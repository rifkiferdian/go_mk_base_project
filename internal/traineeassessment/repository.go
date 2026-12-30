package traineeassessment

import (
	"context"
	"database/sql"
	"fmt"
	"mksiaga/internal/storescope"
	"strings"
	"time"
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ResultCategories(ctx context.Context) ([]ResultCategory, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name,minimum_score,maximum_score,deduction_percentage FROM trainee_assessment_result_categories WHERE is_active=1 ORDER BY sort_order,minimum_score`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []ResultCategory
	for rows.Next() {
		var item ResultCategory
		if err = rows.Scan(&item.Name, &item.Minimum, &item.Maximum, &item.Deduction); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) Assessments(ctx context.Context, userID uint64, all bool, filter ListFilter) ([]Assessment, error) {
	q := `SELECT a.id,a.trainee_employee_id,a.employee_number,a.employee_name,COALESCE(a.trainee_position_name,''),a.department_name,a.store_name,COALESCE(ep.employment_status,''),a.training_month,DATE_FORMAT(a.assessment_date,'%Y-%m-%d'),COALESCE(a.notes,''),a.status,a.assessor_name,COALESCE(a.assessor_position_name,''),COALESCE(v.total_score,0),COALESCE(v.total_weight,0),COALESCE(v.average_score,0),COALESCE(v.raw_average_score,0),COALESCE(v.deduction_percentage,0),COALESCE(v.special_deduction_percentage,0),COALESCE(v.special_deduction_reason,''),COALESCE(v.rating,''),COALESCE(v.scored_count,0),COALESCE(v.criterion_count,0) FROM trainee_assessments a LEFT JOIN employee_profiles ep ON ep.employee_id=a.trainee_employee_id LEFT JOIN trainee_assessment_results v ON v.assessment_id=a.id`
	args := []any{}
	conditions := []string{storescope.SQL(ctx, "a.store_id")}
	if !all {
		q += ` JOIN users au ON au.id=? JOIN employee_assignments aa ON aa.employee_id=au.employee_id JOIN employee_reporting_lines rl ON rl.supervisor_assignment_id=aa.id AND rl.employee_assignment_id=a.trainee_assignment_id`
		args = append(args, userID)
		conditions = append(conditions, `rl.started_at<=a.assessment_date AND (rl.ended_at IS NULL OR rl.ended_at>=a.assessment_date)`)
	}
	if filter.Month > 0 {
		conditions = append(conditions, `MONTH(a.assessment_date)=?`)
		args = append(args, filter.Month)
	}
	if filter.Year > 0 {
		conditions = append(conditions, `YEAR(a.assessment_date)=?`)
		args = append(args, filter.Year)
	}
	if len(conditions) > 0 {
		q += ` WHERE ` + strings.Join(conditions, ` AND `)
	}
	q += ` ORDER BY a.assessment_date DESC,a.id DESC`
	rows, e := r.db.QueryContext(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Assessment
	for rows.Next() {
		var x Assessment
		if e = rows.Scan(&x.ID, &x.TraineeEmployeeID, &x.EmployeeNumber, &x.EmployeeName, &x.PositionName, &x.DepartmentName, &x.StoreName, &x.EmploymentStatus, &x.TrainingMonth, &x.AssessmentDate, &x.Notes, &x.Status, &x.AssessorName, &x.AssessorPosition, &x.TotalScore, &x.TotalWeight, &x.AverageScore, &x.RawAverageScore, &x.DeductionPercentage, &x.SpecialDeduction, &x.SpecialReason, &x.Rating, &x.ScoredCount, &x.CriterionCount); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *Repository) AssessmentYears(ctx context.Context, userID uint64, all bool) ([]int, error) {
	q := `SELECT DISTINCT YEAR(a.assessment_date) FROM trainee_assessments a`
	args := []any{}
	if !all {
		q += ` JOIN users au ON au.id=? JOIN employee_assignments aa ON aa.employee_id=au.employee_id JOIN employee_reporting_lines rl ON rl.supervisor_assignment_id=aa.id AND rl.employee_assignment_id=a.trainee_assignment_id WHERE rl.started_at<=a.assessment_date AND (rl.ended_at IS NULL OR rl.ended_at>=a.assessment_date)`
		args = append(args, userID)
	}
	if all {
		q += " WHERE "
	} else {
		q += " AND "
	}
	q += storescope.SQL(ctx, "a.store_id")
	q += ` ORDER BY YEAR(a.assessment_date) DESC`
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var years []int
	for rows.Next() {
		var year int
		if err = rows.Scan(&year); err != nil {
			return nil, err
		}
		years = append(years, year)
	}
	return years, rows.Err()
}
func (r *Repository) Trainees(ctx context.Context, userID uint64, all bool) ([]Trainee, error) {
	q := `SELECT e.id,a.id,a.store_id,e.employee_number,e.name,p.name,d.name,s.name,d.id,p.id,DATE_FORMAT(a.started_at,'%Y-%m-%d'),COALESCE(ep.employment_status,'') FROM employees e LEFT JOIN employee_profiles ep ON ep.employee_id=e.id JOIN employee_assignments a ON a.employee_id=e.id AND a.ended_at IS NULL JOIN positions p ON p.id=a.position_id JOIN departments d ON d.id=a.department_id JOIN stores s ON s.id=a.store_id`
	args := []any{}
	if !all {
		q += ` JOIN users au ON au.id=? JOIN employee_assignments sa ON sa.employee_id=au.employee_id AND sa.ended_at IS NULL JOIN employee_reporting_lines rl ON rl.employee_assignment_id=a.id AND rl.supervisor_assignment_id=sa.id AND rl.started_at<=DATE(CONVERT_TZ(UTC_TIMESTAMP(),'+00:00','+07:00')) AND (rl.ended_at IS NULL OR rl.ended_at>=DATE(CONVERT_TZ(UTC_TIMESTAMP(),'+00:00','+07:00')))`
		args = append(args, userID)
	}
	q += ` WHERE e.status='active' AND ` + storescope.SQL(ctx, "a.store_id") + ` ORDER BY e.name`
	rows, e := r.db.QueryContext(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Trainee
	for rows.Next() {
		var x Trainee
		if e = rows.Scan(&x.EmployeeID, &x.AssignmentID, &x.StoreID, &x.EmployeeNumber, &x.Name, &x.PositionName, &x.DepartmentName, &x.StoreName, &x.OrganizationDepartmentID, &x.DepartmentID, &x.StartedAt, &x.EmploymentStatus); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r *Repository) Rubric(ctx context.Context) ([]Aspect, error) {
	rows, e := r.db.QueryContext(ctx, `SELECT a.id,a.name,c.id,c.description,c.weight,COALESCE(r.score,0),COALESCE(r.finding_min,0),r.finding_max,COALESCE(r.description,''),COALESCE(r.special_deduction_percentage,0),b.id,cp.position_id,b.month_from,COALESCE(b.month_to,0),b.name,c.employment_status FROM trainee_assessment_aspects a JOIN trainee_assessment_criteria c ON c.aspect_id=a.id JOIN trainee_assessment_criterion_positions cp ON cp.criterion_id=c.id JOIN trainee_assessment_rubrics b ON b.position_id=cp.position_id AND b.is_active=1 LEFT JOIN trainee_assessment_score_rules r ON r.criterion_id=c.id AND r.rubric_id=b.id WHERE EXISTS(SELECT 1 FROM trainee_assessment_score_rules sx JOIN trainee_assessment_criteria cx ON cx.id=sx.criterion_id WHERE sx.rubric_id=b.id AND cx.employment_status=c.employment_status) ORDER BY cp.position_id,b.month_from,a.sort_order,a.id,c.sort_order,c.id,r.score DESC`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Aspect
	var ai, ci = -1, -1
	for rows.Next() {
		var aid, cid uint64
		var an, desc, rd string
		var weight float64
		var metaSpecial float64
		var score int
		var min int
		var max sql.NullInt64
		var meta Criterion
		if e = rows.Scan(&aid, &an, &cid, &desc, &weight, &score, &min, &max, &rd, &metaSpecial, &meta.RubricID, &meta.DepartmentID, &meta.MonthFrom, &meta.MonthTo, &meta.RubricName, &meta.EmploymentStatus); e != nil {
			return nil, e
		}
		if ai < 0 || out[ai].ID != aid {
			out = append(out, Aspect{ID: aid, Name: an})
			ai = len(out) - 1
			ci = -1
		}
		if ci < 0 || out[ai].Criteria[ci].ID != cid {
			meta.ID, meta.AspectID, meta.AspectName, meta.Description, meta.Weight = cid, aid, an, desc, weight
			out[ai].Criteria = append(out[ai].Criteria, meta)
			ci = len(out[ai].Criteria) - 1
		}
		label := fmt.Sprintf("%d+ temuan", min)
		if max.Valid {
			if int64(min) == max.Int64 {
				label = fmt.Sprintf("%d temuan", min)
			} else {
				label = fmt.Sprintf("%d–%d temuan", min, max.Int64)
			}
		}
		if score > 0 {
			out[ai].Criteria[ci].Rules = append(out[ai].Criteria[ci].Rules, Rule{Score: score, Description: rd, FindingLabel: label, FindingMin: min, FindingMax: int(max.Int64), HasFindingMax: max.Valid, SpecialDeduction: metaSpecial})
		}
	}
	for ai := range out {
		for ci := range out[ai].Criteria {
			out[ai].Criteria[ci].Complete = criterionRulesComplete(out[ai].Criteria[ci])
		}
	}
	return out, rows.Err()
}
func (r *Repository) Assessment(ctx context.Context, id, userID uint64, all bool) (Assessment, error) {
	items, e := r.Assessments(ctx, userID, all, ListFilter{})
	if e != nil {
		return Assessment{}, e
	}
	for _, x := range items {
		if x.ID == id {
			return x, nil
		}
	}
	return Assessment{}, sql.ErrNoRows
}
func (r *Repository) DetailScores(ctx context.Context, id uint64) (map[uint64]int, error) {
	rows, e := r.db.QueryContext(ctx, `SELECT criterion_id,COALESCE(score,0) FROM trainee_assessment_details WHERE assessment_id=? AND EXISTS(SELECT 1 FROM trainee_assessments st WHERE st.id=assessment_id AND `+storescope.SQL(ctx, "st.store_id")+`)`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[uint64]int{}
	for rows.Next() {
		var cid uint64
		var score int
		if e = rows.Scan(&cid, &score); e != nil {
			return nil, e
		}
		out[cid] = score
	}
	return out, rows.Err()
}
func (r *Repository) AssessmentDetails(ctx context.Context, id uint64) ([]AssessmentDetail, error) {
	rows, e := r.db.QueryContext(ctx, `SELECT aspect_name,criterion_description,weight,COALESCE(score,0),COALESCE(special_deduction_percentage,0) FROM trainee_assessment_details WHERE assessment_id=? AND EXISTS(SELECT 1 FROM trainee_assessments st WHERE st.id=assessment_id AND `+storescope.SQL(ctx, "st.store_id")+`) ORDER BY criterion_id`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []AssessmentDetail
	for rows.Next() {
		var item AssessmentDetail
		if e = rows.Scan(&item.AspectName, &item.CriterionDescription, &item.Weight, &item.Score, &item.SpecialDeduction); e != nil {
			return nil, e
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
func (r *Repository) Create(ctx context.Context, userID uint64, assessorName string, input Input, all bool) (uint64, error) {
	return r.save(ctx, 0, userID, assessorName, input, all)
}
func (r *Repository) Update(ctx context.Context, id, userID uint64, assessorName string, input Input, all bool) (uint64, error) {
	return r.save(ctx, id, userID, assessorName, input, all)
}
func (r *Repository) save(ctx context.Context, id, userID uint64, assessorName string, input Input, all bool) (uint64, error) {
	tx, e := r.db.BeginTx(ctx, nil)
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	var t Trainee
	trainees, e := r.Trainees(ctx, userID, all)
	if e != nil {
		return 0, e
	}
	for _, x := range trainees {
		if x.EmployeeID == input.TraineeEmployeeID {
			t = x
		}
	}
	if t.EmployeeID == 0 {
		return 0, sql.ErrNoRows
	}
	if t.DepartmentID != input.DepartmentID || input.RubricID == 0 {
		return 0, ErrInvalid
	}
	// Serialize edits to the header and its detail rows.
	if id != 0 {
		var date string
		if e = tx.QueryRowContext(ctx, `SELECT DATE_FORMAT(assessment_date,'%Y-%m-%d') FROM trainee_assessments WHERE id=? AND `+storescope.SQL(ctx, "store_id")+` FOR UPDATE`, id).Scan(&date); e != nil {
			return 0, e
		}
		if !editableAssessmentMonth(date, time.Now()) || !editableAssessmentMonth(input.AssessmentDate, time.Now()) {
			return 0, ErrFinal
		}
	}
	var assessorAssignment sql.NullInt64
	var assessorPosition sql.NullString
	_ = tx.QueryRowContext(ctx, `SELECT a.id,p.name FROM users u JOIN employee_assignments a ON a.employee_id=u.employee_id AND a.ended_at IS NULL JOIN positions p ON p.id=a.position_id WHERE u.id=?`, userID).Scan(&assessorAssignment, &assessorPosition)
	signed := any(nil)
	if input.Status == "final" {
		signed = "CURRENT_TIMESTAMP(6)"
	}
	_ = signed
	if id == 0 {
		res, e := tx.ExecContext(ctx, `INSERT INTO trainee_assessments(assessor_user_id,store_id,employee_name,employee_number,department_name,store_name,training_month,assessment_date,notes,status,assessor_name,assessor_signed_at,trainee_employee_id,trainee_assignment_id,assessor_assignment_id,trainee_position_name,assessor_position_name) VALUES(?,?,?,?,?,?,?,?,?,?,?,IF(?='final',CURRENT_TIMESTAMP(6),NULL),?,?,?,?,?)`, userID, t.StoreID, t.Name, t.EmployeeNumber, t.DepartmentName, t.StoreName, input.TrainingMonth, input.AssessmentDate, nullText(input.Notes), input.Status, assessorName, input.Status, t.EmployeeID, t.AssignmentID, nullInt(assessorAssignment), t.PositionName, nullString(assessorPosition))
		if e != nil {
			return 0, e
		}
		v, _ := res.LastInsertId()
		id = uint64(v)
	} else {
		res, e := tx.ExecContext(ctx, `UPDATE trainee_assessments SET store_id=?,employee_name=?,employee_number=?,department_name=?,store_name=?,training_month=?,assessment_date=?,notes=?,status=?,assessor_name=?,assessor_signed_at=IF(?='final',COALESCE(assessor_signed_at,CURRENT_TIMESTAMP(6)),NULL),trainee_employee_id=?,trainee_assignment_id=?,assessor_assignment_id=?,trainee_position_name=?,assessor_position_name=? WHERE id=?`, t.StoreID, t.Name, t.EmployeeNumber, t.DepartmentName, t.StoreName, input.TrainingMonth, input.AssessmentDate, nullText(input.Notes), input.Status, assessorName, input.Status, t.EmployeeID, t.AssignmentID, nullInt(assessorAssignment), t.PositionName, nullString(assessorPosition), id)
		if e != nil {
			return 0, e
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			var exists int
			if tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM trainee_assessments WHERE id=?`, id).Scan(&exists) != nil || exists == 0 {
				return 0, sql.ErrNoRows
			}
		}
		if _, e = tx.ExecContext(ctx, `DELETE FROM trainee_assessment_details WHERE assessment_id=? AND EXISTS(SELECT 1 FROM trainee_assessments st WHERE st.id=assessment_id AND `+storescope.SQL(ctx, "st.store_id")+`)`, id); e != nil {
			return 0, e
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE trainee_assessments SET department_id=?,position_id=?,rubric_id=? WHERE id=?`, t.OrganizationDepartmentID, input.DepartmentID, input.RubricID, id); e != nil {
		return 0, e
	}
	for _, d := range input.Details {
		var score any
		if d.Score > 0 {
			score = d.Score
		}
		res, insertErr := tx.ExecContext(ctx, `INSERT INTO trainee_assessment_details(assessment_id,criterion_id,aspect_name,criterion_description,weight,score,criterion_code,score_rule_description,finding_min,finding_max,special_deduction_percentage) SELECT ?,c.id,a.name,c.description,c.weight,?,c.code,s.description,s.finding_min,s.finding_max,s.special_deduction_percentage FROM trainee_assessment_criteria c JOIN trainee_assessment_aspects a ON a.id=c.aspect_id JOIN trainee_assessment_criterion_positions cp ON cp.criterion_id=c.id JOIN trainee_assessment_rubrics b ON b.position_id=cp.position_id LEFT JOIN trainee_assessment_score_rules s ON s.criterion_id=c.id AND s.rubric_id=b.id AND s.score=? WHERE c.id=? AND b.id=? AND cp.position_id=? AND b.is_active=1 AND (? IS NULL OR s.score IS NOT NULL)`, id, score, score, d.CriterionID, input.RubricID, input.DepartmentID, score)
		e = insertErr
		if e != nil {
			return 0, e
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return 0, ErrInvalid
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE trainee_assessments a SET
 a.special_deduction_percentage=COALESCE((SELECT MAX(d.special_deduction_percentage) FROM trainee_assessment_details d WHERE d.assessment_id=a.id),0),
 a.special_deduction_reason=(SELECT LEFT(CONCAT(d.criterion_description,' — ',d.score_rule_description),500) FROM trainee_assessment_details d WHERE d.assessment_id=a.id AND d.special_deduction_percentage>0 ORDER BY d.special_deduction_percentage DESC,d.criterion_id LIMIT 1)
 WHERE a.id=?`, id); e != nil {
		return 0, e
	}
	if input.Status == "final" {
		var category string
		var deduction float64
		if e = tx.QueryRowContext(ctx, `SELECT c.name,c.deduction_percentage
			FROM (SELECT ROUND(SUM(weight*score)/NULLIF(SUM(weight),0),2) average_score FROM trainee_assessment_details WHERE assessment_id=?) v
			JOIN trainee_assessment_result_categories c ON c.is_active=1 AND v.average_score BETWEEN c.minimum_score AND c.maximum_score`, id).Scan(&category, &deduction); e != nil {
			if e == sql.ErrNoRows {
				return 0, ErrInvalid
			}
			return 0, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE trainee_assessments SET result_category_name=?,result_deduction_percentage=? WHERE id=?`, category, deduction, id); e != nil {
			return 0, e
		}
	}
	if e = tx.Commit(); e != nil {
		return 0, e
	}
	return id, nil
}
func (r *Repository) Delete(ctx context.Context, id, userID uint64, all bool) error {
	if _, e := r.Assessment(ctx, id, userID, all); e != nil {
		return e
	}
	res, e := r.db.ExecContext(ctx, `DELETE FROM trainee_assessments WHERE id=? AND (? OR status='draft')`, id, all)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
func nullText(v string) any {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return v
}
func nullInt(v sql.NullInt64) any {
	if v.Valid {
		return v.Int64
	}
	return nil
}
func nullString(v sql.NullString) any {
	if v.Valid {
		return v.String
	}
	return nil
}

func (r *Repository) findRubric(ctx context.Context, positionID uint64, status string, month uint64) (uint64, error) {
	var id uint64
	err := r.db.QueryRowContext(ctx, `SELECT b.id FROM trainee_assessment_rubrics b WHERE b.position_id=? AND b.is_active=1 AND b.month_from<=? AND EXISTS(SELECT 1 FROM trainee_assessment_score_rules sr JOIN trainee_assessment_criteria c ON c.id=sr.criterion_id WHERE sr.rubric_id=b.id AND c.employment_status=? AND EXISTS(SELECT 1 FROM trainee_assessment_criterion_positions cp WHERE cp.criterion_id=c.id AND cp.position_id=b.position_id)) ORDER BY b.month_from DESC,COALESCE(b.month_to,65535) DESC,b.id DESC LIMIT 1`, positionID, month, status).Scan(&id)
	return id, err
}
