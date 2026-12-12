package traineeassessment

type Assessment struct {
	CurrentPositionID                                                                       uint64
	StartedAt                                                                               string
	HasQuestions                                                                            bool
	NotStartedYet                                                                           bool
	ID, TraineeEmployeeID, TrainingMonth                                                    uint64
	EmployeeNumber, EmployeeName, PositionName, DepartmentName, StoreName, EmploymentStatus string
	AssessmentDate, Notes, Status, AssessorName, AssessorPosition                           string
	TotalScore, TotalWeight, AverageScore                                                   float64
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
}
type Trainee struct {
	EmploymentStatus                                              string
	DepartmentID, OrganizationDepartmentID                        uint64
	EmployeeID, AssignmentID, StoreID                             uint64
	EmployeeNumber, Name, PositionName, DepartmentName, StoreName string
	StartedAt                                                     string
}
type Rule struct {
	Score        int
	Description  string
	FindingLabel string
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
