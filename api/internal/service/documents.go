package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

// Allowed upload types, detected from content, not from the file name.
var allowedMIME = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"application/xml": ".xml",
}

// UploadFile is one file of an upload batch.
type UploadFile struct {
	Name string
	Data io.Reader
	Size int64
}

type UploadInput struct {
	ClientID      uuid.UUID
	TaxYear       *int32
	Channel       string // portal | camera | office
	RequestItemID *uuid.UUID
	Files         []UploadFile
}

// sniff detects the content type; XML e-invoices are recognised by their root element.
func sniff(head []byte) string {
	t := http.DetectContentType(head)
	switch {
	case strings.HasPrefix(t, "application/pdf"):
		return "application/pdf"
	case strings.HasPrefix(t, "image/jpeg"):
		return "image/jpeg"
	case strings.HasPrefix(t, "image/png"):
		return "image/png"
	case strings.HasPrefix(t, "text/xml"), strings.HasPrefix(t, "application/xml"), strings.HasPrefix(t, "text/plain"):
		s := string(head)
		if strings.Contains(s, "CrossIndustryInvoice") || strings.Contains(s, "<Invoice") || strings.Contains(s, ":Invoice") {
			return "application/xml"
		}
	}
	return ""
}

func cleanTitle(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if len([]rune(name)) > 120 {
		name = string([]rune(name)[:120])
	}
	if name == "" || name == "." || name == "/" {
		name = "Beleg"
	}
	return name
}

