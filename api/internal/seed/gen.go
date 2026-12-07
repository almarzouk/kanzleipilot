package seed

import (
	"bytes"
	"fmt"
	"math/big"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/almarzouk/kanzleipilot/api/internal/domain"
)

type gen struct{ r *rand.Rand }

func newGen(seed uint64) *gen { return &gen{r: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))} }

func (g *gen) intn(n int) int           { return g.r.IntN(n) }
func (g *gen) between(a, b int64) int64 { return a + g.r.Int64N(b-a+1) }
func (g *gen) chance(p float64) bool    { return g.r.Float64() < p }
func pick[T any](g *gen, xs []T) T      { return xs[g.r.IntN(len(xs))] }
func (g *gen) digits(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + g.r.IntN(10)))
	}
	return b.String()
}

// vatID returns a DE VAT number with a valid ISO 7064 MOD 11,10 check digit.
func (g *gen) vatID() string {
	d := fmt.Sprint(1+g.r.IntN(9)) + g.digits(7)
	p := 10
	for _, c := range d {
		s := (int(c-'0') + p) % 10
		if s == 0 {
			s = 10
		}
		p = (2 * s) % 11
	}
	check := (11 - p) % 10
	return "DE" + d + fmt.Sprint(check)
}

// iban returns a German IBAN with a correct mod-97 check (invented bank code).
func (g *gen) iban() string {
	bban := "37099" + g.digits(3) + g.digits(10)
	n, _ := new(big.Int).SetString(bban+"131400", 10) // D=13 E=14, then 00
	mod := new(big.Int).Mod(n, big.NewInt(97)).Int64()
	return fmt.Sprintf("DE%02d%s", 98-mod, bban)
}

// phone uses the number blocks reserved for film and fiction.
func (g *gen) phone(area string) string {
	switch area {
	case "0221":
		return "0221 4710" + g.digits(3)
	case "030":
		return "030 23125" + g.digits(3)
	}
	return "0221 4710" + g.digits(3)
}

func (g *gen) taxNumber() string {
	return fmt.Sprintf("2%02d/%s/%s", 14+g.r.IntN(10), g.digits(4), g.digits(4))
}

func slug(s string) string {
	r := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "Ä", "ae", "Ö", "oe", "Ü", "ue", "ı", "i", " ", "-", "&", "und", ".", "", "(", "", ")", "", "/", "-")
	s = strings.ToLower(r.Replace(s))
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return strings.Trim(s, "-")
}

type invoice struct {
	SupplierName, SupplierStreet, SupplierCity, SupplierVat string
	BuyerName, BuyerStreet, BuyerCity                       string
	No                                                      string
	Date                                                    time.Time
	Item                                                    string
	VatPermille                                             int
	Net, Vat, Gross                                         int64
}

// invoicePDF renders a plain one-page invoice with every § 14 UStG detail.
func invoicePDF(in invoice) []byte {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetCreator("KanzleiPilot Demo", true)
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(20, 18, 20)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 15)
	pdf.Cell(0, 8, tr(in.SupplierName))
	pdf.Ln(7)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, tr(in.SupplierStreet+" · "+in.SupplierCity))
	pdf.Ln(14)
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(90, 5, tr(in.BuyerName+"\n"+in.BuyerStreet+"\n"+in.BuyerCity), "", "L", false)
	pdf.Ln(10)
	title := "Rechnung"
	pdf.SetFont("Helvetica", "B", 13)
	pdf.Cell(0, 7, tr(title))
	pdf.Ln(9)
	pdf.SetFont("Helvetica", "", 10)
	for _, kv := range [][2]string{{"Rechnungsnummer", in.No}, {"Rechnungsdatum", in.Date.Format("02.01.2006")}, {"Leistungsdatum", in.Date.Format("02.01.2006")}} {
		pdf.CellFormat(45, 6, tr(kv[0]), "", 0, "L", false, 0, "")
		pdf.CellFormat(0, 6, tr(kv[1]), "", 1, "L", false, 0, "")
	}
	pdf.Ln(5)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetFillColor(240, 243, 247)
	pdf.CellFormat(120, 8, "Leistung", "B", 0, "L", true, 0, "")
	pdf.CellFormat(50, 8, "Betrag", "B", 1, "R", true, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(120, 7, tr(in.Item), "", 0, "L", false, 0, "")
	pdf.CellFormat(50, 7, tr(domain.FormatEUR(in.Net)), "", 1, "R", false, 0, "")
	pdf.Ln(3)
	vatLabel := fmt.Sprintf("Umsatzsteuer %d %%", in.VatPermille/10)
	if in.VatPermille == 0 {
		vatLabel = "Umsatzsteuer (steuerfrei)"
	}
	for i, kv := range [][2]string{{"Nettobetrag", domain.FormatEUR(in.Net)}, {vatLabel, domain.FormatEUR(in.Vat)}, {"Rechnungsbetrag", domain.FormatEUR(in.Gross)}} {
		if i == 2 {
			pdf.SetFont("Helvetica", "B", 10)
		}
		pdf.CellFormat(120, 7, tr(kv[0]), "", 0, "R", false, 0, "")
		pdf.CellFormat(50, 7, tr(kv[1]), "", 1, "R", false, 0, "")
	}
	pdf.Ln(8)
	pdf.SetFont("Helvetica", "", 9)
	pdf.MultiCell(0, 4.5, tr("Zahlbar innerhalb von 14 Tagen ohne Abzug.\nUSt-IdNr. "+in.SupplierVat), "", "L", false)
	pdf.SetY(-28)
	pdf.SetTextColor(120, 120, 120)
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(0, 4, tr("Demo-Beleg – alle Angaben sind erfunden."), "", 1, "C", false, 0, "")
	var buf bytes.Buffer
	_ = pdf.Output(&buf)
	return buf.Bytes()
}

