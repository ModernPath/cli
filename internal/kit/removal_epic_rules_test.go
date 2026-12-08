package kit

import (
	"strings"
	"testing"
)

// Epic 380, SR-4653-0 criterion d3c8893a: PROCESS.md says how a
// removal Epic ends published behaviour. Pasi approved the process text.
func TestRDDPlanStatesTheRemovalEpicRule(t *testing.T) {
	plan := speedRuleText(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md")
	retireRef := speedRuleText(t, "assets/rdd/skills/rdd-epic-plan/references/retirement.md")
	if !strings.Contains(plan, "`retire` and `remove_traces`") {
		t.Error("rdd-epic-plan must specify both retirement fields")
	}
	const rule = "List every active implementation Trace from each retirement target or its criteria to code in the plan's `remove_traces` array."
	if !strings.Contains(retireRef, rule) {
		t.Errorf("assets/rdd/skills/rdd-epic-plan/references/retirement.md is missing %q", rule)
	}
}
