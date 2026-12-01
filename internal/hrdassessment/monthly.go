package hrdassessment

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"mksiaga/internal/auth"
	"mksiaga/internal/storescope"
)

// Monthly includes staff without a saved assessment; absence never implies reviewed.
func (h *Handler) Monthly(c *gin.Context) {
	period := c.Query("period")
	if period == "" {
		period = time.Now().In(time.FixedZone("WIB", 25200)).Format("2006-01")
	}
	if !validPeriod(period) {
		h.message(c, "error", "Bulan tidak valid.")
		return
	}
	rows, e := h.db.QueryContext(c, `SELECT e.id,e.employee_number,e.name,p.name,COALESCE(s.name,''),COALESCE(m.id,0),COALESCE(m.status,'unreviewed'),COALESCE(m.assessor_name,''),(SELECT COUNT(*) FROM hrd_monthly_assessment_details d WHERE d.assessment_id=m.id AND (d.is_sanction=1 OR d.deduction_percentage>0)) FROM employees e JOIN employee_assignments a ON a.employee_id=e.id AND a.ended_at IS NULL JOIN positions p ON p.id=a.position_id LEFT JOIN stores s ON s.id=a.store_id JOIN job_levels j ON j.id=p.job_level_id AND j.code='staff' LEFT JOIN hrd_monthly_assessments m ON m.employee_id=e.id AND m.period_month=? AND `+storescope.SQL(c, "m.store_id")+` WHERE e.status='active' AND `+storescope.SQL(c, "a.store_id")+` ORDER BY e.name,e.id`, period+"-01")
	if e != nil {
		h.fail(c, e)
		return
	}
	var staff []Assessment
	pending, done := 0, 0
	for rows.Next() {
		var a Assessment
		if e = rows.Scan(&a.EmployeeID, &a.Number, &a.Name, &a.Position, &a.Store, &a.ID, &a.Status, &a.Assessor, &a.Violations); e != nil {
			rows.Close()
			h.fail(c, e)
			return
		}
		if a.Status == "final" {
			done++
		} else {
			pending++
		}
		staff = append(staff, a)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		h.fail(c, e)
		return
	}
	h.render(c, "monthly", gin.H{"Period": period, "Staff": staff, "Count": len(staff), "Pending": pending, "Done": done})
}

// CompleteClear creates checked headers only, never zero-percent detail rows.
// Existing drafts and final records are deliberately left untouched.
func (h *Handler) CompleteClear(c *gin.Context) {
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(303, "/errors/419")
		return
	}
	period := c.PostForm("period")
	rawIDs := c.PostFormArray("employee_ids")
	if !validPeriod(period) || c.PostForm("review_confirmed") != "1" || len(rawIDs) == 0 || len(rawIDs) > 2000 {
		h.message(c, "error", "Pilih karyawan dan konfirmasi pemeriksaan tanpa pelanggaran.")
		return
	}
	ids := map[uint64]bool{}
	for _, raw := range rawIDs {
		id, e := strconv.ParseUint(raw, 10, 64)
		if e != nil || id == 0 {
			h.message(c, "error", "Karyawan tidak valid.")
			return
		}
		ids[id] = true
	}
	tx, e := h.db.BeginTx(c, nil)
	if e != nil {
		h.fail(c, e)
		return
	}
	defer tx.Rollback()
	u, _ := auth.CurrentUser(c)
	created := int64(0)
	for id := range ids {
		result, err := tx.ExecContext(c, `INSERT INTO hrd_monthly_assessments(store_id,employee_id,period_month,employee_number,employee_name,position_name,department_name,store_name,employment_status,assessor_user_id,assessor_name,status,notes,finalized_at) SELECT a.store_id,e.id,?,e.employee_number,e.name,p.name,COALESCE(d.name,''),COALESCE(s.name,''),COALESCE(ep.employment_status,''),?,?,'final','',CURRENT_TIMESTAMP(6) FROM employees e JOIN employee_assignments a ON a.employee_id=e.id AND a.ended_at IS NULL JOIN positions p ON p.id=a.position_id JOIN job_levels j ON j.id=p.job_level_id AND j.code='staff' LEFT JOIN employee_profiles ep ON ep.employee_id=e.id LEFT JOIN departments d ON d.id=a.department_id LEFT JOIN stores s ON s.id=a.store_id WHERE e.id=? AND e.status='active' AND `+storescope.SQL(c, "a.store_id"), period+"-01", u.ID, u.Name, id)
		if err != nil {
			var me *mysql.MySQLError
			if errors.As(err, &me) && me.Number == 1062 {
				continue
			}
			h.fail(c, err)
			return
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			h.fail(c, sql.ErrNoRows)
			return
		}
		created += n
	}
	if e = tx.Commit(); e != nil {
		h.fail(c, e)
		return
	}
	c.Redirect(303, "/hrd-assessments/monthly?period="+url.QueryEscape(period)+"&success="+url.QueryEscape(fmt.Sprintf("%d karyawan selesai diperiksa tanpa pelanggaran. %d pilihan sudah memiliki data atau tidak memenuhi syarat dan dilewati.", created, int64(len(ids))-created)))
}