// invoiceText is what text extraction would read from the PDF.
func invoiceText(in invoice) string {
	return fmt.Sprintf("%s, %s, %s. Rechnung Nr. %s vom %s an %s. Leistung: %s. Nettobetrag %s, Umsatzsteuer %s, Rechnungsbetrag %s. USt-IdNr. %s.",
		in.SupplierName, in.SupplierStreet, in.SupplierCity, in.No, in.Date.Format("02.01.2006"), in.BuyerName, in.Item,
		domain.FormatEUR(in.Net), domain.FormatEUR(in.Vat), domain.FormatEUR(in.Gross), in.SupplierVat)
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func amt(c int64) string { return fmt.Sprintf("%d.%02d", c/100, c%100) }

// xrechnungUBL renders a minimal XRechnung 3.0 (UBL) invoice.
func xrechnungUBL(in invoice) []byte {
	cat := "S"
	if in.VatPermille == 0 {
		cat = "E"
	}
	pct := fmt.Sprintf("%d", in.VatPermille/10)
	x := `<?xml version="1.0" encoding="UTF-8"?>
<ubl:Invoice xmlns:ubl="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:CustomizationID>urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0</cbc:CustomizationID>
  <cbc:ProfileID>urn:fdc:peppol.eu:2017:poacc:billing:01:1.0</cbc:ProfileID>
  <cbc:ID>` + xmlEscape(in.No) + `</cbc:ID>
  <cbc:IssueDate>` + in.Date.Format("2006-01-02") + `</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cbc:BuyerReference>Demo</cbc:BuyerReference>
  <cac:AccountingSupplierParty><cac:Party>
    <cac:PostalAddress><cbc:StreetName>` + xmlEscape(in.SupplierStreet) + `</cbc:StreetName><cbc:CityName>` + xmlEscape(in.SupplierCity) + `</cbc:CityName><cac:Country><cbc:IdentificationCode>DE</cbc:IdentificationCode></cac:Country></cac:PostalAddress>
    <cac:PartyTaxScheme><cbc:CompanyID>` + in.SupplierVat + `</cbc:CompanyID><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:PartyTaxScheme>
    <cac:PartyLegalEntity><cbc:RegistrationName>` + xmlEscape(in.SupplierName) + `</cbc:RegistrationName></cac:PartyLegalEntity>
  </cac:Party></cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty><cac:Party>
    <cac:PostalAddress><cbc:StreetName>` + xmlEscape(in.BuyerStreet) + `</cbc:StreetName><cbc:CityName>` + xmlEscape(in.BuyerCity) + `</cbc:CityName><cac:Country><cbc:IdentificationCode>DE</cbc:IdentificationCode></cac:Country></cac:PostalAddress>
    <cac:PartyLegalEntity><cbc:RegistrationName>` + xmlEscape(in.BuyerName) + `</cbc:RegistrationName></cac:PartyLegalEntity>
  </cac:Party></cac:AccountingCustomerParty>
  <cac:TaxTotal><cbc:TaxAmount currencyID="EUR">` + amt(in.Vat) + `</cbc:TaxAmount>
    <cac:TaxSubtotal><cbc:TaxableAmount currencyID="EUR">` + amt(in.Net) + `</cbc:TaxableAmount><cbc:TaxAmount currencyID="EUR">` + amt(in.Vat) + `</cbc:TaxAmount>
      <cac:TaxCategory><cbc:ID>` + cat + `</cbc:ID><cbc:Percent>` + pct + `</cbc:Percent><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:TaxCategory></cac:TaxSubtotal>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal><cbc:LineExtensionAmount currencyID="EUR">` + amt(in.Net) + `</cbc:LineExtensionAmount><cbc:TaxExclusiveAmount currencyID="EUR">` + amt(in.Net) + `</cbc:TaxExclusiveAmount><cbc:TaxInclusiveAmount currencyID="EUR">` + amt(in.Gross) + `</cbc:TaxInclusiveAmount><cbc:PayableAmount currencyID="EUR">` + amt(in.Gross) + `</cbc:PayableAmount></cac:LegalMonetaryTotal>
  <cac:InvoiceLine><cbc:ID>1</cbc:ID><cbc:InvoicedQuantity unitCode="C62">1</cbc:InvoicedQuantity><cbc:LineExtensionAmount currencyID="EUR">` + amt(in.Net) + `</cbc:LineExtensionAmount>
    <cac:Item><cbc:Name>` + xmlEscape(in.Item) + `</cbc:Name><cac:ClassifiedTaxCategory><cbc:ID>` + cat + `</cbc:ID><cbc:Percent>` + pct + `</cbc:Percent><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:ClassifiedTaxCategory></cac:Item>
    <cac:Price><cbc:PriceAmount currencyID="EUR">` + amt(in.Net) + `</cbc:PriceAmount></cac:Price></cac:InvoiceLine>
</ubl:Invoice>
`
	return []byte(x)
}
