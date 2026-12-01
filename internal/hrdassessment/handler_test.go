package hrdassessment

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"mksiaga/internal/view"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPeriodValidation(t *testing.T) {
	for _, s := range []string{"2026-11", "2027-01"} {
		if !validPeriod(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "2026-13", "2026-1", "2026-11-01"} {
		if validPeriod(s) {
			t.Fatal(s)
		}
	}
}
func TestHRDTemplates(t *testing.T) {
	renderer, e := view.New("../../web/templates")
	if e != nil {
		t.Fatal(e)
	}
	a := Assessment{ID: 1, EmployeeID: 1, Name: "Contoh", Period: "2026-11", Status: "draft", Details: []Detail{{Category: "Terlambat", Condition: "1x", Percentage: sql.NullFloat64{Float64: 25, Valid: true}}, {Category: "HP", Sanction: true}}}
	data := gin.H{"Assessment": a, "Assessments": []Assessment{a}, "Categories": []Category{{ID: 1, Name: "Contoh", Selected: "1", Rules: []Rule{{ID: 1, Condition: "1x", Percentage: sql.NullFloat64{Float64: 25, Valid: true}}, {ID: 2, Condition: "SANKSI", Sanction: true}}}}, "Employees": []Employee{{ID: 1, Name: "Contoh"}}, "CSRFToken": "test"}
	data["Staff"] = []Assessment{a, {EmployeeID: 2, Name: "Belum diperiksa", Status: "unreviewed"}, {ID: 3, EmployeeID: 3, Name: "Tanpa pelanggaran", Status: "final"}}
	data["Period"] = "2026-11"
	data["ReportRows"] = []ReportRow{{Assessment: a}, {Assessment: Assessment{EmployeeID: 2, Name: "Belum diperiksa", Status: "unreviewed"}}, {Assessment: Assessment{ID: 3, Name: "Tanpa pelanggaran", Status: "final"}}}
	for _, page := range []string{"index", "form", "detail", "monthly", "report"} {
		w := httptest.NewRecorder()
		if e = renderer.Instance("hrdassessment/"+page+".html", data).Render(w); e != nil {
			t.Fatal(e)
		}
		if page == "report" {
			for _, expected := range []string{"25%", "Sanksi", "0%", "Belum diperiksa", "Tanpa pelanggaran", "Nilai awal"} {
				if !strings.Contains(w.Body.String(), expected) {
					t.Fatalf("report missing %q", expected)
				}
			}
		}
	}
	for _, status := range []string{"draft", "final"} {
		a.Status = status
		a.Details = nil
		data["Assessment"] = a
		data["CanManageHRD"] = true
		w := httptest.NewRecorder()
		if e = renderer.Instance("hrdassessment/detail.html", data).Render(w); e != nil {
			t.Fatal(e)
		}
		expected := "Pemeriksaan masih draft"
		if status == "final" {
			expected = "tidak ada pelanggaran, potongan 0%"
		}
		if !strings.Contains(w.Body.String(), expected) {
			t.Fatalf("missing review status %s", status)
		}
		if !strings.Contains(w.Body.String(), "Edit penilaian") {
			t.Fatalf("missing edit action for %s", status)
		}
	}
	data["CanManageHRD"] = false
	w := httptest.NewRecorder()
	if e = renderer.Instance("hrdassessment/detail.html", data).Render(w); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(w.Body.String(), "Edit penilaian") {
		t.Fatal("edit action shown without manage permission")
	}
}
func TestMasterDatabaseReadOnly(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("requires database for read-only verification")
	}
	db, e := sql.Open("mysql", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	h := NewHandler("", db, nil)
	cats, e := h.categories(c)
	if e != nil {
		t.Fatal(e)
	}
	if len(cats) < 15 {
		t.Fatalf("expected imported categories: %d", len(cats))
	}
	sanctions := 0
	for _, cat := range cats {
		for _, r := range cat.Rules {
			if r.Sanction {
				sanctions++
				if r.Percentage.Valid {
					t.Fatal("sanction converted into percentage")
				}
			}
		}
	}
	if sanctions == 0 {
		t.Fatal("missing sanction")
	}
}
