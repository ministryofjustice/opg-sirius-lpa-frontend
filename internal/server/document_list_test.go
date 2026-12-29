package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/shared"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type mockDocumentListClient struct {
	mock.Mock
}

func (m *mockDocumentListClient) CasesByDonor(ctx sirius.Context, id int) ([]sirius.Case, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]sirius.Case), args.Error(1)
}

func (m *mockDocumentListClient) Person(ctx sirius.Context, id int) (sirius.Person, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sirius.Person), args.Error(1)
}

func (m *mockDocumentListClient) GetPersonDocuments(ctx sirius.Context, personID int, caseIDs []string) (sirius.DocumentList, error) {
	args := m.Called(ctx, personID, caseIDs)
	return args.Get(0).(sirius.DocumentList), args.Error(1)
}

func (m *mockDocumentListClient) DownloadMultiple(ctx sirius.Context, docIDs []string) (*http.Response, error) {
	args := m.Called(ctx, docIDs)
	return args.Get(0).(*http.Response), args.Error(1)
}

func (m *mockDocumentListClient) GetUserPermissions(ctx sirius.Context) (sirius.Permissions, error) {
	args := m.Called(ctx)
	return args.Get(0).(sirius.Permissions), args.Error(1)
}

func (m *mockDocumentListClient) GetDraftCount(ctx sirius.Context, caseType string, caseId int) (sirius.DocumentDraftCount, error) {
	args := m.Called(ctx, caseType, caseId)
	return args.Get(0).(sirius.DocumentDraftCount), args.Error(1)
}

func (m *mockDocumentListClient) PersonReferences(ctx sirius.Context, id int) ([]sirius.PersonReference, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]sirius.PersonReference), args.Error(1)
}

func (m *mockDocumentListClient) TasksForCase(ctx sirius.Context, caseId int) ([]sirius.Task, error) {
	args := m.Called(ctx, caseId)
	return args.Get(0).([]sirius.Task), args.Error(1)
}

var singleDocumentList = sirius.DocumentList{
	Limit: 999,
	Pages: sirius.Pages{
		Current: 1,
		Total:   1,
	},
	Total: 1,
	Documents: []sirius.Document{
		{
			ID:                  639,
			UUID:                "31e6f4c2-5f8b-47c3-bc98-64b47c938e52",
			Type:                "Save",
			FriendlyDescription: "Letter",
			CreatedDate:         "25/07/2022 14:17:13",
			Direction:           shared.DocumentDirectionOut,
			FileName:            "LP-NA-3A.pdf",
			MimeType:            "application/pdf",
			CaseItems: []sirius.Case{
				{
					UID:      "7000-1234-0000",
					SubType:  "pfa",
					CaseType: "LPA",
				},
			},
			SystemType: "LP-NA-3A",
		},
	},
}

var twoCasesDocumentList = sirius.DocumentList{
	Limit: 999,
	Pages: sirius.Pages{
		Current: 1,
		Total:   1,
	},
	Total: 2,
	Documents: []sirius.Document{
		{
			ID:                  443,
			UUID:                "c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd",
			Type:                "LPA",
			FriendlyDescription: "LP1H - Health Instrument",
			CreatedDate:         "01/06/2022 15:39:01",
			Direction:           shared.DocumentDirectionIn,
			FileName:            "LP1H.pdf",
			MimeType:            "application/pdf",
			CaseItems: []sirius.Case{
				{
					UID:      "7000-9876-0000",
					SubType:  "hw",
					CaseType: "LPA",
				},
			},
			SubType: "hw",
		},
		{
			ID:                  639,
			UUID:                "31e6f4c2-5f8b-47c3-bc98-64b47c938e52",
			Type:                "Save",
			FriendlyDescription: "Letter",
			CreatedDate:         "25/07/2022 14:17:13",
			Direction:           shared.DocumentDirectionEmpty,
			FileName:            "LP-NA-3A.pdf",
			MimeType:            "application/pdf",
			CaseItems: []sirius.Case{
				{
					UID:      "7000-1234-0000",
					SubType:  "pfa",
					CaseType: "LPA",
				},
			},
			SystemType: "LP-NA-3A",
		},
	},
}

