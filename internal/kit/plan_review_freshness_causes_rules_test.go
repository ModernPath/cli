package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const planReviewFreshnessParagraph = "For a plan review the rule is narrower. A plan review goes out of date when the plan's content changes, when something the plan relies on changes, such as which test proves a criterion, when the plan's list of traces to remove (`remove_traces`) changes, when the plan's modernizes traces change, when a stored trace changes that belongs to the plan's requirements or criteria, to a requirement it retires, or that links a test of the plan and code, or when another Epic records a build on a file the plan names. The gate names what changed in `causes`: `plan_content`, `requirement_edit`, `verification`, `decision`, `planning_context`, `release`, `initiative`, `stored_trace`, `trace_removal`, `modernizes_trace` or `other_epic_build`, and lists the changed stored traces in `trace_ids` and the other Epics in `epic_ids`. These leave a plan review current: a trace added, changed or left out of the plan's `traces` that is neither a test's verifies link nor a modernizes trace, a renamed test, a requirement's grouping, the same answer recorded again and a selection change."

// TestCase 35e4c90d-9476-43e5-aab3-f842beab5ccb
func TestProcessAndLoopReferenceSayWhichChangesPutAPlanReviewOutOfDate(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	reviewRef := kitWhitespaceNormalised(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "references", "review-of-the-change.md"))
	for _, want := range []string{
		"A plan review goes out of date when:",
		"`plan_content`", "`requirement_edit`", "`verification`", "`decision`",
		"`planning_context`", "`release`", "`initiative`", "`stored_trace`", "`trace_removal`",
		"`trace_ids`",
		"lane-specific trace cause",
		"These leave a plan review current:",
		"governed_by",
	} {
		if !strings.Contains(reviewRef, want) {
			t.Errorf("installed review-of-the-change.md is missing %q", want)
		}
	}
	modernize := kitWhitespaceNormalised(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-modernize", "SKILL.md"))
	if !strings.Contains(modernize, "`modernizes_trace`") {
		t.Errorf("installed rdd-modernize/SKILL.md is missing `modernizes_trace`")
	}

	loopBody, err := os.ReadFile(filepath.Join("..", "..", "cmd", "reference-loop.md"))
	if err != nil {
		t.Fatal(err)
	}
	loop := kitWhitespaceNormalised(loopBody)
	for _, text := range []struct {
		name, body string
		says, gone []string
	}{
		{"cmd/reference-loop.md", loop,
			[]string{"A new or changed answer puts the plan review out of date; the same answer recorded again does not."},
			[]string{"A new answer invalidates the previous independent review."}},
	} {
		for _, phrase := range text.says {
			if !strings.Contains(text.body, phrase) {
				t.Errorf("the %s does not say %q", text.name, phrase)
			}
		}
		for _, phrase := range text.gone {
			if strings.Contains(text.body, phrase) {
				t.Errorf("the %s still says %q", text.name, phrase)
			}
		}
	}
}
