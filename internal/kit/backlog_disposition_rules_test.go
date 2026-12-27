package kit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Epic 298 (SR-3815, TC-1400): the installed kit says how a delivered backlog,
// gap or tooling record is routed at plan save and closed after completion
// approval, and PROCESS.md says the records are created, routed and closed on
// the server. The sentences are pinned by distinctive fragments of the process
// text and delegation to the owning procedure, read after whitespace normalisation from the installed
// copy under .modernpath/rdd, whose .claude/skills copy must be byte-identical.
func TestInstalledKitRoutesAndClosesBacklogRecords(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		skill   string
		markers []string
	}{
		{"rdd-epic-plan", []string{
			"Use the CLI to mark each backlog, gap, or tooling record the plan delivers as routed to the Epic (`ROUTED to <epic id>`, `disposition_ref: \"USER:<date>:plan-save\"`); the `backlog update` answer holds the routing and counts as its read-back",
		}},
		{"rdd-epic-complete", []string{
			"close every delivered backlog, gap, or tooling record by the Epic (the `backlog update` answer holds its disposition and counts as the read-back)",
			"Keep open any record the human asked to keep open with their reason",
		}},
		{"rdd-small-change", []string{
			"close the discovery by that PR",
			"confirm the PR has merged and every requirement listed in the PR is `DONE`",
		}},
	} {
		canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", c.skill, "SKILL.md")
		claude := installedKitFile(t, root, ".claude", "skills", c.skill, "SKILL.md")
		if !bytes.Equal(canonical, claude) {
			t.Errorf("%s: the .claude/skills copy differs from the .modernpath/rdd copy", c.skill)
		}
		text := kitWhitespaceNormalised(canonical)
		for _, marker := range c.markers {
			if !strings.Contains(text, marker) {
				t.Errorf("installed %s/SKILL.md does not say %q", c.skill, marker)
			}
		}
	}
}

func installedKitFile(t *testing.T, root string, parts ...string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(append([]string{root}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func kitWhitespaceNormalised(body []byte) string {
	return strings.Join(strings.Fields(string(body)), " ")
}

// Planning applies to Epic work; small-change routing belongs to rdd-start and
// AGENTS.md while rdd-epic-plan stays generic.
func TestInstalledPlanningSkillPreservesSmallChangeRoute(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	plan := kitWhitespaceNormalised(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md"))
	if strings.Contains(plan, "small changes have no exemption") {
		t.Fatal("planning skill contradicts the small-change route")
	}
	start := kitWhitespaceNormalised(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-start", "SKILL.md"))
	if !strings.Contains(start, "`rdd-small-change`") {
		t.Fatal("rdd-start must route small changes to rdd-small-change")
	}
}