var allDocumentList = sirius.DocumentList{
	Limit: 999,
	Pages: sirius.Pages{
		Current: 1,
		Total:   1,
	},
	Total: 3,
	Documents: []sirius.Document{
		{
			ID:                  443,
			UUID:                "c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd",
			Type:                "LPA",
			FriendlyDescription: "LP1H - Health Instrument",
			CreatedDate:         "01/06/2022 15:39:01",
			Direction:           shared.DocumentDirectionIn,
			FileName:            "LP1H.pdf",
			MimeType:            "application/pdf",
			CaseItems: []sirius.Case{
				{
					UID:      "7000-9876-0000",
					SubType:  "hw",
					CaseType: "LPA",
				},
			},
			SubType: "hw",
		},
		{
			ID:                  639,
			UUID:                "31e6f4c2-5f8b-47c3-bc98-64b47c938e52",
			Type:                "Save",
			FriendlyDescription: "Letter",
			CreatedDate:         "25/07/2022 14:17:13",
			Direction:           shared.DocumentDirectionOut,
			FileName:            "LP-NA-3A.pdf",
			MimeType:            "application/pdf",
			CaseItems: []sirius.Case{
				{
					UID:      "7000-1234-0000",
					SubType:  "pfa",
					CaseType: "LPA",
				},
			},
			SystemType: "LP-NA-3A",
		},
		{
			ID:                  928,
			UUID:                "d9e12f73-3ab2-4d24-9a63-6b0b3e49b1c5",
			Type:                "Application Related",
			FriendlyDescription: "EPA.pdf",
			CreatedDate:         "08/01/2025 10:36:41",
			Direction:           shared.DocumentDirectionIn,
			FileName:            "EPA.pdf",
			MimeType:            "application/pdf",
			CaseItems: []sirius.Case{
				{
					UID:      "7000-5678-0000",
					SubType:  "pfa",
					CaseType: "EPA",
				},
			},
			SubType: "pfa",
		},
	},
}

var expectedDonor = sirius.Person{
	ID:        82,
	Firstname: "Jane",
	Surname:   "Doe",
}

