package traineeassessment

import (
	"net/http/httptest"
	"regexp"
	"testing"

	"mksiaga/internal/view"
)

func TestNoFindingsCanSaveWithoutTypingNotes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		x     Input
		valid bool
		notes string
	}{
		{"all highest", Input{Details: []DetailInput{{Score: 5}, {Score: 5}}}, true, "Tidak ada temuan."},
		{"whitespace", Input{Notes: "  ", Details: []DetailInput{{Score: 5}}}, true, "Tidak ada temuan."},
		{"finding needs explanation", Input{Details: []DetailInput{{Score: 5}, {Score: 4}}}, false, ""},
		{"missing score", Input{Details: []DetailInput{{Score: 0}}}, false, ""},
		{"empty rubric", Input{}, false, ""},
		{"preserve explanation", Input{Notes: "Perlu perbaikan", Details: []DetailInput{{Score: 3}}}, true, "Perlu perbaikan"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := prepareAssessmentNotes(&tc.x); got != tc.valid || tc.x.Notes != tc.notes {
				t.Fatalf("valid=%v notes=%q", got, tc.x.Notes)
			}
		})
	}
}

func TestHighestScoreDefaultOnlyForNewForm(t *testing.T) {
	renderer, err := view.New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, editing := range []bool{false, true} {
		criterion := Criterion{ID: 1, RubricID: 1}
		for score := 1; score <= 5; score++ {
			criterion.Rules = append(criterion.Rules, Rule{Score: score})
		}
		if editing {
			criterion.Score = 2
		}
		w := httptest.NewRecorder()
		data := map[string]any{"Form": FormData{Editing: editing, Aspects: []Aspect{{Criteria: []Criterion{criterion}}}}, "BackURL": "/assessments"}
		if err := renderer.Instance("trainee_assessment/form.html", data).Render(w); err != nil {
			t.Fatal(err)
		}
		selected := regexp.MustCompile(`value="([1-5])"[^>]*\bchecked`).FindAllStringSubmatch(w.Body.String(), -1)
		want := "5"
		if editing {
			want = "2"
		}
		if len(selected) != 1 || selected[0][1] != want {
			t.Fatalf("editing=%v selected=%v want=%s", editing, selected, want)
		}
	}
}
