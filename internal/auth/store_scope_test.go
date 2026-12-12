package auth

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"mksiaga/internal/storescope"
)

func TestStoreMembershipAndPermissionIsolation(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("requires MySQL temporary-table connection")
	}
	db, e := sql.Open("mysql", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	queries := []string{
		`CREATE TEMPORARY TABLE stores(id BIGINT,status VARCHAR(20),deleted_at DATETIME NULL)`,
		`CREATE TEMPORARY TABLE user_stores(id BIGINT,user_id BIGINT,store_id BIGINT,status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE permissions(id BIGINT,name VARCHAR(100),guard_name VARCHAR(20))`,
		`CREATE TEMPORARY TABLE user_store_permissions(user_store_id BIGINT,permission_id BIGINT)`,
		`CREATE TEMPORARY TABLE user_store_roles(user_store_id BIGINT,role_id BIGINT)`,
		`CREATE TEMPORARY TABLE role_permissions(role_id BIGINT,permission_id BIGINT)`,
		`CREATE TEMPORARY TABLE roles(id BIGINT,name VARCHAR(50),guard_name VARCHAR(20))`,
		`CREATE TEMPORARY TABLE users(id BIGINT,status VARCHAR(20),deleted_at DATETIME NULL)`,
		`INSERT INTO roles VALUES(1,'hrd','web'),(2,'superadmin','web')`,
		`INSERT INTO users VALUES(1,'active',NULL)`,
		`INSERT INTO stores VALUES(1,'active',NULL),(2,'active',NULL),(3,'active',NULL),(4,'active',NULL),(5,'active',CURRENT_TIMESTAMP),(6,'active',NULL)`,
		`INSERT INTO user_stores VALUES(11,1,1,'active'),(12,1,2,'active'),(13,1,3,'inactive'),(14,1,4,'active'),(15,1,5,'active'),(16,2,6,'active')`,
		`INSERT INTO permissions VALUES(1,'hrd_assessments.view','web')`,
		`INSERT INTO user_store_permissions VALUES(11,1),(13,1),(15,1),(16,1)`,
		`INSERT INTO user_store_roles VALUES(12,1)`,
		`INSERT INTO role_permissions VALUES(1,1)`,
	}
	for _, q := range queries {
		if _, e = db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	r := gin.New()
	r.Use(sessions.Sessions("scope-test", cookie.NewStore([]byte("authorization-test-secret-key-32"))))
	role := "hrd"
	r.Use(func(c *gin.Context) {
		s := sessions.Default(c)
		s.Set("user_id", "1")
		s.Set("user_store_id", "11")
		s.Set("role_name", role)
		c.Next()
	})
	r.Use(RequireStoreScope(db))
	r.GET("/admin-scope", func(c *gin.Context) {
		if !storescope.All(c) {
			t.Error("superadmin missing global scope")
		}
		c.Status(200)
	})
	r.GET("/permission", RequirePermission(db, "hrd_assessments.view"), func(c *gin.Context) {
		for _, id := range []uint64{1, 2} {
			if !storescope.Allows(c, id) {
				t.Errorf("missing authorized store %d", id)
			}
		}
		for _, id := range []uint64{3, 4, 5, 6} {
			if storescope.Allows(c, id) {
				t.Errorf("unauthorized store %d allowed", id)
			}
		}
		// Both Gin and request contexts must carry the same restrictions.
		if storescope.SQL(c, "id") != storescope.SQL(c.Request.Context(), "id") {
			t.Error("scope not propagated")
		}
		c.Status(200)
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/permission", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if _, e = db.Exec(`UPDATE user_stores SET status='inactive' WHERE id=12`); e != nil {
		t.Fatal(e)
	}
	scope, e := PermissionStoreScope(context.Background(), db, "1", "hrd_assessments.view")
	if e != nil {
		t.Fatal(e)
	}
	if len(scope.IDs) != 1 || scope.IDs[0] != 1 {
		t.Fatalf("revoked membership retained: %+v", scope)
	}
	role = "superadmin"
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/admin-scope", nil))
	if w.Code != 303 || w.Header().Get("Location") != "/errors/403" {
		t.Fatal("stale superadmin role retained global access")
	}
	if _, e = db.Exec(`INSERT INTO user_store_roles VALUES(11,2)`); e != nil {
		t.Fatal(e)
	}
	granted, e := HasPermission(context.Background(), db, 1, 11, "hrd_assessments.view")
	if e != nil || !granted {
		t.Fatalf("explicit permission was not found: %v", e)
	}
	granted, e = HasPermission(context.Background(), db, 1, 12, "hrd_assessments.view")
	if e != nil || granted {
		t.Fatalf("inactive membership retained permission: %v", e)
	}
	granted, e = HasPermission(context.Background(), db, 1, 11, "trainee_assessments.view_all")
	if e != nil || granted {
		t.Fatalf("role name bypassed missing permission: %v", e)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/admin-scope", nil))
	if w.Code != 200 {
		t.Fatal("active superadmin denied")
	}
}
