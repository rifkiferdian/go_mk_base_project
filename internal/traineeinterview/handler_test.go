package traineeinterview

import (
	"github.com/gin-gonic/gin"
	"mksiaga/internal/view"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInterviewValidation(t *testing.T) {
	for _, result := range []string{"passed", "passed_with_evaluation", "failed"} {
		if err := validate("2026-12-21", result, "Catatan wawancara"); err != nil {
			t.Fatal(err)
		}
	}
	for _, input := range [][3]string{{"2026-02-30", "passed", ""}, {"", "passed", ""}, {"2026-12-21", "other", ""}, {"2026-12-21", "passed", strings.Repeat("あ", 5001)}} {
		if validate(input[0], input[1], input[2]) == nil {
			t.Fatalf("accepted invalid interview: date=%q result=%q", input[0], input[1])
		}
	}
}

func TestInterviewTemplate(t *testing.T) {
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, manage := range []bool{true, false} {
		for _, canDelete := range []bool{true, false} {
			w := httptest.NewRecorder()
			err = renderer.Instance("trainee_interview/index.html", gin.H{"CanManage": manage, "CanDelete": canDelete, "Items": []Interview{{ID: 1, EmployeeID: 1, Name: "Trainee", Result: "passed_with_evaluation", Notes: "<script>alert(1)</script>"}, {EmployeeID: 2, Name: "Pending trainee"}}}).Render(w)
			if err != nil {
				t.Fatal(err)
			}
			body := w.Body.String()
			if strings.Contains(body, "/trainee-interviews/1/delete") != canDelete {
				t.Fatal("delete visibility must follow permission")
			}
			if !strings.Contains(body, "Belum diinput") || !strings.Contains(body, "Sudah diinput") || !strings.Contains(body, "Pending trainee") {
				t.Fatal("missing roster statuses")
			}
			if strings.Contains(body, "/update") {
				t.Fatal("interviews must not expose edit controls")
			}
			if strings.Contains(body, "<script>alert(1)</script>") {
				t.Fatal("unescaped interview note")
			}
			if !strings.Contains(body, "Lolos dengan evaluasi") {
				t.Fatal("missing outcome")
			}
			if strings.Contains(body, "Simpan hasil wawancara") != manage {
				t.Fatal("form visibility must follow manage permission")
			}
		}
	}
}
