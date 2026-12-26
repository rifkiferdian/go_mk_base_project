package traineeassessment

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

func editableAssessmentMonth(date string, now time.Time) bool {
	d, err := time.Parse("2006-01-02", date)
	now = now.In(time.FixedZone("WIB", 7*60*60))
	return err == nil && d.Year() == now.Year() && d.Month() == now.Month()
}

func monthlyFilter(month, year string, now time.Time) ListFilter {
	now = now.In(time.FixedZone("WIB", 7*60*60))
	m, _ := strconv.Atoi(month)
	y, _ := strconv.Atoi(year)
	if m < 1 || m > 12 {
		m = int(now.Month())
	}
	if y < 1 || y > 9999 {
		y = now.Year()
	}
	return ListFilter{Month: m, Year: y}
}

// Keep authorized saved snapshots and add current subordinates without a record
// in the selected calendar month. Training month is a separate rubric selector.
func monthlyRoster(items []Assessment, trainees []Trainee) []Assessment {
	seen := make(map[uint64]bool)
	for _, item := range items {
		seen[item.TraineeEmployeeID] = true
	}
	for _, t := range trainees {
		if seen[t.EmployeeID] {
			continue
		}
		seen[t.EmployeeID] = true
		items = append(items, Assessment{TraineeEmployeeID: t.EmployeeID, EmployeeNumber: t.EmployeeNumber,
			EmployeeName: t.Name, PositionName: t.PositionName, DepartmentName: t.DepartmentName,
			StoreName: t.StoreName, EmploymentStatus: t.EmploymentStatus, Status: "unreviewed", CurrentPositionID: t.DepartmentID, StartedAt: t.StartedAt})
	}
	sort.SliceStable(items, func(i, j int) bool {
		left, right := strings.ToLower(items[i].EmployeeName), strings.ToLower(items[j].EmployeeName)
		if left == right {
			return items[i].EmployeeNumber < items[j].EmployeeNumber
		}
		return left < right
	})
	return items
}

func (s *Service) Monthly(ctx context.Context, uid uint64, roles string, filter ListFilter) ([]Assessment, error) {
	items, err := s.List(ctx, uid, roles, filter)
	if err != nil {
		return nil, err
	}
	wide := wideAccess(ctx)
	trainees, err := s.repository.Trainees(ctx, uid, wide)
	if err != nil {
		return nil, err
	}
	items = monthlyRoster(items, trainees)
	allowedIDs := make(map[uint64]bool, len(trainees))
	for _, trainee := range trainees {
		allowedIDs[trainee.EmployeeID] = true
	}
	for i := range items {
		items[i].CanAssess = allowedIDs[items[i].TraineeEmployeeID]
		items[i].CanEdit = items[i].CanAssess && editableAssessmentMonth(items[i].AssessmentDate, time.Now())
	}
	assessmentDate := time.Date(filter.Year, time.Month(filter.Month), 1, 0, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	now := time.Now().In(assessmentDate.Location())
	if filter.Year == now.Year() && filter.Month == int(now.Month()) {
		assessmentDate = now
	}
	aspects, err := s.repository.Rubric(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Status != "unreviewed" {
			continue
		}
		start, err := time.Parse("2006-01-02", items[i].StartedAt)
		if err != nil {
			continue
		}
		if start.After(assessmentDate) {
			items[i].NotStartedYet = true
			continue
		}
		month := (assessmentDate.Year()-start.Year())*12 + int(assessmentDate.Month()-start.Month())
		if start.Day() <= 15 {
			month++
		}
		if month < 1 || month > 24 {
			continue
		}
		items[i].TrainingMonth = uint64(month)
		rubricID, err := s.repository.findRubric(ctx, items[i].CurrentPositionID, items[i].EmploymentStatus, uint64(month))
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		count := 0
		complete := true
		for _, aspect := range aspects {
			for _, criterion := range aspect.Criteria {
				if criterion.RubricID == rubricID && criterion.DepartmentID == items[i].CurrentPositionID && criterion.EmploymentStatus == items[i].EmploymentStatus {
					count++
					if !criterionRulesComplete(criterion) {
						complete = false
					}
				}
			}
		}
		items[i].HasQuestions = complete && count > 0
	}
	return items, nil
}

func (r *Repository) canCreate(ctx context.Context, userStoreID string, all bool) (bool, error) {
	if all {
		return true, nil
	}
	var allowed bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM permissions p WHERE p.name='trainee_assessments.create' AND p.guard_name='web' AND (EXISTS(SELECT 1 FROM user_store_permissions up WHERE up.user_store_id=? AND up.permission_id=p.id) OR EXISTS(SELECT 1 FROM user_store_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id WHERE ur.user_store_id=? AND rp.permission_id=p.id)))`, userStoreID, userStoreID).Scan(&allowed)
	return allowed, err
}

func prefillMonthlyForm(f *FormData, employeeID uint64, filter ListFilter, now time.Time) error {
	now = now.In(time.FixedZone("WIB", 7*60*60))
	date := time.Date(filter.Year, time.Month(filter.Month), 1, 0, 0, 0, 0, now.Location())
	if filter.Year == now.Year() && filter.Month == int(now.Month()) {
		date = now
	}
	f.Assessment.AssessmentDate = date.Format("2006-01-02")
	if employeeID == 0 {
		return nil
	}
	for _, t := range f.Trainees {
		if t.EmployeeID == employeeID {
			f.Assessment.TraineeEmployeeID = employeeID
			return nil
		}
	}
	return sql.ErrNoRows
}
