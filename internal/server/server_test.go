package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"

	"github.com/ministryofjustice/opg-go-common/telemetry"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const formUrlEncoded = "application/x-www-form-urlencoded"

var errExample = errors.New("error")

type mockTemplate struct {
	mock.Mock
}

func (t *mockTemplate) Func(w io.Writer, data interface{}) error {
	args := t.Called(w, data)
	return args.Error(0)
}

type anUnauthorizedError struct {
	is bool
}

func (anUnauthorizedError) Error() string {
	return "hey"
}

func (e anUnauthorizedError) IsUnauthorized() bool {
	return e.is
}

// Simulate response write failures without relying on network timing.
type failingResponseWriter struct {
	recorder *httptest.ResponseRecorder
	err      error
	writes   int
}

func (w *failingResponseWriter) Header() http.Header {
	return w.recorder.Header()
}

func (w *failingResponseWriter) WriteHeader(code int) {
	w.recorder.WriteHeader(code)
}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, w.err
}

type failingStringResponseWriter struct {
	*failingResponseWriter
}

func (w *failingStringResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func readLogEntries(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()

	var entries []map[string]any
	decoder := json.NewDecoder(buf)
	for {
		var entry map[string]any
		err := decoder.Decode(&entry)
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		entries = append(entries, entry)
	}
	return entries
}

func TestNew(t *testing.T) {
	assert.Implements(t, (*http.Handler)(nil), New(nil, nil, nil, "", "", ""))
}

func TestErrorHandlerError(t *testing.T) {
	assert := assert.New(t)

	var buf bytes.Buffer
	logHandler := slog.NewJSONHandler(&buf, nil)

	ctx := telemetry.ContextWithLogger(context.Background(), slog.New(logHandler))

	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, errorVars{
			SiriusURL: "http://sirius",
			Code:      http.StatusInternalServerError,
			Error:     "hey",
		}).
		Return(nil)

	handler := errorHandler(template.Func, "http://prefix", "http://sirius")(func(w http.ResponseWriter, r *http.Request) error {
		return errors.New("hey")
	})

	w := httptest.NewRecorder()
	r, _ := http.NewRequestWithContext(ctx, "GET", "/path", nil)

	handler.ServeHTTP(w, r)

	resp := w.Result()

	assert.Equal(http.StatusInternalServerError, resp.StatusCode)
	mock.AssertExpectationsForObjects(t, template)

	data := map[string]string{}
	err := json.Unmarshal(buf.Bytes(), &data)
	assert.Nil(err)
	assert.Equal("hey", data["msg"])
	assert.Equal("ERROR", data["level"])
}

func TestErrorHandlerResponseWriteErrors(t *testing.T) {
	// Only broken pipes from response writes should skip the error page and be logged at INFO.
	tests := []struct {
		name         string
		writeErr     error
		stringWriter bool
		disconnected bool
	}{
		{name: "broken pipe", writeErr: syscall.EPIPE, disconnected: true},
		{name: "wrapped broken pipe from string writer", writeErr: fmt.Errorf("write: %w", syscall.EPIPE), stringWriter: true, disconnected: true},
		{name: "other write error", writeErr: errors.New("write failed")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			ctx := telemetry.ContextWithLogger(context.Background(), slog.New(slog.NewJSONHandler(&buf, nil)))
			w := &failingResponseWriter{recorder: httptest.NewRecorder(), err: tt.writeErr}
			var responseWriter http.ResponseWriter = w
			if tt.stringWriter {
				responseWriter = &failingStringResponseWriter{w}
			}

			errorPageRendered := false
			errorPage := func(w io.Writer, data interface{}) error {
				errorPageRendered = true
				return nil
			}
			handler := errorHandler(errorPage, "", "")(func(w http.ResponseWriter, r *http.Request) error {
				_, err := io.WriteString(w, "response")
				return fmt.Errorf("render response: %w", err)
			})

			handler.ServeHTTP(responseWriter, httptest.NewRequestWithContext(ctx, http.MethodPost, "/update-lpa", nil))

			entries := readLogEntries(t, &buf)
			require.Len(t, entries, 1)
			assert.Equal(t, 1, w.writes)
			if tt.disconnected {
				assert.False(t, errorPageRendered)
				assert.Equal(t, "INFO", entries[0]["level"])
				assert.Equal(t, "client disconnected while writing response", entries[0]["msg"])
				assert.Equal(t, tt.writeErr.Error(), entries[0]["error"])
			} else {
				assert.True(t, errorPageRendered)
				assert.Equal(t, "ERROR", entries[0]["level"])
				assert.Equal(t, "render response: write failed", entries[0]["msg"])
			}
		})
	}
}

