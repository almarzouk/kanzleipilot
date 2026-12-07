package domain

import (
	"testing"
	"time"
)

func d(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestFormatAndParseAmount(t *testing.T) {
	fmtTests := map[int64]string{0: "0,00", 5: "0,05", 123456: "1.234,56", -100000099: "-1.000.000,99"}
	for in, want := range fmtTests {
		if got := FormatAmount(in); got != want {
			t.Errorf("FormatAmount(%d) = %q, want %q", in, got, want)
		}
	}
	parseTests := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"1.234,56", 123456, true}, {"1234.56", 123456, true}, {"84,2", 8420, true}, {"12 €", 1200, true},
		{"-3,99 EUR", -399, true}, {"", 0, false}, {"1,234", 0, false}, {"abc", 0, false},
	}
	for _, tt := range parseTests {
		got, err := ParseAmount(tt.in)
		if (err == nil) != tt.ok || (tt.ok && got != tt.want) {
			t.Errorf("ParseAmount(%q) = %d, %v", tt.in, got, err)
		}
	}
	if DatevAmount(-123456) != "1234,56" {
		t.Error("DatevAmount")
	}
}

func TestVAT(t *testing.T) {
	tests := []struct {
		gross    int64
		rate     int
		net, vat int64
	}{{11900, 190, 10000, 1900}, {10700, 70, 10000, 700}, {8420, 190, 7076, 1344}, {500, 0, 500, 0}}
	for _, tt := range tests {
		n, v := VATFromGross(tt.gross, tt.rate)
		if n != tt.net || v != tt.vat {
			t.Errorf("VATFromGross(%d,%d) = %d/%d want %d/%d", tt.gross, tt.rate, n, v, tt.net, tt.vat)
		}
	}
	if VATOnNet(10000, 190) != 1900 {
		t.Error("VATOnNet")
	}
}

func TestHolidaysAndWorkdays(t *testing.T) {
	holidays := []string{"2026-01-01", "2026-04-03", "2026-04-06", "2026-05-01", "2026-05-14", "2026-05-25", "2026-10-03", "2026-12-25", "2026-12-26"}
	for _, h := range holidays {
		if !IsNationalHoliday(d(h)) {
			t.Errorf("%s should be a holiday", h)
		}
	}
	if IsNationalHoliday(d("2026-04-07")) {
		t.Error("2026-04-07 is not a holiday")
	}
	tests := map[string]string{
		"2026-03-07": "2026-03-09", // Saturday -> Monday
		"2026-04-03": "2026-04-07", // Good Friday -> Tuesday after Easter Monday
		"2026-03-10": "2026-03-10",
	}
	for in, want := range tests {
		if got := NextWorkday(d(in)); !got.Equal(d(want)) {
			t.Errorf("NextWorkday(%s) = %s, want %s", in, got.Format("2006-01-02"), want)
		}
	}
}

func TestObjectionDeadline(t *testing.T) {
	tests := []struct{ issued, notified, due string }{
		// Posted Wed 2026-03-04 -> 4th day Sun 08.03 -> Mon 09.03; one month -> Thu 09.04.
		{"2026-03-04", "2026-03-09", "2026-04-09"},
		// Posted Mon 2026-01-26 -> Fri 30.01; one month -> 28.02 is Saturday -> Mon 02.03.
		{"2026-01-26", "2026-01-30", "2026-03-02"},
		// Before 2025 the three-day rule applies: Mon 2024-11-04 -> Thu 07.11 -> Sat 07.12 -> Mon 09.12.
		{"2024-11-04", "2024-11-07", "2024-12-09"},
	}
	for _, tt := range tests {
		n := NotificationDate(d(tt.issued))
		if !n.Equal(d(tt.notified)) {
			t.Errorf("NotificationDate(%s) = %s want %s", tt.issued, n.Format("2006-01-02"), tt.notified)
		}
		if due := ObjectionDeadline(n); !due.Equal(d(tt.due)) {
			t.Errorf("ObjectionDeadline(%s) = %s want %s", tt.notified, due.Format("2006-01-02"), tt.due)
		}
	}
	// 31 Jan + 1 month clamps to end of February.
	if got := addMonthClamped(d("2026-01-31"), 1); !got.Equal(d("2026-02-28")) {
		t.Errorf("clamp = %s", got)
	}
}

func TestVATReturnAndAnnualDue(t *testing.T) {
	if got := VATReturnDue(d("2026-02-28"), false); !got.Equal(d("2026-03-10")) {
		t.Errorf("UStVA Feb = %s", got)
	}
	if got := VATReturnDue(d("2026-02-28"), true); !got.Equal(d("2026-04-10")) {
		t.Errorf("UStVA Feb DFV = %s", got)
	}
	// 10.01.2026 is a Saturday.
	if got := VATReturnDue(d("2025-12-31"), false); !got.Equal(d("2026-01-12")) {
		t.Errorf("UStVA Dec = %s", got)
	}
	tests := map[int]string{2024: "2026-04-30", 2025: "2027-03-01", 2026: "2028-02-29"}
	for y, want := range tests {
		if got := AnnualReturnDue(y); !got.Equal(d(want)) {
			t.Errorf("AnnualReturnDue(%d) = %s want %s", y, got.Format("2006-01-02"), want)
		}
	}
	if VATPeriodLabel(d("2026-06-30"), true) != "Q2/2026" || VATPeriodLabel(d("2026-03-31"), false) != "03/2026" {
		t.Error("labels")
	}
}
