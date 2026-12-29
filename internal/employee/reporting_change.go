package employee

import (
	"context"
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/storescope"
)

// Lock the employee placement so concurrent changes cannot create two active
// supervisors. Closing the previous relation and adding its successor is atomic.
func (r *Repository) replaceReportingLine(ctx context.Context, x ReportingLineInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var assignmentID uint64
	if err = tx.QueryRowContext(ctx, `SELECT id FROM employee_assignments WHERE id=? AND ended_at IS NULL AND `+storescope.SQL(ctx, "store_id")+` FOR UPDATE`, x.EmployeeAssignmentID).Scan(&assignmentID); err != nil {
		return err
	}
	var id, supervisor uint64
	var start string
	err = tx.QueryRowContext(ctx, `SELECT id,supervisor_assignment_id,DATE_FORMAT(started_at,'%Y-%m-%d') FROM employee_reporting_lines WHERE employee_assignment_id=? AND (ended_at IS NULL OR ended_at>=?) ORDER BY started_at DESC,id DESC LIMIT 1 FOR UPDATE`, assignmentID, x.StartedAt).Scan(&id, &supervisor, &start)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil {
		if x.StartedAt < start {
			return ErrInvalid
		}
		// A repeated save of the current relation does not add a duplicate.
		if supervisor == x.SupervisorAssignmentID && x.EndedAt == "" {
			return tx.Commit()
		}
		date, parseErr := time.Parse("2006-01-02", x.StartedAt)
		if parseErr != nil {
			return ErrInvalid
		}
		end := date.AddDate(0, 0, -1).Format("2006-01-02")
		// DATE columns cannot distinguish multiple changes within a single day.
		// Preserve each row, using its ID as the order for same-day changes.
		if end < start {
			end = start
		}
		if _, err = tx.ExecContext(ctx, `UPDATE employee_reporting_lines SET ended_at=? WHERE id=?`, end, id); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO employee_reporting_lines(employee_assignment_id,supervisor_assignment_id,started_at,ended_at) VALUES(?,?,?,?)`, assignmentID, x.SupervisorAssignmentID, x.StartedAt, nullableString(x.EndedAt)); err != nil {
		return err
	}
	return tx.Commit()
}

func (h *Handler) ReportingHistory(c *gin.Context) {
	rows, err := h.service.repository.db.QueryContext(c, `SELECT rl.id,e.employee_number,e.name,se.name,DATE_FORMAT(rl.started_at,'%Y-%m-%d'),COALESCE(DATE_FORMAT(rl.ended_at,'%Y-%m-%d'),''),(rl.ended_at IS NULL OR rl.ended_at>=DATE(CONVERT_TZ(UTC_TIMESTAMP(),'+00:00','+07:00'))) FROM employee_reporting_lines rl JOIN employee_assignments a ON a.id=rl.employee_assignment_id JOIN employees e ON e.id=a.employee_id JOIN employee_assignments sa ON sa.id=rl.supervisor_assignment_id JOIN employees se ON se.id=sa.employee_id WHERE `+storescope.SQL(c, "a.store_id")+` AND `+storescope.SQL(c, "sa.store_id")+` ORDER BY e.name,rl.started_at DESC,rl.id DESC`)
	if err != nil {
		h.fail(c, err)
		return
	}
	defer rows.Close()
	items := []ReportingLine{}
	for rows.Next() {
		var item ReportingLine
		if err = rows.Scan(&item.ID, &item.EmployeeNumber, &item.EmployeeName, &item.SupervisorName, &item.StartedAt, &item.EndedAt, &item.Current); err != nil {
			h.fail(c, err)
			return
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		h.fail(c, err)
		return
	}
	h.render(c, "employee/reporting_history.html", "employee-reporting-lines", gin.H{"Title": "Riwayat Atasan", "ReportingHistory": items})
}
