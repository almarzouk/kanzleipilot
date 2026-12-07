package httpapi

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

func (s *Server) registerCorrespondence(api huma.API) {
	const atag = "Bescheide"
	type aQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"to_check,ok,objection_drafted,objection_sent,closed"`
	}
	handle(api, op(GET, "/assessments", "listAssessments", "Steuerbescheide", atag), func(ctx context.Context, p access.Principal, in *aQuery) (service.Page[sqlc.ListAssessmentsRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListAssessmentsRow]{}, err
		}
		return s.svc.ListAssessments(ctx, p, cid, in.Status, in.req())
	})
	handle(api, created(op(POST, "/assessments", "createAssessment", "Bescheid erfassen und abgleichen", atag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.AssessmentInput }) (*service.AssessmentDetail, error) {
		return s.svc.CreateAssessment(ctx, p, in.Body)
	})
	handle(api, op(GET, "/assessments/{id}", "getAssessment", "Bescheid mit Abweichungen", atag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.AssessmentDetail, error) {
		return s.svc.GetAssessment(ctx, p, in.ID)
	})
	handle(api, op(POST, "/assessments/{id}/recheck", "recheckAssessment", "Erneut mit Erklärung vergleichen", atag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.AssessmentDetail, error) {
		return s.svc.RecheckAssessment(ctx, p, in.ID)
	})
	handle(api, op(PUT, "/assessments/{id}/status", "setAssessmentStatus", "Prüfstatus setzen", atag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body struct {
			Status string `json:"status" enum:"to_check,ok,objection_drafted,objection_sent,closed"`
		}
	}) (sqlc.Assessment, error) {
		return s.svc.SetAssessmentStatus(ctx, p, in.ID, in.Body.Status)
	})
	handle(api, created(op(POST, "/assessments/{id}/objection", "draftObjection", "Einspruchsentwurf erstellen (Freigabe durch Berater)", atag)), func(ctx context.Context, p access.Principal, in *IDPath) (sqlc.LetterDraft, error) {
		return s.svc.DraftObjection(ctx, p, in.ID)
	})

	const ltag = "Schreiben"
	handle(api, op(GET, "/letter-templates", "listLetterTemplates", "Vorlagen", ltag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.LetterTemplate, error) {
		return s.svc.ListLetterTemplates(ctx, p)
	})
	handle(api, op(PUT, "/letter-templates/{id}", "updateLetterTemplate", "Vorlage ändern", ltag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.LetterTemplateInput
	}) (sqlc.LetterTemplate, error) {
		return s.svc.UpdateLetterTemplate(ctx, p, in.ID, in.Body)
	})
	type lQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"draft,approved,sent,discarded"`
		Kind     string `query:"kind" enum:"document_request,objection,client_letter,reminder"`
	}
	handle(api, op(GET, "/letters", "listLetters", "Entwürfe und versandte Schreiben", ltag), func(ctx context.Context, p access.Principal, in *lQuery) (service.Page[sqlc.ListLetterDraftsRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListLetterDraftsRow]{}, err
		}
		return s.svc.ListLetterDrafts(ctx, p, service.LetterFilter{ClientID: cid, Status: in.Status, Kind: in.Kind}, in.req())
	})
	handle(api, created(op(POST, "/letters", "createLetter", "Entwurf aus Vorlage (optional KI-Formulierung)", ltag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.LetterDraftInput }) (sqlc.LetterDraft, error) {
		return s.svc.CreateLetterDraft(ctx, p, in.Body)
	})
	handle(api, op(GET, "/letters/{id}", "getLetter", "Entwurf", ltag), func(ctx context.Context, p access.Principal, in *IDPath) (sqlc.GetLetterDraftRow, error) {
		return s.svc.GetLetterDraft(ctx, p, in.ID)
	})
	handle(api, op(PUT, "/letters/{id}", "updateLetter", "Entwurf bearbeiten", ltag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.LetterEditInput
	}) (sqlc.LetterDraft, error) {
		return s.svc.UpdateLetterDraft(ctx, p, in.ID, in.Body)
	})
	handle(api, op(POST, "/letters/{id}/approve", "approveLetter", "Freigeben (und ins Portal senden)", ltag), func(ctx context.Context, p access.Principal, in *IDPath) (sqlc.LetterDraft, error) {
		return s.svc.ApproveLetter(ctx, p, in.ID)
	})
	handleNC(api, op(POST, "/letters/{id}/discard", "discardLetter", "Entwurf verwerfen", ltag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.DiscardLetter(ctx, p, in.ID)
	})

	const mtag = "Nachrichten"
	type mQuery struct {
		PageQuery
		ClientID  string `query:"client_id" format:"uuid"`
		Direction string `query:"direction" enum:"to_client,from_client"`
	}
	handle(api, op(GET, "/messages", "listMessages", "Sichere Nachrichten", mtag), func(ctx context.Context, p access.Principal, in *mQuery) (service.Page[sqlc.ListMessagesRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListMessagesRow]{}, err
		}
		return s.svc.ListMessages(ctx, p, cid, in.Direction, in.req())
	})
	handle(api, created(op(POST, "/messages", "sendMessage", "Nachricht senden", mtag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.MessageInput }) (sqlc.SecureMessage, error) {
		return s.svc.SendMessage(ctx, p, in.Body)
	})
	handle(api, op(POST, "/messages/{id}/read", "readMessage", "Nachricht lesen", mtag), func(ctx context.Context, p access.Principal, in *IDPath) (sqlc.SecureMessage, error) {
		return s.svc.ReadMessage(ctx, p, in.ID)
	})

	const ftag = "Freigaben"
	type apQuery struct {
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"pending,approved,declined"`
	}
	handle(api, op(GET, "/approvals", "listApprovals", "Freigaben durch Mandanten", ftag), func(ctx context.Context, p access.Principal, in *apQuery) ([]sqlc.ListApprovalsRow, error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return nil, err
		}
		return s.svc.ListApprovals(ctx, p, cid, in.Status)
	})
	handle(api, created(op(POST, "/approvals", "requestApproval", "Freigabe beim Mandanten anfragen", ftag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.ApprovalInput }) (sqlc.ClientApproval, error) {
		return s.svc.RequestApproval(ctx, p, in.Body)
	})
	handle(api, op(POST, "/approvals/{id}/decide", "decideApproval", "Freigeben oder ablehnen (Mandant)", ftag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.ApprovalDecision
	}) (sqlc.ClientApproval, error) {
		return s.svc.DecideApproval(ctx, p, in.ID, in.Body)
	})
}
