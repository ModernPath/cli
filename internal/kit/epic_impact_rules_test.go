package kit

import "testing"

// Epic 527 (SR-5072 criterion 6fb953ab): the process text asks the planner
// for the Epic's impact assessment and tells the reviewer to read it. Each
// test reads the packaged asset and the copies installed to a temporary
// directory, with whitespace folded.

const epicImpactReviewerSentence = "Read the `impact_assessment` of the review bundle: a finding of the assessment that the plan contradicts, and a published requirement, test case or file the plan changes that no finding of the assessment names, is a note."

// TestCase ef41f130-a62f-4c51-a75f-64f8ba5a2908
func TestProcessAsksThePlannerForTheImpactAssessment(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Record the Epic's impact assessment while the Epic is PROPOSED: one finding for each published requirement, test case or code file that the change alters, replaces or removes, with what the plan proposes to do with it (`modernpath epics impact add <id> --file`). The Epic briefing and the review bundle show the assessment as stored. A missing impact assessment blocks nothing.",
	}, nil)
}

// TestCase ef41f130-a62f-4c51-a75f-64f8ba5a2908
func TestPlanSkillSaysToRecordTheImpactAssessmentBeforeThePlanSave(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Record the impact assessment before the plan save (`modernpath epics impact add`); `PROCESS.md` §Planning and readiness says what a finding is.",
	}, nil)
}

// TestCase ef41f130-a62f-4c51-a75f-64f8ba5a2908
func TestColdReviewSkillAndReviewerReadTheImpactAssessmentOfTheBundle(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{epicImpactReviewerSentence}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{epicImpactReviewerSentence}, nil)
}
