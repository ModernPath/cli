package kit

import (
	"strings"
	"testing"
)

// SR-4965: rdd-plan keeps a plan revision small, reads a handoff for the
// cases it leaves open and states a process rule in one place.

func planSkillText(t *testing.T) string {
	t.Helper()
	return buildRecordText(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md")
}

// TestCase 0cd88607-71f5-4cd0-bc98-aca6d8669dfd
func TestPlanKeepsARevisionToTheMaterialFindingsAndTheHumansRequest(t *testing.T) {
	requireBuildRecordPhrases(t, "rdd-epic-plan", planSkillText(t), []string{
		"Change only what material findings and the human's request require (no unrequested names, folders, flags, or record shapes",
	})
}

// TestCase 5236aa13-17a4-425c-bd61-73ea20b9228d
func TestPlanReadsAnApprovedHandoffForTheCasesItLeavesOpen(t *testing.T) {
	requireBuildRecordPhrases(t, "rdd-epic-plan", planSkillText(t), []string{
		"An approved handoff or specification is a source, not an answer to every question — read it for cases it leaves open (failures, authority, done conditions) and ask the human.",
	})
}

// TestCase f98676ff-d5c9-4870-89e0-b72f18c83cb4: kit-specific phrase-test and
// process-text rules stay out of the generic rdd-epic-plan skill.
func TestPlanOmitsKitSpecificProcessTextRules(t *testing.T) {
	text := strings.ToLower(planSkillText(t))
	for _, forbidden := range []string{"phrase tests", "when changing process or prompt text"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("rdd-epic-plan must not carry kit-specific %q rule", forbidden)
		}
	}
}
