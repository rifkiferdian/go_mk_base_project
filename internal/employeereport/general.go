package employeereport

import (
	"database/sql"
	"fmt"
	"mksiaga/internal/auth"
	"mksiaga/internal/storescope"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type GeneralFinding struct {
	Category, Condition, Notes string
	Percentage                 sql.NullFloat64
	Sanction                   bool
}
type GeneralMonth struct {
	ID                                     uint64
	Period, Label, Status, Assessor, Notes string
	Percentage                             float64
	Sanctions                              int
	Findings                               []GeneralFinding
}

func (m GeneralMonth) ShortLabel() string {
	month, err := time.Parse("2006-01", m.Period)
	if err != nil {
		return "—"
	}
	labels := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	return labels[int(month.Month())-1]
}

func (h *Handler) generalReport(c *gin.Context, id uint64, data gin.H) error {
	permissionScope := storescope.Scope{All: storescope.All(c)}
	if !permissionScope.All {
		u, _ := auth.CurrentUser(c)
		var err error
		permissionScope, err = auth.PermissionStoreScope(c, h.db, u.ID, "hrd_assessments.view")
		if err != nil {
			return err
		}
	}
	generalContext := storescope.With(c, permissionScope)
	now := time.Now().In(time.FixedZone("WIB", 25200))
	year := now.Year()
	if raw := c.Query("year"); raw != "" {
		v, e := strconv.Atoi(raw)
		if e == nil && v >= 2000 && v <= now.Year() {
			year = v
		}
	}
	start := fmt.Sprintf("%04d-01-01", year)
	end := fmt.Sprintf("%04d-01-01", year+1)
	rows, e := h.db.QueryContext(c, `SELECT a.id,DATE_FORMAT(a.period_month,'%Y-%m'),a.status,a.assessor_name,a.notes,d.category_name,d.condition_text,d.notes,d.deduction_percentage,d.is_sanction FROM hrd_monthly_assessments a LEFT JOIN hrd_monthly_assessment_details d ON d.assessment_id=a.id WHERE a.employee_id=? AND a.period_month>=? AND a.period_month<? AND `+storescope.SQL(c, "a.store_id")+` AND `+storescope.SQL(generalContext, "a.store_id")+` ORDER BY a.period_month,d.sort_order,d.id`, id, start, end)
	if e != nil {
		return e
	}
	defer rows.Close()
	byMonth := map[string]*GeneralMonth{}
	for rows.Next() {
		var m GeneralMonth
		var cat, condition, note sql.NullString
		var pct sql.NullFloat64
		var sanction sql.NullBool
		if e = rows.Scan(&m.ID, &m.Period, &m.Status, &m.Assessor, &m.Notes, &cat, &condition, &note, &pct, &sanction); e != nil {
			return e
		}
		existing := byMonth[m.Period]
		if existing == nil {
			existing = &m
			byMonth[m.Period] = existing
		}
		if cat.Valid && (sanction.Bool || pct.Float64 > 0) {
			existing.Findings = append(existing.Findings, GeneralFinding{cat.String, condition.String, note.String, pct, sanction.Bool})
			if sanction.Bool {
				existing.Sanctions++
			} else {
				existing.Percentage += pct.Float64
				if existing.Percentage > 100 {
					existing.Percentage = 100
				}
			}
		}
	}
	if e = rows.Err(); e != nil {
		return e
	}
	rows.Close()
	labels := []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	count := 12
	if year == now.Year() {
		count = int(now.Month())
	}
	var months []GeneralMonth
	for i := count; i >= 1; i-- {
		period := fmt.Sprintf("%04d-%02d", year, i)
		m := GeneralMonth{Period: period, Status: "unreviewed"}
		if saved := byMonth[period]; saved != nil {
			m = *saved
		}
		m.Label = fmt.Sprintf("%s %d", labels[i-1], year)
		months = append(months, m)
	}
	yr, e := h.db.QueryContext(c, `SELECT DISTINCT YEAR(period_month) FROM hrd_monthly_assessments WHERE employee_id=? AND YEAR(period_month)<=? AND `+storescope.SQL(c, "store_id")+` AND `+storescope.SQL(generalContext, "store_id")+` ORDER BY YEAR(period_month) DESC`, id, now.Year())
	if e != nil {
		return e
	}
	defer yr.Close()
	years := []int{now.Year()}
	for yr.Next() {
		var v int
		if e = yr.Scan(&v); e != nil {
			return e
		}
		if v != now.Year() {
			years = append(years, v)
		}
	}
	if e = yr.Err(); e != nil {
		return e
	}
	data["GeneralMonths"] = months
	data["GeneralYear"] = year
	data["GeneralYears"] = years
	return nil
}
