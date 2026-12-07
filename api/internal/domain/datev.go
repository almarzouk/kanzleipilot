package domain

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

// DATEV-Format "Buchungsstapel" (EXTF, version 700, format category 21, format version 13).
// Reference: https://developer.datev.de/datev/platform/en/dtvf/formate/header
// We write the header line, the column caption line and the leading booking columns,
// encoded as Windows-1252 with ";" separators, as DATEV's import expects.

type DatevHeader struct {
	CreatedAt       time.Time
	ExportedBy      string
	ConsultantNo    int // Beraternummer 1001..9999999
	ClientNo        int // Mandantennummer 1..99999
	FiscalYearStart time.Time
	AccountLength   int // Sachkontenlänge 4..8
	PeriodFrom      time.Time
	PeriodTo        time.Time
	Label           string
	Chart           string // "SKR03" | "SKR04"
}

type DatevLine struct {
	AmountCents  int64
	DebitCredit  string // "S" | "H"
	Account      string
	ContraAcc    string
	TaxKey       string // BU-Schlüssel, "" when none
	DocumentDate time.Time
	DocumentNo   string // Belegfeld 1 (max 36)
	Text         string // Buchungstext (max 60)
}

var DatevColumns = []string{
	"Umsatz (ohne Soll/Haben-Kz)", "Soll/Haben-Kennzeichen", "WKZ Umsatz", "Kurs", "Basis-Umsatz", "WKZ Basis-Umsatz",
	"Konto", "Gegenkonto (ohne BU-Schlüssel)", "BU-Schlüssel", "Belegdatum", "Belegfeld 1", "Belegfeld 2", "Skonto", "Buchungstext",
}

func q(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func (h DatevHeader) Validate() error {
	if h.ConsultantNo < 1001 || h.ConsultantNo > 9999999 {
		return fmt.Errorf("Beraternummer %d außerhalb 1001..9999999", h.ConsultantNo)
	}
	if h.ClientNo < 1 || h.ClientNo > 99999 {
		return fmt.Errorf("Mandantennummer %d außerhalb 1..99999", h.ClientNo)
	}
	if h.AccountLength < 4 || h.AccountLength > 8 {
		return fmt.Errorf("Sachkontenlänge %d außerhalb 4..8", h.AccountLength)
	}
	if h.PeriodTo.Before(h.PeriodFrom) {
		return fmt.Errorf("Zeitraum ungültig")
	}
	if h.PeriodFrom.Year() != h.PeriodTo.Year() {
		return fmt.Errorf("ein Buchungsstapel darf kein Wirtschaftsjahr überschreiten")
	}
	return nil
}

func (h DatevHeader) Line() string {
	skr := "03"
	if h.Chart == "SKR04" {
		skr = "04"
	}
	fields := []string{
		q("EXTF"), "700", "21", q("Buchungsstapel"), "13",
		h.CreatedAt.Format("20060102150405") + fmt.Sprintf("%03d", h.CreatedAt.Nanosecond()/1e6),
		"", q("RE"), q(clip(h.ExportedBy, 25)), q(""),
		fmt.Sprint(h.ConsultantNo), fmt.Sprint(h.ClientNo),
		h.FiscalYearStart.Format("20060102"), fmt.Sprint(h.AccountLength),
		h.PeriodFrom.Format("20060102"), h.PeriodTo.Format("20060102"),
		q(clip(h.Label, 30)), q("KP"), "1", "0", "0", q("EUR"),
		"", q(""), "", "", q(skr), "", "", q(""), q(""),
	}
	return strings.Join(fields, ";")
}

func (l DatevLine) Validate() error {
	if l.AmountCents == 0 {
		return fmt.Errorf("Umsatz darf nicht 0 sein")
	}
	if l.DebitCredit != "S" && l.DebitCredit != "H" {
		return fmt.Errorf("Soll/Haben-Kennzeichen muss S oder H sein")
	}
	if l.Account == "" || l.ContraAcc == "" {
		return fmt.Errorf("Konto und Gegenkonto sind Pflicht")
	}
	return nil
}

func (l DatevLine) CSV() string {
	tax := l.TaxKey
	if tax == "0" {
		tax = ""
	}
	fields := []string{
		DatevAmount(l.AmountCents), q(l.DebitCredit), q("EUR"), "", "", q(""),
		l.Account, l.ContraAcc, q(tax), l.DocumentDate.Format("0201"),
		q(clip(sanitizeDocNo(l.DocumentNo), 36)), q(""), "", q(clip(l.Text, 60)),
	}
	return strings.Join(fields, ";")
}

// Belegfeld 1 allows letters, digits and $&%*+-/ only.
func sanitizeDocNo(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("$&%*+-/", r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// BuildDatevCSV renders the complete file in Windows-1252; characters outside
// that code page (e.g. Polish or Turkish letters in supplier names) become "?"
// as DATEV itself does on import.
func BuildDatevCSV(h DatevHeader, lines []DatevLine) ([]byte, []string, error) {
	if err := h.Validate(); err != nil {
		return nil, nil, err
	}
	rendered := make([]string, 0, len(lines))
	var buf strings.Builder
	buf.WriteString(h.Line() + "\r\n")
	caps := make([]string, len(DatevColumns))
	for i, c := range DatevColumns {
		caps[i] = c
	}
	buf.WriteString(strings.Join(caps, ";") + "\r\n")
	for i, l := range lines {
		if l.DocumentDate.Before(h.PeriodFrom) || l.DocumentDate.After(h.PeriodTo) {
			return nil, nil, fmt.Errorf("Zeile %d: Belegdatum außerhalb des Zeitraums", i+1)
		}
		if err := l.Validate(); err != nil {
			return nil, nil, fmt.Errorf("Zeile %d: %w", i+1, err)
		}
		s := l.CSV()
		rendered = append(rendered, s)
		buf.WriteString(s + "\r\n")
	}
	enc, err := encoding.ReplaceUnsupported(charmap.Windows1252.NewEncoder()).String(buf.String())
	if err != nil {
		return nil, nil, fmt.Errorf("Zeichensatz: %w", err)
	}
	return bytes.Clone([]byte(enc)), rendered, nil
}
