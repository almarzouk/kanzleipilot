package httpapi

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

func (s *Server) registerBookings(api huma.API) {
	const tag = "Prüfung & Buchungen"
	type queueQuery struct {
		PageQuery
		ClientID      string  `query:"client_id" format:"uuid"`
		MaxConfidence float32 `query:"max_confidence" minimum:"0" maximum:"1" doc:"Nur Vorschläge bis zu dieser Sicherheit"`
		Sort          string  `query:"sort" enum:"oldest,confidence" default:"oldest"`
	}
	handle(api, op(GET, "/review-queue", "reviewQueue", "Offene Buchungsvorschläge", tag), func(ctx context.Context, p access.Principal, in *queueQuery) (service.Page[sqlc.ReviewQueueRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ReviewQueueRow]{}, err
		}
		f := service.ReviewFilter{ClientID: cid, Sort: in.Sort}
		if in.MaxConfidence > 0 {
			f.MaxConfidence = &in.MaxConfidence
		}
		return s.svc.ReviewQueue(ctx, p, f, in.req())
	})
	handle(api, op(POST, "/suggestions/{id}/confirm", "confirmSuggestion", "Vorschlag unverändert buchen", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.DecisionInput
	}) (*service.DecisionResult, error) {
		return s.svc.ConfirmSuggestion(ctx, p, in.ID, in.Body)
	})
	handle(api, op(POST, "/suggestions/{id}/correct", "correctSuggestion", "Korrigiert buchen (optional als Regel)", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.CorrectionInput
	}) (*service.DecisionResult, error) {
		return s.svc.CorrectSuggestion(ctx, p, in.ID, in.Body)
	})
	handleNC(api, op(POST, "/suggestions/{id}/reject", "rejectSuggestion", "Vorschlag verwerfen", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.DecisionInput
	}) error {
		return s.svc.RejectSuggestion(ctx, p, in.ID, in.Body)
	})

	type entryQuery struct {
		ClientPath
		PageQuery
		From     string `query:"from" format:"date"`
		To       string `query:"to" format:"date"`
		Account  string `query:"account" pattern:"^[0-9]{0,8}$"`
		Exported string `query:"exported" enum:"true,false"`
	}
	handle(api, op(GET, "/clients/{client_id}/bookings", "listBookingEntries", "Buchungen eines Mandanten", tag), func(ctx context.Context, p access.Principal, in *entryQuery) (service.Page[sqlc.ListBookingEntriesRow], error) {
		from, err := optDate("from", in.From)
		if err != nil {
			return service.Page[sqlc.ListBookingEntriesRow]{}, err
		}
		to, err := optDate("to", in.To)
		if err != nil {
			return service.Page[sqlc.ListBookingEntriesRow]{}, err
		}
		return s.svc.ListBookingEntries(ctx, p, in.ClientID, service.EntryFilter{From: from, To: to, Account: in.Account, Exported: optBool(in.Exported)}, in.req())
	})
	type totalsQuery struct {
		ClientPath
		From string `query:"from" format:"date" required:"true"`
		To   string `query:"to" format:"date" required:"true"`
	}
	handle(api, op(GET, "/clients/{client_id}/account-totals", "accountTotals", "Summen je Konto", tag), func(ctx context.Context, p access.Principal, in *totalsQuery) ([]sqlc.AccountTotalsRow, error) {
		from, err := optDate("from", in.From)
		if err != nil {
			return nil, err
		}
		to, err := optDate("to", in.To)
		if err != nil {
			return nil, err
		}
		return s.svc.AccountTotals(ctx, p, in.ClientID, *from, *to)
	})
	handle(api, op(POST, "/bookings/{id}/reverse", "reverseEntry", "Buchung stornieren (Gegenbuchung)", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body struct {
			Reason string `json:"reason" minLength:"3" maxLength:"200"`
		}
	}) (sqlc.BookingEntry, error) {
		return s.svc.ReverseEntry(ctx, p, in.ID, in.Body.Reason)
	})
	type accQuery struct {
		Chart string `query:"chart" enum:"SKR03,SKR04" default:"SKR03"`
		Q     string `query:"q" maxLength:"60"`
	}
	handle(api, op(GET, "/accounts", "listAccounts", "Kontenrahmen", tag), func(ctx context.Context, p access.Principal, in *accQuery) ([]sqlc.Account, error) {
		return s.svc.ListAccounts(ctx, p, in.Chart, in.Q)
	})
	handle(api, op(GET, "/tax-keys", "listTaxKeys", "Steuerschlüssel (BU)", tag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.TaxKey, error) {
		return s.svc.ListTaxKeys(ctx, p)
	})

	const etag = "DATEV-Export"
	type previewQuery struct {
		ClientID   string `query:"client_id" format:"uuid" required:"true"`
		PeriodFrom string `query:"period_from" format:"date" required:"true"`
		PeriodTo   string `query:"period_to" format:"date" required:"true"`
	}
	handle(api, op(GET, "/exports/preview", "previewExport", "Vorschau: freigegebene, nicht exportierte Buchungen", etag), func(ctx context.Context, p access.Principal, in *previewQuery) (*service.ExportPreview, error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return nil, err
		}
		from, err := optDate("period_from", in.PeriodFrom)
		if err != nil {
			return nil, err
		}
		to, err := optDate("period_to", in.PeriodTo)
		if err != nil {
			return nil, err
		}
		return s.svc.PreviewExport(ctx, p, service.ExportInput{ClientID: *cid, PeriodFrom: service.NewDate(*from), PeriodTo: service.NewDate(*to)})
	})
	handle(api, created(op(POST, "/exports", "createExport", "DATEV-Buchungsstapel erzeugen (unveränderlich)", etag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.ExportInput }) (sqlc.DatevExport, error) {
		return s.svc.CreateExport(ctx, p, in.Body)
	})
	type exportsQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
	}
	handle(api, op(GET, "/exports", "listExports", "Exporte", etag), func(ctx context.Context, p access.Principal, in *exportsQuery) (service.Page[sqlc.ListDatevExportsRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListDatevExportsRow]{}, err
		}
		return s.svc.ListExports(ctx, p, cid, in.req())
	})
	handle(api, op(GET, "/exports/{id}", "getExport", "Export mit Zeilen", etag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.ExportDetail, error) {
		return s.svc.GetExport(ctx, p, in.ID)
	})
	handleFile(api, op(GET, "/exports/{id}/download", "downloadExport", "ZIP mit EXTF-CSV, Belegen und Prüfsummen", etag), func(ctx context.Context, p access.Principal, in *IDPath) (*FileOut, error) {
		b, name, err := s.svc.OpenExport(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		return fileOut(b, name, "application/zip", false), nil
	})
	_, _ = uuid.Nil, time.Time{}
}
