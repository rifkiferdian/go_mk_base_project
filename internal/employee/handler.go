package employee

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/auth"
	"mksiaga/internal/navigation"
	"mksiaga/internal/storescope"
)

type Handler struct {
	appName    string
	service    *Service
	navigation *navigation.Service
}

func NewHandler(a string, s *Service, n *navigation.Service) *Handler { return &Handler{a, s, n} }
func (h *Handler) Employees(c *gin.Context) {
	items, e := h.service.Employees(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	positions, e := h.service.PositionOptions(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	departments, e := h.service.DepartmentOptions(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	stores, e := h.service.StoreOptions(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	companies, err := h.service.CompanyOptions(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	active, inactive, assigned := 0, 0, 0
	for _, x := range items {
		if x.Status == "active" {
			active++
		} else {
			inactive++
		}
		if x.HasCurrentAssignment {
			assigned++
		}
	}
	h.render(c, "employee/employees.html", "employees", gin.H{"Companies": companies, "Title": "Karyawan", "Employees": items, "Positions": positions, "Departments": departments, "Stores": stores, "EmployeeCount": len(items), "ActiveCount": active, "InactiveCount": inactive, "AssignedCount": assigned})
}
func (h *Handler) CreateEmployee(c *gin.Context) {
	if !h.csrf(c, "employees") {
		return
	}
	h.result(c, "employees", h.service.CreateEmployee(c, employeeInput(c)), "employee-created")
}
func (h *Handler) UpdateEmployee(c *gin.Context) {
	if !h.csrf(c, "employees") {
		return
	}
	id, ok := id(c)
	if !ok {
		h.redirect(c, "employees", "error", "invalid")
		return
	}
	h.result(c, "employees", h.service.UpdateEmployee(c, id, employeeInput(c)), "employee-updated")
}
func (h *Handler) DeleteEmployee(c *gin.Context) {
	if !h.csrf(c, "employees") {
		return
	}
	id, ok := id(c)
	if !ok {
		h.redirect(c, "employees", "error", "invalid")
		return
	}
	if storescope.All(c) && c.PostForm("confirm_employee_delete") != "yes" {
		h.redirect(c, "employees", "error", "invalid")
		return
	}
	h.result(c, "employees", h.service.DeleteEmployee(c, id), "employee-deleted")
}
func employeeInput(c *gin.Context) EmployeeInput {
	x := EmployeeInput{CompanyID: companyID(c),
		EmployeeNumber: c.PostForm("employee_number"), Name: c.PostForm("name"), Email: c.PostForm("email"), Phone: c.PostForm("phone"), Status: c.PostForm("status"),
		BirthPlace: c.PostForm("birth_place"), BirthDate: c.PostForm("birth_date"), Gender: c.PostForm("gender"), Address: c.PostForm("address"),
		JoinedDate: c.PostForm("joined_date"), EmploymentEndedAt: c.PostForm("employment_ended_at"), EmploymentStatus: c.PostForm("employment_status"),
		EmergencyContactName: c.PostForm("emergency_contact_name"), EmergencyContactPhone: c.PostForm("emergency_contact_phone"), EmergencyContactRelationship: c.PostForm("emergency_contact_relationship"),
	}
	if c.PostForm("position_id") != "" {
		x.PositionID, _ = strconv.ParseUint(c.PostForm("position_id"), 10, 64)
		x.DepartmentID, _ = strconv.ParseUint(c.PostForm("department_id"), 10, 64)
		x.StoreID, _ = strconv.ParseUint(c.PostForm("store_id"), 10, 64)
		x.AssignmentStartedAt = c.PostForm("assignment_started_at")
	}
	return x
}

func (h *Handler) Profiles(c *gin.Context) {
	items, e := h.service.Profiles(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	available, e := h.service.EmployeesWithoutProfile(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	companies, err := h.service.CompanyOptions(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.render(c, "employee/profiles.html", "employee-profiles", gin.H{"Companies": companies, "Title": "Biodata Karyawan", "Profiles": items, "AvailableEmployees": available, "ProfileCount": len(items), "IncompleteCount": len(available)})
}
func (h *Handler) CreateProfile(c *gin.Context) {
	if !h.csrf(c, "employee-profiles") {
		return
	}
	x, ok := profileInput(c)
	if !ok {
		h.redirect(c, "employee-profiles", "error", "invalid")
		return
	}
	h.result(c, "employee-profiles", h.service.CreateProfile(c, x), "profile-created")
}
func (h *Handler) UpdateProfile(c *gin.Context) {
	if !h.csrf(c, "employee-profiles") {
		return
	}
	id, ok := id(c)
	x, xok := profileInput(c)
	if !ok || !xok {
		h.redirect(c, "employee-profiles", "error", "invalid")
		return
	}
	h.result(c, "employee-profiles", h.service.UpdateProfile(c, id, x), "profile-updated")
}
func (h *Handler) DeleteProfile(c *gin.Context) {
	if !h.csrf(c, "employee-profiles") {
		return
	}
	id, ok := id(c)
	if !ok {
		h.redirect(c, "employee-profiles", "error", "invalid")
		return
	}
	h.result(c, "employee-profiles", h.service.DeleteProfile(c, id), "profile-deleted")
}
func profileInput(c *gin.Context) (ProfileInput, bool) {
	v, e := strconv.ParseUint(c.PostForm("employee_id"), 10, 64)
	if e != nil && c.PostForm("employee_id") != "" {
		return ProfileInput{}, false
	}
	return ProfileInput{CompanyID: companyID(c), EmployeeID: v, BirthPlace: c.PostForm("birth_place"), BirthDate: c.PostForm("birth_date"), Gender: c.PostForm("gender"), Address: c.PostForm("address"), JoinedDate: c.PostForm("joined_date"), EmploymentEndedAt: c.PostForm("employment_ended_at"), EmploymentStatus: c.PostForm("employment_status"), PhotoPath: c.PostForm("photo_path"), EmergencyContactName: c.PostForm("emergency_contact_name"), EmergencyContactPhone: c.PostForm("emergency_contact_phone"), EmergencyContactRelationship: c.PostForm("emergency_contact_relationship")}, true
}

func (h *Handler) Assignments(c *gin.Context) {
	items, e := h.service.Assignments(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	employees, _ := h.service.EmployeeOptions(c)
	positions, _ := h.service.PositionOptions(c)
	departments, _ := h.service.DepartmentOptions(c)
	stores, _ := h.service.StoreOptions(c)
	current := 0
	for _, x := range items {
		if x.Current {
			current++
		}
	}
	h.render(c, "employee/assignments.html", "employee-assignments", gin.H{"Title": "Penempatan Karyawan", "Assignments": items, "Employees": employees, "Positions": positions, "Departments": departments, "Stores": stores, "AssignmentCount": len(items), "CurrentCount": current})
}
func (h *Handler) CreateAssignment(c *gin.Context) {
	if !h.csrf(c, "employee-assignments") {
		return
	}
	x, ok := assignmentInput(c)
	if !ok {
		h.redirect(c, "employee-assignments", "error", "invalid")
		return
	}
	h.result(c, "employee-assignments", h.service.CreateAssignment(c, x), "assignment-created")
}
func (h *Handler) UpdateAssignment(c *gin.Context) {
	if !h.csrf(c, "employee-assignments") {
		return
	}
	id, ok := id(c)
	x, xok := assignmentInput(c)
	if !ok || !xok {
		h.redirect(c, "employee-assignments", "error", "invalid")
		return
	}
	h.result(c, "employee-assignments", h.service.UpdateAssignment(c, id, x), "assignment-updated")
}
func (h *Handler) DeleteAssignment(c *gin.Context) {
	if !h.csrf(c, "employee-assignments") {
		return
	}
	id, ok := id(c)
	if !ok {
		h.redirect(c, "employee-assignments", "error", "invalid")
		return
	}
	h.result(c, "employee-assignments", h.service.DeleteAssignment(c, id), "assignment-deleted")
}
func assignmentInput(c *gin.Context) (AssignmentInput, bool) {
	vals := make([]uint64, 4)
	for i, k := range []string{"employee_id", "position_id", "department_id", "store_id"} {
		v, e := strconv.ParseUint(c.PostForm(k), 10, 64)
		if e != nil {
			return AssignmentInput{}, false
		}
		vals[i] = v
	}
	return AssignmentInput{EmployeeID: vals[0], PositionID: vals[1], DepartmentID: vals[2], StoreID: vals[3], StartedAt: c.PostForm("started_at")}, true
}

func (h *Handler) ReportingLines(c *gin.Context) {
	items, e := h.service.ReportingLines(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	options, e := h.service.repository.ReportingAssignmentOptions(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	current := 0
	unassigned := 0
	for _, x := range items {
		if x.Current {
			current++
		} else if x.ID == 0 {
			unassigned++
		}
	}
	swapSupervisors := []Option{}
	for _, option := range options {
		if option.LevelCode == "supervisor" {
			swapSupervisors = append(swapSupervisors, option)
		}
	}
	h.render(c, "employee/reporting_lines.html", "employee-reporting-lines", gin.H{"Title": "Struktur Supervisi", "ReportingLines": items, "Assignments": options, "SupervisorAssignments": options, "SwapSupervisorAssignments": swapSupervisors, "ReportingCount": len(items), "CurrentCount": current, "UnassignedCount": unassigned})
}
func (h *Handler) CreateReportingLine(c *gin.Context) {
	if !h.csrf(c, "employee-reporting-lines") {
		return
	}
	x, ok := reportingInput(c)
	if !ok {
		h.redirect(c, "employee-reporting-lines", "error", "invalid")
		return
	}
	h.reportingResult(c, h.service.CreateReportingLine(c, x), x, "reporting-created")
}
func (h *Handler) UpdateReportingLine(c *gin.Context) {
	if !h.csrf(c, "employee-reporting-lines") {
		return
	}
	id, ok := id(c)
	x, xok := reportingInput(c)
	if !ok || !xok {
		h.redirect(c, "employee-reporting-lines", "error", "invalid")
		return
	}
	h.reportingResult(c, h.service.UpdateReportingLine(c, id, x), x, "reporting-updated")
}

func (h *Handler) reportingResult(c *gin.Context, err error, input ReportingLineInput, success string) {
	if err == nil && input.EndedAt != "" && input.EndedAt < time.Now().In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02") {
		c.Redirect(http.StatusSeeOther, "/master/employee-reporting-lines/history?success="+url.QueryEscape(success))
		return
	}
	h.result(c, "employee-reporting-lines", err, success)
}
func (h *Handler) DeleteReportingLine(c *gin.Context) {
	if !h.csrf(c, "employee-reporting-lines") {
		return
	}
	id, ok := id(c)
	if !ok {
		h.redirect(c, "employee-reporting-lines", "error", "invalid")
		return
	}
	h.result(c, "employee-reporting-lines", h.service.DeleteReportingLine(c, id), "reporting-deleted")
}
func reportingInput(c *gin.Context) (ReportingLineInput, bool) {
	a, e := strconv.ParseUint(c.PostForm("employee_assignment_id"), 10, 64)
	b, e2 := strconv.ParseUint(c.PostForm("supervisor_assignment_id"), 10, 64)
	return ReportingLineInput{a, b, c.PostForm("started_at"), c.PostForm("ended_at")}, e == nil && e2 == nil
}

func id(c *gin.Context) (uint64, bool) {
	v, e := strconv.ParseUint(c.Param("id"), 10, 64)
	return v, e == nil && v > 0
}
func (h *Handler) csrf(c *gin.Context, page string) bool {
	if auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		return true
	}
	h.redirect(c, page, "error", "csrf")
	return false
}
func (h *Handler) render(c *gin.Context, t, page string, d gin.H) {
	u, _ := auth.CurrentUser(c)
	menus, e := h.navigation.Menus(c, u, page)
	if e != nil {
		h.fail(c, e)
		return
	}
	token, e := auth.CSRFToken(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	d["IsSuperadmin"] = storescope.All(c)
	d["AppName"], d["IsDashboard"], d["Authenticated"] = h.appName, true, true
	d["ActivePage"], d["Section"] = page, "Data Karyawan"
	d["UserName"], d["UserInitials"], d["StoreName"], d["RoleName"] = u.Name, initials(u.Name), u.StoreName, u.RoleName
	d["CSRFToken"], d["Menus"] = token, menus
	d["SuccessMessage"], d["ErrorMessage"] = message(c.Query("success")), message(c.Query("error"))
	c.HTML(http.StatusOK, t, d)
}
func (h *Handler) result(c *gin.Context, page string, e error, success string) {
	if e == nil {
		h.redirect(c, page, "success", success)
		return
	}
	code := "failed"
	switch {
	case errors.Is(e, ErrReportingDuplicate):
		code = "reporting-duplicate"
	case errors.Is(e, ErrHierarchy):
		code = "hierarchy"
	case errors.Is(e, ErrInvalid):
		code = "invalid"
	case errors.Is(e, ErrDuplicate):
		code = "duplicate"
	case errors.Is(e, ErrInUse):
		code = "in-use"
	case errors.Is(e, sql.ErrNoRows):
		code = "not-found"
	default:
		slog.Error("employee operation failed", "page", page, "error", e)
	}
	h.redirect(c, page, "error", code)
}
func (h *Handler) redirect(c *gin.Context, page, key, value string) {
	c.Redirect(http.StatusSeeOther, "/master/"+page+"?"+key+"="+url.QueryEscape(value))
}
func (h *Handler) fail(c *gin.Context, e error) {
	slog.Error("employee module", "error", e)
	c.Redirect(http.StatusSeeOther, "/errors/500")
}
func initials(n string) string {
	p := strings.Fields(n)
	if len(p) == 0 {
		return "US"
	}
	v := string([]rune(strings.ToUpper(p[0]))[0])
	if len(p) > 1 {
		v += string([]rune(strings.ToUpper(p[len(p)-1]))[0])
	}
	return v
}
func message(c string) string {
	return map[string]string{"swapped": "Pertukaran SPV berhasil disimpan.", "employee-created": "Karyawan berhasil ditambahkan.", "employee-updated": "Data karyawan berhasil diperbarui.", "employee-deleted": "Karyawan berhasil dihapus.", "profile-created": "Biodata berhasil ditambahkan.", "profile-updated": "Biodata berhasil diperbarui.", "profile-deleted": "Biodata berhasil dihapus.", "assignment-created": "Penempatan berhasil ditambahkan.", "assignment-updated": "Penempatan berhasil diperbarui.", "assignment-deleted": "Penempatan berhasil dihapus.", "reporting-created": "Relasi supervisi berhasil ditambahkan.", "reporting-updated": "Relasi supervisi berhasil diperbarui.", "reporting-deleted": "Relasi supervisi berhasil dihapus.", "invalid": "Data belum lengkap atau periode tidak valid.", "hierarchy": "Atasan harus memiliki tingkatan jabatan lebih tinggi daripada karyawan yang dipilih.", "duplicate": "Data aktif atau nomor tersebut sudah digunakan.", "reporting-duplicate": "Karyawan ini sudah memiliki atasan aktif atau relasi dengan tanggal mulai yang sama. Periksa relasi yang ada sebelum menambahkannya.", "in-use": "Data masih digunakan oleh data lain.", "not-found": "Data tidak ditemukan.", "csrf": "Sesi form berakhir. Muat ulang halaman.", "failed": "Operasi gagal diproses."}[c]
}

func companyID(c *gin.Context) uint64 {
	raw := c.PostForm("company_id")
	if raw == "" {
		return 0
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return ^uint64(0)
	}
	return id
}
