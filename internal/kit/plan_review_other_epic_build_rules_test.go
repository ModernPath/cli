package kit

import "testing"

// Epic 467: what the reviewer reads for the cause other_epic_build. The test
// asserts the new sentence together with the sentence it follows, in the
// packaged PROCESS.md and the copy installed to a temporary directory.

// TestCase 4846b91e-755a-443c-82ae-89ec67ddf762
func TestProcessSaysWhatTheReviewerReadsForOtherEpicBuild(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"When no plan save explains a cause, read in full the part of the plan the cause names. For `other_epic_build` it reads the supplied changes that reached the branch in the files the plan's traces and its `Reconnaissance` section name; when none were supplied, it says so under limitations and names the Epics of `epic_ids`.",
	}, nil)
}
