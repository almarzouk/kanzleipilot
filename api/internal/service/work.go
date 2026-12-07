package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

// ───── Fristen ─────

// generateDeadlines creates the statutory deadlines of a calendar year for a client.
// It is idempotent: existing (template, period) pairs are skipped.
func (s *Service) generateDeadlines(ctx context.Context, q *sqlc.Queries, firmID, clientID uuid.UUID, year int) (int, error) {
	c, err := q.GetClient(ctx, sqlc.GetClientParams{ID: clientID, FirmID: firmID})
	if err != nil {
		return 0, notFound(err)
	}
	tpls, err := q.ListDeadlineTemplates(ctx, firmID)
	if err != nil {
		return 0, err
	}
	assignee := c.ResponsibleID
	if assignee == nil {
		if as, err := q.ListAssignmentsForClient(ctx, clientID); err == nil && len(as) > 0 {
			assignee = &as[0].UserID
		}
	}
	created := 0
	add := func(t sqlc.DeadlineTemplate, title, label string, due time.Time) error {
		exists, err := q.DeadlineExists(ctx, sqlc.DeadlineExistsParams{ClientID: clientID, TemplateID: &t.ID, PeriodLabel: label})
		if err != nil || exists {
			return err
		}
		tid := t.ID
		_, err = q.CreateDeadline(ctx, sqlc.CreateDeadlineParams{FirmID: firmID, ClientID: clientID, TemplateID: &tid, Title: title, PeriodLabel: label, DueOn: due, AssigneeID: assignee})
		if err == nil {
			created++
		}
		return err
	}
	business := c.LegalForm != "Privatperson"
	for _, t := range tpls {
		switch t.Rule {
		case "ustva_monthly":
			if !business || c.VatPeriod != "monthly" {
				continue
			}
			for m := 1; m <= 12; m++ {
				end := time.Date(year, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC)
				label := domain.VATPeriodLabel(end, false)
				if err := add(t, "UStVA "+label, label, domain.VATReturnDue(end, c.PermanentExtension)); err != nil {
					return created, err
				}
			}
		case "ustva_quarterly":
			if !business || c.VatPeriod != "quarterly" {
				continue
			}
			for qtr := 1; qtr <= 4; qtr++ {
				end := time.Date(year, time.Month(qtr*3)+1, 0, 0, 0, 0, 0, time.UTC)
				label := domain.VATPeriodLabel(end, true)
				if err := add(t, "UStVA "+label, label, domain.VATReturnDue(end, c.PermanentExtension)); err != nil {
					return created, err
				}
			}
		case "annual_return":
			ty := year - 1
			kind := "ESt-Erklärung"
			switch c.LegalForm {
			case "GmbH", "UG (haftungsbeschränkt)":
				kind = "KSt-/GewSt-Erklärung"
			}
			label := fmt.Sprint(ty)
			if err := add(t, fmt.Sprintf("%s %d", kind, ty), label, domain.AnnualReturnDue(ty)); err != nil {
				return created, err
			}
		case "annual_accounts":
			if !business {
				continue
			}
			ty := year - 1
			if err := add(t, fmt.Sprintf("Jahresabschluss %d", ty), fmt.Sprint(ty), domain.AnnualReturnDue(ty)); err != nil {
				return created, err
			}
		}
	}
	return created, nil
}

func (s *Service) GenerateDeadlines(ctx context.Context, p access.Principal, clientID uuid.UUID, year int) (int, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapDeadlines); err != nil {
		return 0, err
	}
	if year < s.today().Year()-1 || year > s.today().Year()+1 {
		return 0, invalid("year", "Fristen können nur für das Vorjahr bis zum Folgejahr erzeugt werden.")
	}
	var n int
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		n, err = s.generateDeadlines(ctx, q, p.FirmID, clientID, year)
		return err
	})
	if err == nil {
		s.audit(ctx, nil, p, "deadlines.generated", "client", clientID, &clientID, map[string]any{"year": year, "created": n})
	}
	return n, err
}

type DeadlineFilter struct {
	ClientID *uuid.UUID
	Status   string
	From, To *time.Time
}

