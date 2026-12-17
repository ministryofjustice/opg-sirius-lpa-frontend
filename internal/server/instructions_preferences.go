package server

import (
	"net/http"
	"strings"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
)

type InstructionsPreferencesClient interface {
	Lpa(sirius.Context, int) (sirius.Lpa, error)
}

type instructionsPreferencesData struct {
	XSRFToken                  string
	InstructionsAndPreferences sirius.InstructionsPreferences

	CaseId    int
	DonorId   int
	SubType   string
	UID       string
	Title     string
	IsPartial bool
	FlowQuery string
}

func InstructionsPreferences(client InstructionsPreferencesClient, tmpl template.Template) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		ctx := getContext(r)

		donorId, err := strToIntOrStatusError(r.FormValue("id"))
		if err != nil {
			return err
		}

		caseId, err := strToIntOrStatusError(r.FormValue("caseId"))
		if err != nil {
			return err
		}

		lpa, err := client.Lpa(ctx, caseId)
		if err != nil {
			return err
		}

		data := instructionsPreferencesData{
			XSRFToken: ctx.XSRFToken,
			CaseId:    caseId,
			DonorId:   donorId,
			SubType:   strings.ToUpper(lpa.Case.SubType),
			UID:       lpa.Case.UID,
			FlowQuery: getFlowQuery(r),
			IsPartial: r.Header.Get("HX-Request") == "true",
			Title:     "View preferences and instructions",
			InstructionsAndPreferences: sirius.InstructionsPreferences{
				Preferences:           lpa.Preferences,
				Instructions:          lpa.Instructions,
				AdditionalInformation: lpa.AdditionalInformation,
			},
		}

		return tmpl(w, data)
	}
}
