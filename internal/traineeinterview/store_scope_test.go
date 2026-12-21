package traineeinterview

import (
	"context"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"mksiaga/internal/auth"
	"mksiaga/internal/config"
	"mksiaga/internal/database"
	"mksiaga/internal/storescope"
)

// All fixtures shadow real tables on a single connection. No employee or
// interview records are written to persistent tables.
func TestInterviewStoreIsolation(t *testing.T) {
	if os.Getenv("TEST_INTERVIEW_LOCAL") != "1" {
		t.Skip("requires explicit local MySQL temporary-table test opt-in")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(context.Background(), cfg.Database)
	if err != nil {
		t.Fatal("local test database unavailable")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	queries := []string{
		`CREATE TEMPORARY TABLE employees(id BIGINT PRIMARY KEY,status VARCHAR(20),employee_number VARCHAR(50),name VARCHAR(150))`,
		`CREATE TEMPORARY TABLE employee_profiles(employee_id BIGINT PRIMARY KEY,employment_status VARCHAR(30),employment_ended_at DATE NULL)`,
		`CREATE TEMPORARY TABLE employee_assignments(employee_id BIGINT,store_id BIGINT,ended_at DATE NULL)`,
		`CREATE TEMPORARY TABLE trainee_interviews(id BIGINT AUTO_INCREMENT PRIMARY KEY,employee_id BIGINT UNIQUE,interview_date DATE,result VARCHAR(50),notes TEXT,interviewer_user_id BIGINT,updated_at DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6))`,
		`CREATE TEMPORARY TABLE permissions(id BIGINT PRIMARY KEY,name VARCHAR(100),guard_name VARCHAR(20))`,
		`CREATE TEMPORARY TABLE user_stores(id BIGINT PRIMARY KEY,user_id BIGINT,store_id BIGINT,status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE stores(id BIGINT PRIMARY KEY,status VARCHAR(20),deleted_at DATETIME NULL,name VARCHAR(150))`,
		`CREATE TEMPORARY TABLE user_store_permissions(user_store_id BIGINT,permission_id BIGINT)`,
		`CREATE TEMPORARY TABLE user_store_roles(user_store_id BIGINT,role_id BIGINT)`,
		`CREATE TEMPORARY TABLE role_permissions(role_id BIGINT,permission_id BIGINT)`,
		`CREATE TEMPORARY TABLE users(id BIGINT PRIMARY KEY,name VARCHAR(150))`,
		`INSERT INTO users VALUES(1,'Personalia')`,
		`INSERT INTO employees VALUES(1,'active','001','A Completed'),(2,'active','002','Forbidden'),(3,'active','003','Permanent'),(4,'active','004','Z Pending'),(5,'inactive','005','Inactive')`,
		`INSERT INTO employee_profiles VALUES(1,'trainee','2026-12-31'),(2,'trainee',NULL),(3,'permanent',NULL),(4,'trainee',NULL),(5,'trainee',NULL)`,
		`INSERT INTO employee_assignments VALUES(1,1,NULL),(2,2,NULL),(3,1,NULL),(4,1,NULL),(5,1,NULL)`,
		`INSERT INTO permissions VALUES(1,'trainee_interviews.manage','web')`,
		`INSERT INTO stores VALUES(1,'active',NULL,'Allowed'),(2,'active',NULL,'Forbidden')`,
		`INSERT INTO user_stores VALUES(1,1,1,'active'),(2,1,2,'active')`,
		`INSERT INTO user_store_roles VALUES(1,1)`,
		`INSERT INTO role_permissions VALUES(1,1)`,
	}
	for _, q := range queries {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler("Test", db, nil)
	r := gin.New()
	r.Use(sessions.Sessions("interview-test", cookie.NewStore([]byte("temporary-interview-test-secret-123456"))))
	r.Use(func(c *gin.Context) {
		s := sessions.Default(c)
		s.Set("user_id", "1")
		s.Set("user_store_id", "1")
		s.Set("role_name", "personalia")
		s.Set("csrf_token", "test")
		c.Request = c.Request.WithContext(storescope.With(c.Request.Context(), storescope.Scope{IDs: []uint64{1, 2}}))
	})
	r.POST("/interviews", auth.RequirePermission(db, "trainee_interviews.manage"), h.Save)
	r.POST("/interviews/:id/delete", auth.RequirePermission(db, "trainee_interviews.delete"), h.Delete)
	post := func(path, employee, result, token string) *httptest.ResponseRecorder {
		t.Helper()
		data := url.Values{"employee_id": {employee}, "result": {result}, "interview_date": {"2026-12-21"}, "notes": {"Catatan evaluasi"}, "csrf_token": {token}}
		req := httptest.NewRequest("POST", path, strings.NewReader(data.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := post("/interviews", "1", "passed", "wrong"); w.Header().Get("Location") != "/errors/419" {
		t.Fatalf("CSRF not rejected: %d", w.Code)
	}
	if w := post("/interviews", "2", "passed", "test"); w.Code != 404 {
		t.Fatalf("cross-store write: %d", w.Code)
	}
	if w := post("/interviews", "3", "passed", "test"); w.Code != 404 {
		t.Fatalf("non-trainee write: %d", w.Code)
	}
	if w := post("/interviews", "1", "passed", "test"); w.Code != 303 || !strings.Contains(w.Header().Get("Location"), "success=") {
		t.Fatalf("create failed: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w := post("/interviews", "1", "passed", "test"); !strings.Contains(w.Header().Get("Location"), "error=") {
		t.Fatal("duplicate not rejected")
	}
	// Roster must include pending trainees, prioritize pending over completed,
	// and exclude other stores, permanent employees, and inactive employees.
	rows, e := db.QueryContext(context.Background(), rosterSQL(storescope.With(context.Background(), storescope.Scope{IDs: []uint64{1}})))
	if e != nil {
		t.Fatal(e)
	}
	var roster []Interview
	for rows.Next() {
		var x Interview
		if e = rows.Scan(&x.ID, &x.EmployeeID, &x.Number, &x.Name, &x.Store, &x.EndDate, &x.Date, &x.Result, &x.Notes, &x.Interviewer); e != nil {
			rows.Close()
			t.Fatal(e)
		}
		roster = append(roster, x)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		t.Fatal(e)
	}
	if len(roster) != 2 || roster[0].EmployeeID != 4 || roster[0].ID != 0 || roster[1].EmployeeID != 1 || roster[1].ID == 0 {
		t.Fatalf("incorrect roster: %+v", roster)
	}
	if w := post("/interviews/1/update", "1", "failed", "test"); w.Code != 404 {
		t.Fatalf("edit route must be unavailable: %d", w.Code)
	}

	if roster[0].EndDate != "" || roster[1].EndDate != "31-12-2026" {
		t.Fatalf("incorrect trainee end dates: %+v", roster)
	}
	var result string
	if err = db.QueryRow("SELECT result FROM trainee_interviews WHERE id=1").Scan(&result); err != nil || result != "passed" {
		t.Fatal("saved result was overwritten")
	}
	if w := post("/interviews/1/delete", "", "", "test"); w.Header().Get("Location") != "/errors/403" {
		t.Fatal("delete must require its own permission")
	}
	if _, err = db.Exec("INSERT INTO permissions VALUES(2,'trainee_interviews.delete','web')"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO role_permissions VALUES(1,2)"); err != nil {
		t.Fatal(err)
	}
	if w := post("/interviews/1/delete", "", "", "wrong"); w.Header().Get("Location") != "/errors/419" {
		t.Fatal("delete must check CSRF")
	}
	if _, err = db.Exec("INSERT INTO trainee_interviews(employee_id,interview_date,result,notes,interviewer_user_id) VALUES(2,'2026-12-21','passed','forbidden',1)"); err != nil {
		t.Fatal(err)
	}
	if w := post("/interviews/2/delete", "", "", "test"); w.Code != 404 {
		t.Fatalf("cross-store delete: %d", w.Code)
	}
	if w := post("/interviews/1/delete", "", "", "test"); w.Code != 303 || !strings.Contains(w.Header().Get("Location"), "success=") {
		t.Fatal("authorized delete failed")
	}
	var remaining int
	if err = db.QueryRow("SELECT COUNT(*) FROM trainee_interviews WHERE employee_id=1").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatal("interview not deleted")
	}
	if w := post("/interviews", "1", "passed", "test"); !strings.Contains(w.Header().Get("Location"), "success=") {
		t.Fatal("trainee cannot be entered again after deletion")
	}
	if _, err = db.Exec(`DELETE FROM role_permissions`); err != nil {
		t.Fatal(err)
	}
	if w := post("/interviews", "1", "passed", "test"); w.Header().Get("Location") != "/errors/403" {
		t.Fatalf("missing permission not rejected: %d", w.Code)
	}
}
