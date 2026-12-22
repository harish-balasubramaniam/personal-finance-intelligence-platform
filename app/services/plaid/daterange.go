package plaid

import (
	"fmt"
	"strings"
	"time"
)

// ParseUTCDate parses YYYY-MM-DD as midnight UTC.
func ParseUTCDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("date is required")
	}
	t, err := time.ParseInLocation("2006-01-02", value, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (expected YYYY-MM-DD): %w", value, err)
	}
	return t, nil
}

// InclusiveDateRange returns whether candidate (date-only UTC) falls within [from, to] inclusive.
func InclusiveDateRange(candidate, from, to time.Time) bool {
	cd := candidate.UTC().Truncate(24 * time.Hour)
	fd := from.UTC().Truncate(24 * time.Hour)
	td := to.UTC().Truncate(24 * time.Hour)
	return !cd.Before(fd) && !cd.After(td)
}