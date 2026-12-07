package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/aiclient"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

var taxTypeLabels = map[string]string{"est": "Einkommensteuer", "kst": "Körperschaftsteuer", "gewst": "Gewerbesteuer", "ust": "Umsatzsteuer"}

// ───── Steuerbescheide ─────

func (s *Service) ListAssessments(ctx context.Context, p access.Principal, clientID *uuid.UUID, status string, pr PageReq) (Page[sqlc.ListAssessmentsRow], error) {
	var out Page[sqlc.ListAssessmentsRow]
	if err := p.Require(access.CapAssessments); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return out, err
	}
	rows, err := s.Store.ListAssessments(ctx, sqlc.ListAssessmentsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Status: strPtr(status), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountAssessments(ctx, sqlc.CountAssessmentsParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Status: strPtr(status)})
	return Page[sqlc.ListAssessmentsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type AssessmentDetail struct {
	Assessment sqlc.GetAssessmentRow `json:"assessment"`
	Diffs      []sqlc.AssessmentDiff `json:"diffs"`
	Declared   map[string]int64      `json:"declared"`
	Fields     []AssessmentFieldDTO  `json:"fields"`
}

type AssessmentFieldDTO struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

func (s *Service) GetAssessment(ctx context.Context, p access.Principal, id uuid.UUID) (*AssessmentDetail, error) {
	a, err := s.Store.GetAssessment(ctx, sqlc.GetAssessmentParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	if err := s.clientScope(ctx, p, a.ClientID, access.CapAssessments); err != nil {
		return nil, err
	}
	diffs, err := s.Store.ListAssessmentDiffs(ctx, id)
	if err != nil {
		return nil, err
	}
	declared := map[string]int64{}
	if ty, err := s.Store.GetTaxYear(ctx, sqlc.GetTaxYearParams{ClientID: a.ClientID, Year: a.TaxYear}); err == nil {
		_ = json.Unmarshal(ty.Declared, &declared)
	}
	var fields []AssessmentFieldDTO
	for _, f := range domain.AssessmentFields[a.TaxType] {
		fields = append(fields, AssessmentFieldDTO{Key: f.Key, Label: f.Label})
	}
	return &AssessmentDetail{Assessment: a, Diffs: diffs, Declared: declared, Fields: fields}, nil
}

type AssessmentInput struct {
	ClientID   uuid.UUID        `json:"client_id"`
	DocumentID *uuid.UUID       `json:"document_id,omitempty"`
	TaxYear    int32            `json:"tax_year" minimum:"2015" maximum:"2100"`
	TaxType    string           `json:"tax_type" enum:"est,kst,gewst,ust"`
	IssuedOn   Date             `json:"issued_on" doc:"Datum des Bescheids (Aufgabe zur Post)"`
	Figures    map[string]int64 `json:"figures" doc:"Festgesetzte Werte in Cent"`
}

// CreateAssessment records a notice, computes the objection deadline and compares
// the assessed figures with the declared ones.
func (s *Service) CreateAssessment(ctx context.Context, p access.Principal, in AssessmentInput) (*AssessmentDetail, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapAssessments); err != nil {
		return nil, err
	}
	if in.DocumentID != nil {
		d, err := s.Store.GetDocument(ctx, sqlc.GetDocumentParams{ID: *in.DocumentID, FirmID: p.FirmID})
		if err != nil || d.ClientID != in.ClientID {
			return nil, invalid("document_id", "Der Beleg gehört nicht zu diesem Mandanten.")
		}
	}
	if err := checkFigures(in.TaxType, in.Figures); err != nil {
		return nil, err
	}
	var id uuid.UUID
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		a, err := s.insertAssessment(ctx, q, p.FirmID, in)
		if err != nil {
			return err
		}
		id = a.ID
		s.audit(ctx, q, p, "assessment.created", "assessment", a.ID, &in.ClientID, map[string]any{"type": in.TaxType, "year": in.TaxYear})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetAssessment(ctx, p, id)
}

func checkFigures(taxType string, figures map[string]int64) error {
	allowed := map[string]bool{}
	for _, f := range domain.AssessmentFields[taxType] {
		allowed[f.Key] = true
	}
	for k := range figures {
		if !allowed[k] {
			return invalid("figures."+k, "Unbekannte Kennzahl für diese Steuerart.")
		}
	}
	return nil
}

func (s *Service) insertAssessment(ctx context.Context, q *sqlc.Queries, firmID uuid.UUID, in AssessmentInput) (sqlc.Assessment, error) {
	issued := dateOnly(in.IssuedOn.Time)
	notified := domain.NotificationDate(issued)
	due := domain.ObjectionDeadline(notified)
	if in.Figures == nil {
		in.Figures = map[string]int64{}
	}
	fig, _ := json.Marshal(in.Figures)
	a, err := q.CreateAssessment(ctx, sqlc.CreateAssessmentParams{FirmID: firmID, ClientID: in.ClientID, DocumentID: in.DocumentID, TaxYear: in.TaxYear,
		TaxType: in.TaxType, IssuedOn: issued, NotifiedOn: notified, ObjectionDue: due, Assessed: fig, Status: "to_check"})
	if err != nil {
		return a, err
	}
	if err := s.compareAssessment(ctx, q, a); err != nil {
		return a, err
	}
	// The objection deadline becomes a tracked deadline for the client.
	tpls, err := q.ListDeadlineTemplates(ctx, firmID)
	if err != nil {
		return a, err
	}
	var tplID *uuid.UUID
	for _, t := range tpls {
		if t.Rule == "objection" {
			id := t.ID
			tplID = &id
		}
	}
	c, err := q.GetClient(ctx, sqlc.GetClientParams{ID: in.ClientID, FirmID: firmID})
	if err != nil {
		return a, err
	}
	_, err = q.CreateDeadline(ctx, sqlc.CreateDeadlineParams{FirmID: firmID, ClientID: in.ClientID, TemplateID: tplID,
		Title: fmt.Sprintf("Einspruchsfrist %s %d", taxTypeLabels[in.TaxType], in.TaxYear), PeriodLabel: "Bescheid " + issued.Format("02.01.2006"), DueOn: due, AssigneeID: c.ResponsibleID})
	return a, err
}

func (s *Service) compareAssessment(ctx context.Context, q *sqlc.Queries, a sqlc.Assessment) error {
	declared := map[string]int64{}
	if ty, err := q.GetTaxYear(ctx, sqlc.GetTaxYearParams{ClientID: a.ClientID, Year: a.TaxYear}); err == nil {
		_ = json.Unmarshal(ty.Declared, &declared)
	}
	assessed := map[string]int64{}
	_ = json.Unmarshal(a.Assessed, &assessed)
	if err := q.DeleteAssessmentDiffs(ctx, a.ID); err != nil {
		return err
	}
	diffs := domain.CompareAssessment(a.TaxType, declared, assessed)
	for _, d := range diffs {
		if err := q.InsertAssessmentDiff(ctx, sqlc.InsertAssessmentDiffParams{AssessmentID: a.ID, Field: d.Field, Label: d.Label, DeclaredCents: d.Declared, AssessedCents: d.Assessed, DiffCents: d.Diff, Severity: d.Severity}); err != nil {
			return err
		}
	}
	conf := float32(1)
	summary := "Bescheid entspricht der Erklärung."
	if len(diffs) > 0 {
		summary = fmt.Sprintf("%d Abweichung(en), größte: %s %s", len(diffs), diffs[0].Label, domain.FormatEUR(diffs[0].Diff))
	}
	_, err := q.InsertAIAudit(ctx, sqlc.InsertAIAuditParams{FirmID: a.FirmID, ClientID: &a.ClientID, Kind: "assessment_check", SubjectType: "assessment", SubjectID: a.ID,
		Provider: "local", Model: "bescheidpruefung-v1", Summary: summary, Confidence: &conf, Outcome: "informational"})
	return err
}

// createAssessmentFromJob turns figures read from an uploaded notice into an assessment.
func (s *Service) createAssessmentFromJob(ctx context.Context, q *sqlc.Queries, doc sqlc.Document, ja JobAssessment) error {
	if _, ok := taxTypeLabels[ja.TaxType]; !ok {
		return nil
	}
	issued, err := time.Parse("2006-01-02", ja.IssuedOn)
	if err != nil || ja.TaxYear < 2015 {
		return nil
	}
	if checkFigures(ja.TaxType, ja.Figures) != nil {
		return nil
	}
	docID := doc.ID
	_, err = s.insertAssessment(ctx, q, doc.FirmID, AssessmentInput{ClientID: doc.ClientID, DocumentID: &docID, TaxYear: ja.TaxYear, TaxType: ja.TaxType, IssuedOn: Date{issued}, Figures: ja.Figures})
	return err
}

// RecheckAssessment re-runs the comparison, e.g. after the declared values were updated.
func (s *Service) RecheckAssessment(ctx context.Context, p access.Principal, id uuid.UUID) (*AssessmentDetail, error) {
	a, err := s.Store.GetAssessment(ctx, sqlc.GetAssessmentParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	if err := s.clientScope(ctx, p, a.ClientID, access.CapAssessments); err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		return s.compareAssessment(ctx, q, sqlc.Assessment{ID: a.ID, FirmID: a.FirmID, ClientID: a.ClientID, TaxYear: a.TaxYear, TaxType: a.TaxType, Assessed: a.Assessed})
	})
	if err != nil {
		return nil, err
	}
	return s.GetAssessment(ctx, p, id)
}