func (s *Service) ListDeadlines(ctx context.Context, p access.Principal, f DeadlineFilter, pr PageReq) (Page[sqlc.ListDeadlinesRow], error) {
	var out Page[sqlc.ListDeadlinesRow]
	if err := p.Require(access.CapDeadlines); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, f.ClientID); err != nil {
		return out, err
	}
	args := sqlc.ListDeadlinesParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), Status: strPtr(f.Status), DueFrom: f.From, DueTo: f.To, Lim: pr.Limit(), Off: pr.Offset()}
	rows, err := s.Store.ListDeadlines(ctx, args)
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountDeadlines(ctx, sqlc.CountDeadlinesParams{FirmID: args.FirmID, ClientID: args.ClientID, RestrictUser: args.RestrictUser, Status: args.Status, DueFrom: args.DueFrom, DueTo: args.DueTo})
	return Page[sqlc.ListDeadlinesRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type DeadlineInput struct {
	ClientID    uuid.UUID  `json:"client_id"`
	Title       string     `json:"title" minLength:"2" maxLength:"160"`
	PeriodLabel string     `json:"period_label" maxLength:"40"`
	DueOn       Date       `json:"due_on"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty"`
}

func (s *Service) checkAssignee(ctx context.Context, p access.Principal, id *uuid.UUID) error {
	if id == nil {
		return nil
	}
	u, err := s.Store.GetUserInFirm(ctx, sqlc.GetUserInFirmParams{ID: *id, FirmID: p.FirmID})
	if err != nil || !access.Role(u.Role).Internal() {
		return invalid("assignee_id", "Unbekannte zuständige Person.")
	}
	return nil
}

func (s *Service) CreateDeadline(ctx context.Context, p access.Principal, in DeadlineInput) (sqlc.Deadline, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapDeadlines); err != nil {
		return sqlc.Deadline{}, err
	}
	if err := s.checkAssignee(ctx, p, in.AssigneeID); err != nil {
		return sqlc.Deadline{}, err
	}
	d, err := s.Store.CreateDeadline(ctx, sqlc.CreateDeadlineParams{FirmID: p.FirmID, ClientID: in.ClientID, Title: strings.TrimSpace(in.Title),
		PeriodLabel: in.PeriodLabel, DueOn: dateOnly(in.DueOn.Time), AssigneeID: in.AssigneeID})
	if err == nil {
		s.audit(ctx, nil, p, "deadline.created", "deadline", d.ID, &in.ClientID, map[string]any{"due": d.DueOn})
	}
	return d, err
}

type DeadlineUpdate struct {
	Status     string     `json:"status" enum:"open,done,missed,extended"`
	DueOn      Date       `json:"due_on"`
	AssigneeID *uuid.UUID `json:"assignee_id,omitempty"`
}

func (s *Service) UpdateDeadline(ctx context.Context, p access.Principal, id uuid.UUID, in DeadlineUpdate) (sqlc.Deadline, error) {
	cur, err := s.Store.GetDeadline(ctx, sqlc.GetDeadlineParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return cur, notFound(err)
	}
	if err := s.clientScope(ctx, p, cur.ClientID, access.CapDeadlines); err != nil {
		return cur, err
	}
	if err := s.checkAssignee(ctx, p, in.AssigneeID); err != nil {
		return cur, err
	}
	d, err := s.Store.UpdateDeadline(ctx, sqlc.UpdateDeadlineParams{ID: id, FirmID: p.FirmID, Status: in.Status, DueOn: dateOnly(in.DueOn.Time), AssigneeID: in.AssigneeID})
	if err == nil {
		s.audit(ctx, nil, p, "deadline.updated", "deadline", id, &cur.ClientID, map[string]any{"status": in.Status, "due": d.DueOn})
	}
	return d, err
}

func (s *Service) ListDeadlineTemplates(ctx context.Context, p access.Principal) ([]sqlc.DeadlineTemplate, error) {
	if err := p.Require(access.CapDeadlines); err != nil {
		return nil, err
	}
	return s.Store.ListDeadlineTemplates(ctx, p.FirmID)
}

type DeadlineTemplateInput struct {
	Name        string `json:"name" minLength:"2" maxLength:"120"`
	Description string `json:"description" maxLength:"1000"`
	LeadDays    int32  `json:"lead_days" minimum:"0" maximum:"90"`
}

