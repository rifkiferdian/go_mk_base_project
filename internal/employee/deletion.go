package employee

import (
	"context"
	"database/sql"
	"github.com/gin-gonic/gin"
	"mksiaga/internal/storescope"
	"net/http"
)

type deletionItem struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

var deletionRelations = []struct{ label, table, condition string }{
	{"Biodata", "employee_profiles", "employee_id=?"},
	{"Riwayat penempatan", "employee_assignments", "employee_id=?"},
	{"Relasi supervisi (termasuk bawahan)", "employee_reporting_lines", "employee_assignment_id IN (SELECT id FROM employee_assignments WHERE employee_id=?) OR supervisor_assignment_id IN (SELECT id FROM employee_assignments WHERE employee_id=?)"},
	{"Permintaan perubahan penempatan", "employee_placement_change_requests", "employee_id=? OR current_assignment_id IN (SELECT id FROM employee_assignments WHERE employee_id=?)"},
	{"Penilaian trainee beserta rincian nilai", "trainee_assessments", "trainee_employee_id=? OR trainee_assignment_id IN (SELECT id FROM employee_assignments WHERE employee_id=?) OR trainee_user_id IN (SELECT id FROM users WHERE employee_id=?)"},
	{"Penilaian HRD beserta rincian pelanggaran", "hrd_monthly_assessments", "employee_id=?"},
	{"Akun login yang akan dilepas (akun tetap disimpan)", "users", "employee_id=?"},
	{"Penilaian karyawan lain yang tetap disimpan; tautan penempatan penilai dilepas", "trainee_assessments", "assessor_assignment_id IN (SELECT id FROM employee_assignments WHERE employee_id=?) AND (trainee_employee_id IS NULL OR trainee_employee_id<>?)"},
	{"Hasil wawancara akhir trainee", "trainee_interviews", "employee_id=?"},
}

func deletionArgs(condition string, id uint64) []any {
	var args []any
	for _, ch := range condition {
		if ch == '?' {
			args = append(args, id)
		}
	}
	return args
}
func (h *Handler) EmployeeDeletionPreview(c *gin.Context) {
	if !storescope.All(c) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	id, ok := id(c)
	if !ok {
		c.AbortWithStatus(400)
		return
	}
	employee, err := h.service.repository.Employee(c, id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.AbortWithStatus(404)
		} else {
			c.AbortWithStatus(500)
		}
		return
	}
	items := []deletionItem{}
	for _, relation := range deletionRelations {
		var count int
		err = h.service.repository.db.QueryRowContext(c, "SELECT COUNT(*) FROM "+relation.table+" WHERE "+relation.condition, deletionArgs(relation.condition, id)...).Scan(&count)
		if err != nil {
			c.AbortWithStatus(500)
			return
		}
		items = append(items, deletionItem{relation.label, count})
	}
	c.JSON(200, gin.H{"name": employee.Name, "items": items})
}
func (r *Repository) deleteEmployeeWithRelations(ctx context.Context, id uint64) error {
	if !storescope.All(ctx) {
		return ErrInUse
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var lockedID uint64
	if err = tx.QueryRowContext(ctx, "SELECT id FROM employees WHERE id=? FOR UPDATE", id).Scan(&lockedID); err != nil {
		return err
	}
	// Keep assessments of other employees and their assessor identity.
	if _, err = tx.ExecContext(ctx, "UPDATE trainee_assessments SET assessor_assignment_id=NULL WHERE assessor_assignment_id IN (SELECT id FROM employee_assignments WHERE employee_id=?)", id); err != nil {
		return err
	}
	// Delete dependent records before assignments and the employee itself.
	for _, index := range []int{8, 4, 5, 3, 2, 0, 1} {
		relation := deletionRelations[index]
		if _, err = tx.ExecContext(ctx, "DELETE FROM "+relation.table+" WHERE "+relation.condition, deletionArgs(relation.condition, id)...); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE users SET employee_id=NULL WHERE employee_id=?", id); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM employees WHERE id=?", id)
	if err = affected(result, err); err != nil {
		return err
	}
	return tx.Commit()
}
