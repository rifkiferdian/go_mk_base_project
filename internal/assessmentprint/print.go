package assessmentprint

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/storescope"
)

type Detail struct {
	Question, Rule string
	Weight         float64
	Score          sql.NullInt64
}
type Aspect struct {
	Name    string
	Details []Detail
}
type Form struct {
	ID, EmployeeID                                                                                                    uint64
	Name, Number, Position, Department, Store, Date, Assessor, AssessorPosition, Period, Notes, Rating, SpecialReason string
	Month                                                                                                             int
	TotalScore, TotalWeight, RawAverage, Average, Deduction                                                           float64
	Aspects                                                                                                           []Aspect
}

// restriction and args are supplied only by report handlers, never by request SQL.
func Load(ctx context.Context, db *sql.DB, id uint64, restriction string, args ...any) (Form, error) {
	var f Form
	query := `SELECT a.id,COALESCE(a.trainee_employee_id,0),a.employee_name,a.employee_number,COALESCE(a.trainee_position_name,''),a.department_name,a.store_name,DATE_FORMAT(a.assessment_date,'%d-%m-%Y'),a.assessor_name,COALESCE(a.assessor_position_name,''),COALESCE(b.name,''),a.training_month,COALESCE(a.notes,''),v.total_score,v.total_weight,v.raw_average_score,v.average_score,COALESCE(v.rating,''),COALESCE(v.deduction_percentage,0),COALESCE(v.special_deduction_reason,'') FROM trainee_assessments a JOIN trainee_assessment_results v ON v.assessment_id=a.id LEFT JOIN trainee_assessment_rubrics b ON b.id=a.rubric_id WHERE a.id=? AND a.status='final' AND ` + storescope.SQL(ctx, "a.store_id") + ` AND (` + restriction + `)`
	values := append([]any{id}, args...)
	err := db.QueryRowContext(ctx, query, values...).Scan(&f.ID, &f.EmployeeID, &f.Name, &f.Number, &f.Position, &f.Department, &f.Store, &f.Date, &f.Assessor, &f.AssessorPosition, &f.Period, &f.Month, &f.Notes, &f.TotalScore, &f.TotalWeight, &f.RawAverage, &f.Average, &f.Rating, &f.Deduction, &f.SpecialReason)
	if err != nil {
		return f, err
	}
	rows, err := db.QueryContext(ctx, `SELECT aspect_name,criterion_description,weight,score,COALESCE(score_rule_description,'') FROM trainee_assessment_details WHERE assessment_id=? ORDER BY criterion_id`, id)
	if err != nil {
		return f, err
	}
	defer rows.Close()
	indexes := map[string]int{}
	for rows.Next() {
		var name string
		var d Detail
		if err = rows.Scan(&name, &d.Question, &d.Weight, &d.Score, &d.Rule); err != nil {
			return f, err
		}
		i, ok := indexes[name]
		if !ok {
			i = len(f.Aspects)
			indexes[name] = i
			f.Aspects = append(f.Aspects, Aspect{Name: name})
		}
		f.Aspects[i].Details = append(f.Aspects[i].Details, d)
	}
	return f, rows.Err()
}

func Render(c *gin.Context, app string, db *sql.DB, id uint64, restriction string, args ...any) {
	f, err := Load(c.Request.Context(), db, id, restriction, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		slog.Error("assessment print", "error", err)
		c.Redirect(http.StatusSeeOther, "/errors/500")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.HTML(http.StatusOK, "assessment_print/form.html", gin.H{"AppName": app, "Form": f})
}