func (s *Service) UpdateDeadlineTemplate(ctx context.Context, p access.Principal, id uuid.UUID, in DeadlineTemplateInput) (sqlc.DeadlineTemplate, error) {
	if err := p.Require(access.CapFirmSettings); err != nil {
		return sqlc.DeadlineTemplate{}, err
	}
	t, err := s.Store.UpdateDeadlineTemplate(ctx, sqlc.UpdateDeadlineTemplateParams{ID: id, FirmID: p.FirmID, Name: in.Name, Description: in.Description, LeadDays: in.LeadDays})
	if err != nil {
		return t, notFound(err)
	}
	s.audit(ctx, nil, p, "deadline_template.updated", "deadline_template", id, nil, nil)
	return t, nil
}

// ───── Aufgaben ─────

type TaskFilter struct {
	ClientID   *uuid.UUID
	Status     string
	Audience   string
	AssigneeID *uuid.UUID
}

func (s *Service) ListTasks(ctx context.Context, p access.Principal, f TaskFilter, pr PageReq) (Page[sqlc.ListTasksRow], error) {
	var out Page[sqlc.ListTasksRow]
	if err := p.Require(access.CapTasks); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, f.ClientID); err != nil {
		return out, err
	}
	args := sqlc.ListTasksParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), Status: strPtr(f.Status), Audience: strPtr(f.Audience), AssigneeID: f.AssigneeID, Lim: pr.Limit(), Off: pr.Offset()}
	rows, err := s.Store.ListTasks(ctx, args)
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountTasks(ctx, sqlc.CountTasksParams{FirmID: args.FirmID, ClientID: args.ClientID, RestrictUser: args.RestrictUser, Status: args.Status, Audience: args.Audience, AssigneeID: args.AssigneeID})
	return Page[sqlc.ListTasksRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type TaskInput struct {
	ClientID    *uuid.UUID `json:"client_id,omitempty"`
	Title       string     `json:"title" minLength:"2" maxLength:"160"`
	Description string     `json:"description" maxLength:"4000"`
	Audience    string     `json:"audience" enum:"internal,client"`
	Priority    string     `json:"priority" enum:"low,normal,high"`
	DueOn       *Date      `json:"due_on,omitempty"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty"`
}

func (s *Service) CreateTask(ctx context.Context, p access.Principal, in TaskInput) (sqlc.Task, error) {
	if err := p.Require(access.CapTasks); err != nil {
		return sqlc.Task{}, err
	}
	if in.ClientID != nil {
		if err := s.clientScope(ctx, p, *in.ClientID, access.CapTasks); err != nil {
			return sqlc.Task{}, err
		}
	} else if in.Audience == "client" {
		return sqlc.Task{}, invalid("client_id", "Aufgaben für Mandanten brauchen einen Mandanten.")
	}
	if err := s.checkAssignee(ctx, p, in.AssigneeID); err != nil {
		return sqlc.Task{}, err
	}
	var t sqlc.Task
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		t, err = q.CreateTask(ctx, sqlc.CreateTaskParams{FirmID: p.FirmID, ClientID: in.ClientID, Title: strings.TrimSpace(in.Title), Description: in.Description,
			Audience: in.Audience, Priority: in.Priority, DueOn: in.DueOn.ptr(), AssigneeID: in.AssigneeID, CreatedBy: &p.UserID})
		if err != nil {
			return err
		}
		if in.AssigneeID != nil && *in.AssigneeID != p.UserID {
			s.notify(ctx, q, *in.AssigneeID, "task", "Neue Aufgabe: "+t.Title, "", "/aufgaben")
		}
		if in.Audience == "client" {
			s.notifyClientUsers(ctx, q, *in.ClientID, "task", "Neue Aufgabe von Ihrer Kanzlei", t.Title, "/portal/aufgaben")
		}
		s.audit(ctx, q, p, "task.created", "task", t.ID, in.ClientID, map[string]any{"audience": in.Audience})
		return nil
	})
	return t, err
}

type TaskUpdate struct {
	Title       string     `json:"title" minLength:"2" maxLength:"160"`
	Description string     `json:"description" maxLength:"4000"`
	Status      string     `json:"status" enum:"open,in_progress,done,cancelled"`
	Priority    string     `json:"priority" enum:"low,normal,high"`
	DueOn       *Date      `json:"due_on,omitempty"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty"`
}

