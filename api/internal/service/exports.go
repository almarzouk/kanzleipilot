package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

type ExportPreview struct {
	ClientID    uuid.UUID           `json:"client_id"`
	PeriodFrom  time.Time           `json:"period_from"`
	PeriodTo    time.Time           `json:"period_to"`
	Entries     []sqlc.BookingEntry `json:"entries"`
	TotalCents  int64               `json:"total_cents"`
	OpenReviews int32               `json:"open_reviews"`
}

type ExportInput struct {
	ClientID   uuid.UUID  `json:"client_id"`
	PeriodFrom Date       `json:"period_from"`
	PeriodTo   Date       `json:"period_to"`
	Supersedes *uuid.UUID `json:"supersedes,omitempty" doc:"Vorheriger Export desselben Zeitraums, den dieser korrigiert"`
}

func (in ExportInput) validate() error {
	if in.PeriodTo.Before(in.PeriodFrom.Time) {
		return invalid("period_to", "Das Ende liegt vor dem Beginn.")
	}
	if in.PeriodFrom.Year() != in.PeriodTo.Year() {
		return invalid("period_to", "Ein Export darf kein Wirtschaftsjahr überschreiten.")
	}
	return nil
}

// PreviewExport lists the unexported, approved entries of the period without locking them.
func (s *Service) PreviewExport(ctx context.Context, p access.Principal, in ExportInput) (*ExportPreview, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapExport); err != nil {
		return nil, err
	}
	if err := in.validate(); err != nil {
		return nil, err
	}
	var out *ExportPreview
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		entries, err := q.UnexportedEntriesForPeriod(ctx, sqlc.UnexportedEntriesForPeriodParams{ClientID: in.ClientID, DateFrom: dateOnly(in.PeriodFrom.Time), DateTo: dateOnly(in.PeriodTo.Time)})
		if err != nil {
			return err
		}
		stats, err := q.ClientStats(ctx, in.ClientID)
		if err != nil {
			return err
		}
		var total int64
		for _, e := range entries {
			total += e.AmountCents
		}
		out = &ExportPreview{ClientID: in.ClientID, PeriodFrom: dateOnly(in.PeriodFrom.Time), PeriodTo: dateOnly(in.PeriodTo.Time), Entries: entries, TotalCents: total, OpenReviews: stats.OpenReviews}
		return nil
	})
	return out, err
}

// CreateExport writes an immutable DATEV package: Buchungsstapel CSV, document
// images and a manifest with SHA-256 hashes. Exported entries and documents are locked.
func (s *Service) CreateExport(ctx context.Context, p access.Principal, in ExportInput) (sqlc.DatevExport, error) {
	var exp sqlc.DatevExport
	if err := s.clientScope(ctx, p, in.ClientID, access.CapExport); err != nil {
		return exp, err
	}
	if err := in.validate(); err != nil {
		return exp, err
	}
	firm, err := s.Store.GetFirm(ctx, p.FirmID)
	if err != nil {
		return exp, err
	}
	client, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: in.ClientID, FirmID: p.FirmID})
	if err != nil {
		return exp, notFound(err)
	}
	if in.Supersedes != nil {
		prev, err := s.Store.GetDatevExport(ctx, sqlc.GetDatevExportParams{ID: *in.Supersedes, FirmID: p.FirmID})
		if err != nil || prev.ClientID != in.ClientID {
			return exp, invalid("supersedes", "Unbekannter Vorgänger-Export.")
		}
	}
	user, err := s.Store.GetUser(ctx, p.UserID)
	if err != nil {
		return exp, err
	}
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		entries, err := q.UnexportedEntriesForPeriod(ctx, sqlc.UnexportedEntriesForPeriodParams{ClientID: in.ClientID, DateFrom: dateOnly(in.PeriodFrom.Time), DateTo: dateOnly(in.PeriodTo.Time)})
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return conflict("Im Zeitraum gibt es keine freigegebenen, noch nicht exportierten Buchungen.")
		}
		lines := make([]domain.DatevLine, len(entries))
		var total int64
		ids := make([]uuid.UUID, len(entries))
		for i, e := range entries {
			lines[i] = domain.DatevLine{AmountCents: e.AmountCents, DebitCredit: e.DebitCredit, Account: e.AccountNumber, ContraAcc: e.ContraAccount,
				TaxKey: e.TaxKey, DocumentDate: e.BookingDate, DocumentNo: e.DocumentNo, Text: e.BookingText}
			total += e.AmountCents
			ids[i] = e.ID
		}
		now := s.Now().In(s.Cfg.Location)
		fyStart := time.Date(in.PeriodFrom.Year(), time.Month(client.FiscalYearStart), 1, 0, 0, 0, 0, time.UTC)
		csv, rendered, err := domain.BuildDatevCSV(domain.DatevHeader{CreatedAt: now, ExportedBy: user.LastName, ConsultantNo: int(firm.DatevConsultantNo),
			ClientNo: int(client.ClientNo % 100000), FiscalYearStart: fyStart, AccountLength: 4, PeriodFrom: dateOnly(in.PeriodFrom.Time), PeriodTo: dateOnly(in.PeriodTo.Time),
			Label: fmt.Sprintf("KanzleiPilot %s", in.PeriodFrom.Format("01/2006")), Chart: client.Chart}, lines)
		if err != nil {
			return invalid("entries", err.Error())
		}
		docIDs := map[uuid.UUID]bool{}
		for _, e := range entries {
			if e.DocumentID != nil {
				docIDs[*e.DocumentID] = true
			}
		}
		zipBytes, err := s.buildExportZip(ctx, q, csv, client.ClientNo, in.PeriodFrom.Time, docIDs)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(zipBytes)
		id := uuid.New()
		key := fmt.Sprintf("exports/%s/%s.zip", p.FirmID, id)
		if _, _, err := s.Files.Put(key, bytes.NewReader(zipBytes)); err != nil {
			return err
		}
		exp, err = q.CreateDatevExport(ctx, sqlc.CreateDatevExportParams{FirmID: p.FirmID, ClientID: in.ClientID, PeriodFrom: dateOnly(in.PeriodFrom.Time), PeriodTo: dateOnly(in.PeriodTo.Time),
			EntryCount: int32(len(entries)), //nolint:gosec // export size is bounded
			TotalCents: total, Sha256: hex.EncodeToString(sum[:]), StorageKey: key, Supersedes: in.Supersedes, CreatedBy: p.UserID})
		if err != nil {
			_ = s.Files.Delete(key)
			return err
		}
		if err := q.AttachEntriesToExport(ctx, sqlc.AttachEntriesToExportParams{ExportID: &exp.ID, Ids: ids}); err != nil {
			return err
		}
		for i, line := range rendered {
			if err := q.InsertDatevExportLine(ctx, sqlc.InsertDatevExportLineParams{ExportID: exp.ID, LineNo: int32(i + 1), EntryID: ids[i], CsvLine: line}); err != nil {
				return err
			}
		}
		for d := range docIDs {
			if err := q.LockDocument(ctx, d); err != nil {
				return err
			}
		}
		s.audit(ctx, q, p, "datev.exported", "datev_export", exp.ID, &in.ClientID, map[string]any{"entries": len(entries), "total": total, "sha256": exp.Sha256})
		return nil
	})
	return exp, err
}

