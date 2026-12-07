package domain

import (
	"math"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"
)

func header() DatevHeader {
	return DatevHeader{
		CreatedAt: time.Date(2026, 3, 2, 14, 5, 6, 789e6, time.UTC), ExportedBy: "Lindner",
		ConsultantNo: 29098, ClientNo: 10042, FiscalYearStart: d("2026-01-01"), AccountLength: 4,
		PeriodFrom: d("2026-02-01"), PeriodTo: d("2026-02-28"), Label: "Belege 02/2026", Chart: "SKR03",
	}
}

func TestDatevHeaderLine(t *testing.T) {
	line := header().Line()
	if !strings.HasPrefix(line, `"EXTF";700;21;"Buchungsstapel";13;20260302140506789;;"RE";"Lindner";"";29098;10042;20260101;4;20260201;20260228;`) {
		t.Errorf("unexpected header: %s", line)
	}
	if !strings.Contains(line, `"03"`) {
		t.Error("SKR03 marker missing")
	}
	if n := strings.Count(line, ";"); n != 30 {
		t.Errorf("header has %d separators, want 30", n)
	}
}

func TestDatevValidation(t *testing.T) {
	tests := []struct {
		name string
		mod  func(*DatevHeader)
	}{
		{"consultant", func(h *DatevHeader) { h.ConsultantNo = 12 }},
		{"client", func(h *DatevHeader) { h.ClientNo = 100000 }},
		{"length", func(h *DatevHeader) { h.AccountLength = 9 }},
		{"period", func(h *DatevHeader) { h.PeriodTo = d("2026-01-01") }},
		{"fiscal year", func(h *DatevHeader) { h.PeriodTo = d("2027-01-31") }},
	}
	for _, tt := range tests {
		h := header()
		tt.mod(&h)
		if h.Validate() == nil {
			t.Errorf("%s: expected validation error", tt.name)
		}
	}
}

func TestBuildDatevCSV(t *testing.T) {
	lines := []DatevLine{
		{AmountCents: 8420, DebitCredit: "S", Account: "4530", ContraAcc: "1600", TaxKey: "9", DocumentDate: d("2026-02-12"), DocumentNo: "RE-2026/0815 ü", Text: "Aral Tankstelle Kraftstoff"},
		{AmountCents: 119000, DebitCredit: "S", Account: "1400", ContraAcc: "8400", TaxKey: "0", DocumentDate: d("2026-02-20"), DocumentNo: "AR-77", Text: "Müller GmbH Beratung"},
	}
	raw, rendered, err := BuildDatevCSV(header(), lines)
	if err != nil {
		t.Fatal(err)
	}
	if len(rendered) != 2 {
		t.Fatalf("rendered %d", len(rendered))
	}
	if rendered[0] != `84,20;"S";"EUR";;;"";4530;1600;"9";1202;"RE-2026/0815";"";;"Aral Tankstelle Kraftstoff"` {
		t.Errorf("line 1 = %s", rendered[0])
	}
	if !strings.Contains(rendered[1], `;"";2002;`) {
		t.Errorf("tax key 0 must be empty: %s", rendered[1])
	}
	decoded, _ := charmap.Windows1252.NewDecoder().String(string(raw))
	if !strings.Contains(decoded, "Müller GmbH") {
		t.Error("windows-1252 round trip failed")
	}
	if strings.Count(decoded, "\r\n") != 4 {
		t.Error("expected CRLF line endings")
	}
	// Date outside the period is rejected.
	bad := []DatevLine{{AmountCents: 1, DebitCredit: "S", Account: "1", ContraAcc: "2", DocumentDate: d("2026-03-01")}}
	if _, _, err := BuildDatevCSV(header(), bad); err == nil {
		t.Error("expected period error")
	}
	if _, _, err := BuildDatevCSV(header(), []DatevLine{{DebitCredit: "S", Account: "1", ContraAcc: "2", DocumentDate: d("2026-02-02")}}); err == nil {
		t.Error("expected zero amount error")
	}
}

func TestHashEmbed(t *testing.T) {
	a := HashEmbed("Aral Tankstelle Kraftstoff 2025")
	b := HashEmbed("Tankstelle Kraftstoff Aral")
	c := HashEmbed("Telekom Mobilfunk Rechnung")
	cos := func(x, y []float32) float64 {
		var s float64
		for i := range x {
			s += float64(x[i]) * float64(y[i])
		}
		return s
	}
	if math.Abs(cos(a, a)-1) > 1e-5 {
		t.Error("vector not normalised")
	}
	if cos(a, b) <= cos(a, c) {
		t.Errorf("similar texts should score higher: %f vs %f", cos(a, b), cos(a, c))
	}
	if got := Tokenize("Bürobedarf, Größe: A4!"); strings.Join(got, "|") != "buerobedarf|groesse|a4" {
		t.Errorf("Tokenize = %v", got)
	}
}

// Shared with ai/tests/test_embedding.py: both implementations must produce these values.
var SharedEmbeddingVector = map[int]float32{3: 0.218218, 87: 0.218218, 126: -0.436436, 217: 0.436436, 224: -0.218218, 267: 0.218218, 301: -0.436436, 340: 0.436436, 377: 0.218218}

func TestHashEmbedSharedVector(t *testing.T) {
	v := HashEmbed("Aral Tankstelle Kraftstoff 2025")
	for i, x := range v {
		want := SharedEmbeddingVector[i]
		if math.Abs(float64(x-want)) > 1e-5 {
			t.Errorf("dim %d = %f, want %f", i, x, want)
		}
	}
}

func TestChunkText(t *testing.T) {
	words := strings.Repeat("wort ", 250)
	ch := ChunkText(words, 100, 20)
	if len(ch) != 3 {
		t.Errorf("chunks = %d", len(ch))
	}
	if ChunkText("", 10, 2) != nil {
		t.Error("empty text")
	}
}

func TestCompareAssessment(t *testing.T) {
	declared := map[string]int64{"festgesetzte_est": 1250000, "solidaritaetszuschlag": 0, "kirchensteuer": 100000, "einkuenfte_gewerbe": 6000000}
	assessed := map[string]int64{"festgesetzte_est": 1385000, "solidaritaetszuschlag": 0, "kirchensteuer": 100050, "einkuenfte_gewerbe": 6080000}
	diffs := CompareAssessment("est", declared, assessed)
	if len(diffs) != 3 {
		t.Fatalf("diffs = %+v", diffs)
	}
	if diffs[0].Field != "festgesetzte_est" || diffs[0].Severity != "critical" || diffs[0].Diff != 135000 {
		t.Errorf("first diff = %+v", diffs[0])
	}
	sev := map[string]string{}
	for _, d := range diffs {
		sev[d.Field] = d.Severity
	}
	if sev["kirchensteuer"] != "info" || sev["einkuenfte_gewerbe"] != "warning" {
		t.Errorf("severities = %v", sev)
	}
	if len(CompareAssessment("est", declared, declared)) != 0 {
		t.Error("identical figures must produce no diffs")
	}
}