func TestErrorHandlerUpstreamBrokenPipe(t *testing.T) {
	// An upstream broken pipe is not evidence that the response connection was closed.
	var buf bytes.Buffer
	ctx := telemetry.ContextWithLogger(context.Background(), slog.New(slog.NewJSONHandler(&buf, nil)))

	errorPageRendered := false
	errorPage := func(w io.Writer, data interface{}) error {
		errorPageRendered = true
		return nil
	}
	handler := errorHandler(errorPage, "", "")(func(w http.ResponseWriter, r *http.Request) error {
		return fmt.Errorf("upstream request: %w", syscall.EPIPE)
	})

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodPost, "/update-lpa", nil))

	entries := readLogEntries(t, &buf)
	require.Len(t, entries, 1)
	assert.Equal(t, "ERROR", entries[0]["level"])
	assert.Equal(t, "upstream request: broken pipe", entries[0]["msg"])
	assert.True(t, errorPageRendered)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestErrorHandlerBrokenPipeWritingErrorResponse(t *testing.T) {
	// Preserve the original error but avoid another write after the error response fails.
	for _, accept := range []string{"text/html", "application/json"} {
		t.Run(accept, func(t *testing.T) {
			var buf bytes.Buffer
			ctx := telemetry.ContextWithLogger(context.Background(), slog.New(slog.NewJSONHandler(&buf, nil)))
			w := &failingResponseWriter{recorder: httptest.NewRecorder(), err: syscall.EPIPE}

			errorPage := func(w io.Writer, data interface{}) error {
				_, err := w.Write([]byte("error page"))
				return err
			}
			handler := errorHandler(errorPage, "", "")(func(w http.ResponseWriter, r *http.Request) error {
				return errors.New("upstream failed")
			})
			r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/update-lpa", nil)
			r.Header.Set("Accept", accept)

			handler.ServeHTTP(w, r)

			entries := readLogEntries(t, &buf)
			require.Len(t, entries, 2)
			assert.Equal(t, "ERROR", entries[0]["level"])
			assert.Equal(t, "upstream failed", entries[0]["msg"])
			assert.Equal(t, "INFO", entries[1]["level"])
			assert.Equal(t, "client disconnected while writing response", entries[1]["msg"])
			assert.Equal(t, 1, w.writes)
		})
	}
}

func TestErrorHandlerUnauthorizedError(t *testing.T) {
	assert := assert.New(t)

	var buf bytes.Buffer
	logHandler := slog.NewJSONHandler(&buf, nil)
	ctx := telemetry.ContextWithLogger(context.Background(), slog.New(logHandler))

	expectedErr := anUnauthorizedError{is: true}

	handler := errorHandler(nil, "/prefix", "http://sirius")(func(w http.ResponseWriter, r *http.Request) error {
		return expectedErr
	})

	w := httptest.NewRecorder()
	r, _ := http.NewRequestWithContext(ctx, "GET", "/path", nil)

	handler.ServeHTTP(w, r)

	resp := w.Result()

	assert.Equal(http.StatusFound, resp.StatusCode)
	assert.Equal("http://sirius/auth?redirect=%2Fprefix%2Fpath", resp.Header.Get("Location"))
}

func TestErrorHandlerJsonError(t *testing.T) {
	assert := assert.New(t)

	expectedError := sirius.ValidationError{
		Detail: "Not valid complaint",
		Field: sirius.FieldErrors{
			"title": {
				"tooShort": "The title must be at least 5 characters",
			},
		},
	}

	var buf bytes.Buffer
	logHandler := slog.NewJSONHandler(&buf, nil)

	ctx := telemetry.ContextWithLogger(context.Background(), slog.New(logHandler))

	handler := errorHandler(nil, "http://prefix", "http://sirius")(func(w http.ResponseWriter, r *http.Request) error {
		return expectedError
	})

	w := httptest.NewRecorder()
	r, _ := http.NewRequestWithContext(ctx, "GET", "/path", nil)
	r.Header.Add("Accept", "application/json")

	handler.ServeHTTP(w, r)

	resp := w.Result()

	assert.Equal(http.StatusBadRequest, resp.StatusCode)
	assert.Equal("application/problem+json", resp.Header.Get("Content-Type"))

	body := new(bytes.Buffer)
	_, _ = body.ReadFrom(resp.Body)
	assert.Equal(`{"title":"Not valid complaint","detail":"Not valid complaint","validationErrors":{"title":{"tooShort":"The title must be at least 5 characters"}}}`, strings.Trim(body.String(), "\n"))

	assert.Nil(buf.Bytes())
}

