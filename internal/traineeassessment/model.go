package traineeassessment

import "sort"

type Assessment struct {
	CurrentPositionID                                                                       uint64
	StartedAt                                                                               string
	HasQuestions                                                                            bool
	CanAssess                                                                               bool
	CanEdit                                                                                 bool
	NotStartedYet                                                                           bool
	ID, TraineeEmployeeID, TrainingMonth                                                    uint64
	EmployeeNumber, EmployeeName, PositionName, DepartmentName, StoreName, EmploymentStatus string
	AssessmentDate, Notes, Status, AssessorName, AssessorPosition                           string
	TotalScore, TotalWeight, AverageScore                                                   float64
	RawAverageScore, SpecialDeduction, DeductionPercentage                                  float64
	SpecialReason                                                                           string
	Rating                                                                                  string
	ScoredCount, CriterionCount                                                             int
	Details                                                                                 []AssessmentDetail
}
type ListFilter struct {
	Month int
	Year  int
}
type AssessmentDetail struct {
	AspectName, CriterionDescription string
	Weight                           float64
	Score                            int
	SpecialDeduction                 float64
}
type Trainee struct {
	EmploymentStatus                                              string
	DepartmentID, OrganizationDepartmentID                        uint64
	EmployeeID, AssignmentID, StoreID                             uint64
	EmployeeNumber, Name, PositionName, DepartmentName, StoreName string
	StartedAt                                                     string
}
type Rule struct {
	Score            int
	Description      string
	FindingLabel     string
	FindingMin       int
	FindingMax       int
	HasFindingMax    bool
	SpecialDeduction float64
}
type Criterion struct {
	EmploymentStatus                           string
	RubricID, DepartmentID, MonthFrom, MonthTo uint64
	RubricName                                 string
	ID, AspectID                               uint64
	AspectName, Description                    string
	Weight                                     float64
	Score                                      int
	Rules                                      []Rule
	Complete                                   bool
}

func criterionRulesComplete(c Criterion) bool {
	if len(c.Rules) == 5 {
		return true
	}
	if len(c.Rules) < 2 || len(c.Rules) > 4 {
		return false
	}
	rules := append([]Rule(nil), c.Rules...)
	sort.Slice(rules, func(i, j int) bool { return rules[i].FindingMin < rules[j].FindingMin })
	next, hasDefault := 0, false
	for i, rule := range rules {
		if rule.FindingMin != next {
			return false
		}
		if rule.Score == 5 {
			hasDefault = true
		}
		if !rule.HasFindingMax {
			return hasDefault && i == len(rules)-1
		}
		next = rule.FindingMax + 1
	}
	return false
}

type Aspect struct {
	ID       uint64
	Name     string
	Criteria []Criterion
}
type FormData struct {
	Assessment Assessment
	Trainees   []Trainee
	Aspects    []Aspect
	Categories []ResultCategory
	Editing    bool
}
type ResultCategory struct {
	Name                        string
	Minimum, Maximum, Deduction float64
}
type DetailInput struct {
	CriterionID uint64
	Score       int
}
type Input struct {
	EmploymentStatus                 string
	RubricID, DepartmentID           uint64
	TraineeEmployeeID, TrainingMonth uint64
	AssessmentDate, Notes, Status    string
	Details                          []DetailInput
}
