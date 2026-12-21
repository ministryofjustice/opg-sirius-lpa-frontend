package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/shared"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockGetLpaHistory struct {
	mock.Mock
}

func (m *mockGetLpaHistory) GetEvents(ctx sirius.Context, donorId string, caseIds []string, sourceTypes []string, eventIds []string, sortBy string) (sirius.LpaEventsResponse, error) {
	args := m.Called(ctx, donorId, caseIds, sourceTypes, eventIds, sortBy)
	return args.Get(0).(sirius.LpaEventsResponse), args.Error(1)
}

func (m *mockGetLpaHistory) RefDataByCategory(ctx sirius.Context, category string) ([]sirius.RefDataItem, error) {
	args := m.Called(ctx, category)
	return args.Get(0).([]sirius.RefDataItem), args.Error(1)
}

func (m *mockGetLpaHistory) GetUserDetails(ctx sirius.Context) (sirius.User, error) {
	args := m.Called(ctx)
	return args.Get(0).(sirius.User), args.Error(1)
}

func TestGetLpaHistory(t *testing.T) {
	feeReductionTypes := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	complaintSubcategories := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	complaintCategories := []sirius.RefDataItem{{Handle: "test", Label: "Test", Subcategories: complaintSubcategories}}
	complainantCategories := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	complaintOrigins := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	compensationTypes := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	feeDecisionTypeCategory := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	user := sirius.User{Roles: []string{"System Admin"}}

	tests := []struct {
		name        string
		path        string
		caseIdsArgs []string
		response    sirius.LpaEventsResponse
	}{
		{
			name:        "all history by default when no case ID provided",
			path:        "/lpa-api/v1/persons/123/events",
			caseIdsArgs: []string(nil),
			response: sirius.LpaEventsResponse{
				Events: []sirius.LpaEvent{
					{
						ID:         99,
						CreatedOn:  "2024-01-01T12:00:00Z",
						Type:       "INS",
						Hash:       "a",
						SourceType: shared.LpaEventSourceTypeLpa,
						OwningCase: sirius.OwningCase{
							ID:       1,
							CaseType: "LPA",
						},
					},
				},
				Limit: 999,
				Total: 1,
				Pages: sirius.Pages{},
				Metadata: sirius.EventMetaData{
					CaseIds: nil,
					SourceTypes: []sirius.SourceType{
						{
							SourceType: shared.LpaEventSourceTypeLpa,
							Total:      1,
						},
					},
				},
			},
		},
		{
			name:        "case histories when multiple IDs provided",
			path:        "/lpa-api/v1/persons/123/events?id[]=1&id[]=2",
			caseIdsArgs: []string{"1", "2"},
			response: sirius.LpaEventsResponse{
				Events: []sirius.LpaEvent{
					{
						ID:         99,
						CreatedOn:  "2024-01-01T12:00:00Z",
						Type:       "INS",
						Hash:       "a",
						SourceType: shared.LpaEventSourceTypeLpa,
						OwningCase: sirius.OwningCase{
							ID:       1,
							CaseType: "LPA",
						},
					},
					{
						ID:         98,
						CreatedOn:  "2024-02-01T12:00:00Z",
						Type:       "INS",
						Hash:       "b",
						SourceType: shared.LpaEventSourceTypeLpa,
						OwningCase: sirius.OwningCase{
							ID:       2,
							CaseType: "LPA",
						},
					},
				},
				Limit: 999,
				Total: 2,
				Pages: sirius.Pages{},
				Metadata: sirius.EventMetaData{
					CaseIds: nil,
					SourceTypes: []sirius.SourceType{
						{
							SourceType: shared.LpaEventSourceTypeLpa,
							Total:      2,
						},
					},
				},
			},
		},
	}

	client := &mockGetLpaHistory{}
	var err error

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client.
				On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).
				Return(feeReductionTypes, nil)
			client.
				On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).
				Return(complaintCategories, nil)
			client.
				On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).
				Return(complainantCategories, nil)
			client.
				On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).
				Return(complaintOrigins, nil)
			client.
				On("RefDataByCategory", mock.Anything, sirius.CompensationType).
				Return(compensationTypes, nil)
			client.
				On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).
				Return(feeDecisionTypeCategory, nil)
			client.
				On("GetUserDetails", mock.Anything).
				Return(user, nil)

			client.
				On("GetEvents", mock.Anything, "123", tc.caseIdsArgs, []string{}, []string{}, "desc").
				Return(tc.response, err)

			template := &mockTemplate{}
			template.
				On("Func", mock.Anything, getLpaHistory{
					FeeReductionTypes:      feeReductionTypes,
					ComplaintCategories:    complaintCategories,
					ComplaintSubcategories: complaintSubcategories,
					ComplainantCategories:  complainantCategories,
					ComplaintOrigins:       complaintOrigins,
					CompensationTypes:      compensationTypes,
					DecisionTypes:          feeDecisionTypeCategory,
					DonorID:                "123",
					Events:                 tc.response.Events,
					EventFilterData:        tc.response.Metadata.SourceTypes,
					DonorFieldOrder:        donorFieldOrder,
					LpaFieldOrder:          lpaFieldOrder,
					EpaFieldOrder:          epaFieldOrder,
					TotalEvents:            tc.response.Total,
					TotalFilteredEvents:    0,
					Form: FilterLpaEventsForm{
						Sort: "desc",
					},
					IsSysAdminUser: true,
				}).
				Return(nil)

			server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, template.Func))

			req, _ := http.NewRequest(http.MethodGet, tc.path, nil)
			resp, err := server.serve(req)

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.Code)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestGetLpaHistoryNormalisesComplaintTitleChanges(t *testing.T) {
	oldTitle := "Old title"
	newTitle := "New title"

	tests := []struct {
		name           string
		inputChanges   interface{}
		expectedChange FieldChange
	}{
		{
			name:           "Complaint title changes from text to text (slice with two elements)",
			inputChanges:   map[string]interface{}{"title": []interface{}{"Old title", "New title"}},
			expectedChange: FieldChange{OldValue: &oldTitle, NewValue: &newTitle},
		},
		{
			name:           "Complaint title changes from null to text (map with new value only)",
			inputChanges:   map[string]interface{}{"title": map[string]interface{}{"1": "New title"}},
			expectedChange: FieldChange{OldValue: nil, NewValue: &newTitle},
		},
		{
			name:           "Complaint title changes from text to null (slice with one element only)",
			inputChanges:   map[string]interface{}{"title": []interface{}{"Old title"}},
			expectedChange: FieldChange{OldValue: &oldTitle, NewValue: nil},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response := sirius.LpaEventsResponse{
				Events: []sirius.LpaEvent{
					{
						ID:         99,
						CreatedOn:  "2024-01-01T12:00:00Z",
						Type:       "UPD",
						Hash:       "a",
						SourceType: shared.LpaEventSourceTypeComplaint,
						OwningCase: sirius.OwningCase{ID: 1, CaseType: "LPA"},
						Changes:    tc.inputChanges,
					},
				},
				Total: 1,
				Metadata: sirius.EventMetaData{
					SourceTypes: []sirius.SourceType{{SourceType: shared.LpaEventSourceTypeComplaint, Total: 1}},
				},
			}

			expectedEvents := []sirius.LpaEvent{
				{
					ID:         99,
					CreatedOn:  "2024-01-01T12:00:00Z",
					Type:       "UPD",
					Hash:       "a",
					SourceType: shared.LpaEventSourceTypeComplaint,
					OwningCase: sirius.OwningCase{ID: 1, CaseType: "LPA"},
					Changes:    map[string]interface{}{"title": tc.expectedChange},
				},
			}

			client := &mockGetLpaHistory{}
			client.On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.CompensationType).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("GetUserDetails", mock.Anything).Return(sirius.User{}, nil)
			client.On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").Return(response, nil)

			template := &mockTemplate{}
			template.On("Func", mock.Anything, mock.MatchedBy(func(data getLpaHistory) bool {
				return assert.Equal(t, expectedEvents, data.Events)
			})).Return(nil)

			server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, template.Func))

			req, _ := http.NewRequest(http.MethodGet, "/lpa-api/v1/persons/123/events", nil)
			resp, err := server.serve(req)

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.Code)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestGetLpaHistoryWhenFailureOnGetUserDetails(t *testing.T) {
	client := &mockGetLpaHistory{}
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.CompensationType).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("GetUserDetails", mock.Anything).
		Return(sirius.User{}, errExample)
	client.
		On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").
		Return(sirius.LpaEventsResponse{}, nil)

	server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/lpa-api/v1/persons/123/events", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetLpaHistoryWhenFailureOnGetEvents(t *testing.T) {
	client := &mockGetLpaHistory{}
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.CompensationType).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("GetUserDetails", mock.Anything).
		Return(sirius.User{}, nil)
	client.On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").Return(sirius.LpaEventsResponse{}, errExample)

	server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, nil))

	req, _ := http.NewRequest(http.MethodGet, "/lpa-api/v1/persons/123/events", nil)
	_, err := server.serve(req)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestPostFiltersLpaHistory(t *testing.T) {
	feeReductionTypes := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	complaintSubcategories := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	complaintCategories := []sirius.RefDataItem{{Handle: "test", Label: "Test", Subcategories: complaintSubcategories}}
	complainantCategories := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	complaintOrigins := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	compensationTypes := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	feeDecisionTypes := []sirius.RefDataItem{{Handle: "test", Label: "Test"}}
	user := sirius.User{Roles: []string{"System Admin"}}

	unfilteredResponse := sirius.LpaEventsResponse{
		Events: []sirius.LpaEvent{
			{
				ID:         103,
				CreatedOn:  "2025-03-03T12:00:00Z",
				Type:       "INS",
				Hash:       "E",
				SourceType: shared.LpaEventSourceTypeAddress,
				OwningCase: sirius.OwningCase{
					ID:       3,
					CaseType: "LPA",
				},
			},
			{
				ID:         102,
				CreatedOn:  "2024-03-02T12:00:00Z",
				Type:       "UPD",
				Hash:       "D",
				SourceType: shared.LpaEventSourceTypePayment,
				OwningCase: sirius.OwningCase{
					ID:       4,
					CaseType: "LPA",
				},
			},
			{
				ID:         101,
				CreatedOn:  "2023-03-01T12:00:00Z",
				Type:       "INS",
				Hash:       "C",
				SourceType: shared.LpaEventSourceTypeLpa,
				OwningCase: sirius.OwningCase{
					ID:       3,
					CaseType: "LPA",
				},
			},
		},
		Limit: 999,
		Total: 3,
		Pages: sirius.Pages{},
		Metadata: sirius.EventMetaData{
			CaseIds: nil,
			SourceTypes: []sirius.SourceType{
				{SourceType: shared.LpaEventSourceTypeLpa, Total: 1},
				{SourceType: shared.LpaEventSourceTypePayment, Total: 1},
				{SourceType: shared.LpaEventSourceTypeAddress, Total: 1},
			},
		},
	}

	filteredResponse := sirius.LpaEventsResponse{
		Events: []sirius.LpaEvent{
			{
				ID:         101,
				CreatedOn:  "2024-03-01T12:00:00Z",
				Type:       "INS",
				Hash:       "c",
				SourceType: shared.LpaEventSourceTypeLpa,
				OwningCase: sirius.OwningCase{
					ID:       3,
					CaseType: "LPA",
				},
			},
			{
				ID:         102,
				CreatedOn:  "2024-03-02T12:00:00Z",
				Type:       "UPD",
				Hash:       "d",
				SourceType: shared.LpaEventSourceTypePayment,
				OwningCase: sirius.OwningCase{
					ID:       4,
					CaseType: "LPA",
				},
			},
		},
		Limit: 999,
		Total: 2,
		Pages: sirius.Pages{},
		Metadata: sirius.EventMetaData{
			CaseIds: nil,
			SourceTypes: []sirius.SourceType{
				{SourceType: shared.LpaEventSourceTypeLpa, Total: 1},
				{SourceType: shared.LpaEventSourceTypePayment, Total: 1},
			},
		},
	}

	client := &mockGetLpaHistory{}
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).
		Return(feeReductionTypes, nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).
		Return(complaintCategories, nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).
		Return(complainantCategories, nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).
		Return(complaintOrigins, nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.CompensationType).
		Return(compensationTypes, nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).
		Return(feeDecisionTypes, nil)
	client.On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").
		Return(unfilteredResponse, nil)
	client.
		On("GetEvents", mock.Anything, "123", []string(nil), []string{"Lpa", "Payment"}, []string{}, "asc").
		Return(filteredResponse, nil)
	client.
		On("GetUserDetails", mock.Anything).
		Return(user, nil)

	template := &mockTemplate{}
	template.On("Func", mock.Anything, getLpaHistory{
		FeeReductionTypes:      feeReductionTypes,
		ComplaintCategories:    complaintCategories,
		ComplaintSubcategories: complaintSubcategories,
		ComplainantCategories:  complainantCategories,
		ComplaintOrigins:       complaintOrigins,
		CompensationTypes:      compensationTypes,
		DecisionTypes:          feeDecisionTypes,
		DonorID:                "123",
		Events:                 filteredResponse.Events,
		EventFilterData:        unfilteredResponse.Metadata.SourceTypes,
		TotalEvents:            unfilteredResponse.Total,
		TotalFilteredEvents:    filteredResponse.Total,
		DonorFieldOrder:        donorFieldOrder,
		LpaFieldOrder:          lpaFieldOrder,
		EpaFieldOrder:          epaFieldOrder,
		IsFiltered:             true,
		Form: FilterLpaEventsForm{
			Types: []string{"Lpa", "Payment"},
			Sort:  "asc",
		},
		IsSysAdminUser: true,
	}).Return(nil)

	server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, template.Func))

	form := url.Values{
		"sort": {"asc"},
		"type": {"Lpa", "Payment"},
	}

	r, _ := http.NewRequest(http.MethodPost, "/lpa-api/v1/persons/123/events", strings.NewReader(form.Encode()))
	r.Header.Add("Content-Type", formUrlEncoded)
	r.PostForm = form
	_, err := server.serve(r)

	assert.Equal(t, nil, err)
	mock.AssertExpectationsForObjects(t, client, template)
}

