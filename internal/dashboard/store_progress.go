package dashboard

import (
	"context"
	"database/sql"
	"mksiaga/internal/storescope"
	"strings"
	"time"
)

type SupervisorProgress struct {
	Store, Supervisor    string
	Total, Done, Pending int
}

type StoreProgress struct {
	Period, PeriodLabel              string
	Total, Done, Pending, Unassigned int
	Rows                             []SupervisorProgress
}

func (p SupervisorProgress) Completion() float64 {
	if p.Total == 0 {
		return 0
	}
	return float64(p.Done) * 100 / float64(p.Total)
}

func (p StoreProgress) Completion() float64 {
	if p.Total == 0 {
		return 0
	}
	return float64(p.Done) * 100 / float64(p.Total)
}

func canViewStoreProgress(roles string) bool {
	for _, role := range strings.Split(roles, ",") {
		switch strings.TrimSpace(role) {
		case "superadmin", "supervisor", "spv", "manager", "store_manager":
			return true
		}
	}
	return false
}

func loadStoreProgress(ctx context.Context, db *sql.DB, storeID uint64, period string) (StoreProgress, error) {
	out := StoreProgress{Period: period}
	start, err := time.Parse("2006-01", period)
	if err != nil {
		return out, err
	}
	months := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	out.PeriodLabel = months[start.Month()-1] + " " + start.Format("2006")
	query := `SELECT s.name,COALESCE(spv.id,0),COALESCE(spv.name,'Belum dipetakan ke SPV'),COUNT(*),
	SUM(EXISTS(SELECT 1 FROM trainee_assessments assessed WHERE assessed.trainee_employee_id=e.id AND assessed.store_id=ea.store_id AND assessed.status='final' AND assessed.assessment_date>=? AND assessed.assessment_date<?))
	FROM employees e
	JOIN employee_assignments ea ON ea.employee_id=e.id AND ea.ended_at IS NULL
	JOIN positions p ON p.id=ea.position_id
	JOIN job_levels jl ON jl.id=p.job_level_id AND jl.code='staff'
	JOIN stores s ON s.id=ea.store_id AND s.status='active' AND s.deleted_at IS NULL
	LEFT JOIN employee_reporting_lines rl ON rl.employee_assignment_id=ea.id AND rl.ended_at IS NULL
	LEFT JOIN employee_assignments sa ON sa.id=rl.supervisor_assignment_id AND sa.ended_at IS NULL
	LEFT JOIN employees spv ON spv.id=sa.employee_id AND spv.status='active'
	WHERE e.status='active' AND ea.started_at<? AND (?=0 OR ea.store_id=?) AND ` + storescope.SQL(ctx, "ea.store_id") + `
	GROUP BY s.id,s.name,COALESCE(spv.id,0),COALESCE(spv.name,'Belum dipetakan ke SPV')
	ORDER BY (COUNT(*)-SUM(EXISTS(SELECT 1 FROM trainee_assessments assessed WHERE assessed.trainee_employee_id=e.id AND assessed.store_id=ea.store_id AND assessed.status='final' AND assessed.assessment_date>=? AND assessed.assessment_date<?))) DESC,s.name,COALESCE(spv.name,'Belum dipetakan ke SPV')`
	from, until := start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02")
	rows, err := db.QueryContext(ctx, query, from, until, until, storeID, storeID, from, until)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var row SupervisorProgress
		var spvID uint64
		if err := rows.Scan(&row.Store, &spvID, &row.Supervisor, &row.Total, &row.Done); err != nil {
			return out, err
		}
		row.Pending = row.Total - row.Done
		out.Total += row.Total
		out.Done += row.Done
		out.Pending += row.Pending
		if spvID == 0 {
			out.Unassigned += row.Pending
		}
		out.Rows = append(out.Rows, row)
	}
	return out, rows.Err()
}
