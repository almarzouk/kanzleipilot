// Package domain holds pure business rules without I/O: money, deadlines,
// DATEV formatting, embeddings and assessment checks.
package domain

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// FormatEUR renders cents in German notation, e.g. 123456 -> "1.234,56 €".
func FormatEUR(cents int64) string { return FormatAmount(cents) + " €" }

// FormatAmount renders cents as "1.234,56" (negative with leading minus).
func FormatAmount(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	euros := strconv.FormatInt(cents/100, 10)
	var b strings.Builder
	for i, r := range euros {
		if i > 0 && (len(euros)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	s := fmt.Sprintf("%s,%02d", b.String(), cents%100)
	if neg {
		return "-" + s
	}
	return s
}

// DatevAmount renders cents for DATEV CSV: no thousands separator, comma decimal, never negative.
func DatevAmount(cents int64) string {
	if cents < 0 {
		cents = -cents
	}
	return fmt.Sprintf("%d,%02d", cents/100, cents%100)
}

var ErrAmount = errors.New("invalid amount")

// ParseAmount accepts German ("1.234,56") and plain ("1234.56") notations and returns cents.
func ParseAmount(s string) (int64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(strings.ReplaceAll(s, "EUR", "")), "€"))
	if s == "" {
		return 0, ErrAmount
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	}
	parts := strings.SplitN(s, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, ErrAmount
	}
	var frac int64
	if len(parts) == 2 {
		f := parts[1]
		if len(f) > 2 || len(f) == 0 {
			return 0, ErrAmount
		}
		if len(f) == 1 {
			f += "0"
		}
		frac, err = strconv.ParseInt(f, 10, 64)
		if err != nil {
			return 0, ErrAmount
		}
	}
	v := whole*100 + frac
	if neg {
		v = -v
	}
	return v, nil
}

// VATFromGross splits a gross amount at the given rate (permille, e.g. 190 for 19 %),
// rounding the tax half away from zero.
func VATFromGross(grossCents int64, ratePermille int) (net, vat int64) {
	if ratePermille == 0 {
		return grossCents, 0
	}
	num := grossCents * int64(ratePermille)
	den := int64(1000 + ratePermille)
	vat = (2*num + den) / (2 * den)
	if grossCents < 0 {
		vat = -((2*(-num) + den) / (2 * den))
	}
	return grossCents - vat, vat
}

// VATOnNet computes tax on a net amount (rounded half up).
func VATOnNet(netCents int64, ratePermille int) int64 {
	return (netCents*int64(ratePermille) + 500) / 1000
}