func (s *Service) SetAssessmentStatus(ctx context.Context, p access.Principal, id uuid.UUID, status string) (sqlc.Assessment, error) {
	a, err := s.Store.GetAssessment(ctx, sqlc.GetAssessmentParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return sqlc.Assessment{}, notFound(err)
	}
	if err := s.clientScope(ctx, p, a.ClientID, access.CapAssessments); err != nil {
		return sqlc.Assessment{}, err
	}
	if status == "objection_sent" && !p.Can(access.CapObjectionsApprove) {
		return sqlc.Assessment{}, ErrForbidden
	}
	res, err := s.Store.SetAssessmentStatus(ctx, sqlc.SetAssessmentStatusParams{ID: id, FirmID: p.FirmID, Status: status, CheckedBy: &p.UserID})
	if err == nil {
		s.audit(ctx, nil, p, "assessment.status", "assessment", id, &a.ClientID, map[string]any{"status": status})
	}
	return res, err
}

// DraftObjection creates an objection letter draft listing the differences. It is
// clearly marked as a draft and needs approval by a Berufsträger.
func (s *Service) DraftObjection(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.LetterDraft, error) {
	det, err := s.GetAssessment(ctx, p, id)
	if err != nil {
		return sqlc.LetterDraft{}, err
	}
	a := det.Assessment
	var lines []string
	for _, d := range det.Diffs {
		if d.Severity == "info" {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s: erklärt %s, festgesetzt %s (Abweichung %s)", d.Label, domain.FormatEUR(d.DeclaredCents), domain.FormatEUR(d.AssessedCents), domain.FormatEUR(d.DiffCents)))
	}
	if len(lines) == 0 {
		return sqlc.LetterDraft{}, conflict("Es gibt keine wesentlichen Abweichungen für einen Einspruch.")
	}
	facts := map[string]string{
		"steuerart":    taxTypeLabels[a.TaxType],
		"jahr":         fmt.Sprint(a.TaxYear),
		"bescheid_vom": a.IssuedOn.Format("02.01.2006"),
		"frist":        a.ObjectionDue.Format("02.01.2006"),
		"abweichungen": strings.Join(lines, "\n"),
	}
	d, err := s.draftFromTemplate(ctx, p, a.ClientID, "objection", "objection", facts, &a.ID, nil)
	if err != nil {
		return d, err
	}
	_, _ = s.Store.SetAssessmentStatus(ctx, sqlc.SetAssessmentStatusParams{ID: a.ID, FirmID: p.FirmID, Status: "objection_drafted", CheckedBy: &p.UserID})
	return d, nil
}

// ───── Schreiben ─────

func renderPlaceholders(text string, facts map[string]string) string {
	keys := make([]string, 0, len(facts))
	for k := range facts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		text = strings.ReplaceAll(text, "{{"+k+"}}", facts[k])
	}
	return text
}

