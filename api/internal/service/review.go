package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

type ReviewFilter struct {
	ClientID      *uuid.UUID
	MaxConfidence *float32
	Sort          string
}

func (s *Service) ReviewQueue(ctx context.Context, p access.Principal, f ReviewFilter, pr PageReq) (Page[sqlc.ReviewQueueRow], error) {
	var out Page[sqlc.ReviewQueueRow]
	if err := p.Require(access.CapReview); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, f.ClientID); err != nil {
		return out, err
	}
	rows, err := s.Store.ReviewQueue(ctx, sqlc.ReviewQueueParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), MaxConfidence: f.MaxConfidence, Sort: f.Sort, Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountReviewQueue(ctx, sqlc.CountReviewQueueParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), MaxConfidence: f.MaxConfidence})
	return Page[sqlc.ReviewQueueRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

func (s *Service) loadSuggestion(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.BookingSuggestion, error) {
	sg, err := s.Store.GetSuggestion(ctx, sqlc.GetSuggestionParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return sg, notFound(err)
	}
	if err := s.clientScope(ctx, p, sg.ClientID, access.CapReview); err != nil {
		return sg, err
	}
	return sg, nil
}

type DecisionInput struct {
	Comment string `json:"comment" maxLength:"500"`
}

type CorrectionInput struct {
	AccountNumber string `json:"account_number" pattern:"^[0-9]{4,8}$"`
	TaxKey        string `json:"tax_key" maxLength:"4"`
	AmountCents   *int64 `json:"amount_cents,omitempty" minimum:"1"`
	BookingDate   *Date  `json:"booking_date,omitempty"`
	BookingText   string `json:"booking_text" maxLength:"60"`
	CreateRule    bool   `json:"create_rule" default:"true" doc:"Korrektur als Regel für diesen Mandanten speichern"`
	Comment       string `json:"comment" maxLength:"500"`
}

type DecisionResult struct {
	Entry    sqlc.BookingEntry       `json:"entry"`
	Decision sqlc.ReviewDecision     `json:"decision"`
	Rule     *sqlc.ClientBookingRule `json:"rule,omitempty"`
}

// ConfirmSuggestion books the suggestion unchanged. No suggestion is ever booked
// without this explicit human decision, whatever its confidence.
func (s *Service) ConfirmSuggestion(ctx context.Context, p access.Principal, id uuid.UUID, in DecisionInput) (*DecisionResult, error) {
	sg, err := s.loadSuggestion(ctx, p, id)
	if err != nil {
		return nil, err
	}
	return s.decide(ctx, p, sg, "confirmed", sg.AccountNumber, sg.TaxKey, sg.AmountCents, sg.BookingDate, sg.BookingText, false, in.Comment)
}

// CorrectSuggestion books with corrected values; by default the correction becomes a client rule.
func (s *Service) CorrectSuggestion(ctx context.Context, p access.Principal, id uuid.UUID, in CorrectionInput) (*DecisionResult, error) {
	sg, err := s.loadSuggestion(ctx, p, id)
	if err != nil {
		return nil, err
	}
	amount, date, text := sg.AmountCents, sg.BookingDate, sg.BookingText
	if in.AmountCents != nil {
		amount = *in.AmountCents
	}
	if in.BookingDate != nil {
		date = dateOnly(in.BookingDate.Time)
	}
	if t := strings.TrimSpace(in.BookingText); t != "" {
		text = t
	}
	return s.decide(ctx, p, sg, "corrected", in.AccountNumber, in.TaxKey, amount, date, text, in.CreateRule, in.Comment)
}

func (s *Service) decide(ctx context.Context, p access.Principal, sg sqlc.BookingSuggestion, decision, account, taxKey string, amount int64, date time.Time, text string, createRule bool, comment string) (*DecisionResult, error) {
	if sg.Status != "open" {
		return nil, conflict("Dieser Vorschlag wurde bereits entschieden.")
	}
	client, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: sg.ClientID, FirmID: p.FirmID})
	if err != nil {
		return nil, err
	}
	if _, err := s.Store.GetAccount(ctx, sqlc.GetAccountParams{Chart: client.Chart, Number: account}); err != nil {
		return nil, invalid("account_number", "Das Konto gibt es im "+client.Chart+" nicht.")
	}
	if _, err := s.Store.GetTaxKey(ctx, taxKey); err != nil {
		return nil, invalid("tax_key", "Unbekannter Steuerschlüssel.")
	}
	doc, err := s.Store.GetDocumentByID(ctx, sg.DocumentID)
	if err != nil {
		return nil, err
	}
	fields, err := s.Store.ListExtractedFields(ctx, sg.DocumentID)
	if err != nil {
		return nil, err
	}
	f := storedFieldMap(fields)
	dc := "S"
	if doc.DocType == "outgoing_invoice" {
		dc = "H"
	}
	res := &DecisionResult{}
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		n, err := q.SetSuggestionStatus(ctx, sqlc.SetSuggestionStatusParams{ID: sg.ID, Status: decision})
		if err != nil {
			return err
		}
		if n == 0 {
			return conflict("Dieser Vorschlag wurde gerade von jemand anderem entschieden.")
		}
		docID, sgID := sg.DocumentID, sg.ID
		res.Entry, err = q.CreateBookingEntry(ctx, sqlc.CreateBookingEntryParams{FirmID: p.FirmID, ClientID: sg.ClientID, DocumentID: &docID, SuggestionID: &sgID,
			AccountNumber: account, ContraAccount: sg.ContraAccount, TaxKey: taxKey, AmountCents: amount, DebitCredit: dc, BookingDate: date,
			DocumentNo: f["invoice_no"], BookingText: truncate(text, 60), ApprovedBy: p.UserID})
		if err != nil {
			return err
		}
		ruleCreated := false
		if decision == "corrected" && createRule && (account != sg.AccountNumber || taxKey != sg.TaxKey) {
			field, value := "supplier", strings.TrimSpace(f["supplier"])
			if vat := strings.TrimSpace(f["supplier_vat_id"]); vat != "" {
				field, value = "supplier_vat_id", vat
			}
			if value != "" {
				r, err := q.UpsertBookingRule(ctx, sqlc.UpsertBookingRuleParams{ClientID: sg.ClientID, MatchField: field, MatchValue: value,
					AccountNumber: account, TaxKey: taxKey, CreatedBy: &p.UserID, CreatedFrom: &sgID})
				if err != nil {
					return err
				}
				res.Rule = &r
				ruleCreated = true
			}
		}
		res.Decision, err = q.InsertReviewDecision(ctx, sqlc.InsertReviewDecisionParams{SuggestionID: sg.ID, Decision: decision, DecidedBy: p.UserID,
			OldAccount: sg.AccountNumber, NewAccount: account, OldTaxKey: sg.TaxKey, NewTaxKey: taxKey, Comment: comment, RuleCreated: ruleCreated})
		if err != nil {
			return err
		}
		outcome := "accepted"
		if decision == "corrected" {
			outcome = "corrected"
		}
		if err := q.DecideAIAudit(ctx, sqlc.DecideAIAuditParams{SubjectType: "booking_suggestion", SubjectID: sg.ID, Outcome: outcome, DecidedBy: &p.UserID}); err != nil {
			return err
		}
		if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: sg.DocumentID, Status: "booked"}); err != nil {
			return err
		}
		s.audit(ctx, q, p, "booking."+decision, "booking_entry", res.Entry.ID, &sg.ClientID, map[string]any{
			"suggestion": sg.ID, "account": account, "old_account": sg.AccountNumber, "tax_key": taxKey, "amount": amount, "rule": ruleCreated})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// RejectSuggestion discards the suggestion; the document goes back for manual handling.