// Upload stores files, detects exact duplicates and queues extraction jobs.
func (s *Service) Upload(ctx context.Context, p access.Principal, in UploadInput) ([]sqlc.Document, error) {
	if p.Role == access.Mandant {
		if p.ClientID == nil {
			return nil, ErrForbidden
		}
		in.ClientID = *p.ClientID
		if in.Channel != "camera" {
			in.Channel = "portal"
		}
	} else {
		in.Channel = "office"
	}
	cap := access.CapDocumentsUpload
	if p.Role == access.Mandant {
		cap = access.CapPortal
	}
	if err := s.clientScope(ctx, p, in.ClientID, cap); err != nil {
		return nil, err
	}
	if len(in.Files) == 0 {
		return nil, invalid("files", "Bitte mindestens eine Datei auswählen.")
	}
	if len(in.Files) > 20 {
		return nil, invalid("files", "Höchstens 20 Dateien je Upload.")
	}
	if in.RequestItemID != nil && len(in.Files) != 1 {
		return nil, invalid("files", "Für eine angeforderte Unterlage bitte genau eine Datei hochladen.")
	}
	settings, err := s.Store.GetFirmSettings(ctx, p.FirmID)
	if err != nil {
		return nil, err
	}
	today, err := s.Store.CountUploadsToday(ctx, p.FirmID)
	if err != nil {
		return nil, err
	}
	if today+int64(len(in.Files)) > int64(settings.DailyUploadLimit) {
		return nil, &LimitError{Message: "Das tägliche Upload-Limit der Kanzlei ist erreicht. Bitte morgen erneut versuchen."}
	}
	autoProcess, _ := s.processingAllowed(ctx, p.FirmID)

	type stored struct {
		key, sum, mime, title string
		size                  int64
	}
	var files []stored
	for i, f := range in.Files {
		if f.Size > s.Cfg.MaxUploadBytes {
			return nil, invalid(fmt.Sprintf("files[%d]", i), fmt.Sprintf("Die Datei ist größer als %d MB.", s.Cfg.MaxUploadBytes>>20))
		}
		head := make([]byte, 1024)
		n, _ := io.ReadFull(f.Data, head)
		head = head[:n]
		mime := sniff(head)
		ext, ok := allowedMIME[mime]
		if !ok {
			return nil, invalid(fmt.Sprintf("files[%d]", i), "Erlaubt sind PDF, JPG, PNG und E-Rechnungen (XRechnung/ZUGFeRD-XML).")
		}
		key := fmt.Sprintf("documents/%s/%s/%s%s", p.FirmID, in.ClientID, uuid.NewString(), ext)
		sum, size, err := s.Files.Put(key, io.LimitReader(io.MultiReader(bytes.NewReader(head), f.Data), s.Cfg.MaxUploadBytes+1))
		if err != nil {
			return nil, err
		}
		if size > s.Cfg.MaxUploadBytes {
			_ = s.Files.Delete(key)
			return nil, invalid(fmt.Sprintf("files[%d]", i), "Die Datei ist zu groß.")
		}
		files = append(files, stored{key: key, sum: sum, mime: mime, title: cleanTitle(f.Name), size: size})
	}

	retention := time.Date(s.today().Year()+int(settings.RetentionYears), 12, 31, 0, 0, 0, 0, time.UTC)
	var docs []sqlc.Document
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		batch, err := q.CreateUploadBatch(ctx, sqlc.CreateUploadBatchParams{ClientID: in.ClientID, UploadedBy: p.UserID, Channel: in.Channel, FileCount: int32(len(files))}) //nolint:gosec // upload count is capped
		if err != nil {
			return err
		}
		for _, f := range files {
			dupOf, dupErr := q.FindDocumentBySha(ctx, sqlc.FindDocumentByShaParams{ClientID: in.ClientID, Sha256: f.sum})
			status := "uploaded"
			switch {
			case dupErr == nil:
				status = "duplicate"
			case autoProcess:
				status = "processing"
			}
			source := "upload"
			if f.mime == "application/xml" {
				source = "e_invoice"
			} else if in.Channel == "camera" {
				source = "camera"
			} else if in.Channel == "office" {
				source = "office"
			}
			d, err := q.CreateDocument(ctx, sqlc.CreateDocumentParams{FirmID: p.FirmID, ClientID: in.ClientID, BatchID: &batch.ID, TaxYear: in.TaxYear,
				Title: f.title, DocType: "unknown", Status: status, Source: source, MimeType: f.mime, SizeBytes: f.size, Sha256: f.sum,
				StorageKey: f.key, UploadedBy: &p.UserID, RetentionUntil: retention})
			if err != nil {
				return err
			}
			if err := q.InsertDocumentVersion(ctx, sqlc.InsertDocumentVersionParams{DocumentID: d.ID, Version: 1, StorageKey: f.key, Sha256: f.sum, Reason: "Upload", CreatedBy: &p.UserID}); err != nil {
				return err
			}
			if dupErr == nil {
				if err := q.InsertDuplicateLink(ctx, sqlc.InsertDuplicateLinkParams{DocumentID: d.ID, DuplicateOf: dupOf, Reason: "same_file"}); err != nil {
					return err
				}
			} else if autoProcess {
				if _, err := q.EnqueueJob(ctx, sqlc.EnqueueJobParams{DocumentID: d.ID, Kind: "extract"}); err != nil {
					return err
				}
			}
			if in.RequestItemID != nil {
				if err := s.fulfillRequestItem(ctx, q, p, *in.RequestItemID, in.ClientID, d.ID); err != nil {
					return err
				}
			}
			s.audit(ctx, q, p, "document.uploaded", "document", d.ID, &in.ClientID, map[string]any{"status": status, "channel": in.Channel, "sha256": f.sum})
			docs = append(docs, d)
		}
		if p.Role == access.Mandant {
			s.notifyAssignees(ctx, q, in.ClientID, "upload", "Neue Belege vom Mandanten", fmt.Sprintf("%d Datei(en) hochgeladen", len(files)), "/belege?client_id="+in.ClientID.String())
		}
		return nil
	})
	if err != nil {
		for _, f := range files {
			_ = s.Files.Delete(f.key)
		}
		return nil, err
	}
	return docs, nil
}

// processingAllowed checks the firm switch and the daily LLM budget.
func (s *Service) processingAllowed(ctx context.Context, firmID uuid.UUID) (bool, string) {
	st, err := s.Store.GetFirmSettings(ctx, firmID)
	if err != nil || !st.AutoProcessingEnabled {
		return false, "Automatische Verarbeitung ist ausgeschaltet."
	}
	spent, err := s.Store.LLMCostToday(ctx, firmID)
	if err != nil {
		return false, "Kosten konnten nicht geprüft werden."
	}
	// cost is tracked in micro-cents (1e-6 cent); the budget in cents.
	if spent >= int64(st.LlmDailyBudgetCents)*1_000_000 {
		return false, "Das tägliche KI-Budget ist ausgeschöpft."
	}
	return true, ""
}

