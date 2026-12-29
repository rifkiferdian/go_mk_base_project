package employee

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestEmployeeHistoryDateBoundaries(t *testing.T) {
	for _, tc := range []struct{ start, end, want string }{
		{"2026-01-01", "", "Aktif"},
		{"2026-01-01", "2026-12-29", "Aktif"},
		{"2026-01-01", "2027-04-30", "Aktif"},
		{"2026-01-01", "2026-12-28", "Selesai"},
		{"2026-12-30", "", "Terjadwal"},
	} {
		if got := historyState(tc.start, tc.end, "2026-12-29"); got != tc.want {
			t.Fatalf("%s..%s: %s", tc.start, tc.end, got)
		}
	}
}

func TestEmployeeDetailTemplate(t *testing.T) {
	r, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	detail := EmployeeDetail{Employee: Employee{Name: "Staff Contoh", EmployeeNumber: "TEST123", Status: "active", Address: "<script>alert(1)</script>"}, Placements: []PlacementHistory{{Assignment: Assignment{PositionName: "Kasir", StoreName: "Store Contoh", StartedAt: "2026-01-01"}, State: "Aktif"}}, Supervisors: []SupervisorHistory{{ReportingLine: ReportingLine{SupervisorName: "Atasan Lama", EndedAt: "2026-12-01"}, State: "Selesai"}, {ReportingLine: ReportingLine{SupervisorName: "Atasan Baru", EndedAt: "2027-04-30"}, State: "Aktif"}}}
	for _, item := range []EmployeeDetail{detail, {Employee: Employee{Name: "Tanpa riwayat"}}} {
		w := httptest.NewRecorder()
		if err = r.Instance("employee/detail.html", map[string]any{"Detail": item}).Render(w); err != nil {
			t.Fatal(err)
		}
		body := w.Body.String()
		if strings.Contains(body, "<script>alert(1)</script>") {
			t.Fatal("biography must be escaped")
		}
		for _, label := range []string{"Biodata", "Riwayat penempatan", "Riwayat atasan", item.Employee.Name} {
			if !strings.Contains(body, label) {
				t.Fatal("missing", label)
			}
		}
		if len(item.Supervisors) > 0 {
			for _, label := range []string{"Atasan Lama", "Atasan Baru", "2027-04-30", "Store Contoh", "Kasir"} {
				if !strings.Contains(body, label) {
					t.Fatal("missing history field", label)
				}
			}
		}
	}
}

func TestEmployeeDetailReadOnlyScope(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("set TEST_HRD_DSN for read-only detail checks")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NewRepository(db)
	ctx := storescope.With(context.Background(), storescope.Scope{All: true})
	items, err := r.Employees(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Skip("no employees")
	}
	detail, err := r.EmployeeDetail(ctx, items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Employee.ID != items[0].ID {
		t.Fatal("wrong employee")
	}
	for i := 1; i < len(detail.Placements); i++ {
		if detail.Placements[i-1].StartedAt < detail.Placements[i].StartedAt {
			t.Fatal("placements must be newest first")
		}
	}
	if _, err = r.EmployeeDetail(context.Background(), items[0].ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("missing scope exposed detail", err)
	}
	if len(detail.Placements) > 0 {
		blocked := storescope.With(context.Background(), storescope.Scope{IDs: []uint64{999999999}})
		if _, err = r.EmployeeDetail(blocked, items[0].ID); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("foreign store exposed detail", err)
		}
	}
}