// draftFromTemplate renders a template and lets the AI service polish it when the
// budget allows. The result is always a draft that a person must approve.
func (s *Service) draftFromTemplate(ctx context.Context, p access.Principal, clientID uuid.UUID, tplKey, kind string, facts map[string]string, assessmentID, requestID *uuid.UUID) (sqlc.LetterDraft, error) {
	c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: clientID, FirmID: p.FirmID})
	if err != nil {
		return sqlc.LetterDraft{}, notFound(err)
	}
	firm, err := s.Store.GetFirm(ctx, p.FirmID)
	if err != nil {
		return sqlc.LetterDraft{}, err
	}
	u, err := s.Store.GetUser(ctx, p.UserID)
	if err != nil {
		return sqlc.LetterDraft{}, err
	}
	tpl, err := s.Store.GetLetterTemplate(ctx, sqlc.GetLetterTemplateParams{FirmID: p.FirmID, Key: &tplKey})
	if err != nil {
		return sqlc.LetterDraft{}, invalid("template", "Vorlage nicht gefunden.")
	}
	if facts == nil {
		facts = map[string]string{}
	}
	facts["mandant"] = c.Name
	facts["kanzlei"] = firm.Name
	facts["bearbeiter"] = strings.TrimSpace(u.Title + " " + u.FirstName + " " + u.LastName)
	facts["datum"] = s.today().Format("02.01.2006")
	facts["steuernummer"] = c.TaxNumber
	subject := renderPlaceholders(tpl.Subject, facts)
	body := renderPlaceholders(tpl.Body, facts)
	aiGenerated := false
	if ok, _ := s.processingAllowed(ctx, p.FirmID); ok && s.AI != nil {
		res, err := s.AI.Draft(ctx, aiclient.DraftRequest{Kind: kind, Subject: subject, Body: body, Facts: facts, AllowLLM: true})
		if err == nil && strings.TrimSpace(res.Body) != "" {
			if res.Usage != nil {
				_ = s.Store.InsertLLMUsage(ctx, sqlc.InsertLLMUsageParams{FirmID: p.FirmID, Provider: res.Usage.Provider, Model: res.Usage.Model, Operation: "letter_draft",
					InputTokens: res.Usage.InputTokens, OutputTokens: res.Usage.OutputTokens, CostMicrocents: res.Usage.CostMicrocents, LatencyMs: res.Usage.LatencyMS})
				aiGenerated = res.Usage.Provider != "local"
			}
			subject, body = truncate(res.Subject, 200), res.Body
		} else if err != nil {
			s.Log.WarnContext(ctx, "ai draft unavailable, using template", "err", err)
		}
	}
	tid := tpl.ID
	var d sqlc.LetterDraft
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		d, err = q.CreateLetterDraft(ctx, sqlc.CreateLetterDraftParams{FirmID: p.FirmID, ClientID: clientID, TemplateID: &tid, AssessmentID: assessmentID, RequestID: requestID,
			Kind: kind, Subject: subject, Body: body, AiGenerated: aiGenerated, CreatedBy: &p.UserID})
		if err != nil {
			return err
		}
		if _, err := q.InsertAIAudit(ctx, sqlc.InsertAIAuditParams{FirmID: p.FirmID, ClientID: &clientID, Kind: "letter_draft", SubjectType: "letter_draft", SubjectID: d.ID,
			Provider: map[bool]string{true: "llm", false: "local"}[aiGenerated], Model: "vorlage:" + tplKey, Summary: "Entwurf: " + subject, Outcome: "pending"}); err != nil {
			return err
		}
		s.audit(ctx, q, p, "letter.drafted", "letter_draft", d.ID, &clientID, map[string]any{"kind": kind, "ai": aiGenerated})
		return nil
	})
	return d, err
}

