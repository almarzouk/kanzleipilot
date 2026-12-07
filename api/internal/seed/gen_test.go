package seed

import (
	"regexp"
	"testing"

	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

func TestGeneratedIdentifiersAreValid(t *testing.T) {
	g := newGen(1)
	re := regexp.MustCompile(`^DE\d{9}$`)
	for i := 0; i < 500; i++ {
		if v := g.vatID(); !re.MatchString(v) {
			t.Fatalf("vat id %q", v)
		}
		if iban := g.iban(); !service.ValidIBAN(iban) {
			t.Fatalf("iban %q fails checksum", iban)
		}
	}
}

func TestKnownVATCheckDigit(t *testing.T) {
	// DE136695976 is the commonly cited valid example for the MOD 11,10 scheme.
	d := "13669597"
	p := 10
	for _, c := range d {
		s := (int(c-'0') + p) % 10
		if s == 0 {
			s = 10
		}
		p = (2 * s) % 11
	}
	if (11-p)%10 != 6 {
		t.Fatalf("check digit %d", (11-p)%10)
	}
}

func TestInvoiceRendering(t *testing.T) {
	in := invoice{SupplierName: "Rheintank Energie GmbH", SupplierStreet: "Industriestraße 14", SupplierCity: "50735 Köln", SupplierVat: "DE136695976",
		BuyerName: "Bäckerei Hoffmann GmbH", BuyerStreet: "Hauptstraße 1", BuyerCity: "50667 Köln", No: "RHE-2611-0042", Item: "Kraftstoff & Öl <Diesel>",
		VatPermille: 190, Net: 10000, Vat: 1900, Gross: 11900}
	if b := invoicePDF(in); len(b) < 800 || string(b[:5]) != "%PDF-" {
		t.Fatalf("pdf invalid (%d bytes)", len(b))
	}
	x := string(xrechnungUBL(in))
	for _, want := range []string{"<cbc:PayableAmount currencyID=\"EUR\">119.00</cbc:PayableAmount>", "Kraftstoff &amp; Öl &lt;Diesel&gt;", "xrechnung_3.0"} {
		if !regexp.MustCompile(regexp.QuoteMeta(want)).MatchString(x) {
			t.Fatalf("xml lacks %q", want)
		}
	}
	for _, a := range accounts {
		if skr04(a.SKR03) != a.SKR04 {
			t.Fatalf("mapping %s", a.SKR03)
		}
	}
}
