// Package itest runs end-to-end tests against a real PostgreSQL with pgvector.
// Set TEST_DATABASE_URL to a disposable database (it is wiped) with pgvector.
package itest

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/config"
	"github.com/almarzouk/kanzleipilot/api/internal/db"
	"github.com/almarzouk/kanzleipilot/api/internal/domain"
	"github.com/almarzouk/kanzleipilot/api/internal/httpapi"
	"github.com/almarzouk/kanzleipilot/api/internal/seed"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
	"github.com/almarzouk/kanzleipilot/api/internal/storage"
)

const (
	origin   = "http://localhost:3000"
	internal = "itest-internal-token-0123456789"
	password = "Itest-Passwort-2026!"
)

var (
	env  *testEnv
	skip string
)

type testEnv struct {
	svc *service.Service
	srv *httptest.Server
}

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		skip = "TEST_DATABASE_URL not set"
		os.Exit(m.Run())
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if _, err := db.Migrate(ctx, pool); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	pool.Reset()
	dir, _ := os.MkdirTemp("", "kp-itest")
	defer os.RemoveAll(dir)
	files, _ := storage.NewLocal(dir)
	loc, _ := time.LoadLocation("Europe/Berlin")
	cfg := &config.Config{Env: "test", JWTSecret: []byte("itest-secret-0123456789-0123456789-abc"), InternalToken: internal, PublicOrigin: origin,
		AccessTTL: 15 * time.Minute, RefreshTTL: 24 * time.Hour, DemoMode: true, DemoResetAt: "03:30", SeedPassword: password, Location: loc, MaxUploadBytes: 15 << 20, LoginPerMinute: 1000}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.New(db.NewStore(pool), files, nil, cfg, log)
	if _, err := seed.Run(ctx, svc, seed.Options{Password: password, Clients: 16, Log: log}); err != nil {
		fmt.Println("seed:", err)
		os.Exit(1)
	}
	env = &testEnv{svc: svc, srv: httptest.NewServer(httpapi.New(svc, cfg, log))}
	code := m.Run()
	env.srv.Close()
	pool.Close()
	os.Exit(code)
}

func need(t *testing.T) {
	t.Helper()
	if skip != "" {
		t.Skip(skip)
	}
}

type client struct {
	t *testing.T
	h *http.Client
}

func newClient(t *testing.T) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, h: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any) (int, []byte) {
	c.t.Helper()
	var rd io.Reader
	ct := ""
	switch b := body.(type) {
	case nil:
	case *multipartBody:
		rd = &b.Buffer
	case *bytes.Buffer:
		rd = b
	default:
		raw, _ := json.Marshal(b)
		rd, ct = bytes.NewReader(raw), "application/json"
	}
	req, _ := http.NewRequest(method, env.srv.URL+path, rd)
	req.Header.Set("Origin", origin)
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if w, ok := body.(*multipartBody); ok {
		req.Header.Set("Content-Type", w.ct)
	}
	res, err := c.h.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out
}

type multipartBody struct {
	bytes.Buffer
	ct string
}

func (c *client) json(method, path string, body any, want int, out any) {
	c.t.Helper()
	code, b := c.do(method, path, body)
	if code != want {
		c.t.Fatalf("%s %s: status %d want %d: %s", method, path, code, want, b)
	}
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			c.t.Fatalf("decode %s: %v", path, err)
		}
	}
}

func problemCode(b []byte) string {
	var p struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(b, &p)
	return p.Code
}