func (s *Service) ListLetterTemplates(ctx context.Context, p access.Principal) ([]sqlc.LetterTemplate, error) {
	if err := p.Require(access.CapLettersDraft); err != nil {
		return nil, err
	}
	return s.Store.ListLetterTemplates(ctx, p.FirmID)
}

type LetterTemplateInput struct {
	Name    string `json:"name" minLength:"2" maxLength:"120"`
	Subject string `json:"subject" minLength:"2" maxLength:"200"`
	Body    string `json:"body" minLength:"10" maxLength:"10000"`
}

func (s *Service) UpdateLetterTemplate(ctx context.Context, p access.Principal, id uuid.UUID, in LetterTemplateInput) (sqlc.LetterTemplate, error) {
	if err := p.Require(access.CapFirmSettings); err != nil {
		return sqlc.LetterTemplate{}, err
	}
	t, err := s.Store.UpdateLetterTemplate(ctx, sqlc.UpdateLetterTemplateParams{ID: id, FirmID: p.FirmID, Name: in.Name, Subject: in.Subject, Body: in.Body})
	if err != nil {
		return t, notFound(err)
	}
	s.audit(ctx, nil, p, "letter_template.updated", "letter_template", id, nil, nil)
	return t, nil
}

type LetterFilter struct {
	ClientID *uuid.UUID
	Status   string
	Kind     string
}

