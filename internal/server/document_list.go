package server

import (
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type DocumentListClient interface {
	DownloadMultiple(ctx sirius.Context, docIDs []string) (*http.Response, error)
	PageVarsClient
}

type documentPageData struct {
	ActionPanelButtons             []ActionPanelButton
	CaseUids                       string
	CloseURL                       string
	Comparing                      bool
	CompareURLs                    map[string]string
	Document                       sirius.Document
	DocumentList                   sirius.DocumentList
	DonorID                        int
	Entity                         string
	Error                          sirius.ValidationError
	HasV1PersonsCasesGetPermission bool
	HasV1PersonsGetPermission      bool
	HeaderButtons                  SiriusHeaderButtons
	IsPartial                      bool
	MultipleCasesSelected          bool
	Person                         sirius.Person
	SelectedCaseIds                string
	SelectedCaseUids               []string
	SelectedCases                  []sirius.Case
	SortOrder                      string
	Success                        bool
	SuccessMessage                 string
	XSRFToken                      string
	Pane                           int
}

func DocumentList(client DocumentListClient, tmpl template.Template) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		tracer := otel.Tracer("github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/server")
		ctx := getContext(r)
		if err := r.ParseForm(); err != nil {
			return err
		}

		selectedDocUUIDs := r.Form["document"]
		var validationErr sirius.ValidationError
		if r.Method == http.MethodPost && len(selectedDocUUIDs) > 0 && r.FormValue("actionDownload") == "true" {
			downloadResp, err := client.DownloadMultiple(ctx, selectedDocUUIDs)
			if err != nil {
				if err.Error() == "400" {
					validationErr.Detail = "One or more of the following documents could not be downloaded due to being infected."
				} else {
					return err
				}
			} else {
				defer downloadResp.Body.Close() //nolint:errcheck // no need to check error when closing body

				for key, values := range downloadResp.Header {
					for _, value := range values {
						w.Header().Add(key, value)
					}
				}

				w.WriteHeader(downloadResp.StatusCode)
				if _, err := io.Copy(w, downloadResp.Body); err != nil {
					return err
				}

				return nil
			}
		}

		compareView := r.FormValue("comparing") == "true"
		if r.Method == http.MethodPost && len(selectedDocUUIDs) == 0 && r.FormValue("actionDownload") == "true" {
			if compareView {
				w.WriteHeader(http.StatusNoContent)
				return nil
			}
			validationErr.Detail = "Select one or more documents and try again."
		}

		pageVarsContext, pageVarsSpan := tracer.Start(r.Context(), "document-list.load-page-data")
		pageVars, err := GetPageValues(client, r.WithContext(pageVarsContext), true)
		if err != nil {
			pageVarsSpan.SetStatus(codes.Error, "failed to load document-list data")
			pageVarsSpan.End()
			return err
		}
		pageVarsSpan.SetAttributes(attribute.Int("document.count", len(pageVars.DocumentList.Documents)))
		pageVarsSpan.End()

		if pageVars.DonorID == 0 {
			return errors.New("donor not found")
		}

		multipleCasesSelected := len(pageVars.CaseUidsCollection) > 1 || (len(pageVars.CaseUidsCollection) == 0 && len(pageVars.CasesOnDonor) > 1)
		sortOrder := ""
		if !compareView {
			sortOrder = validatedDocumentSort(r.FormValue("sort"), multipleCasesSelected)
			_, sortSpan := tracer.Start(r.Context(), "document-list.sort")
			sortSpan.SetAttributes(
				attribute.Int("document.count", len(pageVars.DocumentList.Documents)),
				attribute.String("sort.order", sortOrder),
			)
			sortDocuments(pageVars.DocumentList.Documents, sortOrder)
			sortSpan.End()
		}

		successMessage := ""
		isSuccess := r.URL.Query().Get("success") == "true" && r.FormValue("dismissNotification") != "true"

		if isSuccess {
			successMessage = successMessageFormatter(r.URL.Query().Get("documentFriendlyName"), r.URL.Query().Get("documentCreatedTime"), "02/01/2006 15:04:05", "02/01/2006")
		}

		data := documentPageData{
			Comparing:                      compareView,
			DocumentList:                   pageVars.DocumentList,
			DonorID:                        pageVars.DonorID,
			Error:                          validationErr,
			HasV1PersonsCasesGetPermission: pageVars.HasV1PersonsCasesGetPermission,
			HasV1PersonsGetPermission:      pageVars.HasV1PersonsGetPermission,
			IsPartial:                      ctx.IsPartial,
			MultipleCasesSelected:          multipleCasesSelected,
			Person:                         pageVars.Person,
			SelectedCaseUids:               pageVars.CaseUidsCollection,
			SelectedCases:                  pageVars.SelectedCases,
			SortOrder:                      sortOrder,
			Success:                        isSuccess,
			SuccessMessage:                 successMessage,
			XSRFToken:                      ctx.XSRFToken,
			Pane:                           1,
		}

		uidParams := buildUIDQueryString(pageVars.CaseUidsCollection)

		data.CaseUids = uidParams

		for index, selectedCase := range data.SelectedCases {
			if index != 0 {
				data.SelectedCaseIds += "+"
			}
			data.SelectedCaseIds += strconv.Itoa(selectedCase.ID)
		}

		data.ActionPanelButtons = GetActionPanelButtons(data.SelectedCases, data.DonorID, uidParams, pageVars.DraftCount > 0, pageVars.PersonReferences, len(pageVars.Person.Children) > 0, pageVars.TaskIDs, pageVars.UserPermissions)

		data.HeaderButtons = SiriusHeaderButtons{
			BackToTimeline: true,
			Calendar:       true,
		}

		data.HasV1PersonsGetPermission = pageVars.HasV1PersonsGetPermission
		data.HasV1PersonsCasesGetPermission = pageVars.HasV1PersonsCasesGetPermission

		_, renderSpan := tracer.Start(r.Context(), "document-list.render")
		renderSpan.SetAttributes(attribute.Int("document.count", len(pageVars.DocumentList.Documents)))
		err = tmpl(w, data)
		if err != nil {
			renderSpan.SetStatus(codes.Error, "failed to render document list")
		}
		renderSpan.End()
		return err
	}
}

