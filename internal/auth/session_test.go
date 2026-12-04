package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func TestDatabaseFailurePreservesLogin(t *testing.T) {
	db, err := sql.Open("mysql", "")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	r := gin.New()
	r.Use(sessions.Sessions(SessionName, cookie.NewStore([]byte("session-regression-test-secret-32"))))
	r.GET("/login-test", func(c *gin.Context) {
		s := sessions.Default(c)
		s.Set(sessionUserID, "1")
		s.Set(sessionID, "test-session")
		if err := s.Save(); err != nil {
			t.Fatal(err)
		}
	})
	r.GET("/protected", RequireLogin(db), func(c *gin.Context) {
		t.Error("protected handler ran without validating the session")
	})
	r.GET("/inspect", func(c *gin.Context) {
		if _, ok := CurrentUser(c); !ok || CurrentSessionID(c) != "test-session" {
			t.Error("login was lost after database failure")
		}
	})
	login := httptest.NewRecorder()
	r.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/login-test", nil))
	cookies := login.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("missing login cookie")
	}
	for _, path := range []string{"/protected", "/inspect"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if path == "/protected" {
			if res.Code != http.StatusServiceUnavailable || res.Header().Get("Location") != "" {
				t.Fatalf("expected temporary failure without redirect, got %d", res.Code)
			}
			if len(res.Result().Cookies()) != 0 {
				t.Fatal("database failure changed the session cookie")
			}
		}
	}
}
