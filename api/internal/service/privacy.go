package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

func (s *Service) ListDSGVORequests(ctx context.Context, p access.Principal) ([]sqlc.ListDSGVORequestsRow, error) {
	if err := p.Require(access.CapDSGVOManage); err != nil {
		return nil, err
	}
	return s.Store.ListDSGVORequests(ctx, p.FirmID)
}

type DSGVORequestInput struct {
	Kind string `json:"kind" enum:"export,erasure"`
	Note string `json:"note,omitempty" maxLength:"1000"`
}

// CreateDSGVORequest is filed by a Mandant in the portal; the office handles it.
func (s *Service) CreateDSGVORequest(ctx context.Context, p access.Principal, in DSGVORequestInput) (sqlc.DsgvoRequest, error) {
	if err := p.Require(access.CapPortal); err != nil || p.ClientID == nil {
		return sqlc.DsgvoRequest{}, ErrForbidden
	}
	if in.Kind != "export" && in.Kind != "erasure" {
		return sqlc.DsgvoRequest{}, invalid("kind", "Unbekannte Anfrageart.")
	}
	r, err := s.Store.CreateDSGVORequest(ctx, sqlc.CreateDSGVORequestParams{FirmID: p.FirmID, ClientID: p.ClientID, UserID: &p.UserID, Kind: in.Kind, Note: strings.TrimSpace(in.Note)})
	if err != nil {
		return r, err
	}
	s.audit(ctx, nil, p, "dsgvo.requested", "dsgvo_request", r.ID, p.ClientID, map[string]any{"kind": in.Kind})
	s.notifyAssignees(ctx, nil, *p.ClientID, "dsgvo", "Datenschutzanfrage eingegangen",
		map[string]string{"export": "Auskunft nach Art. 15 DSGVO", "erasure": "Löschung nach Art. 17 DSGVO"}[in.Kind], "/kanzlei/datenschutz")
	return r, nil
}

type ClientDataExport struct {
	GeneratedAt time.Time                         `json:"generated_at"`
	Legal       string                            `json:"legal_basis"`
	Client      sqlc.GetClientRow                 `json:"client"`
	Contacts    []sqlc.ClientContact              `json:"contacts"`
	PortalUsers []sqlc.ListClientUsersRow         `json:"portal_users"`
	TaxYears    []sqlc.ListTaxYearsRow            `json:"tax_years"`
	Documents   []sqlc.ExportClientDocumentsRow   `json:"documents"`
	Bookings    []sqlc.ExportClientBookingsRow    `json:"bookings"`
	Messages    []sqlc.ExportClientMessagesRow    `json:"messages"`
	Invoices    []sqlc.ExportClientFeeInvoicesRow `json:"fee_invoices"`
	Approvals   []sqlc.ExportClientApprovalsRow   `json:"approvals"`
}

// ExportClientData builds the Art. 15 DSGVO copy as JSON. The office may export
// any client it may see; a Mandant only their own.
func (s *Service) ExportClientData(ctx context.Context, p access.Principal, clientID uuid.UUID) ([]byte, string, error) {
	if p.Role == access.Mandant {
		if p.ClientID == nil || *p.ClientID != clientID {
			return nil, "", ErrNotFound
		}
	} else if err := s.clientScope(ctx, p, clientID, access.CapDSGVOManage); err != nil {
		return nil, "", err
	}
	c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: clientID, FirmID: p.FirmID})
	if err != nil {
		return nil, "", notFound(err)
	}
	ex := ClientDataExport{GeneratedAt: s.Now().UTC(), Legal: "Auskunft nach Art. 15 DSGVO", Client: c}
	steps := []func() error{
		func() (err error) { ex.Contacts, err = s.Store.ListContacts(ctx, clientID); return },
		func() (err error) { ex.PortalUsers, err = s.Store.ListClientUsers(ctx, clientID); return },
		func() (err error) { ex.TaxYears, err = s.Store.ListTaxYears(ctx, clientID); return },
		func() (err error) { ex.Documents, err = s.Store.ExportClientDocuments(ctx, clientID); return },
		func() (err error) { ex.Bookings, err = s.Store.ExportClientBookings(ctx, clientID); return },
		func() (err error) { ex.Messages, err = s.Store.ExportClientMessages(ctx, clientID); return },
		func() (err error) { ex.Invoices, err = s.Store.ExportClientFeeInvoices(ctx, clientID); return },
		func() (err error) { ex.Approvals, err = s.Store.ExportClientApprovals(ctx, clientID); return },
	}
	for _, f := range steps {
		if err := f(); err != nil {
			return nil, "", err
		}
	}
	b, err := json.MarshalIndent(ex, "", "  ")
	if err != nil {
		return nil, "", err
	}
	s.audit(ctx, nil, p, "dsgvo.exported", "client", clientID, &clientID, nil)
	return b, fmt.Sprintf("auskunft-mandant-%d-%s.json", c.ClientNo, s.today().Format("2006-01-02")), nil
}

