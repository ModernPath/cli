package kit

import (
	"strings"
	"testing"
)

// speedRuleText reads a packaged asset with its whitespace folded, so a phrase
// may wrap across lines in the Markdown source.
func speedRuleText(t *testing.T, path string) string {
	t.Helper()
	body, err := assets.ReadFile(path)
	if err != nil {
		t.Errorf("the kit must embed %s: %v", path, err)
		return ""
	}
	return strings.Join(strings.Fields(string(body)), " ")
}

func TestProcessStatesTheDeliverySpeedRules(t *testing.T) {
	skills := map[string][]string{
		"assets/rdd/skills/rdd-epic-plan/SKILL.md": {
			"Write criteria as observable behavior and gate only on deterministic tests",
			"Unchanged behavior needs no return to planning merely for a wording change",
			"Model-dependent runs are measurements run near the end and reported, never RED/GREEN obligations",
			"prompt and model tuning is research outside Epic gates",
		},
		"assets/rdd/skills/rdd-epic-build/SKILL.md": {
			"treat model-dependent runs as reported measurements",
		},
		"assets/rdd/skills/rdd-autopilot/SKILL.md": {
			"Build each Epic from the tip of the sprint branch",
		},
	}
	for path, phrases := range skills {
		text := speedRuleText(t, path)
		for _, phrase := range phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s is missing %q", path, phrase)
			}
		}
	}
}
