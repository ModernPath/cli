package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

// Epic 432: the Cold review row of the loop table, with the kit sentences of
// the same two criteria. The row is isolated with phaseRow because another
// row keeps the review bundle command without a phase. Each text is read as
// rendered or packaged and from a copy installed to a temporary directory,
// with whitespace folded.

type planningLoopText struct{ name, text string }

func planningLoopInstalledRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	reference := kit.Generated{Target: cliReferenceTarget, Body: []byte(renderCLIReference(rootCmd))}
	if _, err := kit.Install(root, reference); err != nil {
		t.Fatal(err)
	}
	return root
}

func planningLoopInstalledFile(t *testing.T, root, path string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// planningLoopColdReviewRows returns the Cold review row of the rendered
// reference and of the installed .modernpath/cli-reference.md.
func planningLoopColdReviewRows(t *testing.T, root string) []planningLoopText {
	t.Helper()
	var rows []planningLoopText
	for _, ref := range []planningLoopText{
		{"rendered CLI reference", renderCLIReference(rootCmd)},
		{"installed " + cliReferenceTarget, planningLoopInstalledFile(t, root, cliReferenceTarget)},
	} {
		end := strings.Index(ref.text, "## Global flags")
		if end < 0 {
			t.Fatalf("the %s has no Global flags section after the loop table", ref.name)
		}
		row := phaseRow(t, ref.text[:end], "| Epic plan, review and approval |")
		rows = append(rows, planningLoopText{"Epic plan row of the " + ref.name, g1Folded(row)})
	}
	return rows
}

func planningLoopKitTexts(t *testing.T, root string, assetPaths []string, installed ...string) []planningLoopText {
	t.Helper()
	var texts []planningLoopText
	for _, asset := range assetPaths {
		body, err := fs.ReadFile(kit.Assets(), asset)
		if err != nil {
			t.Fatal(err)
		}
		texts = append(texts, planningLoopText{asset, g1Folded(string(body))})
	}
	for _, path := range installed {
		texts = append(texts, planningLoopText{"installed " + path, g1Folded(planningLoopInstalledFile(t, root, path))})
	}
	return texts
}

func requirePlanningLoopWording(t *testing.T, texts []planningLoopText, says, gone []string) {
	t.Helper()
	for _, text := range texts {
		for _, phrase := range says {
			if !strings.Contains(text.text, phrase) {
				t.Errorf("the %s does not say %q", text.name, phrase)
			}
		}
		for _, phrase := range gone {
			if strings.Contains(text.text, phrase) {
				t.Errorf("the %s still says %q", text.name, phrase)
			}
		}
	}
}

// TestCase 0374c364-2172-4f23-9c32-ef1518031e8f
func TestLoopTableProcessAndReviewerNameTheFullReviewBeforeApprovalAsTheOneException(t *testing.T) {
	root := planningLoopInstalledRoot(t)
	requirePlanningLoopWording(t, planningLoopColdReviewRows(t, root),
		[]string{"except the full review before approval when due"},
		[]string{"one new review and another human decision"})
	requirePlanningLoopWording(t,
		planningLoopKitTexts(t, root, []string{"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md"},
			".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md"),
		[]string{
			"obtain the full review before approval without pausing for a human decision between the two reviews, and present both reviews together",
		},
		[]string{
			"ONE INDEPENDENT PLAN REVIEW",
			"One review recorded; exact plan",
		})
	requirePlanningLoopWording(t,
		planningLoopKitTexts(t, root,
			[]string{"assets/rdd/skills/rdd-epic-plan/SKILL.md"},
			".modernpath/rdd/skills/rdd-epic-plan/SKILL.md", ".claude/skills/rdd-epic-plan/SKILL.md"),
		[]string{"the full review before approval is not a review to obtain PASS"},
		nil)
}

// TestCase 0374c364-2172-4f23-9c32-ef1518031e8f
func TestLoopTableAllowsTheFullReviewBeforeApprovalBeforeTheHumanDecision(t *testing.T) {
	root := planningLoopInstalledRoot(t)
	requirePlanningLoopWording(t, planningLoopColdReviewRows(t, root),
		[]string{"do not revise or repeat review before the human decides, except the full review before approval when due"},
		nil)
}

// TestCase ae90bc7e-1a86-4e6b-87a4-578ea16c00e0
func TestColdReviewFetchesThePlanReviewBundleWithThePlanReadyPhase(t *testing.T) {
	root := planningLoopInstalledRoot(t)
	requirePlanningLoopWording(t, planningLoopColdReviewRows(t, root),
		[]string{"`epics gates review-bundle <id> --phase plan-ready --json`"},
		[]string{"`epics gates review-bundle <id> --json`"})
	requirePlanningLoopWording(t,
		planningLoopKitTexts(t, root, []string{"assets/rdd/skills/rdd-epic-plan/SKILL.md"},
			".modernpath/rdd/skills/rdd-epic-plan/SKILL.md", ".claude/skills/rdd-epic-plan/SKILL.md"),
		[]string{"Fetch the review bundle with `--phase plan-ready`"},
		nil)
}

// Epic 554 (SR-5141 criterion eb600a06): the Epic plan row and the rdd-epic-plan skill,
// rendered or packaged and installed, record the constraint review and ask for
// the link-state approval before the independent review.
// TestCase d1deda34-3e7c-4c1d-9608-caba170b00bb
func TestPlanRowAndSkillRecordTheConstraintReviewBeforeTheIndependentReview(t *testing.T) {
	root := planningLoopInstalledRoot(t)
	var rows []planningLoopText
	for _, ref := range []planningLoopText{
		{"rendered CLI reference", renderCLIReference(rootCmd)},
		{"installed " + cliReferenceTarget, planningLoopInstalledFile(t, root, cliReferenceTarget)},
	} {
		loop := ref.text[:strings.Index(ref.text, "## Global flags")]
		rows = append(rows, planningLoopText{"Plan row of the " + ref.name, g1Folded(phaseRow(t, loop, "| Epic plan, review and approval |"))})
	}
	requirePlanningLoopWording(t, rows,
		[]string{"`constraints review record <id> --file run.json`", "`constraints link approve <id> --file approve.json --reason \"USER:<date>: ...\"`", "before the independent review"},
		nil)
	requirePlanningLoopWording(t,
		planningLoopKitTexts(t, root, []string{"assets/rdd/skills/rdd-epic-plan/SKILL.md"},
			".modernpath/rdd/skills/rdd-epic-plan/SKILL.md", ".claude/skills/rdd-epic-plan/SKILL.md"),
		[]string{"`constraints review record <id> --file run.json`", "before requesting independent cold review"},
		nil)
}
