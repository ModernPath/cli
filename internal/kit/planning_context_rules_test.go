package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Epic 325 (A2), test case c032955d: the delivery process text the CLI
// installs names the planning contexts of the Epic's Release and Initiative.
// PROCESS.md says what they hold, that an Epic is planned and built within
// both, that the plan review reads them from the review bundle and that a
// change makes a PROPOSED Epic's plan review outdated, and that the agent
// reads them at session entry and before it plans and builds, not from the
// context hook (criterion a90edcb4). rdd-start reads them for the selected
// Epic with `epics get <id> --fields planning_contexts`; rdd-plan and
// rdd-build read them again before planning and before building; rdd-cold-review
// checks the plan against the ones the review bundle carries (criteria
// a90edcb4, b39422f9). Each skill's .claude/skills copy equals its
// .modernpath/rdd copy.

// planningContextText folds whitespace, drops Markdown code and emphasis
// marks, makes typographic quotes plain and lowers letters, so a phrase may
// wrap or be formatted in the installed file.
func planningContextText(body []byte) string {
	plain := strings.NewReplacer("`", "", "*", "", "’", "'", "→", "->").Replace(string(body))
	return strings.ToLower(strings.Join(strings.Fields(plain), " "))
}

const planningContextRead = "epics get <id> --fields planning_contexts"

// 2968d204-4128-4bfa-94e8-fd2ec1d95e60 (SR-4964-0)
func TestInstalledSkillsUseTheLiveInitiativeDescription(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, skill := range []string{"rdd-start", "rdd-epic-plan", "rdd-epic-build"} {
		body := installedKitFile(t, root, ".modernpath", "rdd", "skills", skill, "SKILL.md")
		text := planningContextText(body)
		phrases := []string{planningContextRead + " --json", "initiative description"}
		if skill == "rdd-epic-build" {
			phrases = append(phrases, "approved plan", "return to planning")
		} else {
			phrases = append(phrases, "initiative get <uuid> --json", "before epics create")
		}
		for _, phrase := range phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s is missing %q", skill, phrase)
			}
		}
	}
}

func TestInstalledProcessNamesThePlanningContexts(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	reviewRef := planningContextText(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "references", "review-of-the-change.md"))
	for _, phrase := range []string{
		"planning_context",
		"read the planning contexts in the bundle",
	} {
		if !strings.Contains(reviewRef, phrase) {
			t.Errorf("the installed review-of-the-change.md is missing %q", phrase)
		}
	}
}

func TestInstalledSkillsReadThePlanningContexts(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, skill := range []struct {
		name    string
		phrases []string
	}{
		{"rdd-start", []string{"read release and initiative planning contexts (" + planningContextRead + " --json)"}},
		{"rdd-epic-plan", []string{"read the release and initiative planning contexts (" + planningContextRead + " --json)"}},
		{"rdd-epic-build", []string{"read the release and initiative planning contexts (" + planningContextRead + " --json)"}},
	} {
		canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", skill.name, "SKILL.md")
		claude := installedKitFile(t, root, ".claude", "skills", skill.name, "SKILL.md")
		if !bytes.Equal(canonical, claude) {
			t.Errorf("%s: the .claude/skills copy differs from the .modernpath/rdd copy", skill.name)
		}
		text := planningContextText(canonical)
		for _, phrase := range skill.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("the installed %s is missing %q", skill.name, phrase)
			}
		}
	}
}