type DocumentFilter struct {
	ClientID *uuid.UUID
	Status   string
	DocType  string
	TaxYear  *int32
	Q        string
}

func (s *Service) ListDocuments(ctx context.Context, p access.Principal, f DocumentFilter, pr PageReq) (Page[sqlc.ListDocumentsRow], error) {
	var out Page[sqlc.ListDocumentsRow]
	if p.Role == access.Mandant {
		f.ClientID = p.ClientID
		if err := p.Require(access.CapPortal); err != nil {
			return out, err
		}
	} else if err := p.Require(access.CapDocumentsRead); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, f.ClientID); err != nil {
		return out, err
	}
	args := sqlc.ListDocumentsParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), Status: strPtr(f.Status), DocType: strPtr(f.DocType), TaxYear: f.TaxYear, Q: strPtr(f.Q), Lim: pr.Limit(), Off: pr.Offset()}
	rows, err := s.Store.ListDocuments(ctx, args)
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountDocuments(ctx, sqlc.CountDocumentsParams{FirmID: args.FirmID, ClientID: args.ClientID, RestrictUser: args.RestrictUser, Status: args.Status, DocType: args.DocType, TaxYear: args.TaxYear, Q: args.Q})
	return Page[sqlc.ListDocumentsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

func (s *Service) DocumentStatusCounts(ctx context.Context, p access.Principal, clientID *uuid.UUID) (map[string]int32, error) {
	if p.Role == access.Mandant {
		clientID = p.ClientID
	} else if err := p.Require(access.CapDocumentsRead); err != nil {
		return nil, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return nil, err
	}
	rows, err := s.Store.DocumentStatusCounts(ctx, sqlc.DocumentStatusCountsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser()})
	out := map[string]int32{}
	for _, r := range rows {
		out[r.Status] = r.N
	}
	return out, err
}

type DocumentDetail struct {
	Document    sqlc.GetDocumentRow            `json:"document"`
	Fields      []sqlc.ExtractedField          `json:"fields"`
	Pages       []sqlc.DocumentPage            `json:"pages"`
	Suggestions []sqlc.BookingSuggestion       `json:"suggestions"`
	Decisions   []sqlc.ListReviewDecisionsRow  `json:"decisions"`
	Duplicates  []sqlc.ListDuplicatesRow       `json:"duplicates"`
	Versions    []sqlc.ListDocumentVersionsRow `json:"versions"`
	Jobs        []sqlc.ExtractionJob           `json:"jobs"`
}

// loadDocument fetches a document and checks the caller may see it.
func (s *Service) loadDocument(ctx context.Context, p access.Principal, id uuid.UUID, caps ...access.Capability) (sqlc.GetDocumentRow, error) {
	d, err := s.Store.GetDocument(ctx, sqlc.GetDocumentParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return d, notFound(err)
	}
	if p.Role == access.Mandant {
		caps = []access.Capability{access.CapPortal}
	}
	if err := s.clientScope(ctx, p, d.ClientID, caps...); err != nil {
		return d, err
	}
	return d, nil
}

