package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// The cold reviewer's method for a plan: sample the citations, then check the
// plan itself, the consequences it did not consider and its proof, in that
// order, and rate a promised rule with no mechanism as material. Measured on
// the first plans of Epics 427 and 428 (SR-4883).
//
// TestCase 792da203-2408-49d1-997b-aa7281b6fb03
func TestColdReviewerStatesThePlanReviewOrderAndSeverityRule(t *testing.T) {
	phrases := []string{
		"Sample citations rather than confirming every one mechanically, and focus in order on:",
		"1. **Specification completeness:** Are rules in criteria deterministic and unambiguous so two builders implement the same behavior?",
		"2. **System consequences:** Existing persisted state, downstream gate/lifecycle readers, existing helper/rule functions in code, naming/matching collisions, largest inputs, retry/dry-run/locks/audit, and backward/forward compatibility across versions or empty inputs.",
		"3. **Verification readiness:** Each expected RED fails on its assertion at first commit, refusals name clear outcomes/errors, and planned tests exercise changed behavior using existing test infrastructure.",
		"state the wrong outcome in each material finding (otherwise record it as a note).",
	}

	requireBuildRecordPhrases(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md", buildRecordText(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md"), phrases)

	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".modernpath/rdd/skills/rdd-epic-plan/SKILL.md", ".claude/skills/rdd-epic-plan/SKILL.md"} {
		body, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Errorf("install must write %s: %v", path, err)
			continue
		}
		requireBuildRecordPhrases(t, "installed "+path, foldBuildRecordText(string(body)), phrases)
	}
}
