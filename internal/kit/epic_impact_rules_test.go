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
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Record the Epic's impact assessment while the Epic is Draft, Proposed or In planning, before the plan save: one finding for each published requirement, test case or code file that the change alters, replaces or removes, with what the plan proposes to do with it (`modernpath epics impact add <id> --file`). The Epic briefing and the review bundle show the assessment as stored. A missing impact assessment blocks nothing.",
	}, nil)
}

// TestCase ef41f130-a62f-4c51-a75f-64f8ba5a2908
func TestPlanSkillSaysToRecordTheImpactAssessmentBeforeThePlanSave(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Record the Epic's impact assessment while the Epic is Draft, Proposed or In planning, before the plan save:",
		"`modernpath epics impact add <id> --file`",
	}, nil)
}

// TestCase ef41f130-a62f-4c51-a75f-64f8ba5a2908
func TestColdReviewSkillAndReviewerReadTheImpactAssessmentOfTheBundle(t *testing.T) {
	root := planningLoopInstall(t)
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".claude/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{epicImpactReviewerSentence}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Read the bundle's `impact_assessment`: a finding it contradicts, or a published requirement, test case, or file the plan changes without an impact entry, is a note.",
	}, nil)
}
