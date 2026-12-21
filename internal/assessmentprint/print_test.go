package assessmentprint

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"mksiaga/internal/config"
	"mksiaga/internal/database"
	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestPrintTemplate(t *testing.T) {
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	f := Form{ID: 7, Name: "Nama <script>unsafe</script>", Number: "0001", Month: 2, Notes: "Catatan lengkap\nBaris kedua", Rating: "Sesuai Standar", Average: 4.5, Aspects: []Aspect{{Name: "Layanan", Details: []Detail{{Question: "Kebersihan area kerja", Weight: 1, Score: sql.NullInt64{Int64: 4, Valid: true}}, {Question: "Keramahan", Weight: 2, Score: sql.NullInt64{Int64: 5, Valid: true}}}}}}
	w := httptest.NewRecorder()
	if err = renderer.Instance("assessment_print/form.html", gin.H{"Form": f, "AppName": "Apresiasi Trainee"}).Render(w); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, text := range []string{"Form Penilaian Apresiasi Trainee", "0001", "Bulan ke-2", `rowspan="2"`, "Kebersihan area kerja", "Catatan lengkap\nBaris kedua", "Penilai / atasan langsung", "Karyawan yang dinilai", "Cetak / Simpan PDF", "assessment-print.css"} {
		if !strings.Contains(body, text) {
			t.Fatalf("missing %s", text)
		}
	}
	if strings.Contains(body, "<script>unsafe</script>") || strings.Contains(body, "dashboardSidebar") {
		t.Fatal("unsafe content or application navigation in print document")
	}
}

// Temporary tables shadow existing data; no real assessment is changed.
func TestPrintStoreScopeAndSnapshots(t *testing.T) {
	if os.Getenv("TEST_PRINT_LOCAL") != "1" {
		t.Skip("requires explicit local database test opt-in")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(context.Background(), cfg.Database)
	if err != nil {
		t.Fatal("local database unavailable")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	queries := []string{
		`CREATE TEMPORARY TABLE trainee_assessments(id BIGINT PRIMARY KEY,trainee_employee_id BIGINT,employee_name VARCHAR(150),employee_number VARCHAR(50),trainee_position_name VARCHAR(150),department_name VARCHAR(150),store_name VARCHAR(150),store_id BIGINT,assessment_date DATE,assessor_name VARCHAR(150),assessor_position_name VARCHAR(150),rubric_id BIGINT,training_month INT,notes TEXT,status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE trainee_assessment_results(assessment_id BIGINT PRIMARY KEY,total_score DECIMAL(10,2),total_weight DECIMAL(10,2),raw_average_score DECIMAL(5,2),average_score DECIMAL(5,2),rating VARCHAR(150),deduction_percentage DECIMAL(5,2),special_deduction_reason TEXT)`,
		`CREATE TEMPORARY TABLE trainee_assessment_rubrics(id BIGINT PRIMARY KEY,name VARCHAR(150))`,
		`CREATE TEMPORARY TABLE trainee_assessment_details(assessment_id BIGINT,criterion_id BIGINT,aspect_name VARCHAR(150),criterion_description TEXT,weight DECIMAL(5,2),score INT,score_rule_description TEXT)`,
		`INSERT INTO trainee_assessment_rubrics VALUES(1,'Bulan 1-2')`,
		`INSERT INTO trainee_assessments VALUES(1,1,'Snapshot Name','001','Snapshot Position','Snapshot Department','Snapshot Store',1,'2026-12-21','Snapshot Assessor','SPV',1,2,'Snapshot notes','final'),(2,2,'Forbidden','002','Position','Department','Other Store',2,'2026-12-21','Assessor','SPV',1,2,'Forbidden notes','final'),(3,1,'Draft','001','Position','Department','Store',1,'2026-12-21','Assessor','SPV',1,2,'Draft notes','draft')`,
		`INSERT INTO trainee_assessment_results VALUES(1,14,3,4.67,4.67,'Sesuai Standar',0,''),(2,10,2,5,5,'Sesuai Standar',0,''),(3,5,1,5,5,'Sesuai Standar',0,'')`,
		`INSERT INTO trainee_assessment_details VALUES(1,1,'Layanan','Saved question',1,4,'Saved observation'),(1,2,'Layanan','Saved second question',2,5,'Saved second observation'),(2,3,'Layanan','Forbidden question',1,5,'Forbidden observation')`,
	}
	for _, q := range queries {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	ctx := storescope.With(context.Background(), storescope.Scope{IDs: []uint64{1}})
	f, err := Load(ctx, db, 1, "a.trainee_employee_id=?", 1)
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "Snapshot Name" || f.TotalScore != 14 || len(f.Aspects) != 1 || len(f.Aspects[0].Details) != 2 || f.Aspects[0].Details[0].Rule != "Saved observation" {
		t.Fatalf("incorrect snapshot: %+v", f)
	}
	for _, tc := range []struct {
		ctx          context.Context
		id, employee uint64
		restriction  string
	}{
		{ctx, 2, 2, "a.trainee_employee_id=?"},                  // another store
		{ctx, 1, 2, "a.trainee_employee_id=?"},                  // another employee URL
		{ctx, 3, 1, "a.trainee_employee_id=?"},                  // draft
		{context.Background(), 1, 1, "a.trainee_employee_id=?"}, // missing scope
	} {
		if _, err = Load(tc.ctx, db, tc.id, tc.restriction, tc.employee); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("unauthorized print: %v", err)
		}
	}
	if _, err = Load(ctx, db, 1, "1=0"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("report restriction ignored")
	}
}
