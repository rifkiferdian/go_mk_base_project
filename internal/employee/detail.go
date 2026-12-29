package employee

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/storescope"
)

type PlacementHistory struct {
	Assignment
	State string
}

type SupervisorHistory struct {
	ReportingLine
	State string
}

type EmployeeDetail struct {
	Employee    Employee
	Placements  []PlacementHistory
	Supervisors []SupervisorHistory
}

func historyState(start, end, today string) string {
	if start > today {
		return "Terjadwal"
	}
	if end != "" && end < today {
		return "Selesai"
	}
	return "Aktif"
}

func (r *Repository) EmployeeDetail(ctx context.Context, employeeID uint64) (EmployeeDetail, error) {
	var detail EmployeeDetail
	item, err := r.Employee(ctx, employeeID)
	if err != nil {
		return detail, err
	}
	detail.Employee = item
	today := time.Now().In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02")
	rows, err := r.db.QueryContext(ctx, `SELECT a.id,p.name,jl.name,d.name,s.name,DATE_FORMAT(a.started_at,'%Y-%m-%d'),COALESCE(DATE_FORMAT(a.ended_at,'%Y-%m-%d'),'') FROM employee_assignments a JOIN positions p ON p.id=a.position_id JOIN job_levels jl ON jl.id=p.job_level_id JOIN departments d ON d.id=a.department_id JOIN stores s ON s.id=a.store_id WHERE a.employee_id=? AND `+storescope.SQL(ctx, "a.store_id")+` ORDER BY a.started_at DESC,a.id DESC`, employeeID)
	if err != nil {
		return detail, err
	}
	for rows.Next() {
		var row PlacementHistory
		if err = rows.Scan(&row.ID, &row.PositionName, &row.JobLevelName, &row.DepartmentName, &row.StoreName, &row.StartedAt, &row.EndedAt); err != nil {
			rows.Close()
			return detail, err
		}
		row.State = historyState(row.StartedAt, row.EndedAt, today)
		detail.Placements = append(detail.Placements, row)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return detail, err
	}
	rows, err = r.db.QueryContext(ctx, `SELECT rl.id,se.employee_number,se.name,sp.name,p.name,s.name,DATE_FORMAT(rl.started_at,'%Y-%m-%d'),COALESCE(DATE_FORMAT(rl.ended_at,'%Y-%m-%d'),'') FROM employee_reporting_lines rl JOIN employee_assignments a ON a.id=rl.employee_assignment_id JOIN positions p ON p.id=a.position_id JOIN stores s ON s.id=a.store_id JOIN employee_assignments sa ON sa.id=rl.supervisor_assignment_id JOIN employees se ON se.id=sa.employee_id JOIN positions sp ON sp.id=sa.position_id WHERE a.employee_id=? AND `+storescope.SQL(ctx, "a.store_id")+` AND `+storescope.SQL(ctx, "sa.store_id")+` ORDER BY rl.started_at DESC,rl.id DESC`, employeeID)
	if err != nil {
		return detail, err
	}
	defer rows.Close()
	for rows.Next() {
		var row SupervisorHistory
		if err = rows.Scan(&row.ID, &row.SupervisorNumber, &row.SupervisorName, &row.SupervisorPosition, &row.EmployeePosition, &row.EmployeeStore, &row.StartedAt, &row.EndedAt); err != nil {
			return detail, err
		}
		row.State = historyState(row.StartedAt, row.EndedAt, today)
		detail.Supervisors = append(detail.Supervisors, row)
	}
	return detail, rows.Err()
}

func (h *Handler) EmployeeDetail(c *gin.Context) {
	employeeID, ok := id(c)
	if !ok {
		c.Redirect(http.StatusSeeOther, "/errors/404")
		return
	}
	detail, err := h.service.repository.EmployeeDetail(c, employeeID)
	if errors.Is(err, sql.ErrNoRows) {
		c.Redirect(http.StatusSeeOther, "/errors/404")
		return
	}
	if err != nil {
		h.fail(c, err)
		return
	}
	h.render(c, "employee/detail.html", "employees", gin.H{"Title": "Detail Karyawan", "Detail": detail})
}
