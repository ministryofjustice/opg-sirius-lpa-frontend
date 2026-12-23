package server

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
)

type ActionPanelClient interface {
	PageVarsClient
}

type ActionPanelData struct {
	XSRFToken          string
	IsPartial          bool
	ActionPanelButtons []ActionPanelButton
}

func ActionPanel(client ActionPanelClient, tmpl template.Template) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		err := r.ParseForm()
		if err != nil {
			return err
		}

		ctx := getContext(r)
		data := ActionPanelData{
			XSRFToken: ctx.XSRFToken,
			IsPartial: ctx.IsPartial,
		}

		pageVars, err := GetPageValues(client, r, false)
		if err != nil {
			return err
		}

		caseUidsString := buildUIDQueryString(pageVars.CaseUidsCollection)

		var personHasLinks bool
		if pageVars.DonorID > 0 {
			personHasLinks = len(pageVars.Person.Children) > 0
		}

		data.ActionPanelButtons = GetActionPanelButtons(pageVars.SelectedCases, pageVars.DonorID, caseUidsString, pageVars.DraftCount > 0, pageVars.PersonReferences, personHasLinks, pageVars.TaskIDs, pageVars.UserPermissions)

		return tmpl(w, data)
	}
}

const (
	ActionPanelTabTimeline = "timeline"
	ActionPanelTabWorkflow = "workflow"
)

var actionPanelWorkflowLabels = map[string]bool{
	"Allocate Case":       true,
	"Assign task":         true,
	"Create relationship": true,
	"Delete relationship": true,
	"Edit dates":          true,
	"Link record":         true,
	"MI reporting":        true,
	"Unlink record":       true,
}

type ActionPanelButton struct {
	Label    string
	URL      string
	IconName string
	Disabled bool
	Hidden   bool
}

func (b ActionPanelButton) Tab() string {
	if actionPanelWorkflowLabels[b.Label] {
		return ActionPanelTabWorkflow
	}
	return ActionPanelTabTimeline
}

