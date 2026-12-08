package dashboard

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"mksiaga/internal/assessmentreport"
	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestStoreProgressRenders(t *testing.T) {
	r, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	err = r.Instance("dashboard/index.html", map[string]any{
		"Overview": Overview{}, "Report": assessmentreport.Report{}, "StoreName": "Store A", "ShowStoreProgress": true,
		"StoreProgress": StoreProgress{Period: "2026-12", PeriodLabel: "Desember 2026", Total: 5, Pending: 4, Done: 1, Unassigned: 1, Rows: []SupervisorProgress{{Supervisor: "SPV A", Total: 3, Pending: 2, Done: 1}}},
	}).Render(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Desember 2026", "SPV A", "belum memiliki SPV aktif", "store_period"} {
		if !strings.Contains(w.Body.String(), text) {
			t.Fatalf("missing %q", text)
		}
	}
}

func TestStoreProgressCountsAndBoundaries(t *testing.T) {
	dsn := os.Getenv("TEST_DASHBOARD_DSN")
	if dsn == "" {
		t.Skip("set TEST_DASHBOARD_DSN; fixtures use temporary tables only")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, q := range []string{
		`SET SESSION sql_mode='ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES'`,
		`CREATE TEMPORARY TABLE employees(id BIGINT,name VARCHAR(100),status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE stores(id BIGINT,name VARCHAR(100),status VARCHAR(20),deleted_at DATE NULL)`,
		`CREATE TEMPORARY TABLE positions(id BIGINT,job_level_id BIGINT)`,
		`CREATE TEMPORARY TABLE job_levels(id BIGINT,code VARCHAR(30))`,
		`CREATE TEMPORARY TABLE employee_assignments(id BIGINT,employee_id BIGINT,store_id BIGINT,position_id BIGINT,started_at DATE,ended_at DATE NULL)`,
		`CREATE TEMPORARY TABLE employee_reporting_lines(employee_assignment_id BIGINT,supervisor_assignment_id BIGINT,ended_at DATE NULL)`,
		`CREATE TEMPORARY TABLE trainee_assessments(trainee_employee_id BIGINT,store_id BIGINT,status VARCHAR(20),assessment_date DATE)`,
		`INSERT INTO stores VALUES(1,'Store A','active',NULL),(2,'Store B','active',NULL)`,
		`INSERT INTO positions VALUES(1,1),(2,2)`,
		`INSERT INTO job_levels VALUES(1,'staff'),(2,'supervisor')`,
		`INSERT INTO employees VALUES(1,'Staff 1','active'),(2,'Staff 2','active'),(3,'Staff 3','active'),(4,'Foreign store','active'),(5,'Inactive','inactive'),(6,'Ended','active'),(7,'Future','active'),(8,'Staff 8','active'),(9,'Staff 9','active'),(100,'SPV A','active'),(200,'SPV B','active')`,
		`INSERT INTO employee_assignments VALUES(1,1,1,1,'2026-01-01',NULL),(2,2,1,1,'2026-01-01',NULL),(3,3,1,1,'2026-01-01',NULL),(4,4,2,1,'2026-01-01',NULL),(5,5,1,1,'2026-01-01',NULL),(6,6,1,1,'2026-01-01','2026-11-30'),(7,7,1,1,'2027-01-01',NULL),(8,8,1,1,'2026-01-01',NULL),(9,9,1,1,'2026-01-01',NULL),(100,100,1,2,'2026-01-01',NULL),(200,200,1,2,'2026-01-01',NULL)`,
		`INSERT INTO employee_reporting_lines VALUES(1,100,NULL),(2,200,NULL),(8,200,NULL),(9,100,NULL)`,
		`INSERT INTO trainee_assessments VALUES(1,1,'final','2026-12-01'),(1,1,'final','2026-12-02'),(2,1,'draft','2026-12-01'),(8,1,'final','2026-11-30'),(9,1,'final','2027-01-01')`,
	} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	ctx := storescope.With(context.Background(), storescope.Scope{IDs: []uint64{1}})
	got, err := loadStoreProgress(ctx, db, 1, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 5 || got.Done != 1 || got.Pending != 4 || got.Unassigned != 1 || len(got.Rows) != 3 {
		t.Fatalf("incorrect counts: %+v", got)
	}
	if got.Rows[0].Supervisor != "SPV B" || got.Rows[0].Pending != 2 {
		t.Fatalf("largest pending group must appear first: %+v", got.Rows)
	}
	for _, row := range got.Rows {
		if row.Total != row.Done+row.Pending || strings.Contains(row.Supervisor, "Staff") {
			t.Fatalf("invalid row: %+v", row)
		}
	}
	got, err = loadStoreProgress(ctx, db, 2, "2026-12")
	if err != nil || got.Total != 0 {
		t.Fatalf("foreign store exposed: %+v %v", got, err)
	}
	got, err = loadStoreProgress(context.Background(), db, 1, "2026-12")
	if err != nil || got.Total != 0 {
		t.Fatalf("missing scope exposed data: %+v %v", got, err)
	}
	got, err = loadStoreProgress(ctx, db, 1, "2026-11")
	if err != nil || got.Done != 1 || got.Total != 5 {
		t.Fatalf("wrong month: %+v %v", got, err)
	}
}
