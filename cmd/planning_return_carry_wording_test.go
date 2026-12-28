package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

// SR-5329
func TestPlanningReturnDiscardsOnlyPendingResults(t *testing.T) {
	for _, path := range []string{"assets/rdd/skills/rdd-epic-plan/SKILL.md", "assets/cli-guide/cli.md"} {
		body, err := fs.ReadFile(kit.Assets(), path)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(string(body)), " ")
		if !strings.Contains(text, "discards pending results") || !strings.Contains(text, "retest every required TestCase") {
			t.Errorf("%s must explain the discarded approval's results and fresh verification", path)
		}
	}
	help := epicPlanOperationHelp["return-to-planning"]
	if !strings.Contains(help, "discards pending results") || !strings.Contains(help, "retest every required TestCase") {
		t.Error("return-to-planning help must explain the discarded approval's results and fresh verification")
	}
}

// TestCase 5d479343 (criterion a17434d0, Epics 348 and 353): "return-to-planning help,
// CLI reference, reference loop and PROCESS.md state the decision and RED carry
// rules and that the plan review is renewed".
func TestReturnToPlanningHelpCLIReferenceReferenceLoopAndPROCESSMdStateTheCarryRulesAndTheRenamedOrNewTestCaseRule(t *testing.T) {
	read := func(t *testing.T, path string) string {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	asset, err := fs.ReadFile(kit.Assets(), "assets/rdd/skills/rdd-epic-plan/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	guide, err := fs.ReadFile(kit.Assets(), "assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}

	documents := []struct{ name, text string }{
		{"return-to-planning help", epicPlanOperationHelp["return-to-planning"]},
		{"rendered CLI reference", renderCLIReference(rootCmd)},
		{"kit asset internal/kit/assets/rdd/skills/rdd-epic-plan/SKILL.md", string(asset)},
		{"kit asset internal/kit/assets/cli-guide/cli.md", string(guide)},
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
	// The installed copies exist only in the monorepo checkout; a module built
	// alone (the core image's go test stage) has the documents above.
	installed := filepath.Join("..", "..", "..", "..", ".modernpath")
	if _, err := os.Stat(filepath.Join(installed, "rdd", "skills", "rdd-epic-plan", "SKILL.md")); err == nil {
		documents = append(documents,
			struct{ name, text string }{"installed .modernpath/rdd/skills/rdd-epic-plan/SKILL.md", read(t, filepath.Join(installed, "rdd", "skills", "rdd-epic-plan", "SKILL.md"))},
			struct{ name, text string }{"installed .modernpath/cli-reference.md", read(t, filepath.Join(installed, "cli-reference.md"))},
		)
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
