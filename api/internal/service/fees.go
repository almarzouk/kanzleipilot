package service

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

// ───── Zeiterfassung ─────

type TimeFilter struct {
	ClientID *uuid.UUID
	UserID   *uuid.UUID
	From, To *time.Time
	Unbilled *bool
}

type TimePage struct {
	Page[sqlc.ListTimeEntriesRow]
	TotalMinutes int32 `json:"total_minutes"`
}

func (s *Service) ListTimeEntries(ctx context.Context, p access.Principal, f TimeFilter, pr PageReq) (TimePage, error) {
	var out TimePage
	if err := p.Require(access.CapTimeTrack); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, f.ClientID); err != nil {
		return out, err
	}
	// Only the Berufsträger sees everybody's time; others see their own.
	if !p.Can(access.CapFeesManage) {
		f.UserID = &p.UserID
	}
	rows, err := s.Store.ListTimeEntries(ctx, sqlc.ListTimeEntriesParams{FirmID: p.FirmID, ClientID: f.ClientID, UserID: f.UserID, DateFrom: f.From, DateTo: f.To, Unbilled: f.Unbilled, Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	cnt, err := s.Store.CountTimeEntries(ctx, sqlc.CountTimeEntriesParams{FirmID: p.FirmID, ClientID: f.ClientID, UserID: f.UserID, DateFrom: f.From, DateTo: f.To, Unbilled: f.Unbilled})
	return TimePage{Page: Page[sqlc.ListTimeEntriesRow]{Items: rows, Total: cnt.Count, Page: pr.Page, PerPage: pr.PerPage}, TotalMinutes: cnt.Minutes}, err
}

type TimeEntryInput struct {
	ClientID uuid.UUID `json:"client_id"`
	WorkDate Date      `json:"work_date"`
	Minutes  int32     `json:"minutes" minimum:"1" maximum:"960"`
	Activity string    `json:"activity" minLength:"2" maxLength:"300"`
	Billable bool      `json:"billable"`
}

func (s *Service) CreateTimeEntry(ctx context.Context, p access.Principal, in TimeEntryInput) (sqlc.TimeEntry, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapTimeTrack); err != nil {
		return sqlc.TimeEntry{}, err
	}
	if dateOnly(in.WorkDate.Time).After(s.today()) {
		return sqlc.TimeEntry{}, invalid("work_date", "Zeiten können nicht in der Zukunft erfasst werden.")
	}
	t, err := s.Store.CreateTimeEntry(ctx, sqlc.CreateTimeEntryParams{FirmID: p.FirmID, ClientID: in.ClientID, UserID: p.UserID, WorkDate: dateOnly(in.WorkDate.Time),
		Minutes: in.Minutes, Activity: strings.TrimSpace(in.Activity), Billable: in.Billable})
	if err == nil {
		s.audit(ctx, nil, p, "time.created", "time_entry", t.ID, &in.ClientID, map[string]any{"minutes": in.Minutes})
	}
	return t, err
}

func (s *Service) DeleteTimeEntry(ctx context.Context, p access.Principal, id uuid.UUID) error {
	t, err := s.Store.GetTimeEntry(ctx, sqlc.GetTimeEntryParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return notFound(err)
	}
	if t.UserID != p.UserID && !p.Can(access.CapFeesManage) {
		return ErrForbidden
	}
	if t.InvoiceID != nil {
		return conflict("Abgerechnete Zeiten können nicht gelöscht werden.")
	}
	n, err := s.Store.DeleteTimeEntry(ctx, sqlc.DeleteTimeEntryParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return err
	}
	if n == 0 {
		return conflict("Abgerechnete Zeiten können nicht gelöscht werden.")
	}
	s.audit(ctx, nil, p, "time.deleted", "time_entry", id, &t.ClientID, nil)
	return nil
}

// ───── Honorarrechnungen ─────

