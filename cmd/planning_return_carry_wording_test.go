package cmd

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

// SR-5329
func TestPlanningReturnDiscardsOnlyPendingResults(t *testing.T) {
	const path = "assets/rdd/skills/rdd-epic-plan/SKILL.md"
	body, err := fs.ReadFile(kit.Assets(), path)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(body)), " ")
	if !strings.Contains(text, "discards pending results") || !strings.Contains(text, "retest every required TestCase") {
		t.Errorf("%s must explain the discarded approval's results and fresh verification", path)
	}
	help := epicPlanOperationHelp["return-to-planning"]
	if !strings.Contains(help, "discards pending results") || !strings.Contains(help, "retest every required TestCase") {
		t.Error("return-to-planning help must explain the discarded approval's results and fresh verification")
	}
}

// TestCase 5d479343 (criterion a17434d0, Epics 348 and 353)
func TestReturnToPlanningHelpAndSkillStateTheCarryRules(t *testing.T) {
	asset, err := fs.ReadFile(kit.Assets(), "assets/rdd/skills/rdd-epic-plan/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}

	documents := []struct{ name, text string }{
		{"return-to-planning help", epicPlanOperationHelp["return-to-planning"]},
		{"rendered CLI reference", renderCLIReference(rootCmd)},
		{"kit asset internal/kit/assets/rdd/skills/rdd-epic-plan/SKILL.md", string(asset)},
	}
	for _, link := range []string{"[AGENTS.md](rdd/AGENTS.md)", "[rdd-epic-plan](rdd/skills/rdd-epic-plan/SKILL.md)", "--carry-decision <decision-id>"} {
		if !strings.Contains(referenceLoop, link) {
			t.Errorf("reference loop missing owner link or command %q", link)
		}
	}
	for _, document := range documents {
		text := strings.ToLower(strings.Join(strings.Fields(document.text), " "))
		for _, phrase := range []string{"approved meaning differs from its published meaning", "unchanged criterion proof remains current", "retest"} {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s must state %q", document.name, phrase)
			}
		}
	}
	required := []struct {
		rule    string
		phrases []string
	}{
		{"listed decisions carry", []string{"carry_decisions", "--carry-decision"}},
		{"plan review is renewed", []string{"a new plan review"}},
	}

	obsolete := []string{"fresh review, human approval and executions", "plan-phase digest", "plan review stands", "renamed or new testcase"}
	for _, document := range documents {
		t.Run(document.name, func(t *testing.T) {
			// Markdown wraps lines, so compare lowercased text with collapsed whitespace.
			text := strings.ToLower(strings.Join(strings.Fields(document.text), " "))
			for _, rule := range required {
				found := false
				for _, phrase := range rule.phrases {
					found = found || strings.Contains(text, phrase)
				}
				if !found {
					t.Errorf("%s must state that %s (one of %q)", document.name, rule.rule, rule.phrases)
				}
			}
			for _, phrase := range obsolete {
				if strings.Contains(text, phrase) {
					t.Errorf("%s still says %q", document.name, phrase)
				}
			}
		})
	}
}
