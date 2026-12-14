package employee

import "database/sql"

type Employee struct {
	WorkingMonth                                               int
	JobLevelName                                               string
	CompanyID                                                  uint64
	CompanyName                                                string
	ID, CurrentAssignmentID, PositionID, DepartmentID, StoreID uint64
	EmployeeNumber, Name, Email, Phone, Status                 string
	EmploymentStatus, PositionName, DepartmentName, StoreName  string
	AssignmentStartedAt, AssignmentEndedAt, EmploymentEndedAt  string
	BirthPlace, BirthDate, Gender, Address, JoinedDate         string
	EmergencyContactName, EmergencyContactPhone                string
	EmergencyContactRelationship                               string
	HasProfile, HasCurrentAssignment, HasUser                  bool
	AssignmentCount, SubordinateCount                          int
}

type Profile struct {
	CompanyID                                                                               uint64
	CompanyName                                                                             string
	EmployeeID                                                                              uint64
	EmployeeNumber, EmployeeName                                                            string
	BirthPlace, BirthDate, Gender, Address, JoinedDate, EmploymentEndedAt, EmploymentStatus string
	PhotoPath, EmergencyContactName, EmergencyContactPhone, EmergencyContactRelationship    string
}

type Assignment struct {
	ID, EmployeeID, PositionID, DepartmentID, StoreID                                   uint64
	EmployeeNumber, EmployeeName, PositionName, JobLevelName, DepartmentName, StoreName string
	StartedAt, EndedAt                                                                  string
	Current                                                                             bool
}

type ReportingLine struct {
	ID, EmployeeAssignmentID, SupervisorAssignmentID     uint64
	EmployeeNumber, EmployeeName, EmployeePosition       string
	EmployeeDepartment, EmployeeStore, EmploymentStatus  string
	JobLevelName                                         string
	SupervisorNumber, SupervisorName, SupervisorPosition string
	StartedAt, EndedAt                                   string
	Current                                              bool
}

type Option struct {
	ID           uint64
	DepartmentID uint64
	EmployeeID   uint64
	RankOrder    uint16
	LevelCode    string
	Label        string
}

type EmployeeInput struct {
	CompanyID                                                                 uint64
	EmployeeNumber, Name, Email, Phone, Status                                string
	BirthPlace, BirthDate, Gender, Address, JoinedDate, EmploymentEndedAt     string
	EmploymentStatus                                                          string
	EmergencyContactName, EmergencyContactPhone, EmergencyContactRelationship string
	PositionID, DepartmentID, StoreID                                         uint64
	AssignmentStartedAt                                                       string
}
type ProfileInput struct {
	CompanyID                                                                               uint64
	EmployeeID                                                                              uint64
	BirthPlace, BirthDate, Gender, Address, JoinedDate, EmploymentEndedAt, EmploymentStatus string
	PhotoPath, EmergencyContactName, EmergencyContactPhone, EmergencyContactRelationship    string
}
type AssignmentInput struct {
	EmployeeID, PositionID, DepartmentID, StoreID uint64
	StartedAt, EndedAt                            string
}
type ReportingLineInput struct {
	EmployeeAssignmentID, SupervisorAssignmentID uint64
	StartedAt, EndedAt                           string
}

func nullableID(v uint64) any {
	if v == 0 {
		return nil
	}
	return v
}

func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func scanString(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}
