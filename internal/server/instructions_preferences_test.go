package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockInstructionsPreferencesClient struct {
	mock.Mock
}

func (m *mockInstructionsPreferencesClient) Lpa(ctx sirius.Context, id int) (sirius.Lpa, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sirius.Lpa), args.Error(1)
}

func TestGetInstructionsPreferences(t *testing.T) {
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
			client := &mockInstructionsPreferencesClient{}
			client.
				On("Lpa", mock.Anything, 2).
				Return(mockLpa, nil)

			template := &mockTemplate{}
			template.
				On("Func", mock.Anything, instructionsPreferencesData{
					DonorId:   1,
					CaseId:    2,
					UID:       "7000-0000-0000",
					SubType:   "PFA",
					Title:     "View preferences and instructions",
					IsPartial: isHtmxRequest,
					InstructionsAndPreferences: sirius.InstructionsPreferences{
						Preferences:           "Test preferences",
						Instructions:          "Test instructions",
						AdditionalInformation: "Test additional info",
					},
				}).
				Return(nil)

			r, _ := http.NewRequest(http.MethodGet, "/instructions-preferences?id=1&caseId=2", nil)
			if isHtmxRequest {
				r.Header.Add("HX-Request", "true")
			}
			w := httptest.NewRecorder()

			err := InstructionsPreferences(client, template.Func)(w, r)
			resp := w.Result()

			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			mock.AssertExpectationsForObjects(t, client, template)
		})
	}
}

func TestGetInstructionsPreferencesLpaFails(t *testing.T) {
	client := &mockInstructionsPreferencesClient{}
	client.
		On("Lpa", mock.Anything, 2).
		Return(sirius.Lpa{}, errExample)

	template := &mockTemplate{}

	r, _ := http.NewRequest(http.MethodGet, "/instructions-preferences?id=1&caseId=2", nil)
	w := httptest.NewRecorder()

	err := InstructionsPreferences(client, template.Func)(w, r)
	assert.Equal(t, errExample, err)
	mock.AssertExpectationsForObjects(t, client, template)
}

func TestGetInstructionsPreferencesBadQuery(t *testing.T) {
	testCases := map[string]string{
		"no-id":       "/",
		"bad-id":      "/?id=test",
		"bad-case-id": "/?id=123&caseId=test",
	}

	for name, query := range testCases {
		t.Run(name, func(t *testing.T) {
			r, _ := http.NewRequest(http.MethodGet, query, nil)
			w := httptest.NewRecorder()

			err := InstructionsPreferences(nil, nil)(w, r)

			assert.NotNil(t, err)
		})
	}
}
