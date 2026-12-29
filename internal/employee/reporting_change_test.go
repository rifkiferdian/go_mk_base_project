package employee

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestSupervisorReplacementPreservesHistory(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("set TEST_HRD_DSN; uses temporary tables only")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, q := range []string{
		`CREATE TEMPORARY TABLE employee_assignments(id BIGINT PRIMARY KEY,store_id BIGINT,ended_at DATE NULL) ENGINE=InnoDB`,
		`INSERT INTO employee_assignments VALUES(1,1,NULL)`,
		`CREATE TEMPORARY TABLE employee_reporting_lines(id BIGINT AUTO_INCREMENT PRIMARY KEY,employee_assignment_id BIGINT,supervisor_assignment_id BIGINT CHECK(supervisor_assignment_id>0),started_at DATE,ended_at DATE NULL,current_assignment_id BIGINT GENERATED ALWAYS AS (CASE WHEN ended_at IS NULL THEN employee_assignment_id ELSE NULL END) STORED,UNIQUE KEY reporting_start_unique(employee_assignment_id,started_at),UNIQUE KEY employee_current_supervisor_unique(current_assignment_id),CHECK(ended_at IS NULL OR ended_at>=started_at)) ENGINE=InnoDB`,
	} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	migration, err := os.ReadFile("../../migrations/000031_reporting_supervisor_history.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(migration)); err != nil {
		t.Fatal(err)
	}
	r := NewRepository(db)
	ctx := storescope.With(context.Background(), storescope.Scope{All: true})
	input := ReportingLineInput{EmployeeAssignmentID: 1, SupervisorAssignmentID: 2, StartedAt: "2026-12-01"}
	for i := 0; i < 2; i++ {
		if err = r.CreateReportingLine(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	input.SupervisorAssignmentID = 3
	if err = r.CreateReportingLine(ctx, input); err != nil {
		t.Fatal(err)
	}
	input.SupervisorAssignmentID = 4
	input.StartedAt = "2026-12-10"
	if err = r.CreateReportingLine(ctx, input); err != nil {
		t.Fatal(err)
	}
	var count, active int
	if err = db.QueryRow(`SELECT COUNT(*),SUM(ended_at IS NULL) FROM employee_reporting_lines`).Scan(&count, &active); err != nil || count != 3 || active != 1 {
		t.Fatalf("history count=%d active=%d err=%v", count, active, err)
	}
	var end string
	if err = db.QueryRow(`SELECT DATE_FORMAT(ended_at,'%Y-%m-%d') FROM employee_reporting_lines WHERE supervisor_assignment_id=2`).Scan(&end); err != nil || end != "2026-12-01" {
		t.Fatal("same-day history", end, err)
	}
	if err = db.QueryRow(`SELECT DATE_FORMAT(ended_at,'%Y-%m-%d') FROM employee_reporting_lines WHERE supervisor_assignment_id=3`).Scan(&end); err != nil || end != "2026-12-09" {
		t.Fatal("previous end", end, err)
	}
	input.SupervisorAssignmentID = 5
	input.StartedAt = "2026-12-09"
	if err = r.CreateReportingLine(ctx, input); !errors.Is(err, ErrInvalid) {
		t.Fatal("backdated replacement must preserve chronology", err)
	}
	input.StartedAt = "2026-12-11"
	input.SupervisorAssignmentID = 0
	if err = r.CreateReportingLine(ctx, input); err == nil {
		t.Fatal("expected insertion failure")
	}
	var supervisor uint64
	if err = db.QueryRow(`SELECT supervisor_assignment_id FROM employee_reporting_lines WHERE ended_at IS NULL`).Scan(&supervisor); err != nil || supervisor != 4 {
		t.Fatal("failed insert must restore previous relation", supervisor, err)
	}
	input.SupervisorAssignmentID = 5
	if err = r.CreateReportingLine(context.Background(), input); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("missing scope must deny replacement", err)
	}
	// Both inserting a completed relation and ending an existing relation must
	// persist the supplied dates, even though the active list hides them.
	input.StartedAt = "2026-12-11"
	input.EndedAt = "2026-12-20"
	if err = r.CreateReportingLine(ctx, input); err != nil {
		t.Fatal(err)
	}
	var savedID uint64
	if err = db.QueryRow(`SELECT id,DATE_FORMAT(ended_at,'%Y-%m-%d') FROM employee_reporting_lines WHERE supervisor_assignment_id=5`).Scan(&savedID, &end); err != nil || end != "2026-12-20" {
		t.Fatal("completed insert lost end date", end, err)
	}
	input.EndedAt = "2026-12-21"
	if err = r.UpdateReportingLine(ctx, savedID, input); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT DATE_FORMAT(ended_at,'%Y-%m-%d') FROM employee_reporting_lines WHERE id=?`, savedID).Scan(&end); err != nil || end != "2026-12-21" {
		t.Fatal("completed edit lost end date", end, err)
	}
}

func TestReportingSaveDestination(t *testing.T) {
	for _, tc := range []struct {
		end  string
		err  error
		want string
	}{
		{"2026-12-20", nil, "/master/employee-reporting-lines/history?success=reporting-created"},
		{"", nil, "/master/employee-reporting-lines?success=reporting-created"},
		{"2026-12-20", ErrInvalid, "/master/employee-reporting-lines?error=invalid"},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/master/employee-reporting-lines", nil)
		(&Handler{}).reportingResult(c, tc.err, ReportingLineInput{EndedAt: tc.end}, "reporting-created")
		c.Writer.WriteHeaderNow()
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != tc.want {
			t.Fatalf("end=%q err=%v: %d %s", tc.end, tc.err, w.Code, w.Header().Get("Location"))
		}
	}
}

func TestReportingHistoryTemplate(t *testing.T) {
	r, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	err = r.Instance("employee/reporting_history.html", map[string]any{"ReportingHistory": []ReportingLine{{EmployeeName: "Staff A", SupervisorName: "SPV A", StartedAt: "2026-12-01", EndedAt: "2026-12-09"}, {EmployeeName: "Staff A", SupervisorName: "SPV B", StartedAt: "2026-12-10", Current: true}}}).Render(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Staff A", "SPV A", "SPV B", "2026-12-09", "Sekarang"} {
		if !strings.Contains(w.Body.String(), s) {
			t.Fatal("missing history field", s)
		}
	}
}
