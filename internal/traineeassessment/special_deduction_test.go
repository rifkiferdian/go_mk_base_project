package traineeassessment

import "testing"

func TestSparseRulesNeedCompleteFindingCoverage(t *testing.T) {
	valid := Criterion{Rules: []Rule{
		{Score: 5, FindingMin: 0, FindingMax: 0, HasFindingMax: true},
		{Score: 4, FindingMin: 1, FindingMax: 1, HasFindingMax: true, SpecialDeduction: 50},
		{Score: 3, FindingMin: 2, SpecialDeduction: 100},
	}}
	if !criterionRulesComplete(valid) {
		t.Fatal("0, 1, and 2+ finding rules should be ready")
	}
	gap := valid
	gap.Rules = append([]Rule(nil), valid.Rules...)
	gap.Rules[2].FindingMin = 3
	if criterionRulesComplete(gap) {
		t.Fatal("missing two-findings rule was accepted")
	}
	noDeduction := valid
	noDeduction.Rules = append([]Rule(nil), valid.Rules...)
	noDeduction.Rules[1].SpecialDeduction = 0
	noDeduction.Rules[2].SpecialDeduction = 0
	if !criterionRulesComplete(noDeduction) {
		t.Fatal("complete ordinary rules with three scores were rejected")
	}
	if criterionRulesComplete(Criterion{}) {
		t.Fatal("criterion without rules was accepted")
	}
}