func login(t *testing.T, email string) *client {
	c := newClient(t)
	c.json("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password}, 200, nil)
	return c
}

func demo(t *testing.T, role string) *client {
	c := newClient(t)
	c.json("POST", "/api/v1/auth/demo", map[string]string{"role": role}, 200, nil)
	return c
}

func q(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var s string
	if err := env.svc.Store.Pool.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return s
}

func TestSeedVolume(t *testing.T) {
	need(t)
	for sql, min := range map[string]int{
		`SELECT count(*)::text FROM users`:                                     30,
		`SELECT count(*)::text FROM documents`:                                 100,
		`SELECT count(*)::text FROM booking_entries`:                           50,
		`SELECT count(*)::text FROM datev_exports`:                             5,
		`SELECT count(*)::text FROM knowledge_chunks`:                          100,
		`SELECT count(*)::text FROM deadlines`:                                 50,
		`SELECT count(*)::text FROM booking_suggestions WHERE status = 'open'`: 5,
	} {
		var n int
		fmt.Sscan(q(t, sql), &n)
		if n < min {
			t.Errorf("%s = %d, want ≥ %d", sql, n, min)
		}
	}
}

func TestRoleLoginsAndDeniedAccess(t *testing.T) {
	need(t)
	anon := newClient(t)
	code, b := anon.do("GET", "/api/v1/clients", nil)
	if code != 401 || problemCode(b) != "unauthenticated" {
		t.Fatalf("anonymous: %d %s", code, b)
	}
	bad := newClient(t)
	code, b = bad.do("POST", "/api/v1/auth/login", map[string]string{"email": "demo.berater@lindner-partner.example", "password": "egal-egal-egal"})
	if code != 401 {
		t.Fatalf("demo password login must fail: %d %s", code, b)
	}
	for _, role := range []string{"berater", "sachbearbeiter", "sekretariat", "mandant"} {
		c := demo(t, role)
		var me struct {
			User         struct{ Role string } `json:"user"`
			Capabilities []string              `json:"capabilities"`
		}
		c.json("GET", "/api/v1/auth/me", nil, 200, &me)
		if me.User.Role != role {
			t.Fatalf("role %s got %s", role, me.User.Role)
		}
		// Every demo write is refused by the backend.
		code, b := c.do("POST", "/api/v1/time-entries", map[string]any{"client_id": uuid.NewString(), "work_date": "2026-01-02", "minutes": 30, "activity": "x", "billable": true})
		if code != 403 || problemCode(b) != "demo_read_only" {
			t.Fatalf("%s demo write: %d %s", role, code, b)
		}
	}
	// Mandant: portal only.
	m := demo(t, "mandant")
	for _, path := range []string{"/api/v1/clients", "/api/v1/review-queue", "/api/v1/exports", "/api/v1/ai/audit", "/api/v1/firm/settings"} {
		if code, _ := m.do("GET", path, nil); code != 403 {
			t.Errorf("mandant GET %s = %d, want 403", path, code)
		}
	}
	m.json("GET", "/api/v1/portal/home", nil, 200, nil)
	// Sekretariat: no bookings.
	s := demo(t, "sekretariat")
	if code, _ := s.do("GET", "/api/v1/review-queue", nil); code != 403 {
		t.Errorf("sekretariat review queue = %d", code)
	}
	s.json("GET", "/api/v1/clients", nil, 200, nil)
}

func TestClerkSeesAssignedClientsOnly(t *testing.T) {
	need(t)
	c := demo(t, "sachbearbeiter")
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Total int `json:"total"`
	}
	c.json("GET", "/api/v1/clients?per_page=100", nil, 200, &page)
	all := q(t, `SELECT count(*)::text FROM clients`)
	if page.Total == 0 || fmt.Sprint(page.Total) == all {
		t.Fatalf("clerk sees %d of %s clients", page.Total, all)
	}
	other := q(t, `SELECT c.id::text FROM clients c WHERE NOT EXISTS (SELECT 1 FROM client_assignments a JOIN users u ON u.id = a.user_id
		WHERE a.client_id = c.id AND u.email = 'demo.sachbearbeiter@lindner-partner.example')
		AND EXISTS (SELECT 1 FROM documents d WHERE d.client_id = c.id) LIMIT 1`)
	if code, _ := c.do("GET", "/api/v1/clients/"+other, nil); code != 403 {
		t.Fatalf("unassigned client = %d, want 403", code)
	}
	if code, _ := c.do("GET", "/api/v1/clients/"+uuid.NewString(), nil); code != 404 {
		t.Fatalf("unknown client = %d, want 404", code)
	}
	doc := q(t, `SELECT id::text FROM documents WHERE client_id = $1 LIMIT 1`, other)
	if code, _ := c.do("GET", "/api/v1/documents/"+doc+"/file", nil); code != 403 {
		t.Fatalf("foreign document file = %d", code)
	}
}

