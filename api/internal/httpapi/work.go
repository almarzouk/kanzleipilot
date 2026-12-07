package httpapi

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

func (s *Server) registerWork(api huma.API) {
	const dtag = "Fristen"
	type deadlineQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"open,done,missed,extended"`
		From     string `query:"from" format:"date"`
		To       string `query:"to" format:"date"`
	}
	handle(api, op(GET, "/deadlines", "listDeadlines", "Fristen", dtag), func(ctx context.Context, p access.Principal, in *deadlineQuery) (service.Page[sqlc.ListDeadlinesRow], error) {
		var zero service.Page[sqlc.ListDeadlinesRow]
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return zero, err
		}
		from, err := optDate("from", in.From)
		if err != nil {
			return zero, err
		}
		to, err := optDate("to", in.To)
		if err != nil {
			return zero, err
		}
		return s.svc.ListDeadlines(ctx, p, service.DeadlineFilter{ClientID: cid, Status: in.Status, From: from, To: to}, in.req())
	})
	handle(api, created(op(POST, "/deadlines", "createDeadline", "Frist anlegen", dtag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.DeadlineInput }) (sqlc.Deadline, error) {
		return s.svc.CreateDeadline(ctx, p, in.Body)
	})
	handle(api, op(PUT, "/deadlines/{id}", "updateDeadline", "Frist ändern oder erledigen", dtag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.DeadlineUpdate
	}) (sqlc.Deadline, error) {
		return s.svc.UpdateDeadline(ctx, p, in.ID, in.Body)
	})
	handle(api, op(GET, "/deadline-templates", "listDeadlineTemplates", "Fristvorlagen", dtag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.DeadlineTemplate, error) {
		return s.svc.ListDeadlineTemplates(ctx, p)
	})
	handle(api, op(PUT, "/deadline-templates/{id}", "updateDeadlineTemplate", "Fristvorlage ändern", dtag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.DeadlineTemplateInput
	}) (sqlc.DeadlineTemplate, error) {
		return s.svc.UpdateDeadlineTemplate(ctx, p, in.ID, in.Body)
	})

	const ttag = "Aufgaben"
	type taskQuery struct {
		PageQuery
		ClientID   string `query:"client_id" format:"uuid"`
		Status     string `query:"status" enum:"open,in_progress,done,cancelled"`
		Audience   string `query:"audience" enum:"internal,client"`
		AssigneeID string `query:"assignee_id" format:"uuid"`
	}
	handle(api, op(GET, "/tasks", "listTasks", "Aufgaben", ttag), func(ctx context.Context, p access.Principal, in *taskQuery) (service.Page[sqlc.ListTasksRow], error) {
		var zero service.Page[sqlc.ListTasksRow]
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return zero, err
		}
		aid, err := optUUID("assignee_id", in.AssigneeID)
		if err != nil {
			return zero, err
		}
		return s.svc.ListTasks(ctx, p, service.TaskFilter{ClientID: cid, Status: in.Status, Audience: in.Audience, AssigneeID: aid}, in.req())
	})
	handle(api, created(op(POST, "/tasks", "createTask", "Aufgabe anlegen", ttag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.TaskInput }) (sqlc.Task, error) {
		return s.svc.CreateTask(ctx, p, in.Body)
	})
	handle(api, op(PUT, "/tasks/{id}", "updateTask", "Aufgabe ändern", ttag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.TaskUpdate
	}) (sqlc.Task, error) {
		return s.svc.UpdateTask(ctx, p, in.ID, in.Body)
	})

	const rtag = "Unterlagenanforderungen"
	type reqQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"draft,open,fulfilled,cancelled"`
	}
	handle(api, op(GET, "/document-requests", "listDocumentRequests", "Anforderungen", rtag), func(ctx context.Context, p access.Principal, in *reqQuery) (service.Page[sqlc.ListDocumentRequestsRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListDocumentRequestsRow]{}, err
		}
		return s.svc.ListDocumentRequests(ctx, p, cid, in.Status, in.req())
	})
	handle(api, created(op(POST, "/document-requests", "createDocumentRequest", "Unterlagen anfordern (Portalaufgabe + Nachricht)", rtag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.DocumentRequestInput }) (*service.DocumentRequestDetail, error) {
		return s.svc.CreateDocumentRequest(ctx, p, in.Body)
	})
	handle(api, op(GET, "/document-requests/{id}", "getDocumentRequest", "Anforderung mit Positionen", rtag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.DocumentRequestDetail, error) {
		return s.svc.GetDocumentRequest(ctx, p, in.ID)
	})
	handleNC(api, op(POST, "/document-requests/{id}/cancel", "cancelDocumentRequest", "Anforderung zurückziehen", rtag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.CancelDocumentRequest(ctx, p, in.ID)
	})
}
