package assessmentreport

import (
	"context"
	"mksiaga/internal/storescope"
	"sort"
	"strings"
	"time"
)

func (s *Service) Monthly(ctx context.Context, filter Filter, m MonthlyFilter) ([]RecentResult, error) {
	start, err := time.Parse("2006-01", m.Period)
	if err != nil {
		return nil, err
	}
	q := ` AND a.assessment_date>=? AND a.assessment_date<? AND (?=0 OR a.store_id=?) AND (?=0 OR a.position_id=?) AND (?='' OR LOCATE(?,a.employee_name)>0 OR LOCATE(?,a.employee_number)>0)`
	from, until := start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02")
	results, err := s.repository.results(ctx, filter, q, []any{from, until, m.StoreID, m.StoreID, m.PositionID, m.PositionID, m.Search, m.Search, m.Search}, false)
	if err != nil {
		return nil, err
	}
	// Keep saved, authorized historical snapshots and add the current active staff
	// roster where no matching final result exists. Drafts are never final scores.
	assessmentMatch := `a.trainee_employee_id=e.id AND a.assessment_date>=? AND a.assessment_date<?` + reportFilter(ctx)
	query := `SELECT e.name,e.employee_number,p.name,d.name,s.name,
		EXISTS(SELECT 1 FROM trainee_assessments a WHERE a.status='draft' AND ` + assessmentMatch + `)
		FROM employees e
		JOIN employee_assignments ea ON ea.employee_id=e.id AND ea.ended_at IS NULL
		JOIN positions p ON p.id=ea.position_id
		JOIN job_levels j ON j.id=p.job_level_id AND j.code='staff'
		JOIN departments d ON d.id=ea.department_id
		JOIN stores s ON s.id=ea.store_id AND s.status='active' AND s.deleted_at IS NULL
		WHERE e.status='active' AND ea.started_at<? AND ` + storescope.SQL(ctx, "ea.store_id") + ` AND ` + subordinateSQL(ctx, "e.id") + `
		AND (?=0 OR ea.department_id=?)
		AND (?=0 OR EXISTS(SELECT 1 FROM trainee_assessment_rubrics b WHERE b.id=? AND b.position_id=ea.position_id AND b.department_id=ea.department_id))
		AND (?=0 OR ea.store_id=?) AND (?=0 OR ea.position_id=?)
		AND (?='' OR LOCATE(?,e.name)>0 OR LOCATE(?,e.employee_number)>0)
		AND NOT EXISTS(SELECT 1 FROM trainee_assessments a WHERE a.status='final' AND ` + assessmentMatch + `)
		ORDER BY e.name,e.id`
	args := append([]any{from, until}, filterArgs(filter)...)
	args = append(args, until, filter.DepartmentID, filter.DepartmentID, filter.RubricID, filter.RubricID,
		m.StoreID, m.StoreID, m.PositionID, m.PositionID, m.Search, m.Search, m.Search, from, until)
	args = append(args, filterArgs(filter)...)
	rows, err := s.repository.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item := RecentResult{Pending: true}
		if err := rows.Scan(&item.EmployeeName, &item.EmployeeNumber, &item.PositionName, &item.DepartmentName, &item.StoreName, &item.Draft); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(results, func(i, j int) bool {
		left, right := strings.ToLower(results[i].EmployeeName), strings.ToLower(results[j].EmployeeName)
		if left == right {
			return results[i].EmployeeNumber < results[j].EmployeeNumber
		}
		return left < right
	})
	return results, nil
}

func (s *Service) MonthlyOptions(ctx context.Context) ([]MonthlyOption, []MonthlyOption, error) {
	queries := []string{
		`SELECT id,name FROM stores WHERE status='active' AND deleted_at IS NULL AND ` + storescope.SQL(ctx, "id") + ` AND (` + unrestrictedOptionsSQL(ctx) + ` OR EXISTS(SELECT 1 FROM employee_assignments option_member WHERE option_member.store_id=stores.id AND option_member.ended_at IS NULL AND ` + subordinateSQL(ctx, "option_member.employee_id") + `)) ORDER BY name`,
		`SELECT p.id,p.name FROM positions p WHERE EXISTS(SELECT 1 FROM trainee_assessments a WHERE a.position_id=p.id AND a.status='final' AND ` + storescope.SQL(ctx, "a.store_id") + ` AND ` + subordinateSQL(ctx, "a.trainee_employee_id") + `) OR EXISTS(SELECT 1 FROM employee_assignments ea JOIN employees e ON e.id=ea.employee_id JOIN job_levels j ON j.id=p.job_level_id AND j.code='staff' WHERE ea.position_id=p.id AND ea.ended_at IS NULL AND e.status='active' AND ` + storescope.SQL(ctx, "ea.store_id") + ` AND ` + subordinateSQL(ctx, "e.id") + `) ORDER BY p.name`,
	}
	options := make([][]MonthlyOption, 2)
	for i, q := range queries {
		rows, err := s.repository.db.QueryContext(ctx, q)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var o MonthlyOption
			if err = rows.Scan(&o.ID, &o.Name); err != nil {
				rows.Close()
				return nil, nil, err
			}
			options[i] = append(options[i], o)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, nil, err
		}
	}
	return options[0], options[1], nil
}
