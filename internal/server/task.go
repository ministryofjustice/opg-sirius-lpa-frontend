package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ministryofjustice/opg-go-common/template"
	"github.com/ministryofjustice/opg-sirius-lpa-frontend/internal/sirius"
	"golang.org/x/sync/errgroup"
)

type TaskClient interface {
	CreateTask(ctx sirius.Context, caseID int, task sirius.TaskRequest) error
	GetUserDetails(ctx sirius.Context) (sirius.User, error)
	TaskTypes(ctx sirius.Context) ([]string, error)
	Teams(ctx sirius.Context) ([]sirius.Team, error)
	Case(ctx sirius.Context, id int) (sirius.Case, error)
}

type taskData struct {
	XSRFToken        string
	Entity           string
	Success          bool
	Error            sirius.ValidationError
	IsPartial        bool
	CaseID           int
	CaseUID          string
	TaskTypes        []string
	Teams            []sirius.Team
	Task             sirius.TaskRequest
	AssignTo         string
	AssigneeUserName string
	AssigneeUserErr  map[string]string
	AssigneeTeamErr  map[string]string
	DonorID          int
	EntityType       string
	CaseUIDs         string
}

func assigneeErrors(apiErrors map[string]string, assigneeID int, prompt string) (summary, inline map[string]string) {
	if assigneeID == 0 {
		return map[string]string{"": "Assignee not set"}, map[string]string{"": prompt}
	}

	return apiErrors, apiErrors
}

func Task(client TaskClient, tmpl template.Template) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		if err := r.ParseForm(); err != nil {
			return err
		}

		caseID, err := strToIntOrStatusError(r.FormValue("id"))
		if err != nil {
			return err
		}

		ctx := getContext(r)
		data := taskData{
			XSRFToken: ctx.XSRFToken,
			CaseID:    caseID,
			IsPartial: ctx.IsPartial,
		}

		group, groupCtx := errgroup.WithContext(ctx.Context)

		group.Go(func() error {
			taskTypes, err := client.TaskTypes(ctx.With(groupCtx))
			if err != nil {
				return err
			}

			data.TaskTypes = taskTypes
			return nil
		})

		group.Go(func() error {
			teams, err := client.Teams(ctx.With(groupCtx))
			if err != nil {
				return err
			}

			data.Teams = teams
			return nil
		})

		var caseitem sirius.Case
		group.Go(func() error {
			caseitem, err = client.Case(ctx.With(groupCtx), caseID)
			if err != nil {
				return err
			}
			data.Entity = caseitem.Summary()
			data.CaseUID = caseitem.UID
			return nil
		})

		if err := group.Wait(); err != nil {
			return err
		}

		if caseitem.Donor != nil {
			data.DonorID = caseitem.Donor.ID
		}

		data.CaseUIDs = buildUIDQueryString(r.Form["uid[]"])

		if entityType, err := sirius.ParseEntityType(r.FormValue("entity")); err == nil {
			data.EntityType = string(entityType)
		}

		if r.Method == http.MethodPost {
			task := sirius.TaskRequest{
				Type:        postFormString(r, "taskType"),
				DueDate:     postFormDateString(r, "dueDate"),
				Name:        postFormString(r, "name"),
				Description: postFormString(r, "description"),
			}
			assignTo := postFormString(r, "assignTo")

			switch assignTo {
			case "me":
				user, err := client.GetUserDetails(ctx)
				if err != nil {
					return err
				} else {
					task.AssigneeID = user.ID
					data.AssigneeUserName = user.DisplayName
				}
			case "user":
				parts := strings.SplitN(postFormString(r, "assigneeUser"), ":", 2)
				if len(parts) == 2 {
					assigneeID, _ := strconv.Atoi(parts[0])
					task.AssigneeID = assigneeID
					data.AssigneeUserName = parts[1]
				}
			case "team":
				assigneeID, _ := postFormInt(r, "assigneeTeam")
				task.AssigneeID = assigneeID
			case "caseOwner":
				task.AssigneeID = caseitem.Assignee.ID
			}

			err = client.CreateTask(ctx, caseID, task)

			if ve, ok := err.(sirius.ValidationError); ok {
				w.WriteHeader(http.StatusBadRequest)
				data.Task = task
				data.AssignTo = assignTo
				data.Error = ve

				switch data.AssignTo {
				case "me":
				case "user":
					data.Error.Field["assigneeUser"], data.AssigneeUserErr = assigneeErrors(data.Error.Field["assigneeId"], task.AssigneeID, "Select a user")
				case "caseOwner":
					data.Error.Field["assigneeUser"] = data.Error.Field["assigneeId"]
				case "team":
					data.Error.Field["assigneeTeam"], data.AssigneeTeamErr = assigneeErrors(data.Error.Field["assigneeId"], task.AssigneeID, "Select a team")
				default:
					data.Error.Field["assignTo"] = map[string]string{"": "Assignee not set"}
				}
				delete(data.Error.Field, "assigneeId")
			} else if err != nil {
				return err
			} else {
				data.Success = true

				if caseitem.CaseType == "DIGITAL_LPA" {
					SetFlash(w, FlashNotification{
						Title: "Task created",
					})

					return RedirectError(fmt.Sprintf("/lpa/%s", caseitem.UID))
				}
			}
		}

		return tmpl(w, data)
	}
}
