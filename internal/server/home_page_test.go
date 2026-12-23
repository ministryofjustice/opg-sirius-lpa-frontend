package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockHomePageClient struct {
	mock.Mock
}

func (m *mockHomePageClient) GetPersonDocuments(ctx sirius.Context, personID int, caseIDs []string) (sirius.DocumentList, error) {
	args := m.Called(ctx, personID, caseIDs)
	return args.Get(0).(sirius.DocumentList), args.Error(1)
}

func (m *mockHomePageClient) CasesByDonor(ctx sirius.Context, id int) ([]sirius.Case, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]sirius.Case), args.Error(1)
}

func (m *mockHomePageClient) GetDraftCount(ctx sirius.Context, caseType string, caseId int) (sirius.DocumentDraftCount, error) {
	args := m.Called(ctx, caseType, caseId)
	return args.Get(0).(sirius.DocumentDraftCount), args.Error(1)
}

func (m *mockHomePageClient) Person(ctx sirius.Context, id int) (sirius.Person, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sirius.Person), args.Error(1)
}

func (m *mockHomePageClient) PersonReferences(ctx sirius.Context, id int) ([]sirius.PersonReference, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]sirius.PersonReference), args.Error(1)
}

func (m *mockHomePageClient) TasksForCase(ctx sirius.Context, caseId int) ([]sirius.Task, error) {
	args := m.Called(ctx, caseId)
	return args.Get(0).([]sirius.Task), args.Error(1)
}

func (m *mockHomePageClient) GetUserPermissions(ctx sirius.Context) (sirius.Permissions, error) {
	args := m.Called(ctx)
	return args.Get(0).(sirius.Permissions), args.Error(1)
}

func (m *mockHomePageClient) FeatureToggles(ctx sirius.Context) (sirius.FeatureToggles, error) {
	args := m.Called(ctx)
	return args.Get(0).(sirius.FeatureToggles), args.Error(1)
}

func TestGetHomePage(t *testing.T) {
	client := &mockHomePageClient{}
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, nil)
	client.
		On("FeatureToggles", mock.Anything).
		Return(sirius.FeatureToggles{"poasNewHomePage": true}, nil)

	template := &mockTemplate{}
	template.
		On("Func", mock.Anything,
			homePageData{
				SelectedCases:                  nil,
				Person:                         sirius.Person{},
				CaseUids:                       "",
				ActionPanelButtons:             GetActionPanelButtons([]sirius.Case{}, 0, "", false, false, false, []int{}, sirius.Permissions{}),
				HasV1PersonsGetPermission:      false,
				HasV1PersonsCasesGetPermission: false,
				HeaderButtons:                  SiriusHeaderButtons{},
			},
		).
		Return(nil)

	server := newMockServer("/home", HomePage(client, template.Func))

	r, _ := http.NewRequest(http.MethodGet, "/home", nil)
	_, err := server.serve(r)

	assert.Nil(t, err)
	mock.AssertExpectationsForObjects(t, client, template)
}

func TestGetHomePageWhenFeatureTogglesErrors(t *testing.T) {
	client := &mockHomePageClient{}
	client.
		On("FeatureToggles", mock.Anything).
		Return(sirius.FeatureToggles{}, sirius.StatusError{Code: http.StatusForbidden})

	server := newMockServer("/home", HomePage(client, nil))

	r, _ := http.NewRequest(http.MethodGet, "/home", nil)
	_, err := server.serve(r)

	assert.Equal(t, sirius.StatusError{Code: http.StatusForbidden}, err)
}

func TestGetHomePageWhenFeatureTogglesNotEnabled(t *testing.T) {
	client := &mockHomePageClient{}
	client.
		On("FeatureToggles", mock.Anything).
		Return(sirius.FeatureToggles{"poasNewHomePage": false}, nil)

	server := newMockServer("/home", HomePage(client, nil))

	r, _ := http.NewRequest(http.MethodGet, "/home", nil)
	_, err := server.serve(r)

	assert.Equal(t, sirius.StatusError{Code: http.StatusForbidden}, err)
}

func TestGetHomePageParseFormError(t *testing.T) {
	client := &mockHomePageClient{}
	client.
		On("FeatureToggles", mock.Anything).
		Return(sirius.FeatureToggles{"poasNewHomePage": true}, nil)

	r, _ := http.NewRequest(http.MethodPost, "/home", strings.NewReader("%zz"))
	r.Header.Add("Content-Type", formUrlEncoded)
	w := httptest.NewRecorder()

	err := HomePage(client, nil)(w, r)

	assert.NotNil(t, err)
}

func TestGetHomePageWhenGetPageVarsErrors(t *testing.T) {
	client := &mockCasePageClient{}
	client.
		On("GetUserPermissions", mock.Anything).
		Return(sirius.Permissions{}, errExample)
	client.
		On("FeatureToggles", mock.Anything).
		Return(sirius.FeatureToggles{"poasNewHomePage": true}, nil)

	server := newMockServer("/home", HomePage(client, nil))

	r, _ := http.NewRequest(http.MethodGet, "/home", nil)
	_, err := server.serve(r)

	assert.Equal(t, errExample, err)
}
