package hrdassessment

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"mksiaga/internal/navigation"
	"mksiaga/internal/storescope"
	"mksiaga/internal/view"
)

// Temporary tables shadow real tables on one dedicated connection. Fixtures
// never persist and production/development employee data is never modified.
func TestHRDStoreIsolation(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("requires MySQL temporary-table test connection")
	}
	db, e := sql.Open("mysql", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	queries := []string{
		`CREATE TEMPORARY TABLE companies(id BIGINT PRIMARY KEY,code VARCHAR(50),name VARCHAR(150))`,
		`INSERT INTO companies VALUES(1,'alpha','PT ALPHA'),(2,'beta','PT BETA')`,
		`CREATE TEMPORARY TABLE employees(id BIGINT PRIMARY KEY,employee_number VARCHAR(50),name VARCHAR(150),status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE employee_assignments(id BIGINT PRIMARY KEY,employee_id BIGINT,position_id BIGINT,department_id BIGINT,store_id BIGINT,started_at DATE,ended_at DATE NULL)`,
		`CREATE TEMPORARY TABLE stores(id BIGINT PRIMARY KEY,name VARCHAR(150),status VARCHAR(20),deleted_at DATETIME NULL)`,
		`CREATE TEMPORARY TABLE positions(id BIGINT PRIMARY KEY,name VARCHAR(150),job_level_id BIGINT)`,
		`CREATE TEMPORARY TABLE job_levels(id BIGINT PRIMARY KEY,code VARCHAR(50))`,
		`CREATE TEMPORARY TABLE departments(id BIGINT PRIMARY KEY,name VARCHAR(150))`,
		`CREATE TEMPORARY TABLE employee_profiles(employee_id BIGINT PRIMARY KEY,employment_status VARCHAR(50),company_id BIGINT)`,
		`CREATE TEMPORARY TABLE employee_reporting_lines(employee_assignment_id BIGINT,supervisor_assignment_id BIGINT,started_at DATE,ended_at DATE NULL)`,
		`CREATE TEMPORARY TABLE trainee_assessments(id BIGINT PRIMARY KEY,trainee_employee_id BIGINT,trainee_assignment_id BIGINT,trainee_position_name VARCHAR(150),store_id BIGINT,store_name VARCHAR(150),assessment_date DATE,status VARCHAR(20),notes TEXT)`,
		`CREATE TEMPORARY TABLE trainee_assessment_results(assessment_id BIGINT, deduction_percentage DECIMAL(5,2))`,
		`CREATE TEMPORARY TABLE hrd_monthly_assessments(id BIGINT AUTO_INCREMENT PRIMARY KEY,store_id BIGINT,employee_id BIGINT,period_month DATE,employee_number VARCHAR(50),employee_name VARCHAR(150),position_name VARCHAR(150),department_name VARCHAR(150) DEFAULT '',store_name VARCHAR(150),employment_status VARCHAR(50) DEFAULT '',assessor_user_id BIGINT,assessor_name VARCHAR(150),status VARCHAR(20),notes TEXT,created_at DATETIME DEFAULT CURRENT_TIMESTAMP,updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,finalized_at DATETIME(6) NULL,UNIQUE(employee_id,period_month))`,
		`CREATE TEMPORARY TABLE hrd_monthly_assessment_details(id BIGINT AUTO_INCREMENT PRIMARY KEY,assessment_id BIGINT,category_id BIGINT,rule_id BIGINT,category_name VARCHAR(255),category_description TEXT,condition_text VARCHAR(1000),deduction_percentage DECIMAL(5,2),is_sanction BOOLEAN,notes TEXT,sort_order INT)`,
		`INSERT INTO stores VALUES(1,'Allowed store','active',NULL),(2,'Forbidden store','active',NULL)`,
		`INSERT INTO job_levels VALUES(1,'staff')`,
		`INSERT INTO positions VALUES(1,'Position',1)`,
		`INSERT INTO departments VALUES(1,'Department')`,
		`INSERT INTO employees VALUES(1,'001','Allowed employee','active'),(2,'002','Forbidden employee','active')`,
		`INSERT INTO employee_profiles VALUES(1,'trainee',1),(2,'trainee',2)`,
		`INSERT INTO employee_assignments VALUES(1,1,1,1,1,'2026-01-01',NULL),(2,2,1,1,2,'2026-01-01',NULL)`,
		`INSERT INTO hrd_monthly_assessments(id,store_id,employee_id,period_month,employee_number,employee_name,position_name,store_name,assessor_user_id,assessor_name,status,notes) VALUES(1,1,1,'2026-12-01','001','Allowed employee','Position','Allowed store',1,'HRD','final','Allowed notes'),(2,2,2,'2026-12-01','002','Forbidden employee','Position','Forbidden store',1,'HRD','final','Forbidden notes')`,
		`INSERT INTO trainee_assessments VALUES(1,1,1,'Position',1,'Allowed store','2026-12-01','final','Allowed special'),(2,2,2,'Position',2,'Forbidden store','2026-12-01','final','Forbidden special')`,
		`INSERT INTO trainee_assessment_results VALUES(1,25),(2,50)`,
	}
	for _, q := range queries {
		if _, e = db.Exec(q); e != nil {
			t.Fatalf("fixture: %v; %s", e, q)
		}
	}
	h := NewHandler("Test", db, navigation.NewService(db))
	r := gin.New()
	r.Use(sessions.Sessions("scope-test", cookie.NewStore([]byte("test-store-scope-secret-32-characters"))))
	scope := storescope.Scope{IDs: []uint64{1}}
	r.Use(func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("user_id", "1")
		session.Set("user_name", "HRD")
		session.Set("role_name", "superadmin")
		session.Set("csrf_token", "test")
		// Role bypass here is solely for rendering navigation; tested SQL uses the
		// explicitly restricted scope, independent of the UI's role.
		c.Set(storescope.Key, scope)
		c.Request = c.Request.WithContext(storescope.With(c.Request.Context(), scope))
		c.Next()
	})
	renderer, e := view.New("../../web/templates")
	if e != nil {
		t.Fatal(e)
	}
	r.HTMLRender = renderer
	r.GET("/list", h.Index)
	r.GET("/new", h.Form)
	r.GET("/monthly", h.Monthly)
	r.GET("/report", h.Report)
	r.GET("/combined", h.Combined)
	for _, tc := range []struct {
		company string
		present bool
	}{{"1", true}, {"2", false}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/combined?period=2026-12&company_id="+url.QueryEscape(tc.company), nil))
		if w.Code != 200 || strings.Contains(w.Body.String(), "Allowed employee") != tc.present {
			t.Fatalf("company filter %s: status %d, expected employee present=%v", tc.company, w.Code, tc.present)
		}
	}
	for _, tc := range []struct {
		status  string
		present bool
	}{{"trainee", true}, {"contract", false}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/combined?period=2026-12&employment_status="+tc.status, nil))
		if w.Code != 200 || strings.Contains(w.Body.String(), "Allowed employee") != tc.present {
			t.Fatalf("employment filter %s: status %d, expected employee present=%v", tc.status, w.Code, tc.present)
		}
	}
	r.GET("/detail/:id", h.Detail)
	r.GET("/edit/:id", h.Form)
	for _, tc := range []struct {
		path   string
		status int
	}{{"/detail/1?format=json", 200}, {"/detail/2?format=json", 404}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || !strings.Contains(w.Header().Get("Content-Type"), "application/json") || strings.Contains(w.Body.String(), "Forbidden") {
			t.Fatalf("modal endpoint %s: status=%d body=%s", tc.path, w.Code, w.Body.String())
		}
		if tc.status == 200 && (!strings.Contains(w.Body.String(), "Allowed employee") || w.Header().Get("Cache-Control") != "no-store") {
			t.Fatalf("modal response incomplete: %s", w.Body.String())
		}
	}
	r.POST("/save", h.Save)
	r.POST("/update/:id", h.Save)
	r.POST("/complete", h.CompleteClear)
	for _, p := range []string{"/list", "/new", "/monthly?period=2026-12", "/report?period=2026-12", "/combined?period=2026-12", "/detail/1"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 {
			t.Fatalf("%s returned %d %s", p, w.Code, w.Header().Get("Location"))
		}
		if strings.Contains(w.Body.String(), "Forbidden") {
			t.Fatalf("cross-store leak on %s", p)
		}
		if !strings.Contains(w.Body.String(), "Allowed employee") {
			t.Fatalf("allowed employee missing on %s", p)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/detail/2", nil))
	if w.Code != 303 || w.Header().Get("Location") != "/errors/404" {
		t.Fatal("cross-store detail allowed")
	}
	for _, p := range []string{"/save", "/update/2", "/complete"} {
		form := url.Values{"csrf_token": {"test"}, "employee_id": {"2"}, "employee_ids": {"2"}, "period": {"2026-11"}, "status": {"final"}, "review_confirmed": {"1"}}
		req := httptest.NewRequest("POST", p, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 303 || w.Header().Get("Location") != "/errors/404" {
			t.Fatalf("cross-store write %s: %d %s", p, w.Code, w.Header().Get("Location"))
		}
	}
	for _, p := range []string{"/save", "/complete"} {
		form := url.Values{"csrf_token": {"test"}, "employee_id": {"1"}, "employee_ids": {"1"}, "period": {"2026-11"}, "status": {"final"}, "review_confirmed": {"1"}}
		if p == "/complete" {
			form.Set("period", "2026-10")
		}
		req := httptest.NewRequest("POST", p, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 303 || strings.HasPrefix(w.Header().Get("Location"), "/errors/") {
			t.Fatalf("authorized write failed %s: %d %s", p, w.Code, w.Header().Get("Location"))
		}
	}
	var created int
	if e = db.QueryRow(`SELECT COUNT(*) FROM hrd_monthly_assessments WHERE employee_id=1 AND store_id=1 AND period_month<'2026-12-01'`).Scan(&created); e != nil || created != 2 {
		t.Fatalf("missing authorized store snapshots: %d %v", created, e)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/combined?period=2026-12&export=excel", nil))
	if w.Code != 200 {
		t.Fatal("export failed")
	}
	workbook, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range workbook.File {
		body, e := file.Open()
		if e != nil {
			t.Fatal(e)
		}
		content, e := io.ReadAll(body)
		body.Close()
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Contains(content, []byte("Forbidden")) {
			t.Fatal("cross-store Excel data leak")
		}
	}
	// Reassignment must not expose historical notes from another store.
	if _, e = db.Exec(`UPDATE employee_assignments SET store_id=1 WHERE employee_id=2`); e != nil {
		t.Fatal(e)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/combined?period=2026-12", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "Forbidden special") || strings.Contains(w.Body.String(), "Forbidden notes") {
		t.Fatal("historical records leaked after transfer")
	}
	// Corrections to an already-final HRD assessment must remain possible.
	if _, e = db.Exec(`UPDATE hrd_monthly_assessments SET status='final' WHERE id=1`); e != nil {
		t.Fatal(e)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/edit/1", nil))
	if w.Code != 200 {
		t.Fatalf("final edit form unavailable: %d", w.Code)
	}
	correction := url.Values{"csrf_token": {"test"}, "employee_id": {"1"}, "period": {"2026-12"}, "status": {"final"}, "review_confirmed": {"1"}, "notes": {"Koreksi pemeriksaan HRD"}}
	request := httptest.NewRequest("POST", "/update/1", strings.NewReader(correction.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, request)
	var correctedStatus, correctedNotes string
	if e = db.QueryRow(`SELECT status,notes FROM hrd_monthly_assessments WHERE id=1`).Scan(&correctedStatus, &correctedNotes); e != nil {
		t.Fatal(e)
	}
	if w.Code != 303 || correctedStatus != "final" || correctedNotes != "Koreksi pemeriksaan HRD" {
		t.Fatalf("final correction failed: status=%d assessment=%s notes=%s location=%s", w.Code, correctedStatus, correctedNotes, w.Header().Get("Location"))
	}
	scope = storescope.Scope{All: true}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/detail/2", nil))
	if w.Code != 200 {
		t.Fatal("superadmin lost cross-store access")
	}
}