func (s *Service) ListFeeInvoices(ctx context.Context, p access.Principal, clientID *uuid.UUID, status string, pr PageReq) (Page[sqlc.ListFeeInvoicesRow], int64, error) {
	var out Page[sqlc.ListFeeInvoicesRow]
	if err := p.Require(access.CapFeesManage); err != nil {
		return out, 0, err
	}
	rows, err := s.Store.ListFeeInvoices(ctx, sqlc.ListFeeInvoicesParams{FirmID: p.FirmID, ClientID: clientID, Status: strPtr(status), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, 0, err
	}
	cnt, err := s.Store.CountFeeInvoices(ctx, sqlc.CountFeeInvoicesParams{FirmID: p.FirmID, ClientID: clientID, Status: strPtr(status)})
	return Page[sqlc.ListFeeInvoicesRow]{Items: rows, Total: cnt.Count, Page: pr.Page, PerPage: pr.PerPage}, cnt.OutstandingCents, err
}

type FeeInvoiceDetail struct {
	Invoice sqlc.GetFeeInvoiceRow `json:"invoice"`
	Lines   []sqlc.FeeInvoiceLine `json:"lines"`
}

func (s *Service) GetFeeInvoice(ctx context.Context, p access.Principal, id uuid.UUID) (*FeeInvoiceDetail, error) {
	if err := p.Require(access.CapFeesManage); err != nil {
		return nil, err
	}
	inv, err := s.Store.GetFeeInvoice(ctx, sqlc.GetFeeInvoiceParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	lines, err := s.Store.ListFeeInvoiceLines(ctx, id)
	return &FeeInvoiceDetail{Invoice: inv, Lines: lines}, err
}

type FeeInvoiceInput struct {
	ClientID   uuid.UUID `json:"client_id"`
	PeriodFrom Date      `json:"period_from"`
	PeriodTo   Date      `json:"period_to"`
	FlatFees   []struct {
		Description string `json:"description" minLength:"2" maxLength:"200"`
		NetCents    int64  `json:"net_cents" minimum:"1"`
	} `json:"flat_fees,omitempty" maxItems:"20"`
}

// CreateFeeInvoice bills the unbilled time of a period (plus optional flat fees)
// at the firm's hourly rate with 19 % VAT. Invoices are never edited afterwards.
func (s *Service) CreateFeeInvoice(ctx context.Context, p access.Principal, in FeeInvoiceInput) (*FeeInvoiceDetail, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapFeesManage); err != nil {
		return nil, err
	}
	if in.PeriodTo.Before(in.PeriodFrom.Time) {
		return nil, invalid("period_to", "Das Ende liegt vor dem Beginn.")
	}
	st, err := s.Store.GetFirmSettings(ctx, p.FirmID)
	if err != nil {
		return nil, err
	}
	var id uuid.UUID
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		times, err := q.UnbilledTimeForClient(ctx, sqlc.UnbilledTimeForClientParams{ClientID: in.ClientID, DateFrom: dateOnly(in.PeriodFrom.Time), DateTo: dateOnly(in.PeriodTo.Time)})
		if err != nil {
			return err
		}
		if len(times) == 0 && len(in.FlatFees) == 0 {
			return conflict("Im Zeitraum gibt es keine abrechenbaren Zeiten.")
		}
		var lines []sqlc.InsertFeeInvoiceLineParams
		var net int64
		var minutes int32
		ids := make([]uuid.UUID, len(times))
		for i, t := range times {
			minutes += t.Minutes
			ids[i] = t.ID
		}
		if minutes > 0 {
			total := int64(minutes) * int64(st.HourlyRateCents) / 60
			lines = append(lines, sqlc.InsertFeeInvoiceLineParams{Position: 1, Description: fmt.Sprintf("Zeitgebühr %s – %s (%d Einträge)", in.PeriodFrom.Format("02.01.2006"), in.PeriodTo.Format("02.01.2006"), len(times)),
				QuantityMilli: minutes * 1000 / 60, Unit: "Std.", UnitCents: int64(st.HourlyRateCents), TotalCents: total})
			net += total
		}
		for _, f := range in.FlatFees {
			lines = append(lines, sqlc.InsertFeeInvoiceLineParams{Position: int32(len(lines) + 1), //nolint:gosec // a handful of lines
				Description: f.Description, QuantityMilli: 1000, Unit: "pauschal", UnitCents: f.NetCents, TotalCents: f.NetCents})
			net += f.NetCents
		}
		vat := domain.VATOnNet(net, 190)
		issued := s.today()
		seq, err := q.NextFeeInvoiceNo(ctx, sqlc.NextFeeInvoiceNoParams{FirmID: p.FirmID, Year: int32(issued.Year())}) //nolint:gosec // calendar year
		if err != nil {
			return err
		}
		inv, err := q.CreateFeeInvoice(ctx, sqlc.CreateFeeInvoiceParams{FirmID: p.FirmID, ClientID: in.ClientID, InvoiceNo: fmt.Sprintf("HR-%d-%04d", issued.Year(), seq),
			IssuedOn: issued, DueOn: issued.AddDate(0, 0, 14), NetCents: net, VatCents: vat, GrossCents: net + vat, Status: "issued", CreatedBy: &p.UserID})
		if err != nil {
			return err
		}
		id = inv.ID
		for _, l := range lines {
			l.InvoiceID = inv.ID
			if err := q.InsertFeeInvoiceLine(ctx, l); err != nil {
				return err
			}
		}
		if len(ids) > 0 {
			if err := q.AttachTimeToInvoice(ctx, sqlc.AttachTimeToInvoiceParams{InvoiceID: &inv.ID, Ids: ids}); err != nil {
				return err
			}
		}
		s.audit(ctx, q, p, "fee_invoice.issued", "fee_invoice", inv.ID, &in.ClientID, map[string]any{"no": inv.InvoiceNo, "gross": inv.GrossCents})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetFeeInvoice(ctx, p, id)
}

func (s *Service) MarkFeeInvoicePaid(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.FeeInvoice, error) {
	if err := p.Require(access.CapFeesManage); err != nil {
		return sqlc.FeeInvoice{}, err
	}
	inv, err := s.Store.SetFeeInvoiceStatus(ctx, sqlc.SetFeeInvoiceStatusParams{ID: id, FirmID: p.FirmID, Status: "paid", FromStatus: "issued"})
	if err != nil {
		return inv, conflict("Nur offene Rechnungen können als bezahlt markiert werden.")
	}
	s.audit(ctx, nil, p, "fee_invoice.paid", "fee_invoice", id, &inv.ClientID, nil)
	return inv, nil
}

// CancelFeeInvoice issues a cancellation invoice with negative amounts (Stornorechnung)
// and frees the billed time; the original stays unchanged.
func (s *Service) CancelFeeInvoice(ctx context.Context, p access.Principal, id uuid.UUID) (*FeeInvoiceDetail, error) {
	det, err := s.GetFeeInvoice(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if det.Invoice.Status != "issued" || det.Invoice.Cancels != nil {
		return nil, conflict("Nur offene Rechnungen können storniert werden.")
	}
	var newID uuid.UUID
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		if _, err := q.SetFeeInvoiceStatus(ctx, sqlc.SetFeeInvoiceStatusParams{ID: id, FirmID: p.FirmID, Status: "cancelled", FromStatus: "issued"}); err != nil {
			return conflict("Die Rechnung wurde bereits geändert.")
		}
		issued := s.today()
		seq, err := q.NextFeeInvoiceNo(ctx, sqlc.NextFeeInvoiceNoParams{FirmID: p.FirmID, Year: int32(issued.Year())}) //nolint:gosec // calendar year
		if err != nil {
			return err
		}
		inv, err := q.CreateFeeInvoice(ctx, sqlc.CreateFeeInvoiceParams{FirmID: p.FirmID, ClientID: det.Invoice.ClientID, InvoiceNo: fmt.Sprintf("HR-%d-%04d", issued.Year(), seq),
			IssuedOn: issued, DueOn: issued, NetCents: -det.Invoice.NetCents, VatCents: -det.Invoice.VatCents, GrossCents: -det.Invoice.GrossCents, Status: "issued", Cancels: &id, CreatedBy: &p.UserID})
		if err != nil {
			return err
		}
		newID = inv.ID
		for _, l := range det.Lines {
			if err := q.InsertFeeInvoiceLine(ctx, sqlc.InsertFeeInvoiceLineParams{InvoiceID: inv.ID, Position: l.Position, Description: "Storno: " + l.Description,
				QuantityMilli: l.QuantityMilli, Unit: l.Unit, UnitCents: -l.UnitCents, TotalCents: -l.TotalCents}); err != nil {
				return err
			}
		}
		if err := q.DetachTimeFromInvoice(ctx, &id); err != nil {
			return err
		}
		s.audit(ctx, q, p, "fee_invoice.cancelled", "fee_invoice", id, &det.Invoice.ClientID, map[string]any{"storno": inv.InvoiceNo})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetFeeInvoice(ctx, p, newID)
}

// FeeInvoicePDF renders the invoice with the mandatory details of § 14 Abs. 4 UStG.
func (s *Service) FeeInvoicePDF(ctx context.Context, p access.Principal, id uuid.UUID) ([]byte, string, error) {
	det, err := s.GetFeeInvoice(ctx, p, id)
	if err != nil {
		return nil, "", err
	}
	firm, err := s.Store.GetFirm(ctx, p.FirmID)
	if err != nil {
		return nil, "", err
	}
	inv := det.Invoice
	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(20, 20, 20)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(100, 100, 100)
	pdf.Cell(0, 4, tr(fmt.Sprintf("%s · %s · %s %s", firm.Name, firm.Street, firm.Zip, firm.City)))
	pdf.Ln(10)
	pdf.SetTextColor(20, 20, 20)
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(90, 5, tr(fmt.Sprintf("%s\n%s\n%s %s", inv.ClientName, inv.Street, inv.Zip, inv.City)), "", "L", false)
	pdf.Ln(12)
	title := "Honorarrechnung"
	if inv.Cancels != nil {
		title = "Stornorechnung"
	}
	pdf.SetFont("Helvetica", "B", 16)
	pdf.Cell(0, 8, tr(title))
	pdf.Ln(10)
	pdf.SetFont("Helvetica", "", 10)
	meta := [][2]string{{"Rechnungsnummer", inv.InvoiceNo}, {"Rechnungsdatum", inv.IssuedOn.Format("02.01.2006")},
		{"Leistungszeitraum", "siehe Positionen"}, {"Mandantennummer", fmt.Sprint(inv.ClientNo)}, {"Fällig am", inv.DueOn.Format("02.01.2006")}}
	for _, m := range meta {
		pdf.CellFormat(45, 6, tr(m[0]), "", 0, "L", false, 0, "")
		pdf.CellFormat(0, 6, tr(m[1]), "", 1, "L", false, 0, "")
	}
	pdf.Ln(6)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetFillColor(240, 243, 247)
	pdf.CellFormat(10, 8, "Pos", "B", 0, "L", true, 0, "")
	pdf.CellFormat(90, 8, "Leistung", "B", 0, "L", true, 0, "")
	pdf.CellFormat(25, 8, "Menge", "B", 0, "R", true, 0, "")
	pdf.CellFormat(25, 8, "Einzelpreis", "B", 0, "R", true, 0, "")
	pdf.CellFormat(20, 8, "Betrag", "B", 1, "R", true, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	for _, l := range det.Lines {
		qty := fmt.Sprintf("%s %s", strings.TrimSuffix(strings.TrimSuffix(domain.FormatAmount(int64(l.QuantityMilli)/10), "00"), ","), l.Unit)
		pdf.CellFormat(10, 7, fmt.Sprint(l.Position), "", 0, "L", false, 0, "")
		pdf.CellFormat(90, 7, tr(truncate(l.Description, 60)), "", 0, "L", false, 0, "")
		pdf.CellFormat(25, 7, tr(qty), "", 0, "R", false, 0, "")
		pdf.CellFormat(25, 7, tr(domain.FormatEUR(l.UnitCents)), "", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, tr(domain.FormatEUR(l.TotalCents)), "", 1, "R", false, 0, "")
	}
	pdf.Ln(4)
	sum := [][2]string{{"Nettobetrag", domain.FormatEUR(inv.NetCents)}, {"Umsatzsteuer 19 %", domain.FormatEUR(inv.VatCents)}, {"Gesamtbetrag", domain.FormatEUR(inv.GrossCents)}}
	for i, r := range sum {
		if i == 2 {
			pdf.SetFont("Helvetica", "B", 10)
		}
		pdf.CellFormat(150, 7, tr(r[0]), "", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, tr(r[1]), "", 1, "R", false, 0, "")
	}
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(100, 100, 100)
	pdf.SetY(-35)
	pdf.MultiCell(0, 4, tr(fmt.Sprintf("%s · %s %s %s · %s · USt-IdNr. %s\n%s\nDemo-Umgebung – keine echte Rechnung. Alle Daten sind erfunden.",
		firm.Name, firm.Street, firm.Zip, firm.City, firm.Email, firm.VatID, firm.Chamber)), "", "C", false)
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), inv.InvoiceNo + ".pdf", nil
}
