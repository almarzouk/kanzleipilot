package domain

import (
	"fmt"
	"time"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// easter computes Easter Sunday (Anonymous Gregorian algorithm).
func easter(y int) time.Time {
	a := y % 19
	b := y / 100
	c := y % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1
	return date(y, time.Month(month), day)
}

// IsNationalHoliday reports the public holidays observed in every German state.
// State-specific holidays are not included.
func IsNationalHoliday(t time.Time) bool {
	t = date(t.Year(), t.Month(), t.Day())
	y := t.Year()
	e := easter(y)
	fixed := []time.Time{date(y, 1, 1), date(y, 5, 1), date(y, 10, 3), date(y, 12, 25), date(y, 12, 26)}
	moving := []time.Time{e.AddDate(0, 0, -2), e.AddDate(0, 0, 1), e.AddDate(0, 0, 39), e.AddDate(0, 0, 50)}
	for _, h := range append(fixed, moving...) {
		if h.Equal(t) {
			return true
		}
	}
	return false
}

// NextWorkday applies § 108 Abs. 3 AO: a period ending on a Saturday, Sunday or
// public holiday ends on the next working day.
func NextWorkday(t time.Time) time.Time {
	t = date(t.Year(), t.Month(), t.Day())
	for t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || IsNationalHoliday(t) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// addMonthClamped adds months; if the target month is shorter the period ends on its last day (§ 188 Abs. 3 BGB).
func addMonthClamped(t time.Time, months int) time.Time {
	first := date(t.Year(), t.Month(), 1).AddDate(0, months, 0)
	last := first.AddDate(0, 1, -1).Day()
	d := t.Day()
	if d > last {
		d = last
	}
	return date(first.Year(), first.Month(), d)
}

// NotificationDate is the deemed date of notification for a notice sent by post:
// the fourth day after posting (§ 122 Abs. 2 Nr. 1 AO in the version since 1 Jan 2025;
// three days before), moved to the next working day if needed.
func NotificationDate(issued time.Time) time.Time {
	days := 4
	if issued.Before(date(2025, 1, 1)) {
		days = 3
	}
	return NextWorkday(issued.AddDate(0, 0, days))
}

// ObjectionDeadline is one month after notification (§ 355 AO), moved to the next working day.
func ObjectionDeadline(notified time.Time) time.Time {
	return NextWorkday(addMonthClamped(notified, 1))
}

// VATReturnDue is the due date of an advance VAT return for a period ending in periodEnd's month:
// the 10th of the following month, one month later with Dauerfristverlängerung (§ 18 UStG, § 46 UStDV).
func VATReturnDue(periodEnd time.Time, permanentExtension bool) time.Time {
	m := 1
	if permanentExtension {
		m = 2
	}
	d := date(periodEnd.Year(), periodEnd.Month(), 10).AddDate(0, m, 0)
	return NextWorkday(d)
}

// AnnualReturnDue is the filing deadline for an annual return prepared by a tax advisor.
// § 149 Abs. 3 AO with the transitional extensions of Art. 97 § 36 EGAO:
// 2022 -> 31.07.2024, 2023 -> 31.05.2025, 2024 -> 30.04.2026, from 2025 -> end of February of the second following year.
func AnnualReturnDue(taxYear int) time.Time {
	var d time.Time
	switch taxYear {
	case 2022:
		d = date(2024, 7, 31)
	case 2023:
		d = date(2025, 5, 31)
	case 2024:
		d = date(2026, 4, 30)
	default:
		d = date(taxYear+2, 3, 1).AddDate(0, 0, -1)
	}
	return NextWorkday(d)
}

// VATPeriodLabel renders the label used for UStVA deadlines.
func VATPeriodLabel(periodEnd time.Time, quarterly bool) string {
	if quarterly {
		return fmt.Sprintf("Q%d/%d", (int(periodEnd.Month())-1)/3+1, periodEnd.Year())
	}
	return fmt.Sprintf("%02d/%d", int(periodEnd.Month()), periodEnd.Year())
}
