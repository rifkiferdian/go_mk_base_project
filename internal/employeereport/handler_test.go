package employeereport

import (
	"context"
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestGroupByPositionKeepsTimeline(t *testing.T) {
	items := []Assessment{{ID: 1, Position: "Kasir", Department: "Operational", Month: 2, Average: 4}, {ID: 2, Position: "Cooking", Department: "Operational", Month: 1, Average: 3}, {ID: 3, Position: "Kasir", Department: "Operational", Month: 8, Average: 4.5}}
	groups := groupByPosition(items)
	if len(groups) != 2 || len(groups[0].Assessments) != 2 || groups[0].Change != 0.5 || groups[0].Assessments[1].Month != 8 {
		t.Fatalf("incorrect position timelines: %+v", groups)
	}
}
func TestTemplates(t *testing.T) {
	renderer, e := view.New("../../web/templates")
	if e != nil {
		t.Fatal(e)
	}
	a := Assessment{ID: 1, Date: "2026-11-27", Calendar: "2026-11", Position: "COOKING", Period: "Bulan 5-6", Month: 8, Average: 4, Details: []Detail{{Question: "Contoh", Score: sql.NullInt64{Int64: 4, Valid: true}}}}
	data := gin.H{"Employee": Employee{ID: 1, Name: "Contoh", Status: "trainee"}, "Employees": []Employee{{ID: 1, Name: "Contoh", Status: "trainee"}}, "Positions": groupByPosition([]Assessment{a}), "AssessmentCount": 1}
	for _, page := range []string{"index", "detail"} {
		w := httptest.NewRecorder()
		if e = renderer.Instance("employeereport/"+page+".html", data).Render(w); e != nil {
			t.Fatal(e)
		}
	}
	data["CanHRDReport"] = true
	data["GeneralTab"] = true
	data["GeneralYear"] = 2026
	data["GeneralYears"] = []int{2026, 2025}
	data["GeneralMonths"] = []GeneralMonth{
		{Label: "Desember 2026", Status: "unreviewed"},
		{ID: 1, Label: "November 2026", Status: "final", Percentage: 25, Findings: []GeneralFinding{{Category: "Seragam", Percentage: sql.NullFloat64{Valid: true, Float64: 25}}}},
		{ID: 2, Label: "Oktober 2026", Status: "draft", Sanctions: 1, Findings: []GeneralFinding{{Category: "HP", Sanction: true}}},
	}
	w := httptest.NewRecorder()
	if e = renderer.Instance("employeereport/detail.html", data).Render(w); e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"Nilai Khusus", "Nilai Umum", "Desember 2026", "Belum diperiksa", "25%", "Sanksi"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(w.Body.String(), "data-employee-chart") {
		t.Fatal("special chart rendered in general tab")
	}
}
func TestDatabaseReadOnly(t *testing.T) {
	dsn := os.Getenv("TEST_EMPLOYEE_REPORT_DSN")
	if dsn == "" {
		t.Skip("requires read-only database check")
	}
	db, e := sql.Open("mysql", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := NewHandler("", db, nil)
	employees, e := h.employees(storescope.With(context.Background(), storescope.Scope{All: true}), 0, true)
	if e != nil {
		t.Fatal(e)
	}
	if len(employees) > 0 {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(storescope.Key, storescope.Scope{All: true})
		c.Request = httptest.NewRequest("GET", "/reports/employees/1?tab=general", nil)
		if e = h.generalReport(c, employees[0].ID, gin.H{}); e != nil {
			t.Fatal(e)
		}
		if _, e = h.assessments(storescope.With(context.Background(), storescope.Scope{All: true}), employees[0].ID, 0, true); e != nil {
			t.Fatal(e)
		}
	}
	denied, e := h.employees(storescope.With(context.Background(), storescope.Scope{All: true}), 0, false)
	if e != nil {
		t.Fatal(e)
	}
	if len(denied) != 0 {
		t.Fatal("unknown user can see employees")
	}
	rows, e := db.Query("SELECT DISTINCT trainee_employee_id FROM trainee_assessments WHERE status='final' LIMIT 5")
	if e != nil {
		t.Fatal(e)
	}
	var ids []uint64
	for rows.Next() {
		var id uint64
		if e = rows.Scan(&id); e != nil {
			t.Fatal(e)
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		if _, e = h.assessments(storescope.With(context.Background(), storescope.Scope{All: true}), id, 0, true); e != nil {
			t.Fatal(e)
		}
		denied, e := h.assessments(storescope.With(context.Background(), storescope.Scope{All: true}), id, 0, false)
		if e != nil {
			t.Fatal(e)
		}
		if len(denied) != 0 {
			t.Fatal("unknown user can see results")
		}
	}
}