// TestRetrievalIsolation proves the client filter sits inside the vector query:
// searching with another client's exact invoice text from client A returns
// nothing of client B, although B's chunk would be the perfect match.
func TestRetrievalIsolation(t *testing.T) {
	need(t)
	ctx := context.Background()
	var aID, bID uuid.UUID
	var bText string
	if err := env.svc.Store.Pool.QueryRow(ctx, `SELECT a.id, b.id, k.content FROM clients a, clients b
		JOIN knowledge_chunks k ON k.client_id = b.id WHERE a.id <> b.id AND EXISTS (SELECT 1 FROM knowledge_chunks x WHERE x.client_id = a.id) LIMIT 1`).Scan(&aID, &bID, &bText); err != nil {
		t.Fatal(err)
	}
	firm := q(t, `SELECT firm_id::text FROM clients WHERE id = $1`, aID)
	rows, err := env.svc.Retrieve(ctx, uuid.MustParse(firm), &aID, bText, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.ClientID != nil && *r.ClientID != aID {
			t.Fatalf("chunk of client %s leaked into search for %s", *r.ClientID, aID)
		}
	}
	own, err := env.svc.Retrieve(ctx, uuid.MustParse(firm), &bID, bText, 3)
	if err != nil || len(own) == 0 || own[0].Content != bText {
		t.Fatalf("own search should find the chunk first: %v %+v", err, own)
	}
	// Without client scope only firm-wide knowledge is searched.
	none, _ := env.svc.Retrieve(ctx, uuid.MustParse(firm), nil, bText, 20)
	for _, r := range none {
		if r.ClientID != nil {
			t.Fatal("client chunk returned without client scope")
		}
	}
}

