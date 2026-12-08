package kit

import "testing"

// Epic 465: four rules from delivery feedback. A review of the change reads
// the changes that reached the branch, the build breaks the finished code to
// see each changed criterion's test fail, an empty delegated result is a
// failed run, and a decision of the planning context is applied. Each test
// asserts the new text together with the end of the text it follows, in the
// packaged asset and the copies installed to a temporary directory.

// TestCase eb40844a-5ed3-4a86-b93d-e4e5680442f1
func TestProcessSaysAReviewOfTheChangeReadsWhatReachedTheBranch(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopFiles(t, root, "assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md", ".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md"), []string{
		"Changes (with content) that reached the checkout's branch after the previous review was recorded in files named by the plan's traces or `Reconnaissance` (commits authored earlier that reached the branch later count; say when nothing landed).",
	}, nil)
}

// TestCase 453a03bd-8a02-45a8-a2e6-fa4d383c2ca7
func TestColdReviewSkillSuppliesTheChangesThatReachedTheBranch(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopFiles(t, root, "assets/rdd/skills/rdd-epic-plan/references/initiative-rounds.md", ".modernpath/rdd/skills/rdd-epic-plan/references/initiative-rounds.md"), []string{
		"supply the plan history and post-review branch changes of every Epic in the round for a review of the change",
	}, nil)
}

// TestCase f47338de-9cc4-4d2a-a03f-d0714d6b5344
func TestEntryReviewSkillListsTheChangesThatReachedTheBranch(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"plus any commits that reached the checkout's branch after the review in files named by the plan's traces or `Reconnaissance` (say when none).",
	}, nil)
}

// TestCase 8370e356-a2b8-483d-9639-31734c3d7dd3
func TestBuildSkillBreaksTheFinishedCodeForEachChangedCriterion(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"**Test strength:**",
		"verify strength by making a brief hand-made behavioral break to implemented code, confirming the test fails, removing the break before committing, and rerunning without recording the broken run.",
		"Ensure every changed criterion clause, edge case, state transition, recorded planning assumption, and changed product function is exercised by assertions before wrapping up the build",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"assumed default, and changed product function",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-small-change"), []string{
		"make a brief hand-made behavioral break to implemented code, confirm the test fails, remove the break before committing, and rerun the test without recording the broken run",
	}, nil)
}

// TestCase 1efe9267-05c2-4c6d-8486-c902fd7cbb22
func TestVerifySkillReadsEachChangedCriterionAgainstItsTests(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"Clean up and inspect every changed criterion's statement against its assertions before review; close any coverage gap under the plan's `TestCase`s or raise it with the approver.",
	}, nil)
}

// TestCase 820e79de-bf08-4059-b656-9591f0fc9091: AGENTS.md drops delegated
// hand-backs while keeping the refusal stop rule.
func TestProcessOmitsDelegatedResultAndKeepsRefusalRule(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopFiles(t, root, "assets/rdd/AGENTS.md", ".modernpath/rdd/AGENTS.md"), []string{
		"On any permission, authentication, or process-tool refusal, stop and report it verbatim; never reformulate, split, or retry it.",
	}, []string{
		"delegated result",
		"delegated passes",
	})
}

// TestCase aeb09b29-b1f3-4487-a826-47a7b0a2d00a
func TestPlanSkillAppliesADecisionOfThePlanningContext(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before asking the human a product question, check recorded human decisions (including Release or Initiative planning-context decisions — ask only if they disagree)",
	}, nil)
}

// TestCase af7395f0-5778-4346-890e-79530cf6402f
func TestEntryReviewSkillCountsADecisionOfThePlanningContext(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Name settled sources in the plan rather than re-asking",
		"ask remaining open questions",
	}, nil)
}