func TestPostFiltersLpaHistoryWhenFailureOnGetEvents(t *testing.T) {
	client := &mockGetLpaHistory{}
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.CompensationType).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).
		Return([]sirius.RefDataItem(nil), nil)
	client.
		On("GetUserDetails", mock.Anything).
		Return(sirius.User{}, nil)

	client.On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").
		Return(sirius.LpaEventsResponse{}, nil)
	client.
		On("GetEvents", mock.Anything, "123", []string(nil), []string{"Lpa", "Payment"}, []string{}, "asc").
		Return(sirius.LpaEventsResponse{}, errExample)

	server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, nil))

	form := url.Values{
		"sort": {"asc"},
		"type": {"Lpa", "Payment"},
	}

	r, _ := http.NewRequest(http.MethodPost, "/lpa-api/v1/persons/123/events", strings.NewReader(form.Encode()))
	r.Header.Add("Content-Type", formUrlEncoded)
	_, err := server.serve(r)

	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client)
}

func TestGetLpaHistoryNormalisesFeeDecisionChanges(t *testing.T) {
	remission := "DECLINED_REMISSION"
	exemption := "DECLINED_EXEMPTION"
	oldReason := "Old reason"
	newReason := "New reason"
	oldDate := "01/11/2026"
	newDate := "04/11/2026"

	tests := []struct {
		name            string
		eventType       string
		inputChanges    interface{}
		expectedChanges interface{}
	}{
		{
			name:      "Decision type change",
			eventType: "UPD",
			inputChanges: map[string]interface{}{
				"decisionType": []interface{}{"DECLINED_REMISSION", "DECLINED_EXEMPTION"},
			},
			expectedChanges: map[string]interface{}{
				"decisionType": FieldChange{OldValue: &remission, NewValue: &exemption},
			},
		},
		{
			name:      "Decision type and reason change together",
			eventType: "UPD",
			inputChanges: map[string]interface{}{
				"decisionType":   []interface{}{"DECLINED_REMISSION", "DECLINED_EXEMPTION"},
				"decisionReason": []interface{}{"Old reason", "New reason"},
			},
			expectedChanges: map[string]interface{}{
				"decisionType":   FieldChange{OldValue: &remission, NewValue: &exemption},
				"decisionReason": FieldChange{OldValue: &oldReason, NewValue: &newReason},
			},
		},
		{
			name:      "Reason changes from empty string to text",
			eventType: "UPD",
			inputChanges: map[string]interface{}{
				"decisionReason": []interface{}{"", "New reason"},
			},
			expectedChanges: map[string]interface{}{
				"decisionReason": FieldChange{OldValue: nil, NewValue: &newReason},
			},
		},
		{
			name:      "Reason changes from null to text (map with new value only)",
			eventType: "UPD",
			inputChanges: map[string]interface{}{
				"decisionReason": map[string]interface{}{"1": "New reason"},
			},
			expectedChanges: map[string]interface{}{
				"decisionReason": FieldChange{OldValue: nil, NewValue: &newReason},
			},
		},
		{
			name:      "Decision date change",
			eventType: "UPD",
			inputChanges: map[string]interface{}{
				"decisionDate": []interface{}{
					map[string]interface{}{"date": "2026-11-01 00:00:00.000000", "timezone_type": float64(3), "timezone": "UTC"},
					map[string]interface{}{"date": "2026-11-04 00:00:00.000000", "timezone_type": float64(3), "timezone": "UTC"},
				},
			},
			expectedChanges: map[string]interface{}{
				"decisionDate": FieldChange{OldValue: &oldDate, NewValue: &newDate},
			},
		},
		{
			name:      "Insert events are not normalised",
			eventType: "INS",
			inputChanges: map[string]interface{}{
				"decisionType": []interface{}{"DECLINED_REMISSION", "DECLINED_EXEMPTION"},
			},
			expectedChanges: map[string]interface{}{
				"decisionType": []interface{}{"DECLINED_REMISSION", "DECLINED_EXEMPTION"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response := sirius.LpaEventsResponse{
				Events: []sirius.LpaEvent{
					{
						ID:         99,
						CreatedOn:  "2026-11-04T18:17:47+00:00",
						Type:       tc.eventType,
						Hash:       "a",
						SourceType: shared.LpaEventSourceTypeFeeDecision,
						OwningCase: sirius.OwningCase{ID: 1, CaseType: "LPA"},
						Changes:    tc.inputChanges,
					},
				},
				Total: 1,
				Metadata: sirius.EventMetaData{
					SourceTypes: []sirius.SourceType{{SourceType: shared.LpaEventSourceTypeFeeDecision, Total: 1}},
				},
			}

			expectedEvents := []sirius.LpaEvent{
				{
					ID:         99,
					CreatedOn:  "2026-11-04T18:17:47+00:00",
					Type:       tc.eventType,
					Hash:       "a",
					SourceType: shared.LpaEventSourceTypeFeeDecision,
					OwningCase: sirius.OwningCase{ID: 1, CaseType: "LPA"},
					Changes:    tc.expectedChanges,
				},
			}

			client := &mockGetLpaHistory{}
			client.On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.CompensationType).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("GetUserDetails", mock.Anything).Return(sirius.User{}, nil)
			client.On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").Return(response, nil)

			template := &mockTemplate{}
			template.On("Func", mock.Anything, mock.MatchedBy(func(data getLpaHistory) bool {
				return assert.Equal(t, expectedEvents, data.Events)
			})).Return(nil)

			server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, template.Func))

			req, _ := http.NewRequest(http.MethodGet, "/lpa-api/v1/persons/123/events", nil)
			resp, err := server.serve(req)

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.Code)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestGetLpaHistoryNormalisesLpaAppointmentTypeChanges(t *testing.T) {
	tests := []struct {
		name            string
		inputChanges    interface{}
		expectedChanges interface{}
	}{
		{
			name: "Appointment type added",
			inputChanges: map[string]interface{}{
				"caseAttorneySingular": map[string]interface{}{"1": true},
			},
			expectedChanges: map[string]interface{}{
				"caseAttorneySingular": map[string]interface{}{"1": true},
				"appointmentType":      map[string]interface{}{"1": "One attorney appointed"},
			},
		},
		{
			name: "Appointment type updated from singular to jointly",
			inputChanges: map[string]interface{}{
				"caseAttorneySingular": []interface{}{true, false},
				"caseAttorneyJointly":  []interface{}{false, true},
			},
			expectedChanges: map[string]interface{}{
				"caseAttorneySingular": []interface{}{true, false},
				"caseAttorneyJointly":  []interface{}{false, true},
				"appointmentType":      []interface{}{"One attorney appointed", "Jointly"},
			},
		},
		{
			name: "Appointment type updated from jointly and severally to jointly and jointly and severally",
			inputChanges: map[string]interface{}{
				"caseAttorneyJointlyAndSeverally":           []interface{}{true, false},
				"caseAttorneyJointlyAndJointlyAndSeverally": []interface{}{false, true},
			},
			expectedChanges: map[string]interface{}{
				"caseAttorneyJointlyAndSeverally":           []interface{}{true, false},
				"caseAttorneyJointlyAndJointlyAndSeverally": []interface{}{false, true},
				"appointmentType":                           []interface{}{"Jointly and severally", "Jointly for some decisions, jointly and severally for others"},
			},
		},
		{
			name: "Do nothing if there are no appointment type changes",
			inputChanges: map[string]interface{}{
				"randomChange": map[string]interface{}{"1": true},
			},
			expectedChanges: map[string]interface{}{
				"randomChange": map[string]interface{}{"1": true},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response := sirius.LpaEventsResponse{
				Events: []sirius.LpaEvent{
					{
						ID:         99,
						CreatedOn:  "2026-11-04T18:17:47+00:00",
						Type:       "UPD",
						Hash:       "a",
						SourceType: shared.LpaEventSourceTypeLpa,
						OwningCase: sirius.OwningCase{ID: 1, CaseType: "LPA"},
						Changes:    tc.inputChanges,
					},
				},
				Total: 1,
				Metadata: sirius.EventMetaData{
					SourceTypes: []sirius.SourceType{{SourceType: shared.LpaEventSourceTypeLpa, Total: 1}},
				},
			}

			expectedEvents := []sirius.LpaEvent{
				{
					ID:         99,
					CreatedOn:  "2026-11-04T18:17:47+00:00",
					Type:       "UPD",
					Hash:       "a",
					SourceType: shared.LpaEventSourceTypeLpa,
					OwningCase: sirius.OwningCase{ID: 1, CaseType: "LPA"},
					Changes:    tc.expectedChanges,
				},
			}

			client := &mockGetLpaHistory{}
			client.On("RefDataByCategory", mock.Anything, sirius.FeeReductionTypeCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplaintCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplainantCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.ComplaintOrigin).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.CompensationType).Return([]sirius.RefDataItem(nil), nil)
			client.On("RefDataByCategory", mock.Anything, sirius.FeeDecisionTypeCategory).Return([]sirius.RefDataItem(nil), nil)
			client.On("GetUserDetails", mock.Anything).Return(sirius.User{}, nil)
			client.On("GetEvents", mock.Anything, "123", []string(nil), []string{}, []string{}, "desc").Return(response, nil)

			template := &mockTemplate{}
			template.On("Func", mock.Anything, mock.MatchedBy(func(data getLpaHistory) bool {
				return assert.Equal(t, expectedEvents, data.Events)
			})).Return(nil)

			server := newMockServer("/lpa-api/v1/persons/{donorId}/events", GetLpaHistory(client, template.Func))

			req, _ := http.NewRequest(http.MethodGet, "/lpa-api/v1/persons/123/events", nil)
			resp, err := server.serve(req)

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.Code)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}
