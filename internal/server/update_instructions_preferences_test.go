package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockUpdateInstructionsPreferencesClient struct {
	mock.Mock
}

func (m *mockUpdateInstructionsPreferencesClient) Lpa(ctx sirius.Context, id int) (sirius.Lpa, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sirius.Lpa), args.Error(1)
}

func (m *mockUpdateInstructionsPreferencesClient) UpdateInstructionsPreferences(ctx sirius.Context, id int, instructions sirius.InstructionsPreferences) error {
	args := m.Called(ctx, id, instructions)
	return args.Error(0)
}

func TestGetUpdateInstructionsPreferences(t *testing.T) {
	for _, isHtmxRequest := range []bool{false, true} {
		t.Run("Is Htmx: "+strconv.FormatBool(isHtmxRequest), func(t *testing.T) {
			mockLpa := sirius.Lpa{
				ID:                    2,
				UID:                   "7000-0000-0000",
				SubType:               "pfa",
				Preferences:           "Test preferences",
				Instructions:          "Test instructions",
				AdditionalInformation: "Test additional info",
			}
			client := &mockUpdateInstructionsPreferencesClient{}
			client.
				On("Lpa", mock.Anything, 2).
				Return(mockLpa, nil)

			template := &mockTemplate{}
			template.
				On("Func", mock.Anything, updateInstructionsPreferencesData{
					DonorId:   1,
					CaseId:    2,
					UID:       "7000-0000-0000",
					SubType:   "PFA",
					Title:     "Add preferences and instructions",
					IsPartial: isHtmxRequest,
					InstructionsAndPreferences: sirius.InstructionsPreferences{
						Preferences:           "Test preferences",
						Instructions:          "Test instructions",
						AdditionalInformation: "Test additional info",
					},
				}).
				Return(nil)

			r, _ := http.NewRequest(http.MethodGet, "/update-instructions-preferences?id=1&caseId=2", nil)
			if isHtmxRequest {
				r.Header.Add("HX-Request", "true")
			}
			w := httptest.NewRecorder()

			err := UpdateInstructionsPreferences(client, template.Func)(w, r)
			resp := w.Result()

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestGetUpdateInstructionsPreferencesLpaFails(t *testing.T) {
	client := &mockUpdateInstructionsPreferencesClient{}
	client.
		On("Lpa", mock.Anything, 2).
		Return(sirius.Lpa{}, errExample)

	template := &mockTemplate{}

	r, _ := http.NewRequest(http.MethodGet, "/update-instructions-preferences?id=1&caseId=2", nil)
	w := httptest.NewRecorder()

	err := UpdateInstructionsPreferences(client, template.Func)(w, r)
	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client, template)
}

func TestGetUpdateInstructionsPreferencesBadQuery(t *testing.T) {
	testCases := map[string]string{
		"no-id":       "/",
		"bad-id":      "/?id=test",
		"bad-case-id": "/?id=123&caseId=test",
	}

	for name, query := range testCases {
		t.Run(name, func(t *testing.T) {
			r, _ := http.NewRequest(http.MethodGet, query, nil)
			w := httptest.NewRecorder()

			err := UpdateInstructionsPreferences(nil, nil)(w, r)

			assert.NotNil(t, err)
		})
	}
}

func TestPostUpdateInstructionsPreferences(t *testing.T) {
	tests := []struct {
		name        string
		htmxRequest bool
		swap        string
		error       error
		redirect    string
	}{
		{
			name:        "Submit",
			htmxRequest: false,
			redirect:    "/update-lpa?id=1&caseId=2#accordion-create-lpa-heading-2",
		},
		{
			name:        "Submit API Failure",
			htmxRequest: false,
			error:       errExample,
		},
		{
			name:        "Submit htmx request",
			htmxRequest: true,
			swap:        "innerHTML show:#accordion-create-lpa-heading-2:top",
			redirect:    "/update-lpa?id=1&caseId=2#accordion-create-lpa-heading-2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockLpa := sirius.Lpa{
				ID:      2,
				UID:     "7000-0000-0000",
				SubType: "PFA",
			}
			client := &mockUpdateInstructionsPreferencesClient{}
			client.
				On("Lpa", mock.Anything, 2).
				Return(mockLpa, nil)
			client.
				On("UpdateInstructionsPreferences", mock.Anything, 2, sirius.InstructionsPreferences{
					Preferences:           "Test preferences",
					Instructions:          "Test instructions",
					AdditionalInformation: "Test additional info",
				}).
				Return(tc.error)

			template := &mockTemplate{}
			if tc.htmxRequest {
				template.
					On("Func", mock.Anything, updateInstructionsPreferencesData{
						FlowQuery:    "",
						DonorId:      1,
						CaseId:       2,
						SubType:      "PFA",
						UID:          "7000-0000-0000",
						Title:        "Add preferences and instructions",
						IsPartial:    true,
						HtmxSwap:     tc.swap,
						HtmxRedirect: tc.redirect,
						InstructionsAndPreferences: sirius.InstructionsPreferences{
							Preferences:           "",
							Instructions:          "",
							AdditionalInformation: "",
						},
					}).
					Return(nil)
			}

			form := url.Values{
				"instructions":          {"Test instructions"},
				"preferences":           {"Test preferences"},
				"additionalInformation": {"Test additional info"},
			}

			r, _ := http.NewRequest(http.MethodPost, "/update-instructions-preferences?id=1&caseId=2", strings.NewReader(form.Encode()))
			r.Header.Add("Content-Type", formUrlEncoded)

			if tc.htmxRequest {
				r.Header.Add("HX-Request", "true")
			}
			w := httptest.NewRecorder()

			err := UpdateInstructionsPreferences(client, template.Func)(w, r)
			resp := w.Result()

			expectedErr := tc.error
			if expectedErr == nil && !tc.htmxRequest {
				expectedErr = RedirectError(tc.redirect)
			}
			assert.Equal(t, expectedErr, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestPostUpdateInstructionsPreferencesValidationError(t *testing.T) {
	client := &mockUpdateInstructionsPreferencesClient{}
	client.
		On("Lpa", mock.Anything, 2).
		Return(sirius.Lpa{ID: 2}, nil)
	client.
		On("UpdateInstructionsPreferences", mock.Anything, 2, sirius.InstructionsPreferences{
			Instructions:          "Test instructions",
			AdditionalInformation: "Test additional info",
		}).
		Return(sirius.ValidationError{Field: sirius.FieldErrors{
			"preferences": {"required": "This field is required"},
		}})

	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, updateInstructionsPreferencesData{
			DonorId: 1,
			CaseId:  2,
			Error: sirius.ValidationError{
				Field: sirius.FieldErrors{
					"preferences": {"required": "This field is required"},
				},
			},
			Title: "Add preferences and instructions",
		}).
		Return(nil)

	form := url.Values{
		"instructions":          {"Test instructions"},
		"additionalInformation": {"Test additional info"},
	}

	r, _ := http.NewRequest(http.MethodPost, "/update-instructions-preferences?id=1&caseId=2", strings.NewReader(form.Encode()))
	r.Header.Add("Content-Type", formUrlEncoded)
	w := httptest.NewRecorder()

	err := UpdateInstructionsPreferences(client, template.Func)(w, r)
	assert.Nil(t, err)
	mock.AssertExpectationsForObjects(t, client, template)
}
