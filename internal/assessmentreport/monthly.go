package assessmentreport

import (
	"context"
	"mksiaga/internal/storescope"
	"time"
)

func (s *Service) Monthly(ctx context.Context, filter Filter, m MonthlyFilter) ([]RecentResult, error) {
	start, err := time.Parse("2006-01", m.Period)
	if err != nil {
		return nil, err
	}
	q := ` AND a.assessment_date>=? AND a.assessment_date<? AND (?=0 OR a.store_id=?) AND (?=0 OR a.position_id=?) AND (?='' OR LOCATE(?,a.employee_name)>0 OR LOCATE(?,a.employee_number)>0)`
	return s.repository.results(ctx, filter, q, []any{start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02"), m.StoreID, m.StoreID, m.PositionID, m.PositionID, m.Search, m.Search, m.Search}, false)
}

func (s *Service) MonthlyOptions(ctx context.Context) ([]MonthlyOption, []MonthlyOption, error) {
	queries := []string{
		`SELECT id,name FROM stores WHERE status='active' AND deleted_at IS NULL AND ` + storescope.SQL(ctx, "id") + ` ORDER BY name`,
		`SELECT DISTINCT p.id,p.name FROM positions p JOIN trainee_assessments a ON a.position_id=p.id WHERE a.status='final' AND ` + storescope.SQL(ctx, "a.store_id") + ` ORDER BY p.name`,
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