// TestCoreJourney: Mandant uploads, worker extracts, clerk corrects (rule learned),
// export runs, a second invoice of the same supplier is suggested by the rule.
func TestCoreJourney(t *testing.T) {
	need(t)
	ctx := context.Background()
	clientID := q(t, `SELECT c.id::text FROM clients c JOIN client_users cu ON cu.client_id = c.id JOIN users u ON u.id = cu.user_id
		WHERE NOT u.is_demo AND c.legal_form = 'GmbH' ORDER BY c.client_no LIMIT 1`)
	portalEmail := q(t, `SELECT u.email FROM users u JOIN client_users cu ON cu.user_id = u.id WHERE cu.client_id = $1`, clientID)
	clerkEmail := q(t, `SELECT u.email FROM users u JOIN client_assignments a ON a.user_id = u.id WHERE a.client_id = $1 AND a.role = 'bearbeitung' AND NOT u.is_demo`, clientID)
	berater := q(t, `SELECT email FROM users WHERE role = 'berater' AND NOT is_demo ORDER BY created_at LIMIT 1`)

	upload := func(no string) string {
		portal := login(t, portalEmail)
		body := &multipartBody{}
		mw := multipart.NewWriter(&body.Buffer)
		fw, _ := mw.CreateFormFile("files", no+".pdf")
		fw.Write([]byte("%PDF-1.4\n% Testbeleg " + no + "\n%%EOF\n"))
		mw.WriteField("channel", "camera")
		mw.Close()
		body.ct = mw.FormDataContentType()
		code, b := portal.do("POST", "/api/v1/documents", body)
		if code != 201 {
			t.Fatalf("upload: %d %s", code, b)
		}
		var docs []struct{ ID string }
		json.Unmarshal(b, &docs)
		return docs[0].ID
	}
	process := func(docID, no string) {
		// The worker claims through the internal API.
		var job struct {
			JobID      string `json:"job_id"`
			DocumentID string `json:"document_id"`
		}
		for i := 0; i < 50; i++ {
			req, _ := http.NewRequest("POST", env.srv.URL+"/internal/v1/jobs/claim?worker=itest", nil)
			req.Header.Set("Authorization", "Bearer "+internal)
			res, err := http.DefaultClient.Do(req)
			if err != nil || res.StatusCode != 200 {
				t.Fatalf("claim: %v %v", err, res.StatusCode)
			}
			json.NewDecoder(res.Body).Decode(&job)
			res.Body.Close()
			if job.DocumentID == docID {
				break
			}
			// Another queued seed document: finish it as failed to move on.
			env.svc.FailJob(ctx, uuid.MustParse(job.JobID), "itest skip")
		}
		if job.DocumentID != docID {
			t.Fatal("job for uploaded document not claimed")
		}
		text := "Rheintank Energie GmbH Rechnung " + no + " Kraftstoff Diesel"
		result := service.JobResult{DocType: "incoming_invoice", DocTypeConfidence: 0.9, Provider: "mock", Model: "mock",
			Fields: []service.JobField{{Field: "supplier", Value: "Testlieferant Diesel GmbH", Confidence: 0.9, Source: "pdf_text"},
				{Field: "supplier_vat_id", Value: "DE136695976", Confidence: 0.9, Source: "pdf_text"},
				{Field: "invoice_no", Value: no, Confidence: 0.9, Source: "pdf_text"}, {Field: "invoice_date", Value: time.Now().Format("2006-01-02"), Confidence: 0.9, Source: "pdf_text"},
				{Field: "net_cents", Value: "10000", Confidence: 0.9, Source: "pdf_text"}, {Field: "vat_cents", Value: "1900", Confidence: 0.9, Source: "pdf_text"},
				{Field: "gross_cents", Value: "11900", Confidence: 0.9, Source: "pdf_text"}},
			Suggestion: &service.ModelSuggestion{Account: "4900", TaxKey: "9", Confidence: 0.41, Reasoning: "unsicher"},
			Chunks:     []service.JobChunk{{Content: text, Embedding: domain.HashEmbed(text)}}}
		raw, _ := json.Marshal(result)
		req, _ := http.NewRequest("POST", env.srv.URL+"/internal/v1/jobs/"+job.JobID+"/result", bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+internal)
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 204 {
			b, _ := io.ReadAll(res.Body)
			t.Fatalf("result: %v %d %s", err, res.StatusCode, b)
		}
	}
	// Internal API refuses without token.
	if res, _ := http.Post(env.srv.URL+"/internal/v1/jobs/claim", "", nil); res.StatusCode != 401 {
		t.Fatalf("internal without token = %d", res.StatusCode)
	}

	doc1 := upload("TJ-0001")
	process(doc1, "TJ-0001")
	clerk := login(t, clerkEmail)
	var detail struct {
		Suggestions []struct {
			ID, Status, AccountNumber, Source string
			AccountNumberJSON                 string `json:"account_number"`
		} `json:"suggestions"`
		Document struct{ Status string } `json:"document"`
	}
	clerk.json("GET", "/api/v1/documents/"+doc1, nil, 200, &detail)
	if detail.Document.Status != "needs_review" || len(detail.Suggestions) != 1 {
		t.Fatalf("after processing: %+v", detail)
	}
	sg := detail.Suggestions[0].ID
	// Not exportable before human approval.
	if n := q(t, `SELECT count(*)::text FROM booking_entries WHERE document_id = $1`, doc1); n != "0" {
		t.Fatal("booking without approval")
	}
	chart := q(t, `SELECT chart FROM clients WHERE id = $1`, clientID)
	fuel := map[string]string{"SKR03": "4530", "SKR04": "6530"}[chart]
	var dec struct {
		Rule *struct{ ID string } `json:"rule"`
	}
	clerk.json("POST", "/api/v1/suggestions/"+sg+"/correct", map[string]any{"account_number": fuel, "tax_key": "9", "booking_text": "Diesel", "create_rule": true, "comment": "Kraftstoff"}, 200, &dec)
	if dec.Rule == nil {
		t.Fatal("rule not created")
	}
	// Deciding twice conflicts.
	if code, _ := clerk.do("POST", "/api/v1/suggestions/"+sg+"/confirm", map[string]any{"comment": ""}); code != 409 && code != 404 {
		t.Fatalf("second decision = %d", code)
	}
	// Second invoice: the learned rule wins over the model.
	doc2 := upload("TJ-0002")
	process(doc2, "TJ-0002")
	var d2 struct {
		Suggestions []struct {
			Source        string  `json:"source"`
			AccountNumber string  `json:"account_number"`
			Confidence    float64 `json:"confidence"`
			Status        string  `json:"status"`
		} `json:"suggestions"`
	}
	clerk.json("GET", "/api/v1/documents/"+doc2, nil, 200, &d2)
	if len(d2.Suggestions) == 0 || d2.Suggestions[0].Source != "rule" || d2.Suggestions[0].AccountNumber != fuel {
		t.Fatalf("rule did not win: %+v", d2.Suggestions)
	}
	// Export the month containing doc1 (Berater).
	b := login(t, berater)
	today := time.Now().Format("2006-01-02")
	first := time.Now().Format("2006-01") + "-01"
	var exp struct{ ID string }
	b.json("POST", "/api/v1/exports", map[string]any{"client_id": clientID, "period_from": first, "period_to": today}, 201, &exp)
	code, zipBytes := b.do("GET", "/api/v1/exports/"+exp.ID+"/download", nil)
	if code != 200 {
		t.Fatalf("download %d", code)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatal(err)
	}
	var csvOK, manifestOK bool
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		if strings.HasPrefix(f.Name, "EXTF_") {
			csvOK = strings.HasPrefix(string(data), "\"EXTF\";700;21;") && bytes.Contains(data, []byte("\r\n"))
		}
		if f.Name == "manifest.json" {
			manifestOK = bytes.Contains(data, []byte("sha256"))
		}
	}
	if !csvOK || !manifestOK {
		t.Fatalf("zip content csv=%v manifest=%v", csvOK, manifestOK)
	}
	sum := sha256.Sum256(zipBytes)
	if q(t, `SELECT sha256 FROM datev_exports WHERE id = $1`, exp.ID) != hex.EncodeToString(sum[:]) {
		t.Fatal("stored hash mismatch")
	}
	// An executed export is immutable, also for the database user.
	if _, err := env.svc.Store.Pool.Exec(ctx, `UPDATE datev_exports SET total_cents = 1 WHERE id = $1`, exp.ID); err == nil {
		t.Fatal("export row could be changed")
	}
	// The booked document is locked now.
	if q(t, `SELECT status FROM documents WHERE id = $1`, doc1) != "exported" {
		t.Fatal("document not marked exported")
	}
	_ = access.Berater
}

