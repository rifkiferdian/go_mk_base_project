package assessmentrule

import "testing"

func TestSparseSpecialRuleGroup(t *testing.T) {
	rules := []Rule{
		{Score: 5, FindingMin: 0, FindingMax: 0, HasFindingMax: true},
		{Score: 4, FindingMin: 1, FindingMax: 1, HasFindingMax: true, HasSpecialDeduction: true, SpecialDeduction: 50},
		{Score: 3, FindingMin: 2, HasSpecialDeduction: true, SpecialDeduction: 100},
	}
	if !ruleGroupComplete(rules) {
		t.Fatal("valid special rules marked incomplete")
	}
	rules[1].SpecialDeduction, rules[1].HasSpecialDeduction = 0, false
	rules[2].SpecialDeduction, rules[2].HasSpecialDeduction = 0, false
	if !ruleGroupComplete(rules) {
		t.Fatal("complete ordinary three-score rules were rejected")
	}
	rules[2].FindingMin = 3
	if ruleGroupComplete(rules) {
		t.Fatal("gap in findings accepted")
	}
}