func (s *Service) RejectSuggestion(ctx context.Context, p access.Principal, id uuid.UUID, in DecisionInput) error {
	sg, err := s.loadSuggestion(ctx, p, id)
	if err != nil {
		return err
	}
	if sg.Status != "open" {
		return conflict("Dieser Vorschlag wurde bereits entschieden.")
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		n, err := q.SetSuggestionStatus(ctx, sqlc.SetSuggestionStatusParams{ID: sg.ID, Status: "rejected"})
		if err != nil {
			return err
		}
		if n == 0 {
			return conflict("Dieser Vorschlag wurde bereits entschieden.")
		}
		if _, err := q.InsertReviewDecision(ctx, sqlc.InsertReviewDecisionParams{SuggestionID: sg.ID, Decision: "rejected", DecidedBy: p.UserID,
			OldAccount: sg.AccountNumber, NewAccount: sg.AccountNumber, OldTaxKey: sg.TaxKey, NewTaxKey: sg.TaxKey, Comment: in.Comment}); err != nil {
			return err
		}
		if err := q.DecideAIAudit(ctx, sqlc.DecideAIAuditParams{SubjectType: "booking_suggestion", SubjectID: sg.ID, Outcome: "rejected", DecidedBy: &p.UserID}); err != nil {
			return err
		}
		if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: sg.DocumentID, Status: "filed"}); err != nil {
			return err
		}
		s.audit(ctx, q, p, "booking.rejected", "booking_suggestion", sg.ID, &sg.ClientID, map[string]any{"comment": in.Comment})
		return nil
	})
}

