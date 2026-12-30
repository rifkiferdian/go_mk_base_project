package traineeassessment

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

func TestMonthlyDefaultsUseJakartaAndKeepSelectedPeriod(t *testing.T) {
	now := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		month, year string
		want        ListFilter
	}{
		{"", "", ListFilter{Month: 1, Year: 2027}},
		{"13", "invalid", ListFilter{Month: 1, Year: 2027}},
		{"11", "2026", ListFilter{Month: 11, Year: 2026}},
	} {
		if got := monthlyFilter(tc.month, tc.year, now); got != tc.want {
			t.Fatalf("filter %q/%q: got %+v want %+v", tc.month, tc.year, got, tc.want)
		}
	}
}

func TestMonthlyRosterIncludesUnassessedAndKeepsSavedRecords(t *testing.T) {
	items := []Assessment{{ID: 9, TraineeEmployeeID: 1, EmployeeName: "Budi", Status: "final"},
		{ID: 10, TraineeEmployeeID: 3, EmployeeName: "Citra", Status: "draft"}}
	trainees := []Trainee{{EmployeeID: 1, Name: "Budi"}, {EmployeeID: 2, Name: "Ani", EmployeeNumber: "N002"}, {EmployeeID: 3, Name: "Citra"}}
	got := monthlyRoster(items, trainees)
	if len(got) != 3 || got[0].EmployeeName != "Ani" || got[0].Status != "unreviewed" || got[0].ID != 0 || got[0].TraineeEmployeeID != 2 || got[1].ID != 9 || got[2].Status != "draft" {
		t.Fatalf("unexpected roster: %+v", got)
	}
}

func TestMonthlyFormPrefillKeepsPeriodAndRejectsOtherEmployees(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	f := FormData{Trainees: []Trainee{{EmployeeID: 2}}}
	if err := prefillMonthlyForm(&f, 2, ListFilter{Month: 11, Year: 2026}, now); err != nil {
		t.Fatal(err)
	}
	if f.Assessment.TraineeEmployeeID != 2 || f.Assessment.AssessmentDate != "2026-11-01" {
		t.Fatalf("wrong selected employee/period: %+v", f.Assessment)
	}
	if err := prefillMonthlyForm(&f, 2, ListFilter{Month: 12, Year: 2026}, now); err != nil || f.Assessment.AssessmentDate != "2026-12-07" {
		t.Fatalf("current period should use today's Jakarta date: %+v, %v", f.Assessment, err)
	}
	if err := prefillMonthlyForm(&f, 99, ListFilter{Month: 11, Year: 2026}, now); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unassigned employee accepted: %v", err)
	}
}

func TestEditableAssessmentMonth(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 30, 0, 0, time.FixedZone("WIB", 7*3600))
	for _, date := range []string{"2026-12-31", "2026-01-01", "2027-02-01", "invalid", ""} {
		if editableAssessmentMonth(date, now) {
			t.Fatalf("date %q should be locked", date)
		}
	}
	if !editableAssessmentMonth("2027-01-15", now.UTC()) {
		t.Fatal("current WIB month should be editable")
	}
}

func TestMonthlyPageLinksPendingEmployeeToSelectedPeriod(t *testing.T) {
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, canInput := range []bool{false, true} {
		w := httptest.NewRecorder()
		data := map[string]any{"Filter": ListFilter{Month: 11, Year: 2026}, "Years": []int{2026}, "CanInput": canInput,
			"Assessments": []Assessment{{TraineeEmployeeID: 2, EmployeeName: "Ani", Status: "unreviewed", HasQuestions: true, CanAssess: true}, {ID: 9, TraineeEmployeeID: 1, EmployeeName: "Budi", Status: "final", CanAssess: true, CanEdit: true}, {ID: 10, EmployeeName: "Bulan lalu", Status: "final", CanAssess: true}}}
		if err := renderer.Instance("trainee_assessment/index.html", data).Render(w); err != nil {
			t.Fatal(err)
		}
		body := w.Body.String()
		if !strings.Contains(body, "/assessments/9/edit") {
			t.Fatal("final assessment is missing the edit action")
		}
		if strings.Contains(body, "/assessments/10/edit") {
			t.Fatal("past assessment has an edit action")
		}
		link := "/assessments/new?employee_id=2&amp;month=11&amp;year=2026"
		if strings.Contains(body, link) != canInput || !strings.Contains(body, "Belum dinilai") || !strings.Contains(body, "Sudah dinilai") || strings.Contains(body, "assessmentDetail0") {
			t.Fatalf("invalid monthly page (canInput=%v): %s", canInput, body)
		}
	}
}

