package traineeassessment

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"log/slog"
	"mksiaga/internal/auth"
	"mksiaga/internal/navigation"
	"mksiaga/internal/storescope"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Handler struct {
	appName    string
	service    *Service
	navigation *navigation.Service
}

func NewHandler(a string, s *Service, n *navigation.Service) *Handler { return &Handler{a, s, n} }
func (h *Handler) assessmentContext(c *gin.Context, userID uint64) (context.Context, error) {
	u, _ := auth.CurrentUser(c)
	userStoreID, err := strconv.ParseUint(u.UserStoreID, 10, 64)
	if err != nil {
		return nil, err
	}
	allowed, err := auth.HasPermission(c.Request.Context(), h.service.repository.db, userID, userStoreID, "trainee_assessments.view_all")
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	if !allowed {
		return withWideAccess(ctx, false), nil
	}
	wideScope, err := auth.PermissionStoreScope(ctx, h.service.repository.db, u.ID, "trainee_assessments.view_all")
	if err != nil {
		return nil, err
	}
	baseScope, _ := ctx.Value(storescope.Key).(storescope.Scope)
	if !baseScope.All && !wideScope.All {
		permitted := make(map[uint64]bool, len(wideScope.IDs))
		for _, id := range wideScope.IDs {
			permitted[id] = true
		}
		var ids []uint64
		for _, id := range baseScope.IDs {
			if permitted[id] {
				ids = append(ids, id)
			}
		}
		wideScope.IDs = ids
	}
	if baseScope.All {
		wideScope.All = true
	}
	ctx = storescope.With(ctx, wideScope)
	return withWideAccess(ctx, wideScope.All || len(wideScope.IDs) > 0), nil
}
func (h *Handler) Index(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	uid, _ := strconv.ParseUint(u.ID, 10, 64)
	accessCtx, e := h.assessmentContext(c, uid)
	if e != nil {
		h.fail(c, e)
		return
	}
	filter := monthlyFilter(c.Query("month"), c.Query("year"), time.Now())
	items, e := h.service.Monthly(accessCtx, uid, u.RoleName, filter)
	if e != nil {
		h.fail(c, e)
		return
	}
	years, e := h.service.AssessmentYears(accessCtx, uid, u.RoleName)
	if e != nil {
		h.fail(c, e)
		return
	}
	for _, year := range []int{filter.Year, time.Now().In(time.FixedZone("WIB", 25200)).Year()} {
		found := false
		for _, existing := range years {
			found = found || year == existing
		}
		if !found {
			years = append(years, year)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	canInput, e := h.service.repository.canCreate(c, u.UserStoreID, allAccess(u.RoleName))
	if e != nil {
		h.fail(c, e)
		return
	}
	if canInput {
		canInput = false
		for _, item := range items {
			if item.CanAssess {
				canInput = true
				break
			}
		}
	}
	pending, final := 0, 0
	for _, x := range items {
		if x.Status == "final" {
			final++
		} else {
			pending++
		}
	}
	total := len(items)
	status := c.Query("status")
	if status == "pending" || status == "final" {
		filtered := make([]Assessment, 0, len(items))
		for _, item := range items {
			if (status == "pending" && item.Status != "final") || (status == "final" && item.Status == "final") {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	} else {
		status = ""
	}
	employment := c.Query("employment")
	if employment != "" {
		allowed := map[string]bool{"trainee": true, "probation": true, "contract": true, "permanent": true, "daily_worker": true, "post_retirement_daily_worker": true, "unset": true}
		if allowed[employment] {
			filtered := make([]Assessment, 0, len(items))
			for _, item := range items {
				if item.EmploymentStatus == employment || (employment == "unset" && item.EmploymentStatus == "") {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		} else {
			employment = ""
		}
	}
	questions := c.Query("questions")
	if questions == "missing" || questions == "available" {
		filtered := make([]Assessment, 0, len(items))
		for _, item := range items {
			missing := item.Status == "unreviewed" && !item.HasQuestions
			if (questions == "missing" && missing) || (questions == "available" && !missing) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	} else {
		questions = ""
	}
	months := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	periodLabel := months[filter.Month-1] + " " + strconv.Itoa(filter.Year)
	h.render(c, "trainee_assessment/index.html", gin.H{"Title": "Penilaian Trainee", "Assessments": items, "AssessmentCount": total, "PendingCount": pending, "FinalCount": final, "Filter": filter, "Years": years, "CanInput": canInput, "StatusFilter": status, "EmploymentFilter": employment, "QuestionsFilter": questions, "PeriodLabel": periodLabel})
}
func (h *Handler) New(c *gin.Context) { h.form(c, 0) }
func (h *Handler) Edit(c *gin.Context) {
	id, ok := routeID(c)
	if !ok {
		h.redirect(c, "error", "invalid")
		return
	}
	h.form(c, id)
}
func (h *Handler) form(c *gin.Context, id uint64) {
	u, _ := auth.CurrentUser(c)
	uid, _ := strconv.ParseUint(u.ID, 10, 64)
	accessCtx, e := h.assessmentContext(c, uid)
	if e != nil {
		h.fail(c, e)
		return
	}
	f, e := h.service.Form(accessCtx, id, uid, u.RoleName)
	if e != nil {
		if errors.Is(e, sql.ErrNoRows) {
			h.redirect(c, "error", "not-found")
			return
		}
		if errors.Is(e, ErrFinal) {
			h.redirect(c, "error", "final")
			return
		}
		h.fail(c, e)
		return
	}
	if id == 0 {
		eid, err := strconv.ParseUint(c.Query("employee_id"), 10, 64)
		if c.Query("employee_id") != "" && (err != nil || eid == 0) {
			h.redirect(c, "error", "invalid")
			return
		}
		if err := prefillMonthlyForm(&f, eid, monthlyFilter(c.Query("month"), c.Query("year"), time.Now()), time.Now()); err != nil {
			h.redirect(c, "error", "not-found")
			return
		}
	}
	backURL := "/assessments"
	if date, err := time.Parse("2006-01-02", f.Assessment.AssessmentDate); err == nil {
		backURL += "?" + url.Values{"month": {strconv.Itoa(int(date.Month()))}, "year": {strconv.Itoa(date.Year())}}.Encode()
	}
	h.render(c, "trainee_assessment/form.html", gin.H{"Title": map[bool]string{true: "Edit Penilaian", false: "Input Penilaian"}[f.Editing], "Form": f, "BackURL": backURL, "WideAccess": wideAccess(accessCtx)})
}
func (h *Handler) Create(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	uid, _ := strconv.ParseUint(u.ID, 10, 64)
	accessCtx, err := h.assessmentContext(c, uid)
	if err != nil {
		h.fail(c, err)
		return
	}
	x, ok := input(c)
	if !ok {
		h.redirect(c, "error", "invalid")
		return
	}
	_, e := h.service.Create(accessCtx, uid, u.Name, u.RoleName, x)
	h.result(c, e, "created")
}
func (h *Handler) Update(c *gin.Context) {
	id, ok := routeID(c)
	if !ok {
		h.redirect(c, "error", "invalid")
		return
	}
	u, _ := auth.CurrentUser(c)
	uid, _ := strconv.ParseUint(u.ID, 10, 64)
	accessCtx, err := h.assessmentContext(c, uid)
	if err != nil {
		h.fail(c, err)
		return
	}
	x, ok := input(c)
	if !ok {
		h.redirect(c, "error", "invalid")
		return
	}
	_, e := h.service.Update(accessCtx, id, uid, u.Name, u.RoleName, x)
	h.result(c, e, "updated")
}
func (h *Handler) Delete(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	if !allAccess(u.RoleName) {
		c.Redirect(http.StatusSeeOther, "/errors/403")
		return
	}
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(http.StatusSeeOther, "/errors/419")
		return
	}
	id, ok := routeID(c)
	if !ok {
		h.redirect(c, "error", "invalid")
		return
	}
	uid, _ := strconv.ParseUint(u.ID, 10, 64)
	h.result(c, h.service.Delete(c, id, uid, u.RoleName), "deleted")
}
func input(c *gin.Context) (Input, bool) {
	eid, e := strconv.ParseUint(c.PostForm("trainee_employee_id"), 10, 64)
	month, e2 := strconv.ParseUint(c.PostForm("training_month"), 10, 64)
	if e != nil || e2 != nil {
		return Input{}, false
	}
	x := Input{TraineeEmployeeID: eid, TrainingMonth: month, AssessmentDate: c.PostForm("assessment_date"), Notes: c.PostForm("notes"), Status: "final"}
	for k, values := range c.Request.PostForm {
		if !strings.HasPrefix(k, "score_") {
			continue
		}
		keyParts := strings.Split(strings.TrimPrefix(k, "score_"), "_")
		cid, e := strconv.ParseUint(keyParts[0], 10, 64)
		if e != nil {
			continue
		}
		score := 0
		if len(values) > 0 && values[len(values)-1] != "" {
			score, _ = strconv.Atoi(values[len(values)-1])
		}
		x.Details = append(x.Details, DetailInput{CriterionID: cid, Score: score})
	}
	return x, true
}
func routeID(c *gin.Context) (uint64, bool) {
	id, e := strconv.ParseUint(c.Param("id"), 10, 64)
	return id, e == nil && id > 0
}
func (h *Handler) render(c *gin.Context, t string, d gin.H) {
	u, _ := auth.CurrentUser(c)
	menus, e := h.navigation.Menus(c, u, "trainee-assessments")
	if e != nil {
		h.fail(c, e)
		return
	}
	token, e := auth.CSRFToken(c)
	if e != nil {
		h.fail(c, e)
		return
	}
	d["AppName"], d["IsDashboard"], d["Authenticated"] = h.appName, true, true
	d["ActivePage"], d["Section"] = "trainee-assessments", "Penilaian"
	d["IsSuperadmin"] = allAccess(u.RoleName)
	d["UserName"], d["UserInitials"], d["StoreName"], d["RoleName"] = u.Name, initials(u.Name), u.StoreName, u.RoleName
	d["CSRFToken"], d["Menus"] = token, menus
	d["SuccessMessage"], d["ErrorMessage"] = msg(c.Query("success")), msg(c.Query("error"))
	c.HTML(http.StatusOK, t, d)
}
func (h *Handler) result(c *gin.Context, e error, success string) {
	if e == nil {
		h.redirect(c, "success", success)
		return
	}
	code := "failed"
	switch {
	case errors.Is(e, ErrInvalid):
		code = "invalid"
	case errors.Is(e, ErrDuplicate):
		code = "duplicate"
	case errors.Is(e, ErrFinal):
		code = "final"
	case errors.Is(e, ErrNoRubric):
		code = "no-rubric"
	case errors.Is(e, sql.ErrNoRows):
		code = "not-found"
	default:
		slog.Error("assessment operation", "error", e)
	}
	h.redirect(c, "error", code)
}
func (h *Handler) redirect(c *gin.Context, k, v string) {
	values := url.Values{k: {v}}
	if date, err := time.Parse("2006-01-02", c.PostForm("assessment_date")); err == nil {
		values.Set("month", strconv.Itoa(int(date.Month())))
		values.Set("year", strconv.Itoa(date.Year()))
	}
	c.Redirect(http.StatusSeeOther, "/assessments?"+values.Encode())
}
func (h *Handler) fail(c *gin.Context, e error) {
	slog.Error("assessment module", "error", e)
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
func msg(c string) string {
	if c == "no-rubric" {
		return "Rubrik bagian dan bulan ini belum tersedia, belum lengkap, atau periodenya bertumpang tindih. Hubungi pengelola master penilaian."
	}
	return map[string]string{"created": "Penilaian berhasil disimpan.", "updated": "Penilaian berhasil diperbarui.", "deleted": "Penilaian berhasil dihapus.", "invalid": "Lengkapi data, semua nilai, dan catatan sebelum diajukan.", "duplicate": "Trainee tersebut sudah dinilai pada bulan pelatihan yang sama.", "final": "Penilaian yang sudah diajukan tidak dapat diubah.", "not-found": "Penilaian tidak ditemukan atau tidak dapat diakses.", "failed": "Operasi penilaian gagal diproses."}[c]
}
