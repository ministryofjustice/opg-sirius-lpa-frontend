package server

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"golang.org/x/sync/errgroup"
)

type UpdateDocumentClient interface {
	Documents(ctx sirius.Context, caseType sirius.CaseType, caseId int, docTypes []string, notDocTypes []string) ([]sirius.Document, error)
	Case(ctx sirius.Context, id int) (sirius.Case, error)
	CaseSummary(ctx sirius.Context, uid string) (sirius.CaseSummary, error)
	DocumentByUUID(ctx sirius.Context, uuid string) (sirius.Document, error)
	UpdateDocument(ctx sirius.Context, uuid string, content string) (sirius.Document, error)
	DeleteDocument(ctx sirius.Context, uuid string) error
	CreateDocument(ctx sirius.Context, caseID int, document sirius.Document, docType string, blankSections []string, sendViaNotify bool) (sirius.Document, error)
	DocumentTemplates(ctx sirius.Context, caseType sirius.CaseType) ([]sirius.DocumentTemplateData, error)
	FeatureToggles(ctx sirius.Context) (sirius.FeatureToggles, error)
}

type updateDocumentData struct {
	XSRFToken    string
	IsPartial    bool
	Success      bool
	Error        sirius.ValidationError
	Case         sirius.Case
	CaseSummary  sirius.CaseSummary
	Documents    []sirius.Document
	Document     sirius.Document
	UsesNotify   bool
	Download     string
	SaveAndExit  bool
	PreviewDraft bool
	DownloadUUID string
	DonorId      int

	Section11               string
	Section10And11          string
	Section15               string
	Section11And15          string
	Section10And11And15     string
	Section12And13And15     string
	HasBlankSections        string
	SelectedBlankSections   string
	Section11Count1         string
	Section11Count2         string
	Section11Count3         string
	Section11Count4         string
	BlankSectionsEnabled    bool
	SendingLettersViaNotify bool
	AttorneyCount           int
	CreatedDocument         sirius.Document
	NotifyWarning           string
}

func publishDraftDocument(
	client UpdateDocumentClient,
	ctx sirius.Context,
	caseID int,
	documentUUID string,
	content string,
	blankSections []string,
	sendViaNotify bool,
) (sirius.Document, error) {
	_, err := client.UpdateDocument(ctx, documentUUID, content)
	if err != nil {
		return sirius.Document{}, err
	}

	// need to retrieve for correspondent information
	document, err := client.DocumentByUUID(ctx, documentUUID)
	if err != nil {
		return sirius.Document{}, err
	}

	createdDocument, err := client.CreateDocument(ctx, caseID, document, sirius.TypeSave, blankSections, sendViaNotify)
	if err != nil {
		return sirius.Document{}, err
	}

	err = client.DeleteDocument(ctx, documentUUID)
	if err != nil {
		return sirius.Document{}, err
	}

	return createdDocument, nil
}

const (
	Section11           = "11"
	Section10And11      = "10+11"
	Section15           = "15"
	Section11And15      = "11+15"
	Section10And11And15 = "10+11+15"
	Section12And13And15 = "12+13+15"
)

type section11Counts struct {
	count1 string
	count2 string
	count3 string
	count4 string
}

func parseBlankSections(hasBlankSections bool, selectedBlankSections string, counts section11Counts, caseSubType string) ([]string, error) {
	if !hasBlankSections {
		return []string{}, nil
	}

	if selectedBlankSections == "" {
		return nil, sirius.ValidationError{
			Field: sirius.FieldErrors{
				"blankSections": {"reason": "Please select sections to insert"},
			},
		}
	}

	blankSections := strings.Split(selectedBlankSections, "+")
	for i, blankSection := range blankSections {
		blankSections[i] = caseSubType + "-" + blankSection
	}

	var section11Count string
	var section11CountField string
	switch selectedBlankSections {
	case Section11:
		section11Count, section11CountField = counts.count1, "section11Count1"
	case Section10And11:
		section11Count, section11CountField = counts.count2, "section11Count2"
	case Section11And15:
		section11Count, section11CountField = counts.count3, "section11Count3"
	case Section10And11And15:
		section11Count, section11CountField = counts.count4, "section11Count4"
	}

	if section11CountField != "" && section11Count == "" {
		return nil, sirius.ValidationError{
			Field: sirius.FieldErrors{
				section11CountField: {"reason": "Please select how many section 11 to insert"},
			},
		}
	}

	section11CountInt, _ := strconv.Atoi(section11Count)
	for range section11CountInt - 1 {
		blankSections = append(blankSections, caseSubType+"-11")
	}
	slices.Sort(blankSections)

	return blankSections, nil
}

