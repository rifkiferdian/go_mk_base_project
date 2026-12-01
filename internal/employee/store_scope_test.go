package employee

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"mksiaga/internal/storescope"
)

func TestEmployeeStoreScopeReadOnly(t *testing.T) {
	dsn := os.Getenv("TEST_HRD_DSN")
	if dsn == "" {
		t.Skip("requires database for read-only store boundary checks")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewRepository(db)
	admin := storescope.With(context.Background(), storescope.Scope{All: true})
	all, err := repo.Employees(admin)
	if err != nil {
		t.Fatal(err)
	}
	var store uint64
	for _, e := range all {
		if e.StoreID > 0 {
			store = e.StoreID
			break
		}
	}
	if store == 0 {
		t.Skip("no assigned employees")
	}
	limited := storescope.With(context.Background(), storescope.Scope{IDs: []uint64{store}})
	visible, err := repo.Employees(limited)
	if err != nil {
		t.Fatal(err)
	}
	if len(visible) == 0 {
		t.Fatal("allowed employees not visible")
	}
	for _, e := range visible {
		if e.StoreID != store {
			t.Fatalf("employee %d from store %d leaked", e.ID, e.StoreID)
		}
	}
	for _, e := range all {
		if e.StoreID > 0 && e.StoreID != store {
			if _, err = repo.Employee(limited, e.ID); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("foreign employee detail: %v", err)
			}
			break
		}
	}
	assignments, err := repo.Assignments(limited)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assignments {
		if a.StoreID != store {
			t.Fatal("foreign assignment visible")
		}
	}
	// Missing request scope must never silently grant global access.
	none, err := repo.Employees(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(none) != 0 {
		t.Fatal("missing scope leaked employees")
	}
}