func (s *Service) UpdateTask(ctx context.Context, p access.Principal, id uuid.UUID, in TaskUpdate) (sqlc.Task, error) {
	if err := p.Require(access.CapTasks); err != nil {
		return sqlc.Task{}, err
	}
	cur, err := s.Store.GetTask(ctx, sqlc.GetTaskParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return cur, notFound(err)
	}
	if cur.ClientID != nil {
		if err := s.clientScope(ctx, p, *cur.ClientID, access.CapTasks); err != nil {
			return cur, err
		}
	} else if p.Role == access.Sachbearbeiter && (cur.AssigneeID == nil || *cur.AssigneeID != p.UserID) && (cur.CreatedBy == nil || *cur.CreatedBy != p.UserID) {
		return cur, ErrForbidden
	}
	if err := s.checkAssignee(ctx, p, in.AssigneeID); err != nil {
		return cur, err
	}
	t, err := s.Store.UpdateTask(ctx, sqlc.UpdateTaskParams{ID: id, FirmID: p.FirmID, Title: in.Title, Description: in.Description, Status: in.Status,
		Priority: in.Priority, DueOn: in.DueOn.ptr(), AssigneeID: in.AssigneeID})
	if err == nil {
		s.audit(ctx, nil, p, "task.updated", "task", id, cur.ClientID, map[string]any{"status": in.Status})
	}
	return t, err
}

// ───── Unterlagenanforderungen ─────

