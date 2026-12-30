package traineeassessment

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"mksiaga/internal/storescope"
	"mksiaga/internal/team"
)

func TestCurrentReportingPeriod(t *testing.T) {
	dsn := os.Getenv("TEST_TRAINEE_MONTHLY_DSN")
	if dsn == "" {
		t.Skip("set TEST_TRAINEE_MONTHLY_DSN for temporary-table integration test")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	// Session-local tables shadow application tables without changing saved data.
	for _, query := range []string{
		`CREATE TEMPORARY TABLE employees(id BIGINT,employee_number VARCHAR(50),name VARCHAR(150),status VARCHAR(20))`,
		`CREATE TEMPORARY TABLE employee_profiles(employee_id BIGINT,employment_status VARCHAR(30))`,
		`CREATE TEMPORARY TABLE employee_assignments(id BIGINT,employee_id BIGINT,position_id BIGINT,department_id BIGINT,store_id BIGINT,started_at DATE,ended_at DATE)`,
		`CREATE TEMPORARY TABLE positions(id BIGINT,name VARCHAR(50))`,
		`CREATE TEMPORARY TABLE departments(id BIGINT,name VARCHAR(50))`,
		`CREATE TEMPORARY TABLE stores(id BIGINT,name VARCHAR(50))`,
		`CREATE TEMPORARY TABLE users(id BIGINT,employee_id BIGINT)`,
		`CREATE TEMPORARY TABLE employee_reporting_lines(employee_assignment_id BIGINT,supervisor_assignment_id BIGINT,started_at DATE,ended_at DATE)`,
		`INSERT INTO employees VALUES(1,'001','Employee','active')`,
		`INSERT INTO employee_profiles VALUES(1,'trainee')`,
		`INSERT INTO employee_assignments VALUES(1,1,1,1,6,'2020-01-01',NULL),(2,2,1,1,6,'2020-01-01',NULL),(3,3,1,1,6,'2020-01-01',NULL)`,
		`INSERT INTO positions VALUES(1,'Position')`,
		`INSERT INTO departments VALUES(1,'Department')`,
		`INSERT INTO stores VALUES(6,'Store')`,
		`INSERT INTO users VALUES(21,2),(22,3)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	ctx := storescope.With(context.Background(), storescope.Scope{IDs: []uint64{6}})
	for _, tc := range []struct {
		name, start, end string
		want             int
	}{
		{"open", "@today", "NULL", 1},
		{"future end", "@today", "DATE_ADD(@today,INTERVAL 1 DAY)", 1},
		{"inclusive end", "@today", "@today", 1},
		{"expired", "DATE_SUB(@today,INTERVAL 2 DAY)", "DATE_SUB(@today,INTERVAL 1 DAY)", 0},
		{"future start", "DATE_ADD(@today,INTERVAL 1 DAY)", "NULL", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, q := range []string{
				`SET @today=DATE(CONVERT_TZ(UTC_TIMESTAMP(),'+00:00','+07:00'))`,
				`DELETE FROM employee_reporting_lines`,
				`INSERT INTO employee_reporting_lines VALUES(1,2,` + tc.start + `,` + tc.end + `)`,
			} {
				if _, err := db.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			for _, uid := range []uint64{21, 22} {
				want := tc.want
				if uid == 22 {
					want = 0
				}
				trainees, err := NewRepository(db).Trainees(ctx, uid, false)
				if err != nil || len(trainees) != want {
					t.Fatalf("trainees user %d: count=%d want=%d err=%v", uid, len(trainees), want, err)
				}
				members, err := team.NewRepository(db).Members(ctx, uid, false)
				if err != nil || len(members) != want {
					t.Fatalf("team user %d: count=%d want=%d err=%v", uid, len(members), want, err)
				}
			}
		})
	}
}
