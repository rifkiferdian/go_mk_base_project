package employeereport

import (
	"github.com/gin-gonic/gin"
	"mksiaga/internal/assessmentprint"
	"strconv"
)

func (h *Handler) Print(c *gin.Context) {
	employeeID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || employeeID == 0 {
		c.AbortWithStatus(404)
		return
	}
	id, err := strconv.ParseUint(c.Param("assessmentID"), 10, 64)
	if err != nil || id == 0 {
		c.AbortWithStatus(404)
		return
	}
	uid, admin := access(c)
	employees, err := h.employees(c, uid, admin)
	if err != nil {
		h.fail(c, err)
		return
	}
	allowed := false
	for _, employee := range employees {
		if employee.ID == employeeID {
			allowed = true
			break
		}
	}
	if !allowed {
		c.AbortWithStatus(404)
		return
	}
	restriction := "a.trainee_employee_id=?"
	args := []any{employeeID}
	if !admin {
		restriction += ` AND EXISTS(SELECT 1 FROM employee_reporting_lines rl JOIN employee_assignments sa ON sa.id=rl.supervisor_assignment_id JOIN users u ON u.employee_id=sa.employee_id AND u.id=? WHERE rl.employee_assignment_id=a.trainee_assignment_id AND rl.started_at<=a.assessment_date AND (rl.ended_at IS NULL OR rl.ended_at>=a.assessment_date))`
		args = append(args, uid)
	}
	assessmentprint.Render(c, h.app, h.db, id, restriction, args...)
}