func (s *Service) GetDocument(ctx context.Context, p access.Principal, id uuid.UUID) (*DocumentDetail, error) {
	d, err := s.loadDocument(ctx, p, id, access.CapDocumentsRead)
	if err != nil {
		return nil, err
	}
	out := &DocumentDetail{Document: d}
	if out.Fields, err = s.Store.ListExtractedFields(ctx, id); err != nil {
		return nil, err
	}
	if out.Duplicates, err = s.Store.ListDuplicates(ctx, id); err != nil {
		return nil, err
	}
	if out.Versions, err = s.Store.ListDocumentVersions(ctx, id); err != nil {
		return nil, err
	}
	// Booking details are internal; the portal and the Sekretariat only see the document itself.
	if p.Can(access.CapBookingsRead) {
		if out.Pages, err = s.Store.ListDocumentPages(ctx, id); err != nil {
			return nil, err
		}
		if out.Suggestions, err = s.Store.ListSuggestionsForDocument(ctx, id); err != nil {
			return nil, err
		}
		if out.Decisions, err = s.Store.ListReviewDecisions(ctx, id); err != nil {
			return nil, err
		}
		if out.Jobs, err = s.Store.ListJobsForDocument(ctx, id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// OpenDocumentFile returns the stored file after an access check.
func (s *Service) OpenDocumentFile(ctx context.Context, p access.Principal, id uuid.UUID) (io.ReadCloser, string, string, error) {
	d, err := s.loadDocument(ctx, p, id, access.CapDocumentsRead)
	if err != nil {
		return nil, "", "", err
	}
	f, err := s.Files.Open(d.StorageKey)
	if err != nil {
		return nil, "", "", fmt.Errorf("open file: %w", err)
	}
	return f, d.MimeType, d.Title, nil
}

type DocumentMetaInput struct {
	Title   string `json:"title" minLength:"1" maxLength:"120"`
	DocType string `json:"doc_type" enum:"incoming_invoice,outgoing_invoice,receipt,bank_statement,contract,tax_assessment,payroll,other,unknown"`
	TaxYear *int32 `json:"tax_year,omitempty" minimum:"2015" maximum:"2100"`
}

func (s *Service) UpdateDocumentMeta(ctx context.Context, p access.Principal, id uuid.UUID, in DocumentMetaInput) (sqlc.Document, error) {
	d, err := s.loadDocument(ctx, p, id, access.CapDocumentsEdit)
	if err != nil {
		return sqlc.Document{}, err
	}
	if d.LockedAt != nil {
		return sqlc.Document{}, conflict("Der Beleg ist exportiert und festgeschrieben.")
	}
	doc, err := s.Store.SetDocumentMeta(ctx, sqlc.SetDocumentMetaParams{ID: id, FirmID: p.FirmID, Title: strings.TrimSpace(in.Title), DocType: in.DocType, TaxYear: in.TaxYear})
	if err == nil {
		s.audit(ctx, nil, p, "document.meta_updated", "document", id, &d.ClientID, map[string]any{"doc_type": in.DocType})
	}
	return doc, err
}

// Editable extraction fields and how they are validated.
var editableFields = map[string]func(string) error{
	"supplier": func(v string) error { return nonEmpty(v, 120) },
	"supplier_vat_id": func(v string) error {
		if v != "" && !reVatID.MatchString(v) && len(v) > 20 {
			return fmt.Errorf("ungültige USt-IdNr.")
		}
		return nil
	},
	"invoice_no":   func(v string) error { return nonEmpty(v, 60) },
	"invoice_date": func(v string) error { _, err := time.Parse("2006-01-02", v); return err },
	"net_cents":    cents,
	"vat_cents":    cents,
	"gross_cents":  cents,
	"vat_rate":     func(v string) error { return oneOf(v, "0", "7", "19") },
	"iban": func(v string) error {
		if v != "" && !ValidIBAN(v) {
			return fmt.Errorf("ungültige IBAN")
		}
		return nil
	},
	"description": func(v string) error { return nonEmpty(v, 300) },
}

func nonEmpty(v string, max int) error {
	if strings.TrimSpace(v) == "" || len([]rune(v)) > max {
		return fmt.Errorf("Wert fehlt oder ist zu lang")
	}
	return nil
}

func cents(v string) error {
	if _, err := strconv.ParseInt(v, 10, 64); err != nil {
		return fmt.Errorf("Betrag in Cent erwartet")
	}
	return nil
}

func oneOf(v string, opts ...string) error {
	for _, o := range opts {
		if v == o {
			return nil
		}
	}
	return fmt.Errorf("ungültiger Wert")
}

type FieldCorrection struct {
	Field string `json:"field"`
	Value string `json:"value" maxLength:"300"`
}

// CorrectFields stores manual corrections and refreshes the open suggestion.
func (s *Service) CorrectFields(ctx context.Context, p access.Principal, id uuid.UUID, in []FieldCorrection) (*DocumentDetail, error) {
	d, err := s.loadDocument(ctx, p, id, access.CapDocumentsEdit, access.CapReview)
	if err != nil {
		return nil, err
	}
	if d.LockedAt != nil {
		return nil, conflict("Der Beleg ist exportiert und festgeschrieben.")
	}
	for _, c := range in {
		check, ok := editableFields[c.Field]
		if !ok {
			return nil, invalid(c.Field, "Dieses Feld kann nicht bearbeitet werden.")
		}
		if err := check(strings.TrimSpace(c.Value)); err != nil {
			return nil, invalid(c.Field, err.Error())
		}
	}
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		for _, c := range in {
			if err := q.UpsertExtractedField(ctx, sqlc.UpsertExtractedFieldParams{DocumentID: id, Field: c.Field, Value: strings.TrimSpace(c.Value), Confidence: 1, Source: "manual", CorrectedBy: &p.UserID}); err != nil {
				return err
			}
		}
		s.audit(ctx, q, p, "document.fields_corrected", "document", id, &d.ClientID, map[string]any{"fields": len(in)})
		return s.refreshSuggestion(ctx, q, d.ClientID, id)
	})
	if err != nil {
		return nil, err
	}
	return s.GetDocument(ctx, p, id)
}

// Reprocess queues a new extraction job.
func (s *Service) Reprocess(ctx context.Context, p access.Principal, id uuid.UUID) error {
	d, err := s.loadDocument(ctx, p, id, access.CapDocumentsEdit)
	if err != nil {
		return err
	}
	if d.LockedAt != nil || d.Status == "booked" {
		return conflict("Gebuchte oder exportierte Belege werden nicht neu verarbeitet.")
	}
	if ok, why := s.processingAllowed(ctx, p.FirmID); !ok {
		return &LimitError{Message: why}
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		if _, err := q.EnqueueJob(ctx, sqlc.EnqueueJobParams{DocumentID: id, Kind: "extract"}); err != nil {
			return err
		}
		if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: id, Status: "processing"}); err != nil {
			return err
		}
		s.audit(ctx, q, p, "document.reprocess", "document", id, &d.ClientID, nil)
		return nil
	})
}

