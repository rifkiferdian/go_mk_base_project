package organization

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/employee"
	"mksiaga/internal/view"
)

func TestCompanyForms(t *testing.T) {
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"organization/companies.html", "employee/employees.html", "employee/profiles.html"} {
		data := gin.H{}
		if strings.HasPrefix(page, "organization/") {
			data["Companies"] = []Company{{ID: 1, Code: "contoh", Name: "PT Contoh", EmployeeCount: 1}}
		} else {
			data["Companies"] = []employee.Option{{ID: 1, Label: "PT Contoh"}}
		}
		w := httptest.NewRecorder()
		if err = renderer.Instance(page, data).Render(w); err != nil {
			t.Fatal(page, err)
		}
		body := w.Body.String()
		if !strings.Contains(body, "PT Contoh") {
			t.Fatal("missing company on", page)
		}
		if strings.HasPrefix(page, "employee/") && (!strings.Contains(body, `<select name="company_id"`) || strings.Contains(body, `name="company_name"`)) {
			t.Fatal("company must be selected from master on", page)
		}
	}
}

// Temporary tables isolate CRUD checks from application data.
func TestCompanyCRUD(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("requires MySQL")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{
		`CREATE TEMPORARY TABLE companies(id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,code VARCHAR(50) UNIQUE,name VARCHAR(150) UNIQUE)`,
		`CREATE TEMPORARY TABLE employee_profiles(employee_id BIGINT PRIMARY KEY,company_id BIGINT UNSIGNED)`,
	} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	s := NewService(NewRepository(db))
	if err = s.CreateCompany(ctx, CompanyInput{Code: "pt-a", Name: "PT A"}); err != nil {
		t.Fatal(err)
	}
	if err = s.CreateCompany(ctx, CompanyInput{Code: "pt-b", Name: "PT A"}); !errors.Is(err, ErrDuplicate) {
		t.Fatal("duplicate name accepted", err)
	}
	items, err := s.Companies(ctx)
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	id := items[0].ID
	if _, err = db.Exec("INSERT INTO employee_profiles VALUES(1,?)", id); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteCompany(ctx, id); !errors.Is(err, ErrInUse) {
		t.Fatal("used company deleted", err)
	}
	if err = s.UpdateCompany(ctx, id, CompanyInput{Code: "pt-a", Name: "PT Baru"}); err != nil {
		t.Fatal(err)
	}
	var name string
	if err = db.QueryRow("SELECT c.name FROM employee_profiles p JOIN companies c ON c.id=p.company_id WHERE p.employee_id=1").Scan(&name); err != nil || name != "PT Baru" {
		t.Fatal(name, err)
	}
	if _, err = db.Exec("DELETE FROM employee_profiles"); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteCompany(ctx, id); err != nil {
		t.Fatal(err)
	}
}