func TestGetDocumentList(t *testing.T) {
	cases := []sirius.Case{
		{
			ID:       1,
			CaseType: "LPA",
			SubType:  "PFA",
			UID:      "7000-1234-0000",
		},
		{
			ID:       2,
			CaseType: "LPA",
			SubType:  "HW",
			UID:      "7000-9876-0000",
		},
		{
			ID:       3,
			CaseType: "EPA",
			SubType:  "PFA",
			UID:      "7000-5678-0000",
		},
	}

	tests := []struct {
		name                      string
		cases                     []sirius.Case
		documentList              sirius.DocumentList
		expectedMultiple          bool
		expectedCases             []sirius.Case
		caseIDs                   []string
		caseUids                  string
		selectedCaseIds           string
		path                      string
		hasV1PersonsGetPermission bool
	}{
		{
			name:                      "on person with multiple cases",
			cases:                     cases,
			documentList:              allDocumentList,
			expectedMultiple:          true,
			expectedCases:             cases,
			selectedCaseIds:           "1+2+3",
			caseIDs:                   []string(nil),
			path:                      "/donor/82/documents",
			hasV1PersonsGetPermission: true,
		},
		{
			name:                      "on person with one case",
			cases:                     cases[:1],
			documentList:              singleDocumentList,
			expectedMultiple:          false,
			expectedCases:             cases[:1],
			caseIDs:                   []string(nil),
			selectedCaseIds:           "1",
			path:                      "/donor/82/documents",
			hasV1PersonsGetPermission: false,
		},
		{
			name:                      "one case specified",
			cases:                     cases,
			documentList:              singleDocumentList,
			expectedMultiple:          false,
			expectedCases:             []sirius.Case{cases[0]},
			caseIDs:                   []string{"1"},
			caseUids:                  "&uid[]=7000-1234-0000",
			selectedCaseIds:           "1",
			path:                      "/donor/82/documents?uid[]=7000-1234-0000",
			hasV1PersonsGetPermission: false,
		},
		{
			name:                      "multiple cases specified",
			cases:                     cases,
			documentList:              twoCasesDocumentList,
			expectedMultiple:          true,
			expectedCases:             []sirius.Case{cases[0], cases[1]},
			caseIDs:                   []string{"1", "2"},
			caseUids:                  "&uid[]=7000-1234-0000&uid[]=7000-9876-0000",
			selectedCaseIds:           "1+2",
			path:                      "/donor/82/documents?uid[]=7000-1234-0000&uid[]=7000-9876-0000",
			hasV1PersonsGetPermission: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			permissions := sirius.Permissions{}
			if tc.hasV1PersonsGetPermission {
				permissions = sirius.Permissions{"v1-persons": sirius.PermissionType{Permissions: []string{"GET"}}}
			}
			client := &mockDocumentListClient{}
			client.
				On("CasesByDonor", mock.Anything, 82).
				Return(tc.cases, nil)
			client.
				On("GetPersonDocuments", mock.Anything, 82, tc.caseIDs).
				Return(tc.documentList, nil)
			client.
				On("Person", mock.Anything, 82).
				Return(expectedDonor, nil)
			client.
				On("GetUserPermissions", mock.Anything).
				Return(permissions, nil)
			client.
				On("PersonReferences", mock.Anything, 82).
				Return([]sirius.PersonReference{{ID: 987}}, nil)

			if len(tc.expectedCases) == 1 {
				client.
					On("GetDraftCount", mock.Anything, "lpa", 1).
					Return(sirius.DocumentDraftCount{DraftCount: 1}, nil)
				client.
					On("TasksForCase", mock.Anything, 1).
					Return([]sirius.Task{{ID: 990}}, nil)
			}

			headerButtons := SiriusHeaderButtons{
				BackToTimeline: true,
				Calendar:       true,
			}

			var got documentPageData
			template := &mockTemplate{}
			template.
				On("Func", mock.Anything, mock.Anything).
				Run(func(args mock.Arguments) {
					got = args.Get(1).(documentPageData)
				}).
				Return(nil)

			server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

			r, _ := http.NewRequest(http.MethodGet, tc.path, nil)
			_, err := server.serve(r)

			assert.Nil(t, err)
			mock.AssertExpectationsForObjects(t, client, template)

			assert.Equal(t, tc.expectedCases, got.SelectedCases)
			assert.Equal(t, expectedDonor, got.Person)
			assert.Equal(t, tc.documentList, got.DocumentList)
			assert.Equal(t, tc.expectedMultiple, got.MultipleCasesSelected)
			assert.Equal(t, 82, got.DonorID)
			assert.Equal(t, tc.caseUids, got.CaseUids)
			assert.Equal(t, tc.hasV1PersonsGetPermission, got.HasV1PersonsGetPermission)
			assert.Equal(t, tc.selectedCaseIds, got.SelectedCaseIds)
			assert.Equal(t, headerButtons, got.HeaderButtons)
			assert.Equal(t, 1, got.Pane)
		})
	}
}

func TestValidatedDocumentSort(t *testing.T) {
	tests := []struct {
		name              string
		value             string
		multipleCases     bool
		expectedSortOrder string
	}{
		{name: "accepts a supported sort", value: "name-az", expectedSortOrder: "name-az"},
		{name: "accepts case sorting for multiple cases", value: "case-low-high", multipleCases: true, expectedSortOrder: "case-low-high"},
		{name: "rejects case sorting for one case", value: "case-low-high"},
		{name: "rejects an unknown sort", value: "unknown"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedSortOrder, validatedDocumentSort(tc.value, tc.multipleCases))
		})
	}
}

func TestSortDocumentsUsesCreationTimeAndStableIdentityForTies(t *testing.T) {
	documents := []sirius.Document{
		{ID: 3, UUID: "c", FriendlyDescription: "Same", CreatedDate: "02/09/2024 09:00:00"},
		{ID: 2, UUID: "b", FriendlyDescription: "Same", CreatedDate: "03/09/2025 10:00:00"},
		{ID: 1, UUID: "a", FriendlyDescription: "Same", CreatedDate: "03/09/2025 10:00:00"},
	}

	sortDocuments(documents, "name-az")
	assert.Equal(t, []string{"a", "b", "c"}, []string{documents[0].UUID, documents[1].UUID, documents[2].UUID})

	sortDocuments(documents, "date-new-old")
	assert.Equal(t, []string{"a", "b", "c"}, []string{documents[0].UUID, documents[1].UUID, documents[2].UUID})
}

