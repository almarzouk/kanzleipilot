package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"

	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

// The AI worker claims jobs from extraction_jobs and posts results here.
// Go stays the source of truth: it validates the payload, applies the client's
// learned rules before any model suggestion and writes everything in one transaction.

type JobPage struct {
	PageNo     int32    `json:"page_no"`
	Text       string   `json:"text"`
	Confidence *float32 `json:"confidence"`
}

type JobField struct {
	Field      string  `json:"field"`
	Value      string  `json:"value"`
	Confidence float32 `json:"confidence"`
	Source     string  `json:"source"`
}

type ModelSuggestion struct {
	Account     string  `json:"account"`
	TaxKey      string  `json:"tax_key"`
	Confidence  float32 `json:"confidence"`
	Reasoning   string  `json:"reasoning"`
	BookingText string  `json:"booking_text"`
}

type JobAssessment struct {
	TaxType  string           `json:"tax_type"`
	TaxYear  int32            `json:"tax_year"`
	IssuedOn string           `json:"issued_on"`
	Figures  map[string]int64 `json:"figures"`
}

type JobChunk struct {
	Content   string    `json:"content"`
	Embedding []float32 `json:"embedding"`
}

type JobUsage struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	Operation      string `json:"operation"`
	InputTokens    int32  `json:"input_tokens"`
	OutputTokens   int32  `json:"output_tokens"`
	CostMicrocents int64  `json:"cost_microcents"`
	LatencyMS      int32  `json:"latency_ms"`
}

type JobResult struct {
	DocType           string           `json:"doc_type"`
	DocTypeConfidence float32          `json:"doc_type_confidence"`
	Pages             []JobPage        `json:"pages"`
	Fields            []JobField       `json:"fields"`
	Suggestion        *ModelSuggestion `json:"suggestion"`
	Assessment        *JobAssessment   `json:"assessment"`
	Chunks            []JobChunk       `json:"chunks"`
	Embedder          string           `json:"embedder"`
	Provider          string           `json:"provider"`
	Model             string           `json:"model"`
	Usage             []JobUsage       `json:"usage"`
	Error             string           `json:"error"`
}

var validDocTypes = map[string]bool{"incoming_invoice": true, "outgoing_invoice": true, "receipt": true, "bank_statement": true,
	"contract": true, "tax_assessment": true, "payroll": true, "other": true, "unknown": true}

var validFieldSources = map[string]bool{"xml": true, "pdf_text": true, "ocr": true, "llm": true}

func bookable(docType string) bool {
	return docType == "incoming_invoice" || docType == "outgoing_invoice" || docType == "receipt"
}

// Balance accounts per chart: payables for expenses, receivables for revenue.
var contraAccounts = map[string]struct{ Payable, Receivable string }{
	"SKR03": {"1600", "1400"},
	"SKR04": {"3300", "1200"},
}