func GetActionPanelButtons(selectedCases []sirius.Case, donorId int, caseUids string, hasDrafts bool, hasReferences bool, hasLinks bool, taskIDs []int, userPermissions sirius.Permissions) []ActionPanelButton {
	createDonorUrl := "/create-donor"
	miReportingUrl := "/mi-reporting"
	editCaseUrl := ""
	complaintUrl := ""
	createDocumentUrl := ""
	createInvestigationUrl := ""
	editDocumentUrl := ""
	changeStatusUrl := ""
	paymentsUrl := ""
	newTaskUrl := ""
	editDatesUrl := ""
	allocateCasesUrl := ""
	assignTaskUrl := ""
	warningUrl := ""
	eventUrl := ""
	editDonorUrl := ""
	linkPersonUrl := ""
	unlinkPersonUrl := ""
	deleteRelationshipUrl := ""
	createRelationshipUrl := ""
	createEpaUrl := ""
	createLpaUrl := ""

	if donorId > 0 {
		warningUrl = fmt.Sprintf("/create-warning?id=%d&entity=person%s", donorId, caseUids)
		eventUrl = fmt.Sprintf("/create-event?id=%d&entity=person%s", donorId, caseUids)
		createDonorUrl = fmt.Sprintf("/create-donor?id=%d&entity=person%s", donorId, caseUids)
		editDonorUrl = fmt.Sprintf("/update-donor?id=%d&entity=person%s", donorId, caseUids)
		miReportingUrl = fmt.Sprintf("/mi-reporting?donorId=%d%s", donorId, caseUids)
		linkPersonUrl = fmt.Sprintf("/link-person?id=%d%s", donorId, caseUids)
		unlinkPersonUrl = fmt.Sprintf("/unlink-person?id=%d%s", donorId, caseUids)
		deleteRelationshipUrl = fmt.Sprintf("/delete-relationship?id=%d%s", donorId, caseUids)
		createRelationshipUrl = fmt.Sprintf("/create-relationship?id=%d&entity=person%s", donorId, caseUids)
		createEpaUrl = fmt.Sprintf("/create-epa?id=%d", donorId)
		createLpaUrl = fmt.Sprintf("/create-lpa?id=%d", donorId)
	}

	if len(selectedCases) == 1 { // #nosec G602 -- This is a known false positive
		selectedCase := selectedCases[0]
		caseType := strings.ToLower(selectedCase.CaseType)
		id := selectedCase.ID

		warningUrl = fmt.Sprintf("/create-warning?id=%d&entity=%s%s", donorId, caseType, caseUids)
		eventUrl = fmt.Sprintf("/create-event?id=%d&entity=%s%s", id, caseType, caseUids)
		complaintUrl = fmt.Sprintf("/create-complaint?id=%d&case=%s", id, caseType)
		createDocumentUrl = fmt.Sprintf("/create-document?id=%d&case=%s", id, caseType)
		changeStatusUrl = fmt.Sprintf("/update-status?id=%d&case=%s&donorId=%d%s", id, caseType, donorId, caseUids)
		paymentsUrl = fmt.Sprintf("/payments/%d", id)
		newTaskUrl = fmt.Sprintf("/create-task?id=%d&entity=%s%s", id, caseType, caseUids)
		editDatesUrl = fmt.Sprintf("/update-dates?id=%d&case=%s", id, caseType)
		allocateCasesUrl = fmt.Sprintf("/allocate-cases?id=%d&entity=%s%s", id, caseType, caseUids)
		createInvestigationUrl = fmt.Sprintf("/create-investigation?id=%d&case=%s%s", id, caseType, caseUids)

		if strings.ToLower(selectedCase.CaseType) == "epa" {
			editCaseUrl = fmt.Sprintf("/update-epa?id=%d&caseId=%d", donorId, selectedCases[0].ID) // #nosec G602 -- This is a known false positive
		} else if strings.ToLower(selectedCase.CaseType) == "lpa" {
			editCaseUrl = fmt.Sprintf("/update-lpa?id=%d&caseId=%d", donorId, selectedCases[0].ID) // #nosec G602 -- This is a known false positive
		}

		if hasDrafts {
			editDocumentUrl = fmt.Sprintf("/update-document?id=%d&case=%s", id, caseType)
		}

		if len(taskIDs) > 0 {
			idQuery := ""
			for i, taskID := range taskIDs {
				if i == 0 {
					idQuery += fmt.Sprintf("id=%d", taskID)
				} else {
					idQuery += fmt.Sprintf("&id=%d", taskID)
				}
			}
			assignTaskUrl = fmt.Sprintf("/assign-task?%s&donorId=%d%s", idQuery, donorId, caseUids)
		}
	}
	if len(selectedCases) > 1 {
		idQuery := ""
		caseType := strings.ToLower(selectedCases[0].CaseType)
		for i, c := range selectedCases {
			if i == 0 {
				idQuery += fmt.Sprintf("id=%d", c.ID)
			} else {
				idQuery += fmt.Sprintf("&id=%d", c.ID)
			}
		}
		allocateCasesUrl = fmt.Sprintf("/allocate-cases?%s&entity=%s%s", idQuery, caseType, caseUids)
	}

	return []ActionPanelButton{
		{
			Label:    "Add complaint",
			URL:      complaintUrl,
			IconName: "aw-log-complaint",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-warnings", "POST"),
		},
		{
			Label:    "Add investigation",
			URL:      createInvestigationUrl,
			IconName: "icon-investigation",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-lpas-investigations", "POST"),
		},
		{
			Label:    "Change status",
			URL:      changeStatusUrl,
			IconName: "aw-change-status",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-lpas", "PUT"),
		},
		{
			Label:    "Create document",
			URL:      createDocumentUrl,
			IconName: "aw-new-template",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-lpas-documents-draft", "POST"),
		},
		{
			Label:    "Create donor",
			URL:      createDonorUrl,
			IconName: "aw-create-person",
			Disabled: false,
			Hidden:   !userPermissions.Includes("v1-donors", "POST"),
		},
		{
			Label:    "Create epa case",
			URL:      createEpaUrl,
			IconName: "aw-create-case",
			Disabled: caseUids != "" || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-donors-epas", "POST"),
		},
		{
			Label:    "Create lpa case",
			URL:      createLpaUrl,
			IconName: "aw-create-case",
			Disabled: caseUids != "" || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-donors-lpas", "POST"),
		},
		{
			Label:    "Create warning",
			URL:      warningUrl,
			IconName: "aw-create-warning",
			Disabled: donorId == 0,
			Hidden:   !userPermissions.Includes("v1-warnings", "POST"),
		},
		{
			Label:    "Edit case",
			URL:      editCaseUrl,
			IconName: "aw-edit-case",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-lpas", "PUT"),
		},
		{
			Label:    "Edit donor",
			URL:      editDonorUrl,
			IconName: "aw-edit-person",
			Disabled: donorId == 0,
			Hidden:   !userPermissions.Includes("v1-donors", "PUT"),
		},
		{
			Label:    "Fees",
			URL:      paymentsUrl,
			IconName: "aw-fees",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-payments", "GET"),
		},
		{
			Label:    "New event",
			URL:      eventUrl,
			IconName: "aw-new-event",
			Disabled: donorId == 0,
			Hidden:   !userPermissions.Includes("v1-notes", "POST"),
		},
		{
			Label:    "New task",
			URL:      newTaskUrl,
			IconName: "aw-new-task",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-cases-tasks-post", "POST"),
		},
		{
			Label:    "Retrieve draft",
			URL:      editDocumentUrl,
			IconName: "aw-new-template",
			Disabled: len(selectedCases) != 1 || donorId == 0 || !hasDrafts,
			Hidden:   !userPermissions.Includes("v1-lpas-documents-draft", "POST"),
		},
		{
			Label:    "Allocate Case",
			URL:      allocateCasesUrl,
			IconName: "aw-allocate-case",
			Disabled: len(selectedCases) == 0 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-users-updateusercases", "PUT"),
		},
		{
			Label:    "Assign task",
			URL:      assignTaskUrl,
			IconName: "aw-assign-task",
			Disabled: len(selectedCases) != 1 || donorId == 0 || len(taskIDs) == 0,
			Hidden:   !userPermissions.Includes("v1-cases-tasks-post", "POST"),
		},
		{
			Label:    "Create relationship",
			URL:      createRelationshipUrl,
			IconName: "aw-relationship",
			Disabled: donorId == 0,
			Hidden:   !userPermissions.Includes("v1-persons-references", "POST"),
		},
		{
			Label:    "Delete relationship",
			URL:      deleteRelationshipUrl,
			IconName: "icon-minus",
			Disabled: !hasReferences || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-person-references", "DELETE"),
		},
		{
			Label:    "Edit dates",
			URL:      editDatesUrl,
			IconName: "calendar-open",
			Disabled: len(selectedCases) != 1 || donorId == 0,
			Hidden:   !userPermissions.Includes("v1-lpas", "PUT"),
		},
		{
			Label:    "Link record",
			URL:      linkPersonUrl,
			IconName: "aw-link",
			Disabled: donorId == 0,
			Hidden:   !userPermissions.Includes("v1-person-links", "POST"),
		},
		{
			Label:    "MI reporting",
			URL:      miReportingUrl,
			IconName: "aw-mi",
			Disabled: false,
			Hidden:   !userPermissions.Includes("reporting", "GET"),
		},
		{
			Label:    "Unlink record",
			URL:      unlinkPersonUrl,
			IconName: "aw-unlink",
			Disabled: donorId == 0 || !hasLinks,
			Hidden:   !userPermissions.Includes("v1-person-links", "PATCH"),
		},
	}
}
