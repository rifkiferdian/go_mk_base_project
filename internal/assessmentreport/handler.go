package assessmentreport

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/auth"
	"mksiaga/internal/navigation"
)

type Handler struct {
	appName    string
	service    *Service
	navigation *navigation.Service
}

func NewHandler(appName string, service *Service, navigation *navigation.Service) *Handler {
	return &Handler{appName: appName, service: service, navigation: navigation}
}

func (h *Handler) Index(c *gin.Context) {
	user, _ := auth.CurrentUser(c)
	// Use the same restriction for page queries, statistics, options and export.
	c.Request = c.Request.WithContext(reportContext(c.Request.Context(), user))
	departmentID, _ := strconv.ParseUint(c.Query("department_id"), 10, 64)
	rubricID, _ := strconv.ParseUint(c.Query("rubric_id"), 10, 64)
	filter := Filter{DepartmentID: departmentID, RubricID: rubricID}
	period := c.Query("period")
	if period == "" {
		period = time.Now().In(time.FixedZone("WIB", 25200)).Format("2006-01")
	}
	parsed, parseErr := time.Parse("2006-01", period)
	if parseErr != nil || parsed.Format("2006-01") != period {
		c.String(400, "Bulan laporan tidak valid.")
		return
	}
	storeID, _ := strconv.ParseUint(c.Query("store_id"), 10, 64)
	positionID, _ := strconv.ParseUint(c.Query("position_id"), 10, 64)
	monthlyFilter := MonthlyFilter{Period: period, StoreID: storeID, PositionID: positionID, Search: strings.TrimSpace(c.Query("search"))}
	monthly, err := h.service.Monthly(c.Request.Context(), filter, monthlyFilter)
	if err != nil {
		slog.Error("monthly special report", "error", err)
		c.Redirect(303, "/errors/500")
		return
	}
	if c.Query("export") == "excel" {
		data, e := monthlyWorkbook(monthly)
		if e != nil {
			c.Redirect(303, "/errors/500")
			return
		}
		c.Header("Content-Disposition", `attachment; filename="penilaian-khusus-`+period+`.xlsx"`)
		c.Header("Cache-Control", "no-store")
		c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
		return
	}
	stores, positions, err := h.service.MonthlyOptions(c.Request.Context())
	if err != nil {
		c.Redirect(303, "/errors/500")
		return
	}
	exportQuery := c.Request.URL.Query()
	exportQuery.Set("period", period)
	exportQuery.Set("export", "excel")
	report, err := h.service.ReportWithFilter(c.Request.Context(), filter)
	if err != nil {
		slog.Error("assessment report", "error", err)
		c.Redirect(http.StatusSeeOther, "/errors/500")
		return
	}
	departments, rubrics, err := h.service.FilterOptions(c.Request.Context())
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/errors/500")
		return
	}
	months := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	monthlyPeriodLabel := months[int(parsed.Month())-1] + " " + strconv.Itoa(parsed.Year())
	menus, err := h.navigation.Menus(c, user, "trainee-assessment-reports")
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/errors/500")
		return
	}
	token, err := auth.CSRFToken(c)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/errors/500")
		return
	}
	c.HTML(http.StatusOK, "assessment_report/index.html", gin.H{
		"AppName": h.appName, "Authenticated": true, "IsDashboard": true,
		"Title": "Laporan Penilaian Trainee", "Section": "Laporan", "ActivePage": "trainee-assessment-reports",
		"UserName": user.Name, "UserInitials": reportInitials(user.Name), "StoreName": user.StoreName, "RoleName": user.RoleName,
		"CSRFToken": token, "Menus": menus, "Report": report, "Filter": filter,
		"Departments": departments, "Rubrics": rubrics,
		"MonthlyFilter": monthlyFilter, "MonthlyPeriodLabel": monthlyPeriodLabel, "MonthlyResults": monthly, "MonthlyStores": stores, "MonthlyPositions": positions, "MonthlyExportURL": "/reports/trainee-assessments?" + exportQuery.Encode(),
	})
}

func reportInitials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "US"
	}
	value := string([]rune(strings.ToUpper(parts[0]))[0])
	if len(parts) > 1 {
		value += string([]rune(strings.ToUpper(parts[len(parts)-1]))[0])
	}
	return value
}
