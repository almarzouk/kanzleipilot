package service

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/aiclient"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

const (
	retrievalTopK     = 6
	retrievalMinScore = 0.08
)

// ───── Chat-Verläufe ─────

func (s *Service) ListChatSessions(ctx context.Context, p access.Principal) ([]sqlc.ListChatSessionsRow, error) {
	if err := p.Require(access.CapAssistant); err != nil {
		return nil, err
	}
	return s.Store.ListChatSessions(ctx, p.UserID)
}

type ChatSessionInput struct {
	ClientID *uuid.UUID `json:"client_id,omitempty"`
	Title    string     `json:"title,omitempty" maxLength:"120"`
}

func (s *Service) CreateChatSession(ctx context.Context, p access.Principal, in ChatSessionInput) (sqlc.ChatSession, error) {
	if err := p.Require(access.CapAssistant); err != nil {
		return sqlc.ChatSession{}, err
	}
	if err := s.optionalClient(ctx, p, in.ClientID); err != nil {
		return sqlc.ChatSession{}, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "Neue Frage"
	}
	return s.Store.CreateChatSession(ctx, sqlc.CreateChatSessionParams{FirmID: p.FirmID, UserID: p.UserID, ClientID: in.ClientID, Title: title})
}

type ChatTranscript struct {
	Session   sqlc.ChatSession                  `json:"session"`
	Messages  []sqlc.ChatMessage                `json:"messages"`
	Citations []sqlc.ListCitationsForSessionRow `json:"citations"`
}

func (s *Service) loadSession(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.ChatSession, error) {
	if err := p.Require(access.CapAssistant); err != nil {
		return sqlc.ChatSession{}, err
	}
	cs, err := s.Store.GetChatSession(ctx, sqlc.GetChatSessionParams{ID: id, UserID: p.UserID})
	if err != nil {
		return cs, notFound(err)
	}
	// The assignment may have been removed since the session was opened.
	if err := s.optionalClient(ctx, p, cs.ClientID); err != nil {
		return cs, err
	}
	return cs, nil
}

func (s *Service) GetChatTranscript(ctx context.Context, p access.Principal, id uuid.UUID) (*ChatTranscript, error) {
	cs, err := s.loadSession(ctx, p, id)
	if err != nil {
		return nil, err
	}
	msgs, err := s.Store.ListChatMessages(ctx, id)
	if err != nil {
		return nil, err
	}
	cits, err := s.Store.ListCitationsForSession(ctx, id)
	return &ChatTranscript{Session: cs, Messages: msgs, Citations: cits}, err
}

