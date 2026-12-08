package kit

import "testing"

// Epic 466: the narrow severity rule for plan reviews. A weakness of a planned
// test is material only when no other test catches the wrong implementation,
// and each material plan finding states its wrong outcome. Each test asserts
// the new text together with the end of the text it follows, in both packaged
// reviewer files and both copies installed to a temporary directory.

// TestCase 7e2448e3-fb83-4295-922f-ab01566e1351
func TestColdReviewerMarksATestWeaknessMaterialOnlyWhenNoOtherTestCatchesIt(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"test wiring/grouping details settled by build/tests, unless no planned test or check would catch a wrong implementation (`build` note naming the weak test; an expected RED that won't fail is material).",
	}, nil)
}

// TestCase f8ff9096-8637-4eb3-b2ca-bf4ce85cea59
func TestColdReviewerStatesTheWrongOutcomeOfEachMaterialPlanFinding(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"state the wrong outcome in each material finding (otherwise record it as a note).",
	}, nil)
}