func TestGetDocumentListHasV1PersonsCasesGetPermission(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", UID: "7000-1234-0000"}}

	testCases := []struct {
		name                                   string
		permissions                            sirius.Permissions
		expectedHasV1PersonsCasesGetPermission bool
	}{
		{
			name:                                   "with v1-persons-cases GET permission",
			permissions:                            sirius.Permissions{"v1-persons-cases": sirius.PermissionType{Permissions: []string{"GET"}}},
			expectedHasV1PersonsCasesGetPermission: true,
		},
		{
			name:                                   "without v1-persons-cases GET permission",
			permissions:                            sirius.Permissions{},
			expectedHasV1PersonsCasesGetPermission: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := &mockDocumentListClient{}
			client.
				On("CasesByDonor", mock.Anything, 82).
				Return(cases, nil)
			client.
				On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
				Return(singleDocumentList, nil)
			client.
				On("Person", mock.Anything, 82).
				Return(sirius.Person{}, nil)
			client.
				On("GetUserPermissions", mock.Anything).
				Return(tc.permissions, nil)
			client.
				On("GetDraftCount", mock.Anything, "lpa", 1).
				Return(sirius.DocumentDraftCount{DraftCount: 1}, nil)
			client.
				On("TasksForCase", mock.Anything, 1).
				Return([]sirius.Task{}, nil)
			client.
				On("PersonReferences", mock.Anything, 82).
				Return([]sirius.PersonReference{{ID: 987}}, nil)

			template := &mockTemplate{}
			template.
				On("Func", mock.Anything, mock.MatchedBy(func(data documentPageData) bool {
					return data.HasV1PersonsCasesGetPermission == tc.expectedHasV1PersonsCasesGetPermission
				})).
				Return(nil)

			server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

			req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
			_, err := server.serve(req)

			assert.Nil(t, err)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestDocumentListDownloadMultipleSuccess(t *testing.T) {
	client := &mockDocumentListClient{}

	downloadResp := &http.Response{
		StatusCode: http.StatusCreated,
		Header: http.Header{
			"Content-Type": []string{"content/octet-stream"},
		},
		Body: io.NopCloser(strings.NewReader("document-download-bytes")),
	}

	client.
		On("DownloadMultiple", mock.Anything, []string{"doc-uuid"}).
		Return(downloadResp, nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	form := url.Values{}
	form.Add("document", "doc-uuid")
	form.Add("actionDownload", "true")
	req, _ := http.NewRequest(http.MethodPost, "/donor/82/documents", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", formUrlEncoded)

	resp, err := server.serve(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusCreated, resp.Code)
	assert.Equal(t, "content/octet-stream", resp.Header().Get("Content-Type"))
	assert.Equal(t, "document-download-bytes", resp.Body.String())

	mock.AssertExpectationsForObjects(t, client)
	client.AssertNotCalled(t, "GetPersonDocuments")
}

func TestDocumentListDownloadMultipleError(t *testing.T) {
	client := &mockDocumentListClient{}
	client.
		On("DownloadMultiple", mock.Anything, []string{"doc-uuid"}).
		Return((*http.Response)(nil), errExample)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	form := url.Values{}
	form.Add("document", "doc-uuid")
	form.Add("actionDownload", "true")
	req, _ := http.NewRequest(http.MethodPost, "/donor/82/documents", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", formUrlEncoded)

	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
	client.AssertNotCalled(t, "GetPersonDocuments")
}

func TestDocumentListShowsValidationErrorWhenNoDocumentsSelected(t *testing.T) {
	cases := []sirius.Case{
		{ID: 1, UID: "7000-1234-0000"},
		{ID: 2, UID: "7000-9876-0000"},
	}

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
		Return(allDocumentList, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(expectedDonor, nil)
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)

	var got documentPageData
	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			got = args.Get(1).(documentPageData)
		}).
		Return(nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

	form := url.Values{}
	form.Add("actionDownload", "true")
	req, _ := http.NewRequest(http.MethodPost, "/donor/82/documents", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", formUrlEncoded)

	resp, err := server.serve(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.Code)

	mock.AssertExpectationsForObjects(t, client, template)

	assert.Equal(t, cases, got.SelectedCases)
	assert.Equal(t, expectedDonor, got.Person)
	assert.Equal(t, allDocumentList, got.DocumentList)
	assert.Equal(t, true, got.MultipleCasesSelected)
	assert.Equal(t, 82, got.DonorID)
	assert.Equal(t, false, got.HasV1PersonsGetPermission)
	assert.Equal(t, "1+2", got.SelectedCaseIds)
	assert.Equal(t, SiriusHeaderButtons{
		BackToTimeline: true,
		Calendar:       true,
	}, got.HeaderButtons)
	assert.Equal(t, 1, got.Pane)

	client.AssertNotCalled(t, "DownloadMultiple")
}

func TestDocumentListRecordsPerformanceSpans(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	previousProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		otel.SetTracerProvider(previousProvider)
		assert.NoError(t, provider.Shutdown(context.Background()))
	})

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return([]sirius.Case{}, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, mock.Anything).
		Return(sirius.DocumentList{}, nil)
	client.
		On("Person", mock.Anything, 82).
		Run(func(args mock.Arguments) {
			_, span := otel.Tracer("test").Start(args.Get(0).(sirius.Context).Context, "person-call")
			span.End()
		}).
		Return(expectedDonor, nil)
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{}, nil)

	template := &mockTemplate{}
	template.On("Func", mock.Anything, mock.Anything).Return(nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))
	ctx, requestSpan := provider.Tracer("test").Start(context.Background(), "request")
	request := httptest.NewRequest(http.MethodGet, "/donor/82/documents?sort=name-az", nil).WithContext(ctx)
	_, err := server.serve(request)
	requestSpan.End()

	require.NoError(t, err)
	mock.AssertExpectationsForObjects(t, client, template)

	spans := make(map[string]tracetest.SpanStub)
	for _, span := range exporter.GetSpans() {
		spans[span.Name] = span
	}
	for _, name := range []string{"document-list.load-page-data", "document-list.sort", "document-list.render"} {
		require.Contains(t, spans, name)
		assert.Equal(t, spans["request"].SpanContext.SpanID(), spans[name].Parent.SpanID())
		assert.Contains(t, spans[name].Attributes, attribute.Int("document.count", 0))
	}
	assert.Contains(t, spans["document-list.sort"].Attributes, attribute.String("sort.order", "name-az"))
	require.Contains(t, spans, "person-call")
	assert.Equal(t, spans["document-list.load-page-data"].SpanContext.SpanID(), spans["person-call"].Parent.SpanID())
}

func TestDocumentListReturnsNoContentWhenComparingAndNoDocumentsSelected(t *testing.T) {
	client := &mockDocumentListClient{}

	template := &mockTemplate{}

	server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

	form := url.Values{}
	form.Add("actionDownload", "true")
	form.Add("comparing", "true")
	req, _ := http.NewRequest(http.MethodPost, "/donor/82/documents", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", formUrlEncoded)

	resp, err := server.serve(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, resp.Code)

	client.AssertNotCalled(t, "DownloadMultiple")
	client.AssertNotCalled(t, "GetPersonDocuments")
}

func TestDocumentListDismissValidation(t *testing.T) {
	cases := []sirius.Case{
		{ID: 1, UID: "7000-1234-0000"},
		{ID: 2, UID: "7000-9876-0000"},
		{ID: 3, UID: "7000-5678-0000"},
	}

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string{"1", "2"}).
		Return(twoCasesDocumentList, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(expectedDonor, nil)
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)

	expectedCases := []sirius.Case{cases[0], cases[1]}

	var got documentPageData
	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			got = args.Get(1).(documentPageData)
		}).
		Return(nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

	form := url.Values{}
	form.Add("uid[]", "7000-1234-0000")
	form.Add("uid[]", "7000-9876-0000")
	form.Add("dismissValidation", "true")
	req, _ := http.NewRequest(http.MethodPost, "/donor/82/documents", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", formUrlEncoded)

	resp, err := server.serve(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.Code)

	mock.AssertExpectationsForObjects(t, client, template)

	assert.Equal(t, expectedCases, got.SelectedCases)
	assert.Equal(t, expectedDonor, got.Person)
	assert.Equal(t, twoCasesDocumentList, got.DocumentList)
	assert.Equal(t, true, got.MultipleCasesSelected)
	assert.Equal(t, 82, got.DonorID)
	assert.Equal(t, "&uid[]=7000-1234-0000&uid[]=7000-9876-0000", got.CaseUids)
	assert.Equal(t, false, got.HasV1PersonsGetPermission)
	assert.Equal(t, "1+2", got.SelectedCaseIds)
	assert.Equal(t, SiriusHeaderButtons{
		BackToTimeline: true,
		Calendar:       true,
	}, got.HeaderButtons)
	assert.Equal(t, 1, got.Pane)

	client.AssertNotCalled(t, "DownloadMultiple")
}

func TestDocumentListInvalidDonorID(t *testing.T) {
	client := &mockDocumentListClient{}
	permissions := sirius.Permissions{
		"v1-persons":       {Permissions: []string{"GET"}},
		"v1-persons-cases": {Permissions: []string{"GET"}},
	}
	client.
		On("GetUserPermissions", mock.Anything).
		Return(permissions, nil)
	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/abc/documents", nil)
	_, err := server.serve(req)

	assert.Error(t, err)
}

func TestGetDocumentListWhenCasesByDonorErrors(t *testing.T) {
	client := &mockDocumentListClient{}
	permissions := sirius.Permissions{
		"v1-persons":       {Permissions: []string{"GET"}},
		"v1-persons-cases": {Permissions: []string{"GET"}},
	}
	client.
		On("GetUserPermissions", mock.Anything).
		Return(permissions, nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/0/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, "donor not found", err.Error())
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetDocumentListWhenGetPersonDocumentsErrors(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", SubType: "PFA", UID: "7000-1234-0000"}}

	client := &mockDocumentListClient{}
	permissions := sirius.Permissions{
		"v1-persons":       {Permissions: []string{"GET"}},
		"v1-persons-cases": {Permissions: []string{"GET"}},
	}
	client.
		On("GetUserPermissions", mock.Anything).
		Return(permissions, nil)
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
		Return(sirius.DocumentList{}, errExample)
	client.
		On("GetDraftCount", mock.Anything, "lpa", 1).
		Return(sirius.DocumentDraftCount{DraftCount: 1}, nil)
	client.
		On("TasksForCase", mock.Anything, 1).
		Return([]sirius.Task{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(sirius.Person{ID: 82}, nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetDocumentListWhenPersonErrors(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", SubType: "PFA", UID: "7000-1234-0000"}}

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(sirius.Person{}, errExample)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetDocumentListWhenPermissionsErrors(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", SubType: "PFA", UID: "7000-1234-0000"}}

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
		Return(singleDocumentList, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(sirius.Person{}, nil)
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, errExample)
	client.
		On("GetDraftCount", mock.Anything, "lpa", 1).
		Return(sirius.DocumentDraftCount{DraftCount: 1}, nil)
	client.
		On("TasksForCase", mock.Anything, 1).
		Return([]sirius.Task{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetDocumentListWhenGetDraftCountErrors(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", SubType: "PFA", UID: "7000-1234-0000"}}

	client := &mockDocumentListClient{}
	permissions := sirius.Permissions{
		"v1-persons":       {Permissions: []string{"GET"}},
		"v1-persons-cases": {Permissions: []string{"GET"}},
	}
	client.
		On("GetUserPermissions", mock.Anything).
		Return(permissions, nil)
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetDraftCount", mock.Anything, "lpa", 1).
		Return(sirius.DocumentDraftCount{}, errExample)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(sirius.Person{}, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
		Return(singleDocumentList, nil)
	client.
		On("TasksForCase", mock.Anything, 1).
		Return([]sirius.Task{}, nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
	client.AssertNotCalled(t, "TasksForCase")
}

func TestGetDocumentListWhenGetPersonReferencesErrors(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", SubType: "PFA", UID: "7000-1234-0000"}}

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(sirius.Person{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{}, errExample)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetDocumentListWhenTemplateErrors(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", SubType: "PFA", UID: "7000-1234-0000"}}

	client := &mockDocumentListClient{}
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
		Return(singleDocumentList, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(expectedDonor, nil)
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, nil)
	client.
		On("GetDraftCount", mock.Anything, "lpa", 1).
		Return(sirius.DocumentDraftCount{DraftCount: 1}, nil)
	client.
		On("TasksForCase", mock.Anything, 1).
		Return([]sirius.Task{{ID: 990}}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)

	var got documentPageData
	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			got = args.Get(1).(documentPageData)
		}).
		Return(errExample)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

	req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client, template)

	assert.Equal(t, cases, got.SelectedCases)
	assert.Equal(t, expectedDonor, got.Person)
	assert.Equal(t, singleDocumentList, got.DocumentList)
	assert.Equal(t, false, got.MultipleCasesSelected)
	assert.Equal(t, 82, got.DonorID)
	assert.Equal(t, false, got.HasV1PersonsGetPermission)
	assert.Equal(t, "1", got.SelectedCaseIds)
	assert.Equal(t, SiriusHeaderButtons{
		BackToTimeline: true,
		Calendar:       true,
	}, got.HeaderButtons)
	assert.Equal(t, 1, got.Pane)
}

func TestSuccessMessageFormatter(t *testing.T) {
	tests := []struct {
		name            string
		docFriendlyName string
		docCreatedTime  string
		layout          string
		format          string
		expectedResult  string
	}{
		{
			name:            "valid date format",
			docFriendlyName: "Letter",
			docCreatedTime:  "02/07/2025 14:17:13",
			layout:          "02/01/2006 15:04:05",
			format:          "02/01/2006",
			expectedResult:  "02/07/2025 Letter",
		},
		{
			name:            "different valid date",
			docFriendlyName: "LP1H - Health Instrument",
			docCreatedTime:  "01/06/2022 15:39:01",
			layout:          "02/01/2006 15:04:05",
			format:          "02/01/2006",
			expectedResult:  "01/06/2022 LP1H - Health Instrument",
		},
		{
			name:            "invalid date format",
			docFriendlyName: "Document",
			docCreatedTime:  "invalid-date",
			layout:          "02/01/2006 15:04:05",
			format:          "02/01/2006",
			expectedResult:  "invalid date",
		},
		{
			name:            "empty friendly name",
			docFriendlyName: "",
			docCreatedTime:  "08/01/2025 10:36:41",
			layout:          "02/01/2006 15:04:05",
			format:          "02/01/2006",
			expectedResult:  "08/01/2025 ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := successMessageFormatter(tc.docFriendlyName, tc.docCreatedTime, tc.layout, tc.format)
			assert.Equal(t, tc.expectedResult, result)
		})
	}
}

func TestDocumentListSuccessMessage(t *testing.T) {
	cases := []sirius.Case{{ID: 1, CaseType: "LPA", UID: "7000-1234-0000"}}

	tests := []struct {
		name            string
		queryParams     string
		formValue       string
		expectedSuccess bool
		expectedMessage string
	}{
		{
			name:            "success query with no dismiss notification",
			queryParams:     "?success=true&documentFriendlyName=Letter&documentCreatedTime=02/07/2025%2014:17:13",
			formValue:       "",
			expectedSuccess: true,
			expectedMessage: "02/07/2025 Letter",
		},
		{
			name:            "success query with dismiss notification",
			queryParams:     "?success=true&documentFriendlyName=Letter&documentCreatedTime=02/07/2025%2014:17:13",
			formValue:       "true",
			expectedSuccess: false,
			expectedMessage: "",
		},
		{
			name:            "no success query",
			queryParams:     "?documentFriendlyName=Letter",
			formValue:       "",
			expectedSuccess: false,
			expectedMessage: "",
		},
		{
			name:            "success with invalid date",
			queryParams:     "?success=true&documentFriendlyName=Letter&documentCreatedTime=invalid",
			formValue:       "",
			expectedSuccess: true,
			expectedMessage: "invalid date",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := &mockDocumentListClient{}
			client.
				On("CasesByDonor", mock.Anything, 82).
				Return(cases, nil)
			client.
				On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
				Return(singleDocumentList, nil)
			client.
				On("Person", mock.Anything, 82).
				Return(expectedDonor, nil)
			client.
				On("GetUserPermissions", mock.Anything).
				Return(sirius.Permissions{}, nil)
			client.
				On("GetDraftCount", mock.Anything, "lpa", 1).
				Return(sirius.DocumentDraftCount{DraftCount: 1}, nil)
			client.
				On("TasksForCase", mock.Anything, 1).
				Return([]sirius.Task{}, nil)
			client.
				On("PersonReferences", mock.Anything, 82).
				Return([]sirius.PersonReference{{ID: 987}}, nil)

			template := &mockTemplate{}
			template.
				On("Func", mock.Anything, mock.MatchedBy(func(data documentPageData) bool {
					return data.Success == tc.expectedSuccess && data.SuccessMessage == tc.expectedMessage
				})).
				Return(nil)

			server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

			form := url.Values{}
			if tc.formValue != "" {
				form.Add("dismissNotification", tc.formValue)
			}
			req, _ := http.NewRequest(http.MethodGet, "/donor/82/documents"+tc.queryParams, nil)
			if len(form) > 0 {
				req.Form = form
			}

			resp, err := server.serve(req)

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.Code)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestDocumentListDownloadMultipleInfectedError(t *testing.T) {
	infectedFileStatus := errors.New("400")
	cases := []sirius.Case{
		{ID: 1, UID: "7000-1234-0000"},
		{ID: 2, UID: "7000-9876-0000"},
	}

	client := &mockDocumentListClient{}
	client.
		On("DownloadMultiple", mock.Anything, []string{"doc-uuid"}).
		Return((*http.Response)(nil), infectedFileStatus)
	client.
		On("CasesByDonor", mock.Anything, 82).
		Return(cases, nil)
	client.
		On("GetPersonDocuments", mock.Anything, 82, []string(nil)).
		Return(allDocumentList, nil)
	client.
		On("Person", mock.Anything, 82).
		Return(expectedDonor, nil)
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, nil)
	client.
		On("PersonReferences", mock.Anything, 82).
		Return([]sirius.PersonReference{{ID: 987}}, nil)

	var got documentPageData
	template := &mockTemplate{}
	template.
		On("Func", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			got = args.Get(1).(documentPageData)
		}).
		Return(nil)

	server := newMockServer("/donor/{id}/documents", DocumentList(client, template.Func))

	form := url.Values{}
	form.Add("document", "doc-uuid")
	form.Add("actionDownload", "true")
	form.Add("sort", "name-az")
	req, _ := http.NewRequest(http.MethodPost, "/donor/82/documents", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", formUrlEncoded)

	resp, err := server.serve(req)

	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.Code)

	mock.AssertExpectationsForObjects(t, client, template)

	assert.Equal(t, cases, got.SelectedCases)
	assert.Equal(t, expectedDonor, got.Person)
	assert.Equal(t, allDocumentList, got.DocumentList)
	assert.Equal(t, true, got.MultipleCasesSelected)
	assert.Equal(t, 82, got.DonorID)
	assert.Equal(t, false, got.HasV1PersonsGetPermission)
	assert.Equal(t, "name-az", got.SortOrder)
	assert.Equal(t, "EPA.pdf", got.DocumentList.Documents[0].FriendlyDescription)
	assert.Equal(t, "1+2", got.SelectedCaseIds)
	assert.Equal(t, SiriusHeaderButtons{
		BackToTimeline: true,
		Calendar:       true,
	}, got.HeaderButtons)
	assert.Equal(t, 1, got.Pane)
	assert.Equal(t, sirius.ValidationError{
		Detail: "One or more of the following documents could not be downloaded due to being infected.",
	}, got.Error)

	client.AssertNotCalled(t, "DownloadMultiple")
}
