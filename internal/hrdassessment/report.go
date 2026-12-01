package hrdassessment

import (
	"fmt"
	"mksiaga/internal/storescope"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ReportRow struct {
	Assessment
}

// Report overlays monthly snapshots on the active staff roster, retaining saved
// historical assessments even when the employee's current placement has changed.
func (h *Handler) Report(c *gin.Context) {
	period := c.Query("period")
	if period == "" {
		period = time.Now().In(time.FixedZone("WIB", 25200)).Format("2006-01")
	}
	if !validPeriod(period) {
		h.message(c, "error", "Bulan laporan tidak valid.")
		return
	}
	rows, e := h.db.QueryContext(c, `SELECT e.id,COALESCE(m.id,0),COALESCE(m.employee_number,e.employee_number),COALESCE(m.employee_name,e.name),COALESCE(m.position_name,p.name,''),COALESCE(m.department_name,d.name,''),COALESCE(m.store_name,s.name,''),COALESCE(m.employment_status,ep.employment_status,''),COALESCE(m.assessor_name,''),COALESCE(m.status,'unreviewed'),COALESCE(m.notes,'')
 FROM employees e
 LEFT JOIN employee_assignments a ON a.employee_id=e.id AND a.ended_at IS NULL
 LEFT JOIN positions p ON p.id=a.position_id
 LEFT JOIN job_levels j ON j.id=p.job_level_id
 LEFT JOIN departments d ON d.id=a.department_id
 LEFT JOIN stores s ON s.id=a.store_id
 LEFT JOIN employee_profiles ep ON ep.employee_id=e.id
 LEFT JOIN hrd_monthly_assessments m ON m.employee_id=e.id AND m.period_month=? AND `+storescope.SQL(c, "m.store_id")+`
 WHERE (e.status='active' AND j.code='staff' AND `+storescope.SQL(c, "a.store_id")+`) OR m.id IS NOT NULL
 ORDER BY COALESCE(m.employee_name,e.name),e.id`, period+"-01")
	if e != nil {
		h.fail(c, e)
		return
	}
	var staff []ReportRow
	for rows.Next() {
		var r ReportRow
		if e = rows.Scan(&r.EmployeeID, &r.ID, &r.Number, &r.Name, &r.Position, &r.Department, &r.Store, &r.EmploymentStatus, &r.Assessor, &r.Status, &r.Notes); e != nil {
			rows.Close()
			h.fail(c, e)
			return
		}
		r.Period = period
		staff = append(staff, r)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		h.fail(c, e)
		return
	}
	details, e := h.db.QueryContext(c, `SELECT d.assessment_id,d.category_name,d.category_description,d.condition_text,d.deduction_percentage,d.is_sanction,d.notes FROM hrd_monthly_assessment_details d JOIN hrd_monthly_assessments m ON m.id=d.assessment_id WHERE m.period_month=? AND `+storescope.SQL(c, "m.store_id")+` AND (d.deduction_percentage>0 OR d.is_sanction=1) ORDER BY d.sort_order,d.id`, period+"-01")
	if e != nil {
		h.fail(c, e)
		return
	}
	byID := map[uint64][]Detail{}
	for details.Next() {
		var id uint64
		var d Detail
		if e = details.Scan(&id, &d.Category, &d.Description, &d.Condition, &d.Percentage, &d.Sanction, &d.Notes); e != nil {
			details.Close()
			h.fail(c, e)
			return
		}
		byID[id] = append(byID[id], d)
	}
	e = details.Err()
	details.Close()
	if e != nil {
		h.fail(c, e)
		return
	}
	done, pending, violating, sanctions := 0, 0, 0, 0
	for i := range staff {
		r := &staff[i]
		r.Details = byID[r.ID]
		r.Violations = len(r.Details)
		for _, d := range r.Details {
			if d.Sanction {
				r.Sanctions++
			}
		}
		if r.Status == "final" {
			done++
		} else {
			pending++
		}
		if r.Violations > 0 {
			violating++
		}
		if r.Sanctions > 0 {
			sanctions++
		}
	}
	if c.Query("export") == "excel" {
		selected := filterHRDExport(staff, c.Query("search"), c.Query("store"), c.Query("position"), c.Query("status"), c.Query("result"))
		data, err := hrdReportWorkbook(selected)
		if err != nil {
			h.fail(c, err)
			return
		}
		c.Header("Content-Disposition", `attachment; filename="laporan-umum-hrd-`+period+`.xlsx"`)
		c.Header("Cache-Control", "no-store")
		c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
		return
	}
	month, _ := time.Parse("2006-01", period)
	months := []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	completion := 0
	if len(staff) > 0 {
		completion = done * 100 / len(staff)
	}
	h.render(c, "report", gin.H{"Period": period, "PeriodLabel": fmt.Sprintf("%s %d", months[int(month.Month())-1], month.Year()), "Completion": completion, "ReportRows": staff, "Count": len(staff), "Done": done, "Pending": pending, "Violating": violating, "Sanctions": sanctions, "NavigationKey": "hrd-reports"})
}

func filterHRDExport(staff []ReportRow, search, store, position, status, result string) []ReportRow {
	var out []ReportRow
	search = strings.ToLower(strings.TrimSpace(search))
	for _, r := range staff {
		text := strings.ToLower(strings.Join([]string{r.Name, r.Number, r.Position, r.Department, r.Store, r.EmploymentStatus, r.Assessor}, " "))
		hasFindings := "Tanpa temuan tercatat"
		if r.Violations > 0 {
			hasFindings = "Dengan pelanggaran"
		}
		if strings.Contains(text, search) && (store == "" || r.Store == store) && (position == "" || r.Position == position) && (status == "" || r.Status == status) && (result == "" || hasFindings == result) {
			out = append(out, r)
		}
	}
	return out
}
