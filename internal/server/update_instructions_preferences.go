package server

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
)

type UpdateInstructionsPreferencesClient interface {
	Lpa(sirius.Context, int) (sirius.Lpa, error)
	UpdateInstructionsPreferences(ctx sirius.Context, id int, instructions sirius.InstructionsPreferences) error
}

type updateInstructionsPreferencesData struct {
	XSRFToken string
	Success   bool
	Error     sirius.ValidationError

	InstructionsAndPreferences sirius.InstructionsPreferences

	CaseId       int
	DonorId      int
	SubType      string
	UID          string
	Title        string
	HtmxRedirect string
	HtmxSwap     string
	IsPartial    bool
	FlowQuery    string
}

func UpdateInstructionsPreferences(client UpdateInstructionsPreferencesClient, tmpl template.Template) Handler {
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

		data := updateInstructionsPreferencesData{
			XSRFToken: ctx.XSRFToken,
			CaseId:    caseId,
			DonorId:   donorId,
			FlowQuery: getFlowQuery(r),
			SubType:   strings.ToUpper(lpa.Case.SubType),
			UID:       lpa.Case.UID,
			IsPartial: r.Header.Get("HX-Request") == "true",
			Title:     "Add preferences and instructions",
			InstructionsAndPreferences: sirius.InstructionsPreferences{
				Preferences:           lpa.Preferences,
				Instructions:          lpa.Instructions,
				AdditionalInformation: lpa.AdditionalInformation,
			},
		}

		if r.Method == http.MethodPost {
			instructionsData := sirius.InstructionsPreferences{
				Instructions:          postFormString(r, "instructions"),
				Preferences:           postFormString(r, "preferences"),
				AdditionalInformation: postFormString(r, "additionalInformation"),
			}

			err = client.UpdateInstructionsPreferences(ctx, caseId, instructionsData)

			if ve, ok := err.(sirius.ValidationError); ok {
				w.WriteHeader(http.StatusBadRequest)
				data.Error = ve
			} else if err != nil {
				return err
			} else {
				redirect := fmt.Sprintf("/update-lpa?id=%d&caseId=%d%s#accordion-create-lpa-heading-2", donorId, caseId, data.FlowQuery)

				if data.IsPartial {
					data.HtmxRedirect = redirect
					data.HtmxSwap = "innerHTML show:#accordion-create-lpa-heading-2:top"
					return tmpl(w, data)
				}

				return RedirectError(redirect)
			}
		}

		return tmpl(w, data)
	}
}
