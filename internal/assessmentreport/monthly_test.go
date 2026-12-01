package assessmentreport

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/xml"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestMonthlyTemplateAndExcel(t *testing.T) {
	results := []RecentResult{{EmployeeName: "Nama & Contoh", EmployeeNumber: "00123", PositionName: "Kasir", AverageScore: 4.25, Rating: "SESUAI STANDAR"}}
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	data := gin.H{"IsDashboard": true, "Report": Report{}, "Filter": Filter{}, "MonthlyFilter": MonthlyFilter{Period: "2026-12"}, "MonthlyResults": results, "MonthlyStores": []MonthlyOption{{ID: 1, Name: "Store A"}}, "MonthlyPositions": []MonthlyOption{{ID: 1, Name: "Kasir"}}}
	if err = renderer.Instance("assessment_report/index.html", data).Render(w); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "Penilaian terbaru") || !strings.Contains(w.Body.String(), "Laporan penilaian per bulan") {
		t.Fatal("monthly section missing")
	}
	book, err := monthlyWorkbook(results)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(book), int64(len(book)))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		dec := xml.NewDecoder(bytes.NewReader(body))
		for {
			_, err = dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if f.Name == "xl/worksheets/sheet1.xml" {
			found = true
			for _, text := range []string{"00123", "Nama &amp; Contoh", `<v>4.25</v>`} {
				if !bytes.Contains(body, []byte(text)) {
					t.Fatalf("Excel missing %s", text)
				}
			}
		}
	}
	if !found {
		t.Fatal("missing Excel worksheet")
	}
}

func TestMonthlyQueryBoundaries(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("requires MySQL temporary tables")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	queries := []string{
		`CREATE TEMPORARY TABLE trainee_assessments(id BIGINT PRIMARY KEY,employee_name VARCHAR(150),employee_number VARCHAR(50),trainee_position_name VARCHAR(150),department_name VARCHAR(150),store_name VARCHAR(150),store_id BIGINT,position_id BIGINT,department_id BIGINT,rubric_id BIGINT,training_month INT,assessment_date DATE,assessor_name VARCHAR(150),status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE trainee_assessment_results(assessment_id BIGINT,average_score DECIMAL(5,2),rating VARCHAR(150))`,
		`CREATE TEMPORARY TABLE trainee_assessment_rubrics(id BIGINT,name VARCHAR(150))`,
		`CREATE TEMPORARY TABLE stores(id BIGINT,name VARCHAR(150),status VARCHAR(20),deleted_at DATETIME NULL)`,
		`CREATE TEMPORARY TABLE positions(id BIGINT,name VARCHAR(150))`,
		`INSERT INTO stores VALUES(1,'Allowed','active',NULL),(2,'Forbidden','active',NULL)`,
		`INSERT INTO positions VALUES(1,'Kasir'),(2,'Security')`,
	}
	for _, q := range queries {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 20; i++ {
		store, position, date, status := 1, 1, "2026-12-01", "final"
		if i == 17 {
			store = 2
		}
		if i == 18 {
			date = "2027-01-01"
		}
		if i == 19 {
			date = "2026-11-30"
		}
		if i == 20 {
			status = "draft"
		}
		if i == 16 {
			position = 2
		}
		_, err = db.Exec(`INSERT INTO trainee_assessments VALUES(?,CONCAT('Nama ',?),CONCAT('NIP',?),'Jabatan','Bagian','Store',?,?,1,NULL,2,?,'SPV',?)`, i, i, i, store, position, date, status)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(`INSERT INTO trainee_assessment_results VALUES(?,4,'SESUAI STANDAR')`, i); err != nil {
			t.Fatal(err)
		}
	}
	ctx := storescope.With(context.Background(), storescope.Scope{IDs: []uint64{1}})
	service := NewService(NewRepository(db))
	filter := MonthlyFilter{Period: "2026-12"}
	rows, err := service.Monthly(ctx, Filter{}, filter)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 16 {
		t.Fatalf("expected all 16 authorized December final rows, got %d", len(rows))
	}
	filter.StoreID = 2
	rows, err = service.Monthly(ctx, Filter{}, filter)
	if err != nil || len(rows) != 0 {
		t.Fatal("foreign store selectable")
	}
	filter.StoreID = 1
	filter.PositionID = 2
	rows, err = service.Monthly(ctx, Filter{}, filter)
	if err != nil || len(rows) != 1 {
		t.Fatalf("position filter %d %v", len(rows), err)
	}
	filter.PositionID = 0
	filter.Search = "NIP12"
	rows, err = service.Monthly(ctx, Filter{}, filter)
	if err != nil || len(rows) != 1 || rows[0].EmployeeNumber != "NIP12" {
		t.Fatal("NIP search failed")
	}
	filter.Search = "Nama 16"
	rows, err = service.Monthly(ctx, Filter{}, filter)
	if err != nil || len(rows) != 1 {
		t.Fatal("name search failed")
	}
	stores, _, err := service.MonthlyOptions(ctx)
	if err != nil || len(stores) != 1 || stores[0].ID != 1 {
		t.Fatal("store option scope failed")
	}
}
