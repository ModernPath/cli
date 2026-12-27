package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildRecordText reads a packaged asset with whitespace folded and Markdown
// code ticks removed, so a phrase may wrap or name a command in backticks.
func buildRecordText(t *testing.T, path string) string {
	t.Helper()
	body, err := assets.ReadFile(path)
	if err != nil {
		t.Errorf("the kit must embed %s: %v", path, err)
		return ""
	}
	return foldBuildRecordText(string(body))
}

func foldBuildRecordText(text string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "`", "")), " ")
}

func requireBuildRecordPhrases(t *testing.T, name, text string, phrases []string) {
	t.Helper()
	for _, phrase := range phrases {
		if !strings.Contains(text, phrase) {
			t.Errorf("%s is missing %q", name, phrase)
		}
	}
}

// processSection returns the text of one "### " or "## " section of PROCESS.md.
func processSection(t *testing.T, process, heading string) string {
	t.Helper()
	start := strings.Index(process, heading+"\n")
	if start < 0 {
		t.Errorf("PROCESS.md has no section %q", heading)
		return ""
	}
	rest := process[start+len(heading)+1:]
	end := len(rest)
	for _, marker := range []string{"\n## ", "\n### "} {
		if i := strings.Index(rest, marker); i >= 0 && i < end {
			end = i
		}
	}
	return foldBuildRecordText(rest[:end])
}

// TestCase 8e4ece7f-19af-4035-afb2-86847bf24909
func TestKitDropsDelegatedBuildAndKeepsBuildRecordInCLIReference(t *testing.T) {
	if _, err := assets.ReadFile("assets/rdd/skills/rdd-epic-build/references/delegated-build.md"); err == nil {
		t.Fatal("assets/rdd/skills/rdd-epic-build/references/delegated-build.md must be removed")
	}
	buildText := buildRecordText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md")
	requireBuildRecordPhrases(t, "rdd-epic-build", buildText, []string{
		"epics build record <id> --file <handoff> with --dry-run first when bulk-recording from test result files",
		"the answer holds the stored CriterionTestResults and Traces and counts as the read-back",
	})
	for _, skill := range []string{
		"assets/rdd/skills/rdd-epic-build/SKILL.md",
		"assets/rdd/skills/rdd-small-change/SKILL.md",
		"assets/rdd/skills/rdd-autopilot/SKILL.md",
		"assets/rdd/AGENTS.md",
	} {
		text := strings.ToLower(buildRecordText(t, skill))
		for _, forbidden := range []string{"delegated build", "delegated agent"} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s must not mention %q", skill, forbidden)
			}
		}
	}

	// The pass-to-command table lives in cmd/reference-loop.md.
	loop, err := os.ReadFile(filepath.Join("..", "..", "cmd", "reference-loop.md"))
	if err != nil {
		t.Fatalf("read cmd/reference-loop.md: %v", err)
	}
	implement := ""
	for _, line := range strings.Split(string(loop), "\n") {
		if strings.HasPrefix(line, "| Epic build and verify |") {
			implement = line
		}
	}
	if implement == "" {
		t.Fatal("cmd/reference-loop.md has no Epic build and verify row")
	}
	if !strings.Contains(implement, "for bulk recording from test reports, use `epics build record") {
		t.Errorf("the Epic build and verify row must scope epics build record to bulk recording: %s", implement)
	}
}

// TestCase 1a062fc6-9dfd-42bb-ad08-ffbf17999249
func TestCompletionReviewWaitsForAPassingFullRunAndVerifyDoesNotRebase(t *testing.T) {
	build := buildRecordText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md")
	requireSprintPhrases(t, "rdd-epic-build", build, []string{
		"note tested commit, commands, outputs, and limits in the build summary",
		"proceed to rdd-epic-complete",
	})
	forbidSprintPhrases(t, "rdd-epic-build", build, []string{
		"Make the single rebase onto main",
	})
	complete := buildRecordText(t, "assets/rdd/skills/rdd-epic-complete/SKILL.md")
	requireSprintPhrases(t, "rdd-epic-complete", complete, []string{
		"Unless the Epic changes no code or tests, wait for a passing full run containing the Epic before requesting independent implementation review",
		"Keep a current passing result without re-recording it when the full run executed its owning tests and they passed.",
		"Record any owning test failure in a full run as the criterion's current outcome, and its pass after the fix or rerun.",
		"Run and record owning checks for any remaining criteria first.",
	})
	forbidSprintPhrases(t, "rdd-epic-complete", complete, []string{
		"the branch has not been rebased since",
		"nothing in the owning package or app",
		"git diff --name-only",
	})
}