func (s *Service) ListDocumentRequests(ctx context.Context, p access.Principal, clientID *uuid.UUID, status string, pr PageReq) (Page[sqlc.ListDocumentRequestsRow], error) {
	var out Page[sqlc.ListDocumentRequestsRow]
	if err := p.Require(access.CapRequests); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return out, err
	}
	rows, err := s.Store.ListDocumentRequests(ctx, sqlc.ListDocumentRequestsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Status: strPtr(status), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountDocumentRequests(ctx, sqlc.CountDocumentRequestsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Status: strPtr(status)})
	return Page[sqlc.ListDocumentRequestsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type DocumentRequestDetail struct {
	Request sqlc.GetDocumentRequestRow `json:"request"`
	Items   []sqlc.DocumentRequestItem `json:"items"`
}

func (s *Service) GetDocumentRequest(ctx context.Context, p access.Principal, id uuid.UUID) (*DocumentRequestDetail, error) {
	r, err := s.Store.GetDocumentRequest(ctx, sqlc.GetDocumentRequestParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	if p.Role == access.Mandant {
		if err := s.clientScope(ctx, p, r.ClientID, access.CapPortal); err != nil {
			return nil, err
		}
		if r.Status == "draft" {
			return nil, ErrNotFound
		}
	} else if err := s.clientScope(ctx, p, r.ClientID, access.CapRequests); err != nil {
		return nil, err
	}
	items, err := s.Store.ListDocumentRequestItems(ctx, id)
	return &DocumentRequestDetail{Request: r, Items: items}, err
}

type DocumentRequestItemInput struct {
	Label       string `json:"label" minLength:"2" maxLength:"160"`
	DocType     string `json:"doc_type" enum:"incoming_invoice,outgoing_invoice,receipt,bank_statement,contract,tax_assessment,payroll,other"`
	PeriodLabel string `json:"period_label" maxLength:"40"`
}

type DocumentRequestInput struct {
	ClientID uuid.UUID                  `json:"client_id"`
	Title    string                     `json:"title" minLength:"2" maxLength:"160"`
	Message  string                     `json:"message" maxLength:"4000"`
	DueOn    *Date                      `json:"due_on,omitempty"`
	Items    []DocumentRequestItemInput `json:"items" minItems:"1" maxItems:"30"`
}

// CreateDocumentRequest asks the client for documents: the request becomes a
// portal task and a secure message, both written by the requesting user.
func (s *Service) CreateDocumentRequest(ctx context.Context, p access.Principal, in DocumentRequestInput) (*DocumentRequestDetail, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapRequests); err != nil {
		return nil, err
	}
	var id uuid.UUID
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		r, err := q.CreateDocumentRequest(ctx, sqlc.CreateDocumentRequestParams{FirmID: p.FirmID, ClientID: in.ClientID, Title: strings.TrimSpace(in.Title),
			Message: in.Message, Status: "open", DueOn: in.DueOn.ptr(), CreatedBy: &p.UserID})
		if err != nil {
			return err
		}
		id = r.ID
		var lines []string
		for _, it := range in.Items {
			if _, err := q.CreateDocumentRequestItem(ctx, sqlc.CreateDocumentRequestItemParams{RequestID: r.ID, Label: strings.TrimSpace(it.Label), DocType: it.DocType, PeriodLabel: it.PeriodLabel}); err != nil {
				return err
			}
			l := "• " + it.Label
			if it.PeriodLabel != "" {
				l += " (" + it.PeriodLabel + ")"
			}
			lines = append(lines, l)
		}
		if _, err := q.CreateTask(ctx, sqlc.CreateTaskParams{FirmID: p.FirmID, ClientID: &in.ClientID, Title: r.Title, Description: in.Message,
			Audience: "client", Priority: "normal", DueOn: in.DueOn.ptr(), CreatedBy: &p.UserID, RequestID: &r.ID}); err != nil {
			return err
		}
		body := strings.TrimSpace(in.Message + "\n\nBitte laden Sie folgende Unterlagen im Mandantenportal hoch:\n" + strings.Join(lines, "\n"))
		if _, err := q.CreateMessage(ctx, sqlc.CreateMessageParams{FirmID: p.FirmID, ClientID: in.ClientID, SenderID: &p.UserID, Direction: "to_client",
			Subject: "Unterlagenanforderung: " + r.Title, Body: body}); err != nil {
			return err
		}
		s.notifyClientUsers(ctx, q, in.ClientID, "document_request", "Ihre Kanzlei bittet um Unterlagen", r.Title, "/portal/aufgaben")
		s.audit(ctx, q, p, "document_request.created", "document_request", r.ID, &in.ClientID, map[string]any{"items": len(in.Items)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetDocumentRequest(ctx, p, id)
}

func (s *Service) CancelDocumentRequest(ctx context.Context, p access.Principal, id uuid.UUID) error {
	r, err := s.Store.GetDocumentRequest(ctx, sqlc.GetDocumentRequestParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return notFound(err)
	}
	if err := s.clientScope(ctx, p, r.ClientID, access.CapRequests); err != nil {
		return err
	}
	if r.Status != "open" && r.Status != "draft" {
		return conflict("Nur offene Anforderungen können storniert werden.")
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		if err := q.SetDocumentRequestStatus(ctx, sqlc.SetDocumentRequestStatusParams{ID: id, Status: "cancelled"}); err != nil {
			return err
		}
		if err := q.CompleteTasksForRequest(ctx, &id); err != nil {
			return err
		}
		s.audit(ctx, q, p, "document_request.cancelled", "document_request", id, &r.ClientID, nil)
		return nil
	})
}

// fulfillRequestItem links an uploaded document to a request item and closes the
// request (and its portal task) once every item is fulfilled.
func (s *Service) fulfillRequestItem(ctx context.Context, q *sqlc.Queries, p access.Principal, itemID, clientID, docID uuid.UUID) error {
	it, err := q.GetDocumentRequestItem(ctx, itemID)
	if err != nil || it.ClientID != clientID || it.FirmID != p.FirmID {
		return invalid("request_item_id", "Unbekannte Anforderung.")
	}
	n, err := q.FulfillDocumentRequestItem(ctx, sqlc.FulfillDocumentRequestItemParams{ID: itemID, DocumentID: &docID})
	if err != nil {
		return err
	}
	if n == 0 {
		return conflict("Diese Unterlage wurde bereits geliefert.")
	}
	open, err := q.CountOpenRequestItems(ctx, it.RequestID)
	if err != nil {
		return err
	}
	if open == 0 {
		if err := q.SetDocumentRequestStatus(ctx, sqlc.SetDocumentRequestStatusParams{ID: it.RequestID, Status: "fulfilled"}); err != nil {
			return err
		}
		reqID := it.RequestID
		if err := q.CompleteTasksForRequest(ctx, &reqID); err != nil {
			return err
		}
		s.notifyAssignees(ctx, q, clientID, "document_request", "Unterlagen vollständig", it.Label, "/anforderungen/"+it.RequestID.String())
	}
	return nil
}
