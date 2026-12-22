package plaid

import (
	"testing"
	"time"
)

func TestInclusiveDateRange(t *testing.T) {
	from := time.Date(2026, 11, 1, 15, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	mid, _ := ParseUTCDate("2026-11-15")
	edge, _ := ParseUTCDate("2026-11-30")
	before, _ := ParseUTCDate("2026-10-31")
	after, _ := ParseUTCDate("2026-12-01")

	if !InclusiveDateRange(mid, from, to) {
		t.Fatal("expected mid November in range")
	}
	if !InclusiveDateRange(edge, from, to) {
		t.Fatal("expected end edge in range")
	}
	if InclusiveDateRange(before, from, to) {
		t.Fatal("expected October out of range")
	}
	if InclusiveDateRange(after, from, to) {
		t.Fatal("expected December out of range")
	}
}