// RejectDocument marks a document as not bookable (e.g. private receipt). It stays archived (GoBD).
func (s *Service) RejectDocument(ctx context.Context, p access.Principal, id uuid.UUID, reason string) error {
	d, err := s.loadDocument(ctx, p, id, access.CapReview)
	if err != nil {
		return err
	}
	if d.LockedAt != nil || d.Status == "booked" || d.Status == "exported" {
		return conflict("Gebuchte Belege können nicht abgelehnt werden.")
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: id, Status: "rejected"}); err != nil {
			return err
		}
		if err := q.SupersedeOpenSuggestions(ctx, id); err != nil {
			return err
		}
		s.audit(ctx, q, p, "document.rejected", "document", id, &d.ClientID, map[string]any{"reason": reason})
		return nil
	})
}

// ResolveDuplicate marks the duplicate warning as checked; keep=true continues processing.
func (s *Service) ResolveDuplicate(ctx context.Context, p access.Principal, id uuid.UUID, keep bool) error {
	d, err := s.loadDocument(ctx, p, id, access.CapDocumentsEdit)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		if _, err := q.ResolveDuplicate(ctx, id); err != nil {
			return err
		}
		if keep && d.Status == "duplicate" {
			if _, err := q.EnqueueJob(ctx, sqlc.EnqueueJobParams{DocumentID: id, Kind: "extract"}); err != nil {
				return err
			}
			if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: id, Status: "processing"}); err != nil {
				return err
			}
		} else if !keep {
			if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: id, Status: "duplicate"}); err != nil {
				return err
			}
			if err := q.SupersedeOpenSuggestions(ctx, id); err != nil {
				return err
			}
		}
		s.audit(ctx, q, p, "document.duplicate_resolved", "document", id, &d.ClientID, map[string]any{"keep": keep})
		return nil
	})
}

func (s *Service) ListUploadBatches(ctx context.Context, p access.Principal, clientID uuid.UUID) ([]sqlc.ListUploadBatchesRow, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapDocumentsRead); err != nil {
		return nil, err
	}
	return s.Store.ListUploadBatches(ctx, clientID)
}