func TestNoMessageReachesClientWithoutApproval(t *testing.T) {
	need(t)
	// Letters (incl. objections) sit as drafts until a user approves them;
	// the portal only shows messages, never drafts.
	n := q(t, `SELECT count(*)::text FROM secure_messages m JOIN letter_drafts l ON l.id = m.letter_id WHERE l.status <> 'sent'`)
	if n != "0" {
		t.Fatalf("%s messages from unapproved letters", n)
	}
	sachb := demo(t, "sachbearbeiter")
	_ = sachb
	if q(t, `SELECT count(*)::text FROM letter_drafts WHERE kind = 'objection' AND status = 'draft'`) == "0" {
		t.Fatal("seed should contain objection drafts awaiting approval")
	}
}

// While the seeder rebuilds the data it holds the queue lock, and a live
// worker must not claim anything (it would steal jobs the seeder processes).
func TestWorkerPausedDuringSeed(t *testing.T) {
	need(t)
	ctx := context.Background()
	conn, err := env.svc.Store.Pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(7316001)"); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(ctx, "SELECT pg_advisory_unlock(7316001)")
	if _, err := env.svc.Store.Pool.Exec(ctx, `INSERT INTO extraction_jobs (document_id, status)
		SELECT id, 'queued' FROM documents WHERE NOT EXISTS (SELECT 1 FROM extraction_jobs j WHERE j.document_id = documents.id AND j.status = 'queued') LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Store.ClaimJob(ctx, "itest"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("claim during seed: want no rows, got %v", err)
	}
}