func (s *Service) DeleteChatSession(ctx context.Context, p access.Principal, id uuid.UUID) error {
	if err := p.Require(access.CapAssistant); err != nil {
		return err
	}
	n, err := s.Store.DeleteChatSession(ctx, sqlc.DeleteChatSessionParams{ID: id, UserID: p.UserID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ───── Fragen & Antworten ─────

type Citation struct {
	ID         uuid.UUID  `json:"id"`
	Rank       int32      `json:"rank"`
	Score      float32    `json:"score"`
	Title      string     `json:"title"`
	Excerpt    string     `json:"excerpt"`
	DocumentID *uuid.UUID `json:"document_id,omitempty"`
}

type AskResult struct {
	Question  sqlc.ChatMessage `json:"question"`
	Answer    sqlc.ChatMessage `json:"answer"`
	Citations []Citation       `json:"citations"`
	Grounded  bool             `json:"grounded"`
	Mode      string           `json:"mode" enum:"llm,extractive,none"`
}

// Retrieve embeds the question and searches the knowledge base. The client
// filter is applied inside the vector query (see SearchChunks), so another
// client's chunks can never reach the ranking.
func (s *Service) Retrieve(ctx context.Context, firmID uuid.UUID, clientID *uuid.UUID, question string, k int) ([]sqlc.SearchChunksRow, error) {
	type probe struct {
		embedder string
		vec      []float32
	}
	var probes []probe
	if s.AI != nil {
		if res, err := s.AI.Embed(ctx, []string{question}); err == nil && len(res.Vectors) == 1 && len(res.Vectors[0]) == domain.EmbeddingDims {
			probes = append(probes, probe{res.Embedder, res.Vectors[0]})
			if res.Usage != nil && res.Usage.CostMicrocents > 0 {
				s.recordUsage(ctx, firmID, "embed", res.Usage)
			}
		}
	}
	if len(probes) == 0 || probes[0].embedder != domain.EmbedderHashingV1 {
		probes = append(probes, probe{domain.EmbedderHashingV1, domain.HashEmbed(question)})
	}
	pool := int32(min(max(k, 1), 50) * 4) //nolint:gosec // bounded to 4..200
	var vec []sqlc.SearchChunksRow
	for _, pr := range probes {
		rows, err := s.Store.SearchChunks(ctx, sqlc.SearchChunksParams{Query: pgvector.NewVector(pr.vec), FirmID: firmID, Embedder: pr.embedder, ClientID: clientID, Lim: pool})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			if r.Score >= retrievalMinScore {
				vec = append(vec, r)
			}
		}
		if len(vec) > 0 {
			break
		}
	}
	var text []sqlc.SearchChunksTextRow
	if q := ftsQuery(question); q != "" {
		rows, err := s.Store.SearchChunksText(ctx, sqlc.SearchChunksTextParams{Query: q, FirmID: firmID, ClientID: clientID, Lim: pool})
		if err != nil {
			return nil, err
		}
		text = rows
	}
	return fuse(vec, text, k), nil
}

var ftsWord = regexp.MustCompile(`[\p{L}\p{N}]{3,}`)

// ftsQuery turns a question into an OR query for Postgres full-text search.
// Only letters and digits survive, so user input can never alter the query syntax.
func ftsQuery(question string) string {
	seen := map[string]bool{}
	var words []string
	for _, w := range ftsWord.FindAllString(strings.ToLower(question), -1) {
		if !seen[w] && len(words) < 16 {
			seen[w] = true
			words = append(words, w)
		}
	}
	return strings.Join(words, " | ")
}

// fuse combines the vector and full-text rankings by reciprocal rank fusion.
// Exact terms such as supplier names or invoice numbers come from the text side,
// paraphrases from the vector side. The text side weighs more because the local
// hashing embedder is weak on German compounds. The score is scaled to 0..1.
func fuse(vec []sqlc.SearchChunksRow, text []sqlc.SearchChunksTextRow, k int) []sqlc.SearchChunksRow {
	const (
		c          = 60.0
		vecWeight  = 0.5
		textWeight = 1.0
	)
	type cand struct {
		row   sqlc.SearchChunksRow
		score float64
	}
	byID := map[uuid.UUID]*cand{}
	var order []uuid.UUID
	add := func(r sqlc.SearchChunksRow, rank int, w float64) {
		x, ok := byID[r.ID]
		if !ok {
			x = &cand{row: r}
			byID[r.ID] = x
			order = append(order, r.ID)
		}
		x.score += w / (c + float64(rank+1))
	}
	for i, r := range vec {
		add(r, i, vecWeight)
	}
	for i, r := range text {
		add(sqlc.SearchChunksRow{ID: r.ID, SourceID: r.SourceID, ClientID: r.ClientID, ChunkNo: r.ChunkNo, Content: r.Content, Title: r.Title, DocumentID: r.DocumentID, Kind: r.Kind}, i, textWeight)
	}
	out := make([]cand, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	if len(out) > k {
		out = out[:k]
	}
	rows := make([]sqlc.SearchChunksRow, len(out))
	for i, x := range out {
		x.row.Score = float32(x.score / ((vecWeight + textWeight) / (c + 1)))
		rows[i] = x.row
	}
	return rows
}

func (s *Service) recordUsage(ctx context.Context, firmID uuid.UUID, op string, u *aiclient.Usage) {
	if u == nil {
		return
	}
	if err := s.Store.InsertLLMUsage(ctx, sqlc.InsertLLMUsageParams{FirmID: firmID, Provider: truncate(u.Provider, 40), Model: truncate(u.Model, 80), Operation: op,
		InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, CostMicrocents: u.CostMicrocents, LatencyMs: u.LatencyMS}); err != nil {
		s.Log.WarnContext(ctx, "llm usage not recorded", "err", err)
	}
}

type AskInput struct {
	Question string `json:"question" minLength:"3" maxLength:"1000"`
}

func (s *Service) Ask(ctx context.Context, p access.Principal, sessionID uuid.UUID, in AskInput) (*AskResult, error) {
	cs, err := s.loadSession(ctx, p, sessionID)
	if err != nil {
		return nil, err
	}
	question := strings.TrimSpace(in.Question)
	if len([]rune(question)) < 3 {
		return nil, invalid("question", "Bitte eine Frage eingeben.")
	}
	chunks, err := s.Retrieve(ctx, p.FirmID, cs.ClientID, question, retrievalTopK)
	if err != nil {
		return nil, err
	}
	clientName := ""
	if cs.ClientID != nil {
		if c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: *cs.ClientID, FirmID: p.FirmID}); err == nil {
			clientName = c.Name
		}
	}

	mode, answer, used := "none", "Dazu finde ich in den hinterlegten Unterlagen keine Stelle. Bitte prüfen Sie die Akte direkt oder laden Sie das passende Dokument hoch.", []int{}
	if len(chunks) > 0 {
		allow, _ := s.processingAllowed(ctx, p.FirmID)
		allow = allow && !p.Demo // the public demo never spends LLM budget
		if s.AI != nil {
			req := aiclient.AnswerRequest{Question: question, ClientName: clientName, AllowLLM: allow}
			for i, c := range chunks {
				req.Chunks = append(req.Chunks, aiclient.AnswerChunk{Ref: i + 1, Title: c.Title, Content: c.Content})
			}
			if res, err := s.AI.Answer(ctx, req); err == nil && strings.TrimSpace(res.Answer) != "" {
				answer, used, mode = res.Answer, res.Used, "extractive"
				if res.Usage != nil && res.Usage.Provider != "local" {
					mode = "llm"
					s.recordUsage(ctx, p.FirmID, "answer", res.Usage)
				}
			} else if err != nil {
				s.Log.WarnContext(ctx, "ai answer unavailable, extractive fallback", "err", err)
			}
		}
		if mode == "none" {
			answer, used = ExtractiveAnswer(question, chunks)
			mode = "extractive"
		}
	}

	res := &AskResult{Mode: mode, Grounded: len(used) > 0}
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		if res.Question, err = q.InsertChatMessage(ctx, sqlc.InsertChatMessageParams{SessionID: cs.ID, Role: "user", Content: question}); err != nil {
			return err
		}
		if res.Answer, err = q.InsertChatMessage(ctx, sqlc.InsertChatMessageParams{SessionID: cs.ID, Role: "assistant", Content: answer, AiGenerated: mode == "llm"}); err != nil {
			return err
		}
		for rank, ref := range used {
			if ref < 1 || ref > len(chunks) {
				continue
			}
			c := chunks[ref-1]
			if err := q.InsertCitation(ctx, sqlc.InsertCitationParams{MessageID: res.Answer.ID, ChunkID: c.ID, Rank: int32(rank + 1), Score: c.Score}); err != nil {
				return err
			}
			res.Citations = append(res.Citations, Citation{ID: c.ID, Rank: int32(rank + 1), Score: c.Score, Title: c.Title, Excerpt: truncate(c.Content, 400), DocumentID: c.DocumentID})
		}
		if err := q.TouchChatSession(ctx, cs.ID); err != nil {
			return err
		}
		if _, err := q.InsertAIAudit(ctx, sqlc.InsertAIAuditParams{FirmID: p.FirmID, ClientID: cs.ClientID, Kind: "chat_answer", SubjectType: "chat_message", SubjectID: res.Answer.ID,
			Provider: map[bool]string{true: "llm", false: "local"}[mode == "llm"], Model: mode, Summary: truncate(question, 200), Outcome: "informational"}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if res.Citations == nil {
		res.Citations = []Citation{}
		res.Grounded = false
	}
	return res, nil
}

var sentenceSplit = regexp.MustCompile(`(?:[.!?;]\s+|\n+)`)

// ExtractiveAnswer quotes the sentences that overlap most with the question.
// It never invents text: every sentence comes from a retrieved chunk and carries
// its reference number.
func ExtractiveAnswer(question string, chunks []sqlc.SearchChunksRow) (string, []int) {
	qTok := map[string]bool{}
	for _, t := range domain.Tokenize(question) {
		if len(t) > 2 {
			qTok[t] = true
		}
	}
	type cand struct {
		ref   int
		text  string
		score float64
	}
	var cands []cand
	for i, c := range chunks {
		for _, sent := range sentenceSplit.Split(c.Content, -1) {
			sent = strings.TrimSpace(sent)
			if len([]rune(sent)) < 15 {
				continue
			}
			hit := 0
			for _, t := range domain.Tokenize(sent) {
				if qTok[t] {
					hit++
				}
			}
			if hit == 0 {
				continue
			}
			cands = append(cands, cand{ref: i + 1, text: truncate(sent, 300), score: float64(hit) + float64(c.Score)})
		}
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	if len(cands) == 0 {
		// Fall back to the best chunk's opening.
		return fmt.Sprintf("Die passendste Stelle in den Unterlagen ist „%s“: %s [1]", chunks[0].Title, truncate(chunks[0].Content, 280)), []int{1}
	}
	if len(cands) > 3 {
		cands = cands[:3]
	}
	var b strings.Builder
	b.WriteString("Laut den hinterlegten Unterlagen:\n")
	seen := map[int]bool{}
	var used []int
	for _, c := range cands {
		fmt.Fprintf(&b, "• %s [%d]\n", c.text, c.ref)
		if !seen[c.ref] {
			seen[c.ref] = true
			used = append(used, c.ref)
		}
	}
	b.WriteString("\nAuszug ohne KI-Formulierung. Bitte die Quellen prüfen.")
	return b.String(), used
}

// GetCitation returns a citation only to the owner of the chat session and only
// while they may still see the client.
func (s *Service) GetCitation(ctx context.Context, p access.Principal, id uuid.UUID) (sqlc.GetCitationRow, error) {
	if err := p.Require(access.CapAssistant); err != nil {
		return sqlc.GetCitationRow{}, err
	}
	c, err := s.Store.GetCitation(ctx, id)
	if err != nil || c.UserID != p.UserID {
		return sqlc.GetCitationRow{}, ErrNotFound
	}
	if err := s.optionalClient(ctx, p, c.ClientID); err != nil {
		return sqlc.GetCitationRow{}, err
	}
	return c, nil
}

// ───── Wissensbasis (Kanzlei-Notizen) ─────

func (s *Service) ListKnowledgeSources(ctx context.Context, p access.Principal, clientID *uuid.UUID) ([]sqlc.ListKnowledgeSourcesRow, error) {
	if err := p.Require(access.CapAssistant); err != nil {
		return nil, err
	}
	if err := s.optionalClient(ctx, p, clientID); err != nil {
		return nil, err
	}
	return s.Store.ListKnowledgeSources(ctx, sqlc.ListKnowledgeSourcesParams{FirmID: p.FirmID, ClientID: clientID})
}

type KnowledgeNoteInput struct {
	Title   string `json:"title" minLength:"3" maxLength:"160"`
	Content string `json:"content" minLength:"20" maxLength:"40000"`
}

// AddKnowledgeNote stores firm-wide guidance (Kanzleihandbuch) for retrieval.
func (s *Service) AddKnowledgeNote(ctx context.Context, p access.Principal, in KnowledgeNoteInput) (sqlc.KnowledgeSource, error) {
	var src sqlc.KnowledgeSource
	if err := p.Require(access.CapKnowledgeManage); err != nil {
		return src, err
	}
	parts := domain.ChunkText(in.Content, 180, 30)
	if len(parts) == 0 {
		return src, invalid("content", "Der Text ist leer.")
	}
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		src, err = q.CreateKnowledgeSource(ctx, sqlc.CreateKnowledgeSourceParams{FirmID: p.FirmID, Kind: "firm_note", Title: strings.TrimSpace(in.Title)})
		if err != nil {
			return err
		}
		for i, part := range parts {
			if err := q.InsertKnowledgeChunk(ctx, sqlc.InsertKnowledgeChunkParams{SourceID: src.ID, FirmID: p.FirmID, ChunkNo: int32(i), Content: part,
				Embedding: pgvector.NewVector(domain.HashEmbed(in.Title + " " + part)), Embedder: domain.EmbedderHashingV1}); err != nil {
				return err
			}
		}
		s.audit(ctx, q, p, "knowledge.added", "knowledge_source", src.ID, nil, map[string]any{"chunks": len(parts)})
		return nil
	})
	return src, err
}

func (s *Service) DeleteKnowledgeSource(ctx context.Context, p access.Principal, id uuid.UUID) error {
	if err := p.Require(access.CapKnowledgeManage); err != nil {
		return err
	}
	n, err := s.Store.DeleteKnowledgeSource(ctx, sqlc.DeleteKnowledgeSourceParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	s.audit(ctx, nil, p, "knowledge.deleted", "knowledge_source", id, nil, nil)
	return nil
}