func validatedDocumentSort(value string, multipleCasesSelected bool) string {
	switch value {
	case "date-new-old", "date-old-new", "direction-incoming", "direction-outgoing", "type-az", "type-za", "name-az", "name-za":
		return value
	case "case-low-high", "case-high-low":
		if multipleCasesSelected {
			return value
		}
	}

	return ""
}

func sortDocuments(documents []sirius.Document, sortOrder string) {
	if sortOrder == "" {
		return
	}

	sort.Slice(documents, func(i, j int) bool {
		a, b := documents[i], documents[j]
		primary := compareDocumentSortValues(a, b, sortOrder)
		if primary != 0 {
			return primary < 0
		}

		if sortOrder != "date-new-old" && sortOrder != "date-old-new" {
			if created := compareDocumentCreatedDates(b, a); created != 0 {
				return created < 0
			}
		}

		if a.UUID != b.UUID {
			return a.UUID < b.UUID
		}
		return a.ID < b.ID
	})
}

func compareDocumentSortValues(a, b sirius.Document, sortOrder string) int {
	switch sortOrder {
	case "date-new-old":
		return compareDocumentCreatedDates(b, a)
	case "date-old-new":
		return compareDocumentCreatedDates(a, b)
	case "direction-incoming":
		return strings.Compare(strings.ToLower(a.Direction.Key()), strings.ToLower(b.Direction.Key()))
	case "direction-outgoing":
		return strings.Compare(strings.ToLower(b.Direction.Key()), strings.ToLower(a.Direction.Key()))
	case "type-az", "type-za":
		aType, bType := documentTypeSortValue(a), documentTypeSortValue(b)
		if sortOrder == "type-za" {
			aType, bType = bType, aType
		}
		return strings.Compare(aType, bType)
	case "name-az", "name-za":
		aName, bName := strings.ToLower(strings.TrimSpace(a.FriendlyDescription)), strings.ToLower(strings.TrimSpace(b.FriendlyDescription))
		if sortOrder == "name-za" {
			aName, bName = bName, aName
		}
		return strings.Compare(aName, bName)
	case "case-low-high", "case-high-low":
		aCase, bCase := documentCaseSortValue(a), documentCaseSortValue(b)
		if sortOrder == "case-high-low" {
			aCase, bCase = bCase, aCase
		}
		return strings.Compare(aCase, bCase)
	default:
		return 0
	}
}

func documentTypeSortValue(document sirius.Document) string {
	switch document.Direction.Key() {
	case "Outgoing":
		return strings.ToLower(strings.TrimSpace(document.SystemType))
	case "Incoming":
		return strings.ToLower(strings.TrimSpace(document.Type + subtypeSuffix(document.SubType)))
	default:
		if document.Type == "Correspondence" {
			return strings.ToLower(strings.TrimSpace(document.SubType))
		}
		return ""
	}
}

func subtypeSuffix(subtype string) string {
	if subtype == "" {
		return ""
	}
	return " - " + strings.ToUpper(strings.TrimSpace(subtype))
}

func documentCaseSortValue(document sirius.Document) string {
	if len(document.CaseItems) == 0 {
		return ""
	}
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(document.CaseItems[0].UID), "-", ""))
}

func compareDocumentCreatedDates(a, b sirius.Document) int {
	aDate, aErr := time.Parse("02/01/2006 15:04:05", a.CreatedDate)
	bDate, bErr := time.Parse("02/01/2006 15:04:05", b.CreatedDate)
	if aErr == nil && bErr == nil {
		if aDate.Before(bDate) {
			return -1
		}
		if aDate.After(bDate) {
			return 1
		}
		return 0
	}
	return strings.Compare(a.CreatedDate, b.CreatedDate)
}

func successMessageFormatter(docFriendlyName string, docCreatedTime, layout string, format string) string {
	t, err := time.Parse(layout, docCreatedTime)
	if err != nil {
		return "invalid date"
	}

	return t.Format(format) + " " + docFriendlyName
}

func buildUIDQueryString(uids []string) string {
	var result string
	for _, uid := range uids {
		result += "&uid[]=" + uid
	}
	return result
}
