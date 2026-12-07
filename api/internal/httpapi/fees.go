package httpapi

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type FeeInvoicePage struct {
	service.Page[sqlc.ListFeeInvoicesRow]
	OutstandingCents int64 `json:"outstanding_cents"`
}

func (s *Server) registerFees(api huma.API) {
	const ttag = "Zeiterfassung"
	type tQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		UserID   string `query:"user_id" format:"uuid"`
		From     string `query:"from" format:"date"`
		To       string `query:"to" format:"date"`
		Unbilled string `query:"unbilled" enum:"true,false"`
	}
	handle(api, op(GET, "/time-entries", "listTimeEntries", "Zeiten", ttag), func(ctx context.Context, p access.Principal, in *tQuery) (service.TimePage, error) {
		var zero service.TimePage
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return zero, err
		}
		uid, err := optUUID("user_id", in.UserID)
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
		return s.svc.ListTimeEntries(ctx, p, service.TimeFilter{ClientID: cid, UserID: uid, From: from, To: to, Unbilled: optBool(in.Unbilled)}, in.req())
	})
	handle(api, created(op(POST, "/time-entries", "createTimeEntry", "Zeit erfassen", ttag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.TimeEntryInput }) (sqlc.TimeEntry, error) {
		return s.svc.CreateTimeEntry(ctx, p, in.Body)
	})
	handleNC(api, op(DELETE, "/time-entries/{id}", "deleteTimeEntry", "Zeit löschen (nur nicht abgerechnet)", ttag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.DeleteTimeEntry(ctx, p, in.ID)
	})

	const ftag = "Honorar"
	type fQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"draft,issued,paid,cancelled"`
	}
	handle(api, op(GET, "/fee-invoices", "listFeeInvoices", "Honorarrechnungen", ftag), func(ctx context.Context, p access.Principal, in *fQuery) (FeeInvoicePage, error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return FeeInvoicePage{}, err
		}
		pg, outstanding, err := s.svc.ListFeeInvoices(ctx, p, cid, in.Status, in.req())
		return FeeInvoicePage{Page: pg, OutstandingCents: outstanding}, err
	})
	handle(api, created(op(POST, "/fee-invoices", "createFeeInvoice", "Rechnung aus offenen Zeiten erstellen", ftag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.FeeInvoiceInput }) (*service.FeeInvoiceDetail, error) {
		return s.svc.CreateFeeInvoice(ctx, p, in.Body)
	})
	handle(api, op(GET, "/fee-invoices/{id}", "getFeeInvoice", "Rechnung", ftag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.FeeInvoiceDetail, error) {
		return s.svc.GetFeeInvoice(ctx, p, in.ID)
	})
	handle(api, op(POST, "/fee-invoices/{id}/paid", "markFeeInvoicePaid", "Als bezahlt markieren", ftag), func(ctx context.Context, p access.Principal, in *IDPath) (sqlc.FeeInvoice, error) {
		return s.svc.MarkFeeInvoicePaid(ctx, p, in.ID)
	})
	handle(api, created(op(POST, "/fee-invoices/{id}/cancel", "cancelFeeInvoice", "Stornorechnung erstellen", ftag)), func(ctx context.Context, p access.Principal, in *IDPath) (*service.FeeInvoiceDetail, error) {
		return s.svc.CancelFeeInvoice(ctx, p, in.ID)
	})
	handleFile(api, op(GET, "/fee-invoices/{id}/pdf", "feeInvoicePDF", "Rechnung als PDF", ftag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Download bool `query:"download"`
	}) (*FileOut, error) {
		b, name, err := s.svc.FeeInvoicePDF(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		return fileOut(b, name, "application/pdf", !in.Download), nil
	})
}
