package kit

import (
	"strings"
	"testing"
)

// Epic 324 (A1), test case 5dc338b0: the delivery process text the CLI
// installs says what a Release, an Initiative and the Roadmap are, that an
// Initiative has one bounded context its Epics' requirements share, the chain
// Initiative -> Epic -> requirement -> trace, and how an agent reads the
// Roadmap and applies a plan on a person's word; rdd-start and rdd-plan tell
// the agent to read the Roadmap with `modernpath roadmap show` before
// planning.

// roadmapText reads a packaged asset with its whitespace folded, Markdown
// emphasis and code marks removed, typographic quotes and arrows made plain
// and letters lowered, so a phrase may wrap or be formatted in the source.
func roadmapText(t *testing.T, path string) string {
	t.Helper()
	body, err := assets.ReadFile(path)
	if err != nil {
		t.Errorf("the kit must embed %s: %v", path, err)
		return ""
	}
	plain := strings.NewReplacer("`", "", "*", "", "’", "'", "→", "->").Replace(string(body))
	return strings.ToLower(strings.Join(strings.Fields(plain), " "))
}

func TestProcessNamesTheReleaseTheInitiativeAndTheRoadmap(t *testing.T) {
	plan := roadmapText(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md")
	for _, phrase := range []string{
		"read the roadmap (modernpath roadmap show)",
		"each initiative with the epics it covers",
		"preview with roadmap apply --dry-run, show what it changes, obtain the human's decision, apply with --agent, and read back",
	} {
		if !strings.Contains(plan, phrase) {
			t.Errorf("rdd-epic-plan is missing %q", phrase)
		}
	}
}

func TestStartAndPlanReadTheRoadmapBeforePlanning(t *testing.T) {
	for _, tc := range []struct {
		path    string
		phrases []string
	}{
		{"assets/rdd/skills/rdd-start/SKILL.md", []string{"before planning", "roadmap (modernpath roadmap show)", "initiative's bounded context"}},
		{"assets/rdd/skills/rdd-epic-plan/SKILL.md", []string{"read the roadmap", "the epics it covers", "the context of its linked initiative"}},
	} {
		text := roadmapText(t, tc.path)
		for _, phrase := range tc.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s is missing %q", tc.path, phrase)
			}
		}
	}
}
