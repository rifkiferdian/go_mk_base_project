package assessmentcriterion

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestCriteriaCountsWithMultiplePositionsAndAssessments(t *testing.T) {
	dsn := os.Getenv("TEST_CRITERIA_DSN")
	if dsn == "" {
		t.Skip("set TEST_CRITERIA_DSN; fixtures use temporary tables only")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, query := range []string{
		`SET SESSION sql_mode='ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES'`,
		`CREATE TEMPORARY TABLE assessment_question_groups(id BIGINT PRIMARY KEY,name VARCHAR(100))`,
		`CREATE TEMPORARY TABLE trainee_assessment_aspects(id BIGINT PRIMARY KEY,code VARCHAR(20),name VARCHAR(100),sort_order INT)`,
		`CREATE TEMPORARY TABLE trainee_assessment_criteria(id BIGINT PRIMARY KEY,question_group_id BIGINT NULL,employment_status VARCHAR(20),aspect_id BIGINT,code VARCHAR(20),description VARCHAR(100),weight DECIMAL(10,2),sort_order INT)`,
		`CREATE TEMPORARY TABLE trainee_assessment_criterion_positions(criterion_id BIGINT,position_id BIGINT,PRIMARY KEY(criterion_id,position_id))`,
		`CREATE TEMPORARY TABLE positions(id BIGINT PRIMARY KEY,name VARCHAR(100))`,
		`CREATE TEMPORARY TABLE trainee_assessment_score_rules(criterion_id BIGINT,rubric_id BIGINT,score INT,PRIMARY KEY(criterion_id,rubric_id,score))`,
		`CREATE TEMPORARY TABLE trainee_assessment_rubrics(id BIGINT PRIMARY KEY,position_id BIGINT,is_active INT)`,
		`CREATE TEMPORARY TABLE trainee_assessment_details(criterion_id BIGINT,assessment_id BIGINT,PRIMARY KEY(criterion_id,assessment_id))`,
		`INSERT INTO assessment_question_groups VALUES(1,'Group A')`,
		`INSERT INTO trainee_assessment_aspects VALUES(1,'A','Aspect A',2),(2,'B','Aspect B',1)`,
		`INSERT INTO trainee_assessment_criteria VALUES(1,1,'trainee',1,'C1','First',10,1),(2,NULL,'trainee',2,'C2','Empty',20,1)`,
		`INSERT INTO positions VALUES(1,'Position A'),(2,'Position B')`,
		`INSERT INTO trainee_assessment_criterion_positions VALUES(1,1),(1,2),(2,1)`,
		`INSERT INTO trainee_assessment_rubrics VALUES(1,1,1),(2,2,1),(3,2,0)`,
		`INSERT INTO trainee_assessment_score_rules VALUES(1,1,5),(1,1,4),(1,2,5)`,
		`INSERT INTO trainee_assessment_details VALUES(1,1),(1,2),(1,3),(1,4)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := NewRepository(db).Criteria(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != 2 || rows[1].ID != 1 {
		t.Fatalf("unexpected ordering: %+v", rows)
	}
	empty, populated := rows[0], rows[1]
	if empty.RuleCount != 0 || empty.AssessmentCount != 0 || empty.QuestionGroupID != 0 || empty.ExpectedRuleCount != 5 {
		t.Fatalf("incorrect empty criterion: %+v", empty)
	}
	if populated.RuleCount != 3 || populated.AssessmentCount != 4 || populated.ExpectedRuleCount != 10 || populated.PositionIDs != "1,2" || populated.DepartmentName != "Position A, Position B" || populated.QuestionGroupName != "Group A" {
		t.Fatalf("counts must not multiply across positions, rules and assessments: %+v", populated)
	}
}
