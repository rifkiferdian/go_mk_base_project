package employee

import (
	"testing"
	"time"
)

func TestWorkingMonth(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.FixedZone("WIB", 7*60*60))
	for _, tt := range []struct {
		name, start, end string
		want             int
	}{
		{"same month", "2026-12-01", "", 1},
		{"after cutoff counts next month", "2026-11-30", "", 1},
		{"year boundary", "2025-12-31", "", 12},
		{"finished", "2026-08-15", "2026-10-01", 3},
		{"future end", "2026-08-15", "2027-01-01", 5},
		{"future start", "2026-12-20", "", 0},
		{"on cutoff", "2026-11-15", "", 2},
		{"day after cutoff", "2026-11-16", "", 1},
		{"before first counted month", "2026-12-16", "", 0},
		{"finished before first counted month", "2026-11-20", "2026-11-30", 0},
		{"missing start", "", "", 0},
		{"end before start", "2026-08-15", "2026-07-01", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := workingMonth(tt.start, tt.end, now); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
