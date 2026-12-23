package hrdassessment

import (
	"testing"
	"time"
)

func TestIndexPeriodDefaultsToCurrentJakartaMonth(t *testing.T) {
	// It is already January in Jakarta while UTC is still in December.
	now := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ raw, want string }{{"", "2027-01"}, {"2026-11", "2026-11"}, {"all", "all"}} {
		if got := indexPeriod(tc.raw, now); got != tc.want {
			t.Fatalf("period %q: got %q want %q", tc.raw, got, tc.want)
		}
	}
}
