package server

import (
	"net/http"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
)

type HomePageClient interface {
	PageVarsClient
	FeatureToggles(ctx sirius.Context) (sirius.FeatureToggles, error)
}

type homePageData struct {
	ActionPanelButtons             []ActionPanelButton
	CaseUids                       string
	HasV1PersonsCasesGetPermission bool
	HasV1PersonsGetPermission      bool
	HeaderButtons                  SiriusHeaderButtons
	Person                         sirius.Person
	SelectedCases                  []sirius.Case
	XSRFToken                      string
}

func HomePage(client HomePageClient, tmpl template.Template) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		ctx := getContext(r)

		featureToggles, err := client.FeatureToggles(ctx)
		if err != nil || !featureToggles.Enabled("poasNewHomePage") {
			return sirius.StatusError{Code: http.StatusForbidden}
		}

		if err := r.ParseForm(); err != nil {
			return err
		}

		pageVars, err := GetPageValues(client, r, true)
		if err != nil {
			return err
		}

		uidParams := buildUIDQueryString(pageVars.CaseUidsCollection)

		data := homePageData{
			XSRFToken:                      ctx.XSRFToken,
			CaseUids:                       uidParams,
			HasV1PersonsCasesGetPermission: pageVars.HasV1PersonsCasesGetPermission,
			HasV1PersonsGetPermission:      pageVars.HasV1PersonsGetPermission,
			Person:                         sirius.Person{},
			SelectedCases:                  pageVars.SelectedCases,
		}

		data.ActionPanelButtons = GetActionPanelButtons(data.SelectedCases, 0, uidParams, pageVars.DraftCount > 0, pageVars.PersonReferences, len(pageVars.Person.Children) > 0, pageVars.TaskIDs, pageVars.UserPermissions)

		data.HeaderButtons = SiriusHeaderButtons{}

		return tmpl(w, data)
	}
}
