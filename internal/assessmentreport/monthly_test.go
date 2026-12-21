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
	"mksiaga/internal/auth"
	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestMonthlyTemplateAndExcel(t *testing.T) {
	results := []RecentResult{
		{ID: 12, EmployeeName: "Nama & Contoh", EmployeeNumber: "00123", PositionName: "Kasir", AverageScore: 4.25, Rating: "SESUAI STANDAR"},
		{EmployeeName: "Belum Ada Penilaian", EmployeeNumber: "00124", Pending: true},
		{EmployeeName: "Masih Draft", EmployeeNumber: "00125", Pending: true, Draft: true},
	}
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	data := gin.H{"IsDashboard": true, "Report": Report{}, "Filter": Filter{}, "MonthlyFilter": MonthlyFilter{Period: "2026-07"}, "MonthlyPeriodLabel": "Juli 2026", "MonthlyResults": results, "MonthlyStores": []MonthlyOption{{ID: 1, Name: "Store A"}}, "MonthlyPositions": []MonthlyOption{{ID: 1, Name: "Kasir"}}}
	if err = renderer.Instance("assessment_report/index.html", data).Render(w); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "Penilaian terbaru") || !strings.Contains(w.Body.String(), "Rekap staff · Juli 2026") {
		t.Fatal("monthly section missing")
	}
	if !strings.Contains(w.Body.String(), "/reports/trainee-assessments/12/print") || strings.Contains(w.Body.String(), "/reports/trainee-assessments/0/print") {
		t.Fatal("print links must reference saved final assessments only")
	}
	for _, text := range []string{"Belum Ada Penilaian", "Masih Draft", "Belum dinilai", `data-filter-status="unreviewed"`, `data-filter-status="draft"`, `data-filter-status="final"`} {
		if !strings.Contains(w.Body.String(), text) {
			t.Fatalf("monthly report missing %s", text)
		}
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
			for _, text := range []string{"00123", "Nama &amp; Contoh", `<v>4.25</v>`, "Belum dinilai", "Draft - belum final", `autoFilter ref="A1:M4"`} {
				if !bytes.Contains(body, []byte(text)) {
					t.Fatalf("Excel missing %s", text)
				}
			}
			for _, cell := range []string{`<c r="J3"><v>`, `<c r="J4"><v>`} {
				if bytes.Contains(body, []byte(cell)) {
					t.Fatal("pending assessment exported as a numeric score")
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
		`CREATE TEMPORARY TABLE trainee_assessments(id BIGINT PRIMARY KEY,employee_name VARCHAR(150),employee_number VARCHAR(50),trainee_position_name VARCHAR(150),department_name VARCHAR(150),store_name VARCHAR(150),store_id BIGINT,position_id BIGINT,department_id BIGINT,rubric_id BIGINT,training_month INT,assessment_date DATE,assessor_name VARCHAR(150),status VARCHAR(20),trainee_employee_id BIGINT)`,
		`CREATE TEMPORARY TABLE trainee_assessment_results(assessment_id BIGINT,average_score DECIMAL(5,2),rating VARCHAR(150),special_deduction_reason VARCHAR(500))`,
		`CREATE TEMPORARY TABLE trainee_assessment_rubrics(id BIGINT,name VARCHAR(150),position_id BIGINT,department_id BIGINT)`,
		`CREATE TEMPORARY TABLE stores(id BIGINT,name VARCHAR(150),status VARCHAR(20),deleted_at DATETIME NULL)`,
		`CREATE TEMPORARY TABLE positions(id BIGINT,name VARCHAR(150),job_level_id BIGINT)`,
		`CREATE TEMPORARY TABLE job_levels(id BIGINT,code VARCHAR(50))`,
		`CREATE TEMPORARY TABLE employees(id BIGINT,employee_number VARCHAR(50),name VARCHAR(150),status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE departments(id BIGINT,name VARCHAR(150))`,
		`CREATE TEMPORARY TABLE employee_assignments(id BIGINT,employee_id BIGINT,position_id BIGINT,department_id BIGINT,store_id BIGINT,started_at DATE,ended_at DATE NULL)`,
		`INSERT INTO stores VALUES(1,'Allowed','active',NULL),(2,'Forbidden','active',NULL)`,
		`INSERT INTO positions VALUES(1,'Kasir',1),(2,'Security',1),(3,'Jabatan Baru',1),(4,'Manager',2)`,
		`INSERT INTO job_levels VALUES(1,'staff'),(2,'manager')`,
		`INSERT INTO departments VALUES(1,'Bagian')`,
		`INSERT INTO employees VALUES(1,'NIP1','Nama 1','active'),(20,'NIP20','Nama 20','active'),(21,'NIP21','Belum Dinilai','active'),(22,'NIP22','Toko Lain','active'),(23,'NIP23','Nonaktif','inactive'),(24,'NIP24','Manager','active'),(25,'NIP25','Belum Mulai','active'),(26,'NIP26','Jabatan Baru','active')`,
		`INSERT INTO employee_assignments VALUES(1,1,1,1,1,'2026-12-01',NULL),(20,20,1,1,1,'2026-12-01',NULL),(21,21,1,1,1,'2026-12-01',NULL),(22,22,1,1,2,'2026-12-01',NULL),(23,23,1,1,1,'2026-12-01',NULL),(24,24,4,1,1,'2026-12-01',NULL),(25,25,1,1,1,'2027-01-01',NULL),(26,26,3,1,1,'2026-12-01',NULL)`,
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
		_, err = db.Exec(`INSERT INTO trainee_assessments VALUES(?,CONCAT('Nama ',?),CONCAT('NIP',?),'Jabatan','Bagian','Store',?,?,1,NULL,2,?,'SPV',?,?)`, i, i, i, store, position, date, status, i)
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
	if len(rows) != 19 {
		t.Fatalf("expected 16 authorized final rows and 3 pending staff, got %d", len(rows))
	}
	pending, drafts := 0, 0
	for _, row := range rows {
		if row.Pending {
			pending++
		}
		if row.Draft {
			drafts++
		}
	}
	if pending != 3 || drafts != 1 {
		t.Fatalf("pending=%d drafts=%d", pending, drafts)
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
	_, positions, err := service.MonthlyOptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foundNewPosition := false
	for _, position := range positions {
		foundNewPosition = foundNewPosition || position.ID == 3
	}
	if !foundNewPosition {
		t.Fatal("position without final assessments missing from options")
	}
	if _, err = db.Exec(`INSERT INTO trainee_assessment_rubrics VALUES(7,'Periode Kasir',1,1)`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE trainee_assessments SET rubric_id=7 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	rows, err = service.Monthly(ctx, Filter{RubricID: 7}, MonthlyFilter{Period: "2026-12"})
	if err != nil || len(rows) != 3 {
		t.Fatalf("rubric should include matching final and two eligible pending staff: %d %v", len(rows), err)
	}
	rows, err = service.Monthly(ctx, Filter{DepartmentID: 2}, MonthlyFilter{Period: "2026-12"})
	if err != nil || len(rows) != 0 {
		t.Fatal("department filter exposed unmatched rows")
	}
	rows, err = service.Monthly(context.Background(), Filter{}, MonthlyFilter{Period: "2026-12"})
	if err != nil || len(rows) != 0 {
		t.Fatal("missing authorization scope exposed rows")
	}
	for _, query := range []string{
		`CREATE TEMPORARY TABLE users(id BIGINT,employee_id BIGINT)`,
		`CREATE TEMPORARY TABLE employee_reporting_lines(supervisor_assignment_id BIGINT,employee_assignment_id BIGINT,ended_at DATE NULL)`,
		`INSERT INTO users VALUES(100,100),(200,200)`,
		`INSERT INTO employee_assignments VALUES(100,100,4,1,1,'2026-01-01',NULL),(200,200,4,1,1,'2026-01-01',NULL)`,
		`INSERT INTO employee_reporting_lines VALUES(100,1,NULL),(100,20,NULL),(100,21,NULL),(100,26,'2026-11-30'),(200,26,NULL)`,
	} {
		if _, err = db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	spvCtx := reportContext(ctx, auth.SessionUser{ID: "100", RoleName: "supervisor"})
	rows, err = service.Monthly(spvCtx, Filter{}, MonthlyFilter{Period: "2026-12"})
	if err != nil || len(rows) != 3 {
		t.Fatalf("expected own final, draft and unreviewed subordinate: %d %v", len(rows), err)
	}
	for _, row := range rows {
		if row.EmployeeNumber != "NIP1" && row.EmployeeNumber != "NIP20" && row.EmployeeNumber != "NIP21" {
			t.Fatalf("SPV saw another supervisor's subordinate: %+v", row)
		}
	}
	rows, err = service.Monthly(spvCtx, Filter{}, MonthlyFilter{Period: "2026-12", Search: "NIP26"})
	if err != nil || len(rows) != 0 {
		t.Fatal("search bypassed subordinate restriction")
	}
	_, positions, err = service.MonthlyOptions(spvCtx)
	if err != nil || len(positions) != 1 || positions[0].ID != 1 {
		t.Fatalf("SPV position options exposed other employees: %+v %v", positions, err)
	}
	recent, err := service.repository.Recent(spvCtx, Filter{})
	if err != nil || len(recent) != 1 || recent[0].EmployeeNumber != "NIP1" {
		t.Fatalf("recent reports escaped SPV restriction: %+v %v", recent, err)
	}
	missingCtx := reportContext(ctx, auth.SessionUser{ID: "999", RoleName: "supervisor"})
	rows, err = service.Monthly(missingCtx, Filter{}, MonthlyFilter{Period: "2026-12"})
	if err != nil || len(rows) != 0 {
		t.Fatal("SPV without subordinates saw data")
	}
	for _, query := range []string{
		`ALTER TABLE trainee_assessment_rubrics ADD COLUMN month_from INT DEFAULT 1, ADD COLUMN month_to INT NULL, ADD COLUMN is_active INT DEFAULT 1`,
		`CREATE TEMPORARY TABLE trainee_assessment_details(assessment_id BIGINT,aspect_name VARCHAR(100),weight DECIMAL(5,2),score INT,criterion_id BIGINT)`,
		`INSERT INTO trainee_assessment_details VALUES(1,'Layanan',1,4,1),(2,'Layanan',1,1,1)`,
	} {
		if _, err = db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	report, err := service.ReportWithFilter(spvCtx, Filter{})
	if err != nil || report.Summary.AssessmentCount != 1 || report.Summary.TraineeCount != 1 || len(report.Aspects) != 1 || report.Aspects[0].Average != 4 {
		t.Fatalf("summary/analytics leaked another employee: %+v %v", report, err)
	}
	departments, rubrics, err := service.FilterOptions(spvCtx)
	if err != nil || len(departments) != 1 || len(rubrics) != 1 {
		t.Fatalf("SPV filter options failed: %+v %+v %v", departments, rubrics, err)
	}
	adminCtx := reportContext(ctx, auth.SessionUser{ID: "100", RoleName: "supervisor,superadmin"})
	summary, err := service.repository.Summary(adminCtx, Filter{})
	if err != nil || summary.AssessmentCount <= 1 {
		t.Fatalf("superadmin access was restricted to subordinates: %+v %v", summary, err)
	}
}