func (s *Service) buildExportZip(ctx context.Context, q *sqlc.Queries, csv []byte, clientNo int32, from time.Time, docIDs map[uuid.UUID]bool) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	name := fmt.Sprintf("EXTF_Buchungsstapel_%d_%s.csv", clientNo, from.Format("2006-01"))
	w, err := zw.Create(name)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(csv); err != nil {
		return nil, err
	}
	type entry struct {
		File   string `json:"file"`
		SHA256 string `json:"sha256"`
	}
	manifest := []entry{{File: name, SHA256: sha(csv)}}
	for id := range docIDs {
		d, err := q.GetDocumentByID(ctx, id)
		if err != nil {
			return nil, err
		}
		f, err := s.Files.Open(d.StorageKey)
		if err != nil {
			return nil, fmt.Errorf("beleg %s: %w", id, err)
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		fname := "Belege/" + safeName(id.String()[:8]+"_"+d.Title)
		if path.Ext(fname) == "" {
			fname += map[string]string{"application/pdf": ".pdf", "image/jpeg": ".jpg", "image/png": ".png", "application/xml": ".xml"}[d.MimeType]
		}
		w, err := zw.Create(fname)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		manifest = append(manifest, entry{File: fname, SHA256: sha(data)})
	}
	mb, _ := json.MarshalIndent(map[string]any{"format": "DATEV EXTF Buchungsstapel 700/21/13", "files": manifest}, "", "  ")
	w, err = zw.Create("manifest.json")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(mb); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sha(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r < 32 {
			return '_'
		}
		return r
	}, s)
}

func (s *Service) ListExports(ctx context.Context, p access.Principal, clientID *uuid.UUID, pr PageReq) (Page[sqlc.ListDatevExportsRow], error) {
	var out Page[sqlc.ListDatevExportsRow]
	if err := p.Require(access.CapBookingsRead); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return out, err
	}
	rows, err := s.Store.ListDatevExports(ctx, sqlc.ListDatevExportsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountDatevExports(ctx, sqlc.CountDatevExportsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser()})
	return Page[sqlc.ListDatevExportsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type ExportDetail struct {
	Export sqlc.GetDatevExportRow `json:"export"`
	Lines  []sqlc.DatevExportLine `json:"lines"`
}

func (s *Service) GetExport(ctx context.Context, p access.Principal, id uuid.UUID) (*ExportDetail, error) {
	e, err := s.Store.GetDatevExport(ctx, sqlc.GetDatevExportParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	if err := s.clientScope(ctx, p, e.ClientID, access.CapBookingsRead); err != nil {
		return nil, err
	}
	lines, err := s.Store.ListDatevExportLines(ctx, id)
	return &ExportDetail{Export: e, Lines: lines}, err
}

// OpenExport returns the stored ZIP after verifying its hash is unchanged.
func (s *Service) OpenExport(ctx context.Context, p access.Principal, id uuid.UUID) ([]byte, string, error) {
	e, err := s.Store.GetDatevExport(ctx, sqlc.GetDatevExportParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, "", notFound(err)
	}
	if err := s.clientScope(ctx, p, e.ClientID, access.CapExport); err != nil {
		return nil, "", err
	}
	f, err := s.Files.Open(e.StorageKey)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, "", err
	}
	if sha(data) != e.Sha256 {
		s.Log.ErrorContext(ctx, "export hash mismatch", "export", id)
		return nil, "", conflict("Die Exportdatei wurde verändert und wird nicht ausgeliefert.")
	}
	s.audit(ctx, nil, p, "datev.downloaded", "datev_export", id, &e.ClientID, nil)
	return data, fmt.Sprintf("DATEV_%d_%s.zip", e.ClientNo, e.PeriodFrom.Format("2006-01")), nil
}