func TestMonthlyPageDoesNotOfferInputForOtherSupervisorsEmployee(t *testing.T) {
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	data := map[string]any{"Filter": ListFilter{Month: 12, Year: 2026}, "Years": []int{2026}, "CanInput": true,
		"Assessments": []Assessment{{TraineeEmployeeID: 2, EmployeeName: "Bukan bawahan", Status: "unreviewed", HasQuestions: true}}}
	if err := renderer.Instance("trainee_assessment/index.html", data).Render(w); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "/assessments/new?employee_id=2") || !strings.Contains(w.Body.String(), "Hanya atasan langsung") {
		t.Fatal("input action was shown for an employee outside the supervisor's team")
	}
}

// Optional read-only check against a configured local database.
func TestMonthlyDatabaseReadOnly(t *testing.T) {
	dsn := os.Getenv("TEST_TRAINEE_MONTHLY_DSN")
	if dsn == "" {
		t.Skip("set TEST_TRAINEE_MONTHLY_DSN for read-only subordinate/monthly verification")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var uid uint64
	err = db.QueryRow(`SELECT u.id FROM users u JOIN employee_assignments sa ON sa.employee_id=u.employee_id AND sa.ended_at IS NULL JOIN employee_reporting_lines rl ON rl.supervisor_assignment_id=sa.id AND rl.started_at<=DATE(CONVERT_TZ(UTC_TIMESTAMP(),'+00:00','+07:00')) AND (rl.ended_at IS NULL OR rl.ended_at>=DATE(CONVERT_TZ(UTC_TIMESTAMP(),'+00:00','+07:00'))) JOIN employee_assignments ca ON ca.id=rl.employee_assignment_id AND ca.ended_at IS NULL JOIN employees ce ON ce.id=ca.employee_id AND ce.status='active' ORDER BY u.id LIMIT 1`).Scan(&uid)
	if err != nil {
		t.Fatal(err)
	}
	ctx := storescope.With(context.Background(), storescope.Scope{All: true})
	repo := NewRepository(db)
	trainees, err := repo.Trainees(ctx, uid, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trainees) == 0 {
		t.Fatal("supervisor fixture has no eligible subordinates")
	}
	for _, filter := range []ListFilter{{Month: 12, Year: 2026}, {Month: 11, Year: 2026}} {
		items, err := NewService(repo).Monthly(ctx, uid, "supervisor", filter)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[uint64]bool{}
		for _, item := range items {
			seen[item.TraineeEmployeeID] = true
			if item.ID != 0 {
				date, err := time.Parse("2006-01-02", item.AssessmentDate)
				if err != nil || int(date.Month()) != filter.Month || date.Year() != filter.Year {
					t.Fatalf("record from another period: %+v", item)
				}
			}
		}
		for _, trainee := range trainees {
			if !seen[trainee.EmployeeID] {
				t.Fatalf("missing subordinate %d for %+v", trainee.EmployeeID, filter)
			}
		}
		t.Logf("supervisor %d: %d subordinates, %d rows for %02d/%d", uid, len(trainees), len(items), filter.Month, filter.Year)
	}
	// Store restrictions must also apply to the pending roster, not just saved rows.
	denied := storescope.With(context.Background(), storescope.Scope{})
	items, err := NewService(repo).Monthly(denied, uid, "supervisor", ListFilter{Month: 12, Year: 2026})
	if err != nil || len(items) != 0 {
		t.Fatalf("store restriction failed: rows=%d err=%v", len(items), err)
	}
}