// IngestJobResult stores the worker's result for a job.
func (s *Service) IngestJobResult(ctx context.Context, jobID uuid.UUID, r JobResult) error {
	job, err := s.Store.GetJob(ctx, jobID)
	if err != nil {
		return notFound(err)
	}
	if job.Status != "running" {
		return conflict("Job ist nicht in Bearbeitung (Status %s).", job.Status)
	}
	doc, err := s.Store.GetDocumentByID(ctx, job.DocumentID)
	if err != nil {
		return notFound(err)
	}
	if r.Error != "" {
		return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
			if err := q.FinishJob(ctx, sqlc.FinishJobParams{ID: jobID, Status: "failed", Error: truncate(r.Error, 500)}); err != nil {
				return err
			}
			return q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: doc.ID, Status: "failed"})
		})
	}
	if !validDocTypes[r.DocType] {
		r.DocType = "unknown"
	}
	if r.Embedder == "" {
		r.Embedder = domain.EmbedderHashingV1
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		for _, u := range r.Usage {
			if err := q.InsertLLMUsage(ctx, sqlc.InsertLLMUsageParams{FirmID: doc.FirmID, Provider: truncate(u.Provider, 40), Model: truncate(u.Model, 80),
				Operation: truncate(u.Operation, 40), InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, CostMicrocents: u.CostMicrocents, LatencyMs: u.LatencyMS}); err != nil {
				return err
			}
		}
		for _, pg := range r.Pages {
			if err := q.UpsertDocumentPage(ctx, sqlc.UpsertDocumentPageParams{DocumentID: doc.ID, PageNo: pg.PageNo, TextContent: truncate(pg.Text, 100_000), OcrConfidence: pg.Confidence}); err != nil {
				return err
			}
		}
		existing, err := q.ListExtractedFields(ctx, doc.ID)
		if err != nil {
			return err
		}
		manual := map[string]bool{}
		for _, f := range existing {
			if f.Source == "manual" {
				manual[f.Field] = true
			}
		}
		for _, f := range r.Fields {
			if _, ok := editableFields[f.Field]; !ok && f.Field != "currency" && f.Field != "buyer" && f.Field != "due_date" {
				continue
			}
			if manual[f.Field] || !validFieldSources[f.Source] {
				continue
			}
			if err := q.UpsertExtractedField(ctx, sqlc.UpsertExtractedFieldParams{DocumentID: doc.ID, Field: f.Field, Value: truncate(strings.TrimSpace(f.Value), 300),
				Confidence: clamp01(f.Confidence), Source: f.Source}); err != nil {
				return err
			}
		}
		title := doc.Title
		var taxYear = doc.TaxYear
		fields := fieldMap(r.Fields)
		if d, err := time.Parse("2006-01-02", fields["invoice_date"]); err == nil && taxYear == nil {
			y := int32(d.Year()) //nolint:gosec // calendar year
			taxYear = &y
		}
		if _, err := q.SetDocumentMeta(ctx, sqlc.SetDocumentMetaParams{ID: doc.ID, FirmID: doc.FirmID, Title: title, DocType: r.DocType, TaxYear: taxYear}); err != nil {
			return err
		}
		if _, err := q.InsertAIAudit(ctx, sqlc.InsertAIAuditParams{FirmID: doc.FirmID, ClientID: &doc.ClientID, Kind: "extraction", SubjectType: "document", SubjectID: doc.ID,
			Provider: nz(r.Provider, "local"), Model: nz(r.Model, "extractor"), Summary: fmt.Sprintf("Dokumenttyp %s, %d Felder erkannt", r.DocType, len(r.Fields)),
			Confidence: &r.DocTypeConfidence, Outcome: "informational"}); err != nil {
			return err
		}
		// Duplicate detection by invoice number and supplier.
		if no, sup := fields["invoice_no"], fields["supplier"]; no != "" && sup != "" {
			if other, err := q.FindDuplicateByInvoiceNo(ctx, sqlc.FindDuplicateByInvoiceNoParams{ClientID: doc.ClientID, InvoiceNo: no, DocumentID: doc.ID, Supplier: sup}); err == nil {
				if err := q.InsertDuplicateLink(ctx, sqlc.InsertDuplicateLinkParams{DocumentID: doc.ID, DuplicateOf: other, Reason: "same_invoice_no"}); err != nil {
					return err
				}
			}
		}
		status := "filed"
		if bookable(r.DocType) {
			if err := s.createSuggestion(ctx, q, doc.ClientID, doc.ID, r.DocType, r.Suggestion, r.Provider, r.Model); err != nil {
				return err
			}
			status = "needs_review"
		}
		if r.Assessment != nil && r.DocType == "tax_assessment" {
			if err := s.createAssessmentFromJob(ctx, q, doc, *r.Assessment); err != nil {
				return err
			}
		}
		if err := s.indexChunks(ctx, q, doc, r.Chunks, r.Embedder); err != nil {
			return err
		}
		if err := q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: doc.ID, Status: status}); err != nil {
			return err
		}
		return q.FinishJob(ctx, sqlc.FinishJobParams{ID: jobID, Status: "done"})
	})
}

func (s *Service) indexChunks(ctx context.Context, q *sqlc.Queries, doc sqlc.Document, chunks []JobChunk, embedder string) error {
	if len(chunks) == 0 {
		return nil
	}
	if err := q.DeleteKnowledgeForDocument(ctx, &doc.ID); err != nil {
		return err
	}
	src, err := q.CreateKnowledgeSource(ctx, sqlc.CreateKnowledgeSourceParams{FirmID: doc.FirmID, ClientID: &doc.ClientID, DocumentID: &doc.ID, Kind: "document", Title: doc.Title})
	if err != nil {
		return err
	}
	for i, c := range chunks {
		if len(c.Embedding) != domain.EmbeddingDims {
			return invalid("chunks", fmt.Sprintf("Embedding mit %d statt %d Dimensionen", len(c.Embedding), domain.EmbeddingDims))
		}
		if err := q.InsertKnowledgeChunk(ctx, sqlc.InsertKnowledgeChunkParams{SourceID: src.ID, FirmID: doc.FirmID, ClientID: &doc.ClientID, ChunkNo: int32(i),
			Content: truncate(c.Content, 4000), Embedding: pgvector.NewVector(c.Embedding), Embedder: embedder}); err != nil {
			return err
		}
	}
	return nil
}