func (s *Service) ListLetterDrafts(ctx context.Context, p access.Principal, f LetterFilter, pr PageReq) (Page[sqlc.ListLetterDraftsRow], error) {
	var out Page[sqlc.ListLetterDraftsRow]
	if err := p.Require(access.CapLettersDraft); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, f.ClientID); err != nil {
		return out, err
	}
	rows, err := s.Store.ListLetterDrafts(ctx, sqlc.ListLetterDraftsParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), Status: strPtr(f.Status), Kind: strPtr(f.Kind), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountLetterDrafts(ctx, sqlc.CountLetterDraftsParams{FirmID: p.FirmID, ClientID: f.ClientID, RestrictUser: p.RestrictUser(), Status: strPtr(f.Status), Kind: strPtr(f.Kind)})
	return Page[sqlc.ListLetterDraftsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

func (s *Service) loadLetter(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.GetLetterDraftRow, error) {
	l, err := s.Store.GetLetterDraft(ctx, sqlc.GetLetterDraftParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return l, notFound(err)
	}
	if err := s.clientScope(ctx, p, l.ClientID, access.CapLettersDraft); err != nil {
		return l, err
	}
	return l, nil
}

func (s *Service) GetLetterDraft(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.GetLetterDraftRow, error) {
	return s.loadLetter(ctx, p, id)
}

type LetterDraftInput struct {
	ClientID    uuid.UUID         `json:"client_id"`
	TemplateKey string            `json:"template_key" enum:"client_letter,document_request,reminder"`
	Facts       map[string]string `json:"facts,omitempty" doc:"Zusätzliche Platzhalter, z. B. jahr, frist, unterlagen"`
}

func (s *Service) CreateLetterDraft(ctx context.Context, p access.Principal, in LetterDraftInput) (sqlc.LetterDraft, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapLettersDraft); err != nil {
		return sqlc.LetterDraft{}, err
	}
	facts := map[string]string{}
	for k, v := range in.Facts {
		if len(k) <= 30 && len(v) <= 2000 {
			facts[k] = v
		}
	}
	return s.draftFromTemplate(ctx, p, in.ClientID, in.TemplateKey, in.TemplateKey, facts, nil, nil)
}

type LetterEditInput struct {
	Subject string `json:"subject" minLength:"2" maxLength:"200"`
	Body    string `json:"body" minLength:"10" maxLength:"20000"`
}

func (s *Service) UpdateLetterDraft(ctx context.Context, p access.Principal, id uuid.UUID, in LetterEditInput) (sqlc.LetterDraft, error) {
	l, err := s.loadLetter(ctx, p, id)
	if err != nil {
		return sqlc.LetterDraft{}, err
	}
	d, err := s.Store.UpdateLetterDraft(ctx, sqlc.UpdateLetterDraftParams{ID: id, FirmID: p.FirmID, Subject: in.Subject, Body: in.Body})
	if err != nil {
		return d, conflict("Nur Entwürfe können bearbeitet werden.")
	}
	s.audit(ctx, nil, p, "letter.edited", "letter_draft", id, &l.ClientID, nil)
	return d, nil
}

// ApproveLetter is the human approval every outgoing text needs. Client letters
// are delivered as secure portal messages; objections are approved for filing
// with the tax office and require a Berufsträger.
func (s *Service) ApproveLetter(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.LetterDraft, error) {
	l, err := s.loadLetter(ctx, p, id)
	if err != nil {
		return sqlc.LetterDraft{}, err
	}
	if l.Kind == "objection" {
		if err := p.Require(access.CapObjectionsApprove); err != nil {
			return sqlc.LetterDraft{}, err
		}
	} else if err := p.Require(access.CapLettersApprove); err != nil {
		return sqlc.LetterDraft{}, err
	}
	if l.Status != "draft" {
		return sqlc.LetterDraft{}, conflict("Dieser Entwurf ist bereits erledigt.")
	}
	status := "sent"
	if l.Kind == "objection" {
		status = "approved"
	}
	var d sqlc.LetterDraft
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		d, err = q.ApproveLetterDraft(ctx, sqlc.ApproveLetterDraftParams{ID: id, FirmID: p.FirmID, Status: status, ApprovedBy: &p.UserID})
		if err != nil {
			return conflict("Dieser Entwurf ist bereits erledigt.")
		}
		if status == "sent" {
			if _, err := q.CreateMessage(ctx, sqlc.CreateMessageParams{FirmID: p.FirmID, ClientID: l.ClientID, SenderID: &p.UserID, Direction: "to_client",
				Subject: l.Subject, Body: l.Body, LetterID: &id}); err != nil {
				return err
			}
			s.notifyClientUsers(ctx, q, l.ClientID, "message", "Neue Nachricht Ihrer Kanzlei", l.Subject, "/portal/nachrichten")
		}
		if err := q.DecideAIAudit(ctx, sqlc.DecideAIAuditParams{SubjectType: "letter_draft", SubjectID: id, Outcome: "accepted", DecidedBy: &p.UserID}); err != nil {
			return err
		}
		s.audit(ctx, q, p, "letter.approved", "letter_draft", id, &l.ClientID, map[string]any{"kind": l.Kind, "status": status})
		return nil
	})
	return d, err
}

