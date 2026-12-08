package kit

import "testing"

// Epic 467: what the reviewer reads for the cause other_epic_build. The test
// asserts the new sentence together with the sentence it follows, in the
// packaged review-of-the-change reference and the copy installed to a temporary directory.

// TestCase 4846b91e-755a-443c-82ae-89ec67ddf762
func TestProcessSaysWhatTheReviewerReadsForOtherEpicBuild(t *testing.T) {
	root := planningLoopInstall(t)
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".claude/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{
		"When no plan save explains a cause, read in full the part of the plan the cause names. For `other_epic_build` it reads the supplied changes that reached the branch in the files the plan's traces and its `Reconnaissance` section name; when none were supplied, it says so under limitations and names the Epics of `epic_ids`.",
	}, nil)
}