func fieldMap(fs []JobField) map[string]string {
	m := map[string]string{}
	for _, f := range fs {
		m[f.Field] = strings.TrimSpace(f.Value)
	}
	return m
}

func storedFieldMap(fs []sqlc.ExtractedField) map[string]string {
	m := map[string]string{}
	for _, f := range fs {
		m[f.Field] = f.Value
	}
	return m
}

// createSuggestion builds a booking suggestion: a learned client rule wins over the model.
func (s *Service) createSuggestion(ctx context.Context, q *sqlc.Queries, clientID, docID uuid.UUID, docType string, model *ModelSuggestion, provider, modelName string) error {
	client, err := q.GetClientFirm(ctx, clientID)
	if err != nil {
		return err
	}
	c, err := q.GetClient(ctx, sqlc.GetClientParams{ID: clientID, FirmID: client})
	if err != nil {
		return err
	}
	stored, err := q.ListExtractedFields(ctx, docID)
	if err != nil {
		return err
	}
	f := storedFieldMap(stored)
	amount, _ := strconv.ParseInt(f["gross_cents"], 10, 64)
	if amount <= 0 {
		return nil // nothing to book without an amount; the document stays for manual review
	}
	date, err := time.Parse("2006-01-02", f["invoice_date"])
	if err != nil {
		date = dateOnly(s.Now())
	}
	contra := contraAccounts[c.Chart]
	params := sqlc.CreateSuggestionParams{DocumentID: docID, ClientID: clientID, AmountCents: amount, BookingDate: date,
		BookingText: bookingText(f), ContraAccount: contra.Payable, Source: "heuristic", Confidence: 0.2, TaxKey: "9",
		AccountNumber: map[string]string{"SKR03": "4980", "SKR04": "6850"}[c.Chart], Reasoning: "Kein Treffer: sonstiger Betriebsbedarf als Platzhalter."}
	if docType == "outgoing_invoice" {
		params.ContraAccount = contra.Receivable
		params.AccountNumber = map[string]string{"SKR03": "8400", "SKR04": "4400"}[c.Chart]
		params.TaxKey = "0"
		params.Confidence = 0.75
		params.Reasoning = "Ausgangsrechnung: Erlöse 19 % (Automatikkonto)."
	}
	if model != nil && model.Account != "" {
		if _, err := q.GetAccount(ctx, sqlc.GetAccountParams{Chart: c.Chart, Number: model.Account}); err == nil {
			if _, err := q.GetTaxKey(ctx, model.TaxKey); err == nil {
				params.AccountNumber, params.TaxKey = model.Account, model.TaxKey
				params.Confidence, params.Source = clamp01(model.Confidence), "model"
				params.Reasoning = truncate(model.Reasoning, 500)
				if model.BookingText != "" {
					params.BookingText = truncate(model.BookingText, 60)
				}
			}
		}
	}
	rule, err := q.FindActiveRule(ctx, sqlc.FindActiveRuleParams{ClientID: clientID, Supplier: f["supplier"], VatID: f["supplier_vat_id"], Text: f["supplier"] + " " + f["description"]})
	if err == nil {
		params.AccountNumber, params.TaxKey, params.Confidence, params.Source = rule.AccountNumber, rule.TaxKey, 0.97, "rule"
		params.RuleID = &rule.ID
		params.Reasoning = fmt.Sprintf("Gelernte Regel für diesen Mandanten (%s = %q).", ruleFieldLabel(rule.MatchField), rule.MatchValue)
		if err := q.BumpRuleHit(ctx, rule.ID); err != nil {
			return err
		}
	}
	if err := q.SupersedeOpenSuggestions(ctx, docID); err != nil {
		return err
	}
	sg, err := q.CreateSuggestion(ctx, params)
	if err != nil {
		return err
	}
	conf := sg.Confidence
	_, err = q.InsertAIAudit(ctx, sqlc.InsertAIAuditParams{FirmID: c.FirmID, ClientID: &clientID, Kind: "booking_suggestion", SubjectType: "booking_suggestion", SubjectID: sg.ID,
		Provider: nz(provider, "local"), Model: nz(modelName, sg.Source), Summary: fmt.Sprintf("Konto %s, BU %s, %s (%s)", sg.AccountNumber, sg.TaxKey, domain.FormatEUR(sg.AmountCents), sg.Source),
		Confidence: &conf, Outcome: "pending"})
	return err
}

