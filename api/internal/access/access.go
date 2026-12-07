// Package access holds the authorization model: who may do what, and on which client.
// Every rule is enforced here in the backend; the frontend only hides buttons.
package access

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type Role string

const (
	Berater        Role = "berater"
	Sachbearbeiter Role = "sachbearbeiter"
	Sekretariat    Role = "sekretariat"
	Mandant        Role = "mandant"
)

func (r Role) Valid() bool {
	switch r {
	case Berater, Sachbearbeiter, Sekretariat, Mandant:
		return true
	}
	return false
}

func (r Role) Internal() bool { return r == Berater || r == Sachbearbeiter || r == Sekretariat }

// Principal is the authenticated caller.
type Principal struct {
	UserID   uuid.UUID
	FirmID   uuid.UUID
	Role     Role
	ClientID *uuid.UUID // set for Mandant
	Demo     bool
}

type Capability string

const (
	CapClientsRead       Capability = "clients.read"
	CapClientsWrite      Capability = "clients.write"
	CapAssignmentsManage Capability = "assignments.manage"
	CapUsersManage       Capability = "users.manage"
	CapFirmSettings      Capability = "firm.settings"
	CapDocumentsRead     Capability = "documents.read"
	CapDocumentsUpload   Capability = "documents.upload"
	CapDocumentsEdit     Capability = "documents.edit"
	CapBookingsRead      Capability = "bookings.read"
	CapReview            Capability = "review.decide"
	CapExport            Capability = "datev.export"
	CapRulesManage       Capability = "rules.manage"
	CapAssistant         Capability = "assistant.use"
	CapKnowledgeManage   Capability = "knowledge.manage"
	CapDeadlines         Capability = "deadlines.manage"
	CapTasks             Capability = "tasks.manage"
	CapRequests          Capability = "requests.manage"
	CapAssessments       Capability = "assessments.manage"
	CapLettersDraft      Capability = "letters.draft"
	CapLettersApprove    Capability = "letters.approve"
	CapObjectionsApprove Capability = "objections.approve"
	CapMessages          Capability = "messages.use"
	CapTimeTrack         Capability = "time.track"
	CapFeesManage        Capability = "fees.manage"
	CapAIAuditRead       Capability = "ai_audit.read"
	CapAuditRead         Capability = "audit.read"
	CapDSGVOManage       Capability = "dsgvo.manage"
	CapPortal            Capability = "portal.use"
	CapApprovalsRequest  Capability = "approvals.request"
)

// matrix is the single source of truth for role capabilities.
var matrix = map[Role]map[Capability]bool{
	Berater: set(CapClientsRead, CapClientsWrite, CapAssignmentsManage, CapUsersManage, CapFirmSettings,
		CapDocumentsRead, CapDocumentsUpload, CapDocumentsEdit, CapBookingsRead, CapReview, CapExport, CapRulesManage,
		CapAssistant, CapKnowledgeManage, CapDeadlines, CapTasks, CapRequests, CapAssessments, CapLettersDraft,
		CapLettersApprove, CapObjectionsApprove, CapMessages, CapTimeTrack, CapFeesManage, CapAIAuditRead, CapAuditRead,
		CapDSGVOManage, CapApprovalsRequest),
	Sachbearbeiter: set(CapClientsRead, CapDocumentsRead, CapDocumentsUpload, CapDocumentsEdit, CapBookingsRead,
		CapReview, CapExport, CapRulesManage, CapAssistant, CapDeadlines, CapTasks, CapRequests, CapAssessments,
		CapLettersDraft, CapLettersApprove, CapMessages, CapTimeTrack, CapApprovalsRequest),
	// Sekretariat: appointments, correspondence and document requests, no bookings.
	Sekretariat: set(CapClientsRead, CapDocumentsRead, CapDocumentsUpload, CapDeadlines, CapTasks, CapRequests,
		CapLettersDraft, CapLettersApprove, CapMessages, CapTimeTrack),
	Mandant: set(CapPortal),
}

func set(cs ...Capability) map[Capability]bool {
	m := make(map[Capability]bool, len(cs))
	for _, c := range cs {
		m[c] = true
	}
	return m
}

// Can reports whether the role holds the capability.
func (p Principal) Can(c Capability) bool { return matrix[p.Role][c] }

var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("not found")
)

// Require returns ErrForbidden unless the principal holds every capability.
func (p Principal) Require(cs ...Capability) error {
	for _, c := range cs {
		if !p.Can(c) {
			return ErrForbidden
		}
	}
	return nil
}

// RestrictUser returns the user id that list queries must filter assignments by,
// or nil when the role sees every client of the firm.
func (p Principal) RestrictUser() *uuid.UUID {
	if p.Role == Sachbearbeiter {
		id := p.UserID
		return &id
	}
	return nil
}

// AssignmentChecker answers whether a user is assigned to a client.
type AssignmentChecker interface {
	IsAssigned(ctx context.Context, clientID, userID uuid.UUID) (bool, error)
	ClientFirm(ctx context.Context, clientID uuid.UUID) (uuid.UUID, error)
}

// CheckClient decides whether the principal may see data of the client.
// Unknown clients and clients of another firm both yield ErrNotFound, so ids
// cannot be probed across firms.
func CheckClient(ctx context.Context, chk AssignmentChecker, p Principal, clientID uuid.UUID) error {
	firm, err := chk.ClientFirm(ctx, clientID)
	if err != nil {
		return ErrNotFound
	}
	if firm != p.FirmID {
		return ErrNotFound
	}
	switch p.Role {
	case Berater, Sekretariat:
		return nil
	case Sachbearbeiter:
		ok, err := chk.IsAssigned(ctx, clientID, p.UserID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrForbidden
		}
		return nil
	case Mandant:
		if p.ClientID != nil && *p.ClientID == clientID {
			return nil
		}
		return ErrForbidden
	}
	return ErrForbidden
}
