package service

import (
	"bytes"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// Date is a calendar date exchanged as "YYYY-MM-DD" (time.Time alone would
// require a full RFC 3339 timestamp in JSON).
type Date struct{ time.Time }

func NewDate(t time.Time) Date { return Date{dateOnly(t)} }

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Format("2006-01-02") + `"`), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		d.Time = time.Time{}
		return nil
	}
	s := string(bytes.Trim(b, `"`))
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		if t, err = time.Parse(time.RFC3339, s); err != nil {
			return invalid("date", "Ungültiges Datum (JJJJ-MM-TT).")
		}
	}
	d.Time = dateOnly(t)
	return nil
}

// Schema tells huma to document and validate the field as a date string.
func (Date) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Format: "date", Examples: []any{"2026-03-31"}}
}

// ptr converts an optional Date to an optional time.Time.
func (d *Date) ptr() *time.Time {
	if d == nil || d.IsZero() {
		return nil
	}
	t := d.Time
	return &t
}
