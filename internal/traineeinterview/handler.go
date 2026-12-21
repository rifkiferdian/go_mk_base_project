package traineeinterview

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"mksiaga/internal/auth"
	"mksiaga/internal/navigation"
	"mksiaga/internal/storescope"
)

type Handler struct {
	app string
	db  *sql.DB
	nav *navigation.Service
}

func NewHandler(app string, db *sql.DB, nav *navigation.Service) *Handler {
	return &Handler{app, db, nav}
}

type Interview struct {
	ID, EmployeeID                                                 uint64
	Number, Name, Store, EndDate, Date, Result, Notes, Interviewer string
}

// Use ISO dates for chronological sorting while keeping the displayed date local.
func (i Interview) EndDateSort() string {
	d, err := time.Parse("02-01-2006", i.EndDate)
	if err != nil {
		return ""
	}
	return d.Format("2006-01-02")
}

func resultLabel(value string) string {
	switch value {
	case "passed":
		return "Lolos"
	case "passed_with_evaluation":
		return "Lolos dengan evaluasi"
	case "failed":
		return "Tidak lolos"
	}
	return ""
}
func validate(date, result, notes string) error {
	d, err := time.Parse("2006-01-02", date)
	if err != nil || d.Year() < 1000 || d.Year() > 9999 {
		return errors.New("Tanggal wawancara tidak valid.")
	}
	if resultLabel(result) == "" {
		return errors.New("Pilih hasil wawancara yang valid.")
	}
	if utf8.RuneCountInString(notes) > 5000 {
		return errors.New("Catatan maksimal 5.000 karakter.")
	}
	return nil
}
func (h *Handler) fail(c *gin.Context, err error) {
	slog.Error("trainee interview", "error", err)
	c.Redirect(http.StatusSeeOther, "/errors/500")
}
func redirect(c *gin.Context, key, message string) {
	c.Redirect(http.StatusSeeOther, "/trainee-interviews?"+key+"="+url.QueryEscape(message))
}
func (h *Handler) Index(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	rows, err := h.db.QueryContext(c.Request.Context(), rosterSQL(c.Request.Context()))
	if err != nil {
		h.fail(c, err)
		return
	}
	var items []Interview
	for rows.Next() {
		var x Interview
		if err = rows.Scan(&x.ID, &x.EmployeeID, &x.Number, &x.Name, &x.Store, &x.EndDate, &x.Date, &x.Result, &x.Notes, &x.Interviewer); err != nil {
			rows.Close()
			h.fail(c, err)
			return
		}
		items = append(items, x)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		h.fail(c, err)
		return
	}
	userStoreID, _ := strconv.ParseUint(u.UserStoreID, 10, 64)
	if c.Query("export") == "excel" {
		workbook, err := interviewWorkbook(exportRows(items, c.Request.URL.Query()))
		if err != nil {
			h.fail(c, err)
			return
		}
		c.Header("Content-Disposition", `attachment; filename="wawancara-akhir-trainee.xlsx"`)
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", workbook)
		return
	}
	userID, _ := strconv.ParseUint(u.ID, 10, 64)
	canManage, err := auth.HasPermission(c.Request.Context(), h.db, userID, userStoreID, "trainee_interviews.manage")
	if err != nil {
		h.fail(c, err)
		return
	}
	done := 0
	canDelete, err := auth.HasPermission(c.Request.Context(), h.db, userID, userStoreID, "trainee_interviews.delete")
	if err != nil {
		h.fail(c, err)
		return
	}
	for _, item := range items {
		if item.ID != 0 {
			done++
		}
	}
	status := c.Query("status")
	if status != "pending" && status != "done" {
		status = ""
	}
	menus, err := h.nav.Menus(c.Request.Context(), u, "trainee-interviews")
	if err != nil {
		h.fail(c, err)
		return
	}
	token, err := auth.CSRFToken(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.HTML(http.StatusOK, "trainee_interview/index.html", gin.H{"Title": "Wawancara Akhir Trainee", "Section": "Penilaian", "AppName": h.app, "IsDashboard": true, "Authenticated": true, "UserName": u.Name, "UserInitials": "HR", "StoreName": u.StoreName, "RoleName": u.RoleName, "Menus": menus, "CSRFToken": token, "Items": items, "Total": len(items), "Done": done, "Pending": len(items) - done, "Status": status, "CanManage": canManage, "CanDelete": canDelete, "SuccessMessage": c.Query("success"), "ErrorMessage": c.Query("error")})
}
func (h *Handler) Delete(c *gin.Context) {
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(http.StatusSeeOther, "/errors/419")
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	ctx := c.Request.Context()
	result, err := h.db.ExecContext(ctx, "DELETE FROM trainee_interviews WHERE id=? AND "+storescope.EmployeeSQL(ctx, "trainee_interviews.employee_id"), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		h.fail(c, err)
		return
	}
	if n == 0 {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	redirect(c, "success", "Hasil wawancara berhasil dihapus. Trainee dapat diinput kembali.")
}

func (h *Handler) Save(c *gin.Context) {
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(http.StatusSeeOther, "/errors/419")
		return
	}
	date, result, notes := strings.TrimSpace(c.PostForm("interview_date")), strings.TrimSpace(c.PostForm("result")), strings.TrimSpace(c.PostForm("notes"))
	if err := validate(date, result, notes); err != nil {
		redirect(c, "error", err.Error())
		return
	}
	u, _ := auth.CurrentUser(c)
	ctx := c.Request.Context()
	var res sql.Result
	var err error

	employeeID, e := strconv.ParseUint(c.PostForm("employee_id"), 10, 64)
	if e != nil || employeeID == 0 {
		redirect(c, "error", "Pilih trainee yang valid.")
		return
	}
	res, err = h.db.ExecContext(ctx, `INSERT INTO trainee_interviews(employee_id,interview_date,result,notes,interviewer_user_id) SELECT e.id,?,?,?,? FROM employees e JOIN employee_profiles p ON p.employee_id=e.id WHERE e.id=? AND e.status='active' AND p.employment_status='trainee' AND `+storescope.EmployeeSQL(ctx, "e.id"), date, result, notes, u.ID, employeeID)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			redirect(c, "error", "Hasil wawancara trainee ini sudah diinput. Setiap trainee hanya dapat diinput sekali.")
			return
		}
		h.fail(c, err)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		h.fail(c, err)
		return
	}
	if n == 0 {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	redirect(c, "success", "Hasil wawancara berhasil disimpan.")
}

// Start with every active trainee, including those without interview records.
func rosterSQL(ctx context.Context) string {
	return "SELECT COALESCE(i.id,0),e.id,e.employee_number,e.name,COALESCE(s.name,''),COALESCE(DATE_FORMAT(p.employment_ended_at,'%d-%m-%Y'),''),COALESCE(DATE_FORMAT(i.interview_date,'%Y-%m-%d'),''),COALESCE(i.result,''),COALESCE(i.notes,''),COALESCE(u.name,'') FROM employees e JOIN employee_profiles p ON p.employee_id=e.id LEFT JOIN employee_assignments a ON a.employee_id=e.id AND a.ended_at IS NULL LEFT JOIN stores s ON s.id=a.store_id LEFT JOIN trainee_interviews i ON i.employee_id=e.id LEFT JOIN users u ON u.id=i.interviewer_user_id WHERE e.status='active' AND p.employment_status='trainee' AND " + storescope.EmployeeSQL(ctx, "e.id") + " ORDER BY (i.id IS NOT NULL),e.name,e.id"
}