type ErasureInput struct {
	// ConfirmName must repeat the client name, so an erasure is never a misclick.
	ConfirmName string     `json:"confirm_name"`
	RequestID   *uuid.UUID `json:"request_id,omitempty"`
}

type ErasureResult struct {
	AnonymizedUsers int    `json:"anonymized_users"`
	RetainedUntil   Date   `json:"retained_until"`
	Note            string `json:"note"`
}

// EraseClient implements Art. 17 DSGVO within the limits of Art. 17 Abs. 3 lit. b:
// master data, contacts, portal logins and assistant chats are removed or
// anonymised; bookings and Belege stay locked until the § 147 AO period ends.
func (s *Service) EraseClient(ctx context.Context, p access.Principal, clientID uuid.UUID, in ErasureInput) (*ErasureResult, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapDSGVOManage); err != nil {
		return nil, err
	}
	c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: clientID, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	if c.AnonymizedAt != nil {
		return nil, conflict("Dieser Mandant wurde bereits anonymisiert.")
	}
	if strings.TrimSpace(in.ConfirmName) != c.Name {
		return nil, invalid("confirm_name", "Bitte den Mandantennamen exakt zur Bestätigung eingeben.")
	}
	st, err := s.Store.GetFirmSettings(ctx, p.FirmID)
	if err != nil {
		return nil, err
	}
	res := &ErasureResult{}
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		last, err := q.LatestBookingDate(ctx, clientID)
		if err != nil {
			return err
		}
		base := s.today()
		if last.Year() > 1900 {
			base = last
		}
		res.RetainedUntil = Date{time.Date(base.Year()+int(st.RetentionYears), 12, 31, 0, 0, 0, 0, time.UTC)}
		ids, err := q.AnonymizeClientUsers(ctx, clientID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := q.RevokeUserTokens(ctx, id); err != nil {
				return err
			}
		}
		res.AnonymizedUsers = len(ids)
		if err := q.DeleteClientContacts(ctx, clientID); err != nil {
			return err
		}
		if err := q.DeleteClientChat(ctx, &clientID); err != nil {
			return err
		}
		if err := q.AnonymizeClient(ctx, sqlc.AnonymizeClientParams{ID: clientID, FirmID: p.FirmID}); err != nil {
			return err
		}
		res.Note = fmt.Sprintf("Stammdaten, Ansprechpartner, Portalzugänge und Assistenz-Verläufe wurden entfernt. Buchungen und Belege bleiben nach § 147 AO bis %s gesperrt aufbewahrt.",
			res.RetainedUntil.Format("02.01.2006"))
		if in.RequestID != nil {
			if _, err := q.CompleteDSGVORequest(ctx, sqlc.CompleteDSGVORequestParams{ID: *in.RequestID, FirmID: p.FirmID, Status: "completed", HandledBy: &p.UserID, Note: res.Note}); err != nil {
				return conflict("Die Anfrage ist nicht mehr offen.")
			}
		}
		s.audit(ctx, q, p, "dsgvo.erased", "client", clientID, &clientID, map[string]any{"users": len(ids), "retained_until": res.RetainedUntil.Format("2006-01-02")})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

type DSGVOCloseInput struct {
	Status string `json:"status" enum:"completed,rejected"`
	Note   string `json:"note" minLength:"3" maxLength:"1000"`
}

func (s *Service) CloseDSGVORequest(ctx context.Context, p access.Principal, id uuid.UUID, in DSGVOCloseInput) (sqlc.DsgvoRequest, error) {
	if err := p.Require(access.CapDSGVOManage); err != nil {
		return sqlc.DsgvoRequest{}, err
	}
	if in.Status != "completed" && in.Status != "rejected" {
		return sqlc.DsgvoRequest{}, invalid("status", "Ungültiger Status.")
	}
	r, err := s.Store.CompleteDSGVORequest(ctx, sqlc.CompleteDSGVORequestParams{ID: id, FirmID: p.FirmID, Status: in.Status, HandledBy: &p.UserID, Note: in.Note})
	if err != nil {
		return r, conflict("Die Anfrage ist nicht mehr offen.")
	}
	s.audit(ctx, nil, p, "dsgvo."+in.Status, "dsgvo_request", id, r.ClientID, nil)
	return r, nil
}
