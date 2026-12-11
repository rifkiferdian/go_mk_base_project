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
		{"calendar month regardless of day", "2026-11-30", "", 2},
		{"year boundary", "2025-12-31", "", 13},
		{"finished", "2026-08-15", "2026-10-01", 3},
		{"future end", "2026-08-15", "2027-01-01", 5},
		{"future start", "2026-12-20", "", 0},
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