// ───── Buchungen ─────

type EntryFilter struct {
	From, To *time.Time
	Account  string
	Exported *bool
}

func (s *Service) ListBookingEntries(ctx context.Context, p access.Principal, clientID uuid.UUID, f EntryFilter, pr PageReq) (Page[sqlc.ListBookingEntriesRow], error) {
	var out Page[sqlc.ListBookingEntriesRow]
	if err := s.clientScope(ctx, p, clientID, access.CapBookingsRead); err != nil {
		return out, err
	}
	rows, err := s.Store.ListBookingEntries(ctx, sqlc.ListBookingEntriesParams{FirmID: p.FirmID, ClientID: clientID, DateFrom: f.From, DateTo: f.To, Account: strPtr(f.Account), Exported: f.Exported, Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountBookingEntries(ctx, sqlc.CountBookingEntriesParams{FirmID: p.FirmID, ClientID: clientID, DateFrom: f.From, DateTo: f.To, Account: strPtr(f.Account), Exported: f.Exported})
	return Page[sqlc.ListBookingEntriesRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

func (s *Service) AccountTotals(ctx context.Context, p access.Principal, clientID uuid.UUID, from, to time.Time) ([]sqlc.AccountTotalsRow, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapBookingsRead); err != nil {
		return nil, err
	}
	if to.Before(from) {
		return nil, invalid("date_to", "Das Ende liegt vor dem Beginn.")
	}
	return s.Store.AccountTotals(ctx, sqlc.AccountTotalsParams{ClientID: clientID, DateFrom: from, DateTo: to})
}

// ReverseEntry creates a Storno entry (GoBD: no change or deletion, only reversal).
func (s *Service) ReverseEntry(ctx context.Context, p access.Principal, id uuid.UUID, reason string) (sqlc.BookingEntry, error) {
	e, err := s.Store.GetBookingEntry(ctx, sqlc.GetBookingEntryParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return e, notFound(err)
	}
	if err := s.clientScope(ctx, p, e.ClientID, access.CapReview); err != nil {
		return e, err
	}
	if e.ReversalOf != nil {
		return e, conflict("Eine Stornobuchung kann nicht erneut storniert werden.")
	}
	if strings.TrimSpace(reason) == "" {
		return e, invalid("reason", "Bitte einen Grund für die Stornierung angeben.")
	}
	dc := "H"
	if e.DebitCredit == "H" {
		dc = "S"
	}
	var rev sqlc.BookingEntry
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		rev, err = q.CreateBookingEntry(ctx, sqlc.CreateBookingEntryParams{FirmID: p.FirmID, ClientID: e.ClientID, DocumentID: e.DocumentID,
			AccountNumber: e.AccountNumber, ContraAccount: e.ContraAccount, TaxKey: e.TaxKey, AmountCents: e.AmountCents, DebitCredit: dc,
			BookingDate: s.today(), DocumentNo: e.DocumentNo, BookingText: truncate("Storno: "+e.BookingText, 60), ApprovedBy: p.UserID, ReversalOf: &e.ID})
		if err != nil {
			return err
		}
		s.audit(ctx, q, p, "booking.reversed", "booking_entry", e.ID, &e.ClientID, map[string]any{"reversal": rev.ID, "reason": reason})
		return nil
	})
	return rev, err
}

func (s *Service) ListAccounts(ctx context.Context, p access.Principal, chart, q string) ([]sqlc.Account, error) {
	if err := p.Require(access.CapBookingsRead); err != nil {
		return nil, err
	}
	if chart != "SKR03" && chart != "SKR04" {
		return nil, invalid("chart", "SKR03 oder SKR04")
	}
	return s.Store.ListAccounts(ctx, sqlc.ListAccountsParams{Chart: chart, Q: strPtr(q)})
}

func (s *Service) ListTaxKeys(ctx context.Context, p access.Principal) ([]sqlc.TaxKey, error) {
	if err := p.Require(access.CapBookingsRead); err != nil {
		return nil, err
	}
	return s.Store.ListTaxKeys(ctx)
}