func getAttorneyCount(caseItem sirius.Case) int {
	var count int

	for _, attorney := range caseItem.Attorneys {
		if attorney.SystemStatus != nil && *attorney.SystemStatus {
			count++
		}
	}

	for range caseItem.ReplacementAttorneys {
		count++
	}

	for _, trustCorporation := range caseItem.TrustCorporations {
		if trustCorporation.IsReplacementAttorney || (trustCorporation.SystemStatus != nil && *trustCorporation.SystemStatus) {
			count++
		}
	}

	return count
}

func UpdateDocument(client UpdateDocumentClient, tmpl template.Template) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		ctx := getContext(r)

		caseID, err := strToIntOrStatusError(r.FormValue("id"))
		if err != nil {
			return err
		}

		caseType, err := sirius.ParseCaseType(r.FormValue("case"))
		if err != nil {
			return err
		}

		data := updateDocumentData{
			XSRFToken:           ctx.XSRFToken,
			IsPartial:           ctx.IsPartial,
			Section11:           Section11,
			Section10And11:      Section10And11,
			Section15:           Section15,
			Section11And15:      Section11And15,
			Section10And11And15: Section10And11And15,
			Section12And13And15: Section12And13And15,
		}

		featureToggles, err := client.FeatureToggles(ctx)
		if err == nil {
			data.BlankSectionsEnabled = featureToggles.Enabled("poasBlankSections")
			data.SendingLettersViaNotify = featureToggles.Enabled("poasSendingLettersViaNotify")
		}

		caseItem, err := client.Case(ctx, caseID)
		if err != nil {
			return err
		}
		data.Case = caseItem
		data.DonorId = caseItem.Donor.ID
		data.AttorneyCount = getAttorneyCount(caseItem)

		var documentTemplates []sirius.DocumentTemplateData

		switch r.Method {
		case http.MethodGet:
			group, groupCtx := errgroup.WithContext(ctx.Context)

			if caseType == sirius.CaseTypeDigitalLpa {
				group.Go(func() error {
					data.CaseSummary, err = client.CaseSummary(ctx, data.Case.UID)
					if err != nil {
						return err
					}
					return nil
				})
			}

			group.Go(func() error {
				documents, err := client.Documents(ctx.With(groupCtx), caseType, caseID, []string{sirius.TypeDraft}, []string{})
				if err != nil {
					return err
				}
				data.Documents = documents
				return nil
			})

			group.Go(func() error {
				documentTemplates, err = client.DocumentTemplates(ctx, caseType)
				if err != nil {
					return err
				}

				return nil
			})

			if err := group.Wait(); err != nil {
				return err
			}

			if len(data.Documents) > 0 {
				defaultDocumentUUID := data.Documents[0].UUID
				selectedDocumentUUID := r.FormValue("document")
				if selectedDocumentUUID != "" {
					defaultDocumentUUID = selectedDocumentUUID
				}
				document, err := client.DocumentByUUID(ctx, defaultDocumentUUID)
				if err != nil {
					return err
				}
				data.Document = document
			}
		case http.MethodPost:
			documentControls := postFormString(r, "documentControls")
			content := r.FormValue("documentTextEditor")
			documentUUID := r.FormValue("documentUUID")

			data.HasBlankSections = r.FormValue("hasBlankSections")
			data.SelectedBlankSections = r.FormValue("blankSections")
			data.Section11Count1 = r.FormValue("section11Count1")
			data.Section11Count2 = r.FormValue("section11Count2")
			data.Section11Count3 = r.FormValue("section11Count3")
			data.Section11Count4 = r.FormValue("section11Count4")
			hasBlankSections := data.HasBlankSections == "true"
			counts := section11Counts{
				count1: data.Section11Count1,
				count2: data.Section11Count2,
				count3: data.Section11Count3,
				count4: data.Section11Count4,
			}

			switch documentControls {
			case "save":
				document, err := client.UpdateDocument(ctx, documentUUID, content)
				if err != nil {
					return err
				}
				data.Document = document

			case "preview":
				blankSections, err := parseBlankSections(hasBlankSections, data.SelectedBlankSections, counts, caseItem.SubType)
				if ve, ok := err.(sirius.ValidationError); ok {
					w.WriteHeader(http.StatusBadRequest)
					data.Error = ve
				} else {
					_, err = client.UpdateDocument(ctx, documentUUID, content)
					if err != nil {
						return err
					}

					// need to retrieve for correspondent information
					document, err := client.DocumentByUUID(ctx, documentUUID)
					if err != nil {
						return err
					}

					previewDocument, err := client.CreateDocument(ctx, caseID, document, sirius.TypePreview, blankSections, false)
					if err != nil {
						return err
					}

					data.Document = document
					data.PreviewDraft = true
					data.DownloadUUID = previewDocument.UUID
				}

			case "delete":
				err := client.DeleteDocument(ctx, documentUUID)
				if err != nil {
					return err
				}

				if caseType == sirius.CaseTypeDigitalLpa {
					SetFlash(w, FlashNotification{
						Title: "Draft document deleted",
					})

					return RedirectError(fmt.Sprintf("/lpa/%s/documents", caseItem.UID))
				}

			case "publish", "publishAndSend":
				blankSections, err := parseBlankSections(hasBlankSections, data.SelectedBlankSections, counts, caseItem.SubType)
				sendViaNotify := documentControls == "publishAndSend"
				if err == nil {
					data.CreatedDocument, err = publishDraftDocument(client, ctx, caseID, documentUUID, content, blankSections, sendViaNotify)
				}
				if ve, ok := err.(sirius.ValidationError); ok {
					w.WriteHeader(http.StatusBadRequest)
					data.Error = ve
				} else if err != nil {
					return err
				} else {
					if caseType == sirius.CaseTypeDigitalLpa {
						SetFlash(w, FlashNotification{
							Title: "Document published",
						})

						return RedirectError(fmt.Sprintf("/lpa/%s/documents", caseItem.UID))
					}

					data.Success = true
				}

			case "saveAndExit":
				_, err := client.UpdateDocument(ctx, documentUUID, content)
				if err != nil {
					return err
				}

				if caseType == sirius.CaseTypeDigitalLpa {
					SetFlash(w, FlashNotification{
						Title: "Document saved",
					})

					return RedirectError(fmt.Sprintf("/lpa/%s/documents", caseItem.UID))
				}

				data.SaveAndExit = true
			}

			if !data.SaveAndExit {
				group, groupCtx := errgroup.WithContext(ctx.Context)

				group.Go(func() error {
					if caseType == sirius.CaseTypeDigitalLpa {
						data.CaseSummary, err = client.CaseSummary(ctx.With(groupCtx), data.Case.UID)
						if err != nil {
							return err
						}
					}

					return nil
				})

				group.Go(func() error {
					data.Documents, err = client.Documents(ctx.With(groupCtx), caseType, caseID, []string{sirius.TypeDraft}, []string{})
					if err != nil {
						return err
					}
					return nil
				})

				group.Go(func() error {
					documentTemplates, err = client.DocumentTemplates(ctx, caseType)
					if err != nil {
						return err
					}
					return nil
				})

				if err := group.Wait(); err != nil {
					return err
				}

				if documentControls == "delete" || documentControls == "publish" || documentControls == "publishAndSend" || documentControls == "preview" {
					if len(data.Documents) > 0 {
						defaultDocumentUUID := data.Documents[0].UUID
						documentUUIDToDisplay := defaultDocumentUUID
						// if there is an error, display the document from the form submission that instead of the default one
						if data.Error.Any() {
							documentUUIDToDisplay = documentUUID
						}

						if data.CreatedDocument.NotifyStatus == "page-limit-exceeded" {
							if documentControls == "publishAndSend" {
								return RedirectError(fmt.Sprintf("/notify-error/%d/%s/%s/%d/%s?defaultDocumentUUID=%s", data.DonorId, data.CreatedDocument.UUID, data.Case.CaseType, data.Case.ID, data.Case.UID, defaultDocumentUUID))
							}
						}
						documentToDisplay, err := client.DocumentByUUID(ctx, documentUUIDToDisplay)
						if err != nil {
							return err
						}
						if data.Error.Any() {
							// if there was an error, replace the content of the document with the potentially user edited content from the form submission
							documentToDisplay.Content = content
						}
						data.Document = documentToDisplay
					} else {
						if documentControls == "publishAndSend" && data.CreatedDocument.NotifyStatus == "page-limit-exceeded" {
							return RedirectError(fmt.Sprintf("/notify-error/%d/%s/%s/%d/%s?defaultDocumentUUID=%s", data.DonorId, data.CreatedDocument.UUID, data.Case.CaseType, data.Case.ID, data.Case.UID, ""))
						}
					}
				}
			}
		}

		if len(documentTemplates) > 0 && data.Document.SystemType != "" {
			for _, dt := range documentTemplates {
				if dt.TemplateId == data.Document.SystemType {
					data.UsesNotify = dt.UsesNotify

					break
				}
			}
		}

		return tmpl(w, data)
	}
}
