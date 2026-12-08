package kit

import (
	"strings"
	"testing"
)

// The plan review loop: each plan submission gets one independent review and
// then goes to the human, who decides on any revision. The planner asks the
// human's questions before drafting, checks the draft before the first review
// and checks each requested change for side effects; the reviewer marks each
// note as requirement text or build, and the build applies the notes left to it.
func TestKitStatesThePlanReviewRules(t *testing.T) {
	rules := map[string][]string{
		"assets/rdd/skills/rdd-epic-plan/SKILL.md": {
			"ask remaining open questions",
			"verify every design claim cites code read",
			"Change only what material findings and the human's request require",
			"Verify reviewer suggestions against code",
			"check the actual output of any tool or command a fix names",
			"through downstream approval, evidence recording and completion",
			"Verify each fix in the exact saved text against code from a read-only context independent of the author",
			"Group notes into `requirement text`",
			"Record each build note as left to the build unless the human chose to fix it",
			"otherwise never revise or request another review before the human decides",
			"Classify every non-blocking note as `requirement text`",
			"Verify suggested fixes against code first",
			"Return one review for the human-decision handoff in `rdd-epic-plan`",
			"review-of-the-change.md",
		},
		"assets/rdd/skills/rdd-epic-build/SKILL.md": {
			"plan-review build notes left to the build",
		},
	}
	for path, phrases := range rules {
		text := speedRuleText(t, path)
		for _, phrase := range phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s is missing %q", path, phrase)
			}
		}
	}
}