func (s *Service) DiscardLetter(ctx context.Context, p access.Principal, id uuid.UUID) error {
	l, err := s.loadLetter(ctx, p, id)
	if err != nil {
		return err
	}
	n, err := s.Store.DiscardLetterDraft(ctx, sqlc.DiscardLetterDraftParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return err
	}
	if n == 0 {
		return conflict("Nur Entwürfe können verworfen werden.")
	}
	_ = s.Store.DecideAIAudit(ctx, sqlc.DecideAIAuditParams{SubjectType: "letter_draft", SubjectID: id, Outcome: "rejected", DecidedBy: &p.UserID})
	s.audit(ctx, nil, p, "letter.discarded", "letter_draft", id, &l.ClientID, nil)
	return nil
}

// ───── Sichere Nachrichten ─────

func (s *Service) ListMessages(ctx context.Context, p access.Principal, clientID *uuid.UUID, direction string, pr PageReq) (Page[sqlc.ListMessagesRow], error) {
	var out Page[sqlc.ListMessagesRow]
	if p.Role == access.Mandant {
		if err := p.Require(access.CapPortal); err != nil {
			return out, err
		}
		clientID = p.ClientID
	} else if err := p.Require(access.CapMessages); err != nil {
		return out, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return out, err
	}
	rows, err := s.Store.ListMessages(ctx, sqlc.ListMessagesParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Direction: strPtr(direction), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountMessages(ctx, sqlc.CountMessagesParams{FirmID: p.FirmID, ClientID: clientID, RestrictUser: p.RestrictUser(), Direction: strPtr(direction)})
	return Page[sqlc.ListMessagesRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type MessageInput struct {
	ClientID   uuid.UUID  `json:"client_id,omitempty" doc:"Nur für die Kanzlei; im Portal immer der eigene Mandant"`
	Subject    string     `json:"subject" minLength:"2" maxLength:"200"`
	Body       string     `json:"body" minLength:"1" maxLength:"10000"`
	DocumentID *uuid.UUID `json:"document_id,omitempty"`
}

// SendMessage: staff writing a message themselves is the human approval; the
// portal user writes to the firm.
func (s *Service) SendMessage(ctx context.Context, p access.Principal, in MessageInput) (sqlc.SecureMessage, error) {
	direction := "to_client"
	if p.Role == access.Mandant {
		if p.ClientID == nil {
			return sqlc.SecureMessage{}, ErrForbidden
		}
		in.ClientID = *p.ClientID
		direction = "from_client"
		if err := s.clientScope(ctx, p, in.ClientID, access.CapPortal); err != nil {
			return sqlc.SecureMessage{}, err
		}
	} else if err := s.clientScope(ctx, p, in.ClientID, access.CapMessages); err != nil {
		return sqlc.SecureMessage{}, err
	}
	if in.DocumentID != nil {
		d, err := s.Store.GetDocument(ctx, sqlc.GetDocumentParams{ID: *in.DocumentID, FirmID: p.FirmID})
		if err != nil || d.ClientID != in.ClientID {
			return sqlc.SecureMessage{}, invalid("document_id", "Unbekannter Beleg.")
		}
	}
	var m sqlc.SecureMessage
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		m, err = q.CreateMessage(ctx, sqlc.CreateMessageParams{FirmID: p.FirmID, ClientID: in.ClientID, SenderID: &p.UserID, Direction: direction,
			Subject: strings.TrimSpace(in.Subject), Body: strings.TrimSpace(in.Body), DocumentID: in.DocumentID})
		if err != nil {
			return err
		}
		if direction == "to_client" {
			s.notifyClientUsers(ctx, q, in.ClientID, "message", "Neue Nachricht Ihrer Kanzlei", m.Subject, "/portal/nachrichten")
		} else {
			s.notifyAssignees(ctx, q, in.ClientID, "message", "Neue Nachricht vom Mandanten", m.Subject, "/nachrichten?client_id="+in.ClientID.String())
		}
		s.audit(ctx, q, p, "message.sent", "secure_message", m.ID, &in.ClientID, map[string]any{"direction": direction})
		return nil
	})
	return m, err
}

func (s *Service) ReadMessage(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.SecureMessage, error) {
	m, err := s.Store.GetMessage(ctx, sqlc.GetMessageParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return m, notFound(err)
	}
	cap := access.CapMessages
	if p.Role == access.Mandant {
		cap = access.CapPortal
	}
	if err := s.clientScope(ctx, p, m.ClientID, cap); err != nil {
		return m, err
	}
	// Only the receiving side marks a message as read.
	if (p.Role == access.Mandant && m.Direction == "to_client") || (p.Role != access.Mandant && m.Direction == "from_client") {
		if err := s.Store.MarkMessageRead(ctx, id); err != nil {
			return m, err
		}
	}
	return m, nil
}

// ───── Freigaben ─────

func (s *Service) ListApprovals(ctx context.Context, p access.Principal, clientID *uuid.UUID, status string) ([]sqlc.ListApprovalsRow, error) {
	if p.Role == access.Mandant {
		clientID = p.ClientID
		if err := p.Require(access.CapPortal); err != nil {
			return nil, err
		}
	} else if err := p.Require(access.CapApprovalsRequest); err != nil {
		return nil, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return nil, err
	}
	if clientID == nil && p.Role == access.Sachbearbeiter {
		return nil, invalid("client_id", "Bitte einen Mandanten wählen.")
	}
	return s.Store.ListApprovals(ctx, sqlc.ListApprovalsParams{FirmID: p.FirmID, ClientID: clientID, Status: strPtr(status)})
}

type ApprovalInput struct {
	ClientID    uuid.UUID  `json:"client_id"`
	Title       string     `json:"title" minLength:"2" maxLength:"160"`
	Description string     `json:"description" maxLength:"4000"`
	DocumentID  *uuid.UUID `json:"document_id,omitempty"`
}

func (s *Service) RequestApproval(ctx context.Context, p access.Principal, in ApprovalInput) (sqlc.ClientApproval, error) {
	if err := s.clientScope(ctx, p, in.ClientID, access.CapApprovalsRequest); err != nil {
		return sqlc.ClientApproval{}, err
	}
	var a sqlc.ClientApproval
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		a, err = q.CreateApproval(ctx, sqlc.CreateApprovalParams{FirmID: p.FirmID, ClientID: in.ClientID, Title: in.Title, Description: in.Description, DocumentID: in.DocumentID, RequestedBy: &p.UserID})
		if err != nil {
			return err
		}
		s.notifyClientUsers(ctx, q, in.ClientID, "approval", "Freigabe erbeten", in.Title, "/portal/freigaben")
		s.audit(ctx, q, p, "approval.requested", "client_approval", a.ID, &in.ClientID, nil)
		return nil
	})
	return a, err
}

type ApprovalDecision struct {
	Approve bool   `json:"approve"`
	Comment string `json:"comment" maxLength:"2000"`
}

func (s *Service) DecideApproval(ctx context.Context, p access.Principal, id uuid.UUID, in ApprovalDecision) (sqlc.ClientApproval, error) {
	if err := p.Require(access.CapPortal); err != nil || p.ClientID == nil {
		return sqlc.ClientApproval{}, ErrForbidden
	}
	status := "declined"
	if in.Approve {
		status = "approved"
	}
	var a sqlc.ClientApproval
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		a, err = q.DecideApproval(ctx, sqlc.DecideApprovalParams{ID: id, ClientID: *p.ClientID, Status: status, DecidedBy: &p.UserID, Comment: in.Comment})
		if err != nil {
			return ErrNotFound
		}
		if a.RequestedBy != nil {
			s.notify(ctx, q, *a.RequestedBy, "approval", "Freigabe "+map[bool]string{true: "erteilt", false: "abgelehnt"}[in.Approve], a.Title, "/mandanten/"+a.ClientID.String())
		}
		s.audit(ctx, q, p, "approval."+status, "client_approval", id, p.ClientID, nil)
		return nil
	})
	return a, err
}