// refreshSuggestion rebuilds the open suggestion after manual field corrections,
// keeping the previous model choice as the fallback.
func (s *Service) refreshSuggestion(ctx context.Context, q *sqlc.Queries, clientID, docID uuid.UUID) error {
	doc, err := q.GetDocumentByID(ctx, docID)
	if err != nil {
		return err
	}
	if !bookable(doc.DocType) {
		return nil
	}
	var model *ModelSuggestion
	if prev, err := q.GetOpenSuggestionForDocument(ctx, docID); err == nil && prev.Source == "model" {
		model = &ModelSuggestion{Account: prev.AccountNumber, TaxKey: prev.TaxKey, Confidence: prev.Confidence, Reasoning: prev.Reasoning}
	}
	if err := s.createSuggestion(ctx, q, clientID, docID, doc.DocType, model, "", ""); err != nil {
		return err
	}
	if doc.Status == "filed" || doc.Status == "uploaded" || doc.Status == "failed" {
		return q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: docID, Status: "needs_review"})
	}
	return nil
}

func ruleFieldLabel(f string) string {
	switch f {
	case "supplier":
		return "Lieferant"
	case "supplier_vat_id":
		return "USt-IdNr."
	}
	return "Stichwort"
}

func bookingText(f map[string]string) string {
	t := strings.TrimSpace(f["supplier"])
	if no := f["invoice_no"]; no != "" {
		t += " " + no
	}
	if t == "" {
		t = "Beleg"
	}
	return truncate(t, 60)
}

// FailJob is called by the worker when processing failed permanently.
func (s *Service) FailJob(ctx context.Context, jobID uuid.UUID, msg string) error {
	job, err := s.Store.GetJob(ctx, jobID)
	if err != nil {
		return notFound(err)
	}
	return s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		if err := q.FinishJob(ctx, sqlc.FinishJobParams{ID: jobID, Status: "failed", Error: truncate(msg, 500)}); err != nil {
			return err
		}
		return q.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: job.DocumentID, Status: "failed"})
	})
}

// JobDocument is what the worker may read about a claimed job.
type JobDocument struct {
	JobID      uuid.UUID `json:"job_id"`
	Kind       string    `json:"kind"`
	DocumentID uuid.UUID `json:"document_id"`
	MimeType   string    `json:"mime_type"`
	Title      string    `json:"title"`
	Chart      string    `json:"chart"`
	Industry   string    `json:"industry"`
	ClientName string    `json:"client_name"`
	AllowLLM   bool      `json:"allow_llm"`
}

// JobInfo returns document metadata for a running job, including whether the
// daily LLM budget still allows model calls.
func (s *Service) JobInfo(ctx context.Context, jobID uuid.UUID) (*JobDocument, error) {
	job, err := s.Store.GetJob(ctx, jobID)
	if err != nil {
		return nil, notFound(err)
	}
	if job.Status != "running" {
		return nil, conflict("Job ist nicht in Bearbeitung.")
	}
	doc, err := s.Store.GetDocumentByID(ctx, job.DocumentID)
	if err != nil {
		return nil, notFound(err)
	}
	c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: doc.ClientID, FirmID: doc.FirmID})
	if err != nil {
		return nil, err
	}
	allow, _ := s.processingAllowed(ctx, doc.FirmID)
	return &JobDocument{JobID: job.ID, Kind: job.Kind, DocumentID: doc.ID, MimeType: doc.MimeType, Title: doc.Title, Chart: c.Chart, Industry: c.Industry, ClientName: c.Name, AllowLLM: allow}, nil
}

// OpenJobFile streams the document of a running job to the worker.
func (s *Service) OpenJobFile(ctx context.Context, jobID uuid.UUID) (*JobDocument, func() ([]byte, error), error) {
	info, err := s.JobInfo(ctx, jobID)
	if err != nil {
		return nil, nil, err
	}
	doc, err := s.Store.GetDocumentByID(ctx, info.DocumentID)
	if err != nil {
		return nil, nil, err
	}
	read := func() ([]byte, error) {
		f, err := s.Files.Open(doc.StorageKey)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return io.ReadAll(io.LimitReader(f, s.Cfg.MaxUploadBytes+1))
	}
	return info, read, nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func clamp01(f float32) float32 {
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

func nz(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

var _ = json.Marshal

// ClaimJob hands the next queued job to a worker and marks its document as
// processing. It returns nil when the queue is empty.
func (s *Service) ClaimJob(ctx context.Context, worker string) (*JobDocument, error) {
	job, err := s.Store.ClaimJob(ctx, truncate(worker, 60))
	if err != nil {
		if errors.Is(notFound(err), ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := s.Store.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: job.DocumentID, Status: "processing"}); err != nil {
		return nil, err
	}
	return s.JobInfo(ctx, job.ID)
}
