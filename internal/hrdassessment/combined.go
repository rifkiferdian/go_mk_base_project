package hrdassessment

import (
	"database/sql"
	"math"
	"mksiaga/internal/storescope"
	"sort"

	"mksiaga/internal/employee"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const appreciationBase int64 = 250000

type CombinedRow struct {
	EmployeeID, GeneralID, SpecialID                 uint64
	Number, Name, Supervisor, Position, Store, Notes string
	CompanyID                                        uint64
	CompanyName                                      string
	EmploymentStatus                                 string
	GeneralStatus                                    string
	GeneralNotes                                     string
	General, Special                                 sql.NullFloat64
	GeneralCount, Sanctions                          int
	GeneralValues                                    []float64
	Receive                                          string
	Calculable                                       bool
}

func rupiah(v int64) string {
	s := strconv.FormatInt(v, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

func combinedAmount(general, special float64) int64 {
	remaining := 1 - (math.Max(0, general)+math.Max(0, special))/100
	return int64(math.Round(float64(appreciationBase) * math.Max(0, math.Min(1, remaining))))
}

func combinedNotes(notes ...string) string {
	var parts []string
	seen := map[string]bool{}
	for _, note := range notes {
		note = strings.Join(strings.Fields(note), " ")
		if note != "" && !seen[note] {
			parts = append(parts, note)
			seen[note] = true
		}
	}
	return strings.Join(parts, ", ")
}

func (h *Handler) Combined(c *gin.Context) {
	employment := c.Query("employment_status")
	if employment != "" && employment != "unset" && !oneOfEmploymentStatus(employment) {
		h.message(c, "error", "Status kerja tidak valid.")
		return
	}
	company, err := strconv.ParseUint(c.DefaultQuery("company_id", "0"), 10, 64)
	if err != nil {
		h.message(c, "error", "PT tidak valid.")
		return
	}
	period := c.Query("period")
	if period == "" {
		period = time.Now().In(time.FixedZone("WIB", 25200)).Format("2006-01")
	}
	if !validPeriod(period) {
		h.message(c, "error", "Bulan laporan tidak valid.")
		return
	}
	start, _ := time.Parse("2006-01", period)
	end := start.AddDate(0, 1, 0).Format("2006-01-02")
	rows, e := h.db.QueryContext(c, `SELECT e.id,e.employee_number,e.name,COALESCE(ep.company_id,0),COALESCE(co.name,''),COALESCE(ep.employment_status,g.employment_status,''),COALESCE(t.trainee_position_name,g.position_name,p.name,''),COALESCE(t.store_name,g.store_name,s.name,''),COALESCE((SELECT GROUP_CONCAT(DISTINCT se.name ORDER BY se.name SEPARATOR ', ') FROM employee_reporting_lines rl JOIN employee_assignments sa ON sa.id=rl.supervisor_assignment_id JOIN employees se ON se.id=sa.employee_id WHERE rl.employee_assignment_id=COALESCE(t.trainee_assignment_id,a.id) AND rl.started_at<=LAST_DAY(?) AND (rl.ended_at IS NULL OR rl.ended_at>=?)),''),COALESCE(g.id,0),COALESCE(g.status,'unreviewed'),COALESCE(t.id,0),v.deduction_percentage,COALESCE(t.notes,''),CASE WHEN g.status='final' THEN COALESCE(g.notes,'') ELSE '' END
 FROM employees e
 LEFT JOIN employee_profiles ep ON ep.employee_id=e.id LEFT JOIN companies co ON co.id=ep.company_id
 LEFT JOIN employee_assignments a ON a.employee_id=e.id AND a.ended_at IS NULL
 LEFT JOIN positions p ON p.id=a.position_id
 LEFT JOIN job_levels j ON j.id=p.job_level_id
 LEFT JOIN stores s ON s.id=a.store_id
 LEFT JOIN hrd_monthly_assessments g ON g.employee_id=e.id AND g.period_month=? AND `+storescope.SQL(c, "g.store_id")+`
 LEFT JOIN trainee_assessments t ON t.id=(SELECT ta.id FROM trainee_assessments ta WHERE ta.trainee_employee_id=e.id AND ta.status='final' AND `+storescope.SQL(c, "ta.store_id")+` AND ta.assessment_date>=? AND ta.assessment_date<? ORDER BY ta.assessment_date DESC,ta.id DESC LIMIT 1)
 LEFT JOIN trainee_assessment_results v ON v.assessment_id=t.id
 WHERE (e.status='active' AND j.code='staff' AND `+storescope.SQL(c, "a.store_id")+`) OR g.id IS NOT NULL OR t.id IS NOT NULL
 ORDER BY e.name,e.id`, period+"-01", period+"-01", period+"-01", period+"-01", end)
	if e != nil {
		h.fail(c, e)
		return
	}
	var report []CombinedRow
	for rows.Next() {
		var r CombinedRow
		if e = rows.Scan(&r.EmployeeID, &r.Number, &r.Name, &r.CompanyID, &r.CompanyName, &r.EmploymentStatus, &r.Position, &r.Store, &r.Supervisor, &r.GeneralID, &r.GeneralStatus, &r.SpecialID, &r.Special, &r.Notes, &r.GeneralNotes); e != nil {
			rows.Close()
			h.fail(c, e)
			return
		}
		report = append(report, r)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		h.fail(c, e)
		return
	}
	details, e := h.db.QueryContext(c, `SELECT d.assessment_id,d.deduction_percentage,d.is_sanction,d.notes FROM hrd_monthly_assessment_details d JOIN hrd_monthly_assessments g ON g.id=d.assessment_id WHERE g.period_month=? AND `+storescope.SQL(c, "g.store_id")+` AND g.status='final' AND (d.deduction_percentage>0 OR d.is_sanction=1) ORDER BY d.sort_order,d.id`, period+"-01")
	if e != nil {
		h.fail(c, e)
		return
	}
	percentages := map[uint64][]float64{}
	sanctions := map[uint64]int{}
	categoryNotes := map[uint64][]string{}
	for details.Next() {
		var id uint64
		var pct sql.NullFloat64
		var sanction bool
		var note string
		if e = details.Scan(&id, &pct, &sanction, &note); e != nil {
			details.Close()
			h.fail(c, e)
			return
		}
		categoryNotes[id] = append(categoryNotes[id], note)
		if sanction {
			sanctions[id]++
		} else if pct.Valid {
			percentages[id] = append(percentages[id], pct.Float64)
		}
	}
	e = details.Err()
	details.Close()
	if e != nil {
		h.fail(c, e)
		return
	}
	companies := []employee.Option{}
	seenCompanies := map[uint64]bool{}
	filtered := report[:0]
	for _, r := range report {
		if r.CompanyID != 0 && !seenCompanies[r.CompanyID] {
			companies = append(companies, employee.Option{ID: r.CompanyID, Label: r.CompanyName})
			seenCompanies[r.CompanyID] = true
		}
		if (company == 0 || r.CompanyID == company) && (employment == "" || r.EmploymentStatus == employment || (employment == "unset" && r.EmploymentStatus == "")) {
			filtered = append(filtered, r)
		}
	}
	sort.Slice(companies, func(i, j int) bool { return companies[i].Label < companies[j].Label })
	report = filtered
	ready := 0
	total := int64(0)
	for i := range report {
		r := &report[i]
		r.Sanctions = sanctions[r.GeneralID]
		r.GeneralValues = percentages[r.GeneralID]
		r.GeneralCount = len(r.GeneralValues)
		if r.GeneralStatus == "final" {
			r.General.Valid = true
			for _, p := range r.GeneralValues {
				r.General.Float64 += p
			}
			r.General.Float64 = math.Min(100, r.General.Float64)
		}
		r.Calculable = (r.General.Valid || r.GeneralCount == 0) && r.Sanctions == 0
		if r.Calculable {
			amount := combinedAmount(r.General.Float64, r.Special.Float64)
			r.Receive = rupiah(amount)
			total += amount
			ready++
		}
		notes := []string{r.Notes, r.GeneralNotes}
		notes = append(notes, categoryNotes[r.GeneralID]...)
		r.Notes = combinedNotes(notes...)
	}
	if c.Query("export") == "excel" {
		data, err := combinedWorkbook(report)
		if err != nil {
			h.fail(c, err)
			return
		}
		c.Header("Content-Disposition", `attachment; filename="laporan-gabungan-`+period+`.xlsx"`)
		c.Header("Cache-Control", "no-store")
		c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
		return
	}
	months := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	periodLabel := months[int(start.Month())-1] + " " + strconv.Itoa(start.Year())
	h.render(c, "combined", gin.H{"Company": company, "Companies": companies, "EmploymentStatus": employment, "Period": period, "PeriodLabel": periodLabel, "Rows": report, "Count": len(report), "Ready": ready, "Total": rupiah(total), "GrossTotal": rupiah(int64(len(report)) * appreciationBase), "Base": rupiah(appreciationBase), "NavigationKey": "combined-reports"})
}

func oneOfEmploymentStatus(status string) bool {
	switch status {
	case "trainee", "probation", "contract", "permanent", "daily_worker", "post_retirement_daily_worker":
		return true
	}
	return false
}