func TestGetContext(t *testing.T) {
	assert := assert.New(t)

	r, _ := http.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: "XSRF-TOKEN", Value: "z3tVRZ00yx4dHz3KWYv3boLWHZ4/RsCsVAKbvo2SBNc%3D", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	r.AddCookie(&http.Cookie{Name: "another", Value: "one", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})

	ctx := getContext(r)
	assert.Equal(r.Context(), ctx.Context)
	assert.Equal(r.Cookies(), ctx.Cookies)
	assert.Equal("z3tVRZ00yx4dHz3KWYv3boLWHZ4/RsCsVAKbvo2SBNc=", ctx.XSRFToken)
}

func TestGetContextBadXSRFToken(t *testing.T) {
	assert := assert.New(t)

	r, _ := http.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: "XSRF-TOKEN", Value: "%", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	r.AddCookie(&http.Cookie{Name: "another", Value: "one", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})

	ctx := getContext(r)
	assert.Equal(r.Context(), ctx.Context)
	assert.Equal(r.Cookies(), ctx.Cookies)
	assert.Equal("", ctx.XSRFToken)
}

func TestGetContextMissingXSRFToken(t *testing.T) {
	assert := assert.New(t)

	r, _ := http.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: "another", Value: "one", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})

	ctx := getContext(r)
	assert.Equal(r.Context(), ctx.Context)
	assert.Equal(r.Cookies(), ctx.Cookies)
	assert.Equal("", ctx.XSRFToken)
}

func TestXsrfHandlerIncorrectXSRFToken(t *testing.T) {
	var buf bytes.Buffer
	logHandler := slog.NewJSONHandler(&buf, nil)
	logger := slog.New(logHandler)

	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, errorVars{
			SiriusURL: "http://sirius",
			Path:      "/",
			Code:      http.StatusForbidden,
			Error:     "Post request was not valid. Please refresh the page and try again.",
		}).
		Return(nil)

	xsrfMiddleware := xsrfHandler(logger, template.Func, "http://sirius")

	httpHandler := xsrfMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader("xsrfToken=xZKapp6sHWgRoXHJr5W3cy=="))
	req.Header.Add("Content-Type", formUrlEncoded)
	req.AddCookie(&http.Cookie{Name: "XSRF-TOKEN", Value: "cGoJkHDPgQyzRM8TPByxKT==", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})

	respRecorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(respRecorder, req)
	res := respRecorder.Result()

	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestXsrfHandlerMatchesXSRFToken(t *testing.T) {
	var buf bytes.Buffer
	logHandler := slog.NewJSONHandler(&buf, nil)
	logger := slog.New(logHandler)

	template := &mockTemplate{}

	xsrfMiddleware := xsrfHandler(logger, template.Func, "http://sirius")

	httpHandler := xsrfMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader("xsrfToken=HEXyWv4XQyee6TMu7LRsn9=="))
	req.Header.Add("Content-Type", formUrlEncoded)
	req.AddCookie(&http.Cookie{Name: "XSRF-TOKEN", Value: "HEXyWv4XQyee6TMu7LRsn9==", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})

	respRecorder := httptest.NewRecorder()
	httpHandler.ServeHTTP(respRecorder, req)
	res := respRecorder.Result()

	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestPostFormString(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/?name=ignored", strings.NewReader("name=%20%20%09%0Ahello%0A%0A%20%20%09%09"))
	r.Header.Add("Content-Type", formUrlEncoded)

	assert.Equal(t, "hello", postFormString(r, "name"))
}

func TestPostFormInt(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/?name=ignored", strings.NewReader("name=%20%20%09%0A123%0A%0A%20%20%09%09"))
	r.Header.Add("Content-Type", formUrlEncoded)

	n, err := postFormInt(r, "name")
	assert.Equal(t, 123, n)
	assert.Nil(t, err)
}

func TestPostFormDateString(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/?name=ignored", strings.NewReader("name=%20%20%09%0A2022-01-02%0A%0A%20%20%09%09"))
	r.Header.Add("Content-Type", formUrlEncoded)

	assert.Equal(t, sirius.DateString("2022-01-02"), postFormDateString(r, "name"))
}

func TestCancelledContext(t *testing.T) {
	assert := assert.New(t)

	var buf bytes.Buffer
	logHandler := slog.NewJSONHandler(&buf, nil)
	ctx := telemetry.ContextWithLogger(context.Background(), slog.New(logHandler))

	expectedErr := context.Canceled

	template := &mockTemplate{}

	handler := errorHandler(template.Func, "http://prefix", "http://sirius")(func(w http.ResponseWriter, r *http.Request) error {
		return expectedErr
	})

	w := httptest.NewRecorder()
	r, _ := http.NewRequestWithContext(ctx, "POST", "/", strings.NewReader("xsrfToken=the-real-one"))

	handler.ServeHTTP(w, r)

	resp := w.Result()

	assert.Equal(499, resp.StatusCode)
	mock.AssertExpectationsForObjects(t, template)
}
