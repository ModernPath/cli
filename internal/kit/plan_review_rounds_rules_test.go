package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// Epic 457: at most three plan reviews in a planning cycle. The planner reads
// named reconnaissance areas before the first draft, the agent checks the
// review bundle before a review, and the reviewer marks details that the build
// settles as notes. Each test reads the packaged asset and the copies installed
// to a temporary directory, with whitespace folded.

// TestCase a72be8b7-22b1-4f6b-bbdb-cd65948b2067
func TestProcessNamesTheReconnaissanceAreas(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Read the code, schemas, config, tests, and stored Traces (`traces list` and the review bundle) for each area the change touches",
		"**Interfaces & contracts:**",
		"**Data, concurrency & jobs:**",
		"**Shared mechanisms, config & dependencies:**",
		"**Existing behavior & tests:**",
		"database upgrade paths, locks, transactions, scheduled jobs, cron, or background workers",
		"stored requirements, existing test suites, repository checks",
	}, nil)
}

// TestCase 7e0273ee-05fe-4431-9b95-e83c4da8585a
func TestProcessSaysTheProjectNamesFilesAndThePlanHasAReconnaissanceSection(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"(starting from `.modernpath/<system-slug>/` and project root `AGENTS.md`)",
		"Write a `Reconnaissance` section naming the commit read once, the Knowledge Core or project docs used (`DOC:`), existing patterns/components/requirements reused, and each verified code entry by file and function or module",
	}, nil)
}

// TestCase db902d06-1a04-4585-9de7-8df34b745b71
func TestPlanSkillReadsTheReconnaissanceAreas(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"for each area the change touches (starting from `.modernpath/<system-slug>/` and project root `AGENTS.md`)",
		"Write a `Reconnaissance` section",
	}, nil)
}

// TestCase e092e242-00b6-4de8-afd6-bc11b94c1c01
func TestColdReviewSkillChecksTheBundleForTitlesAndPlanningContexts(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Confirm it carries every linked TestCase title and Release/Initiative planning contexts; supply any missing piece via `test-cases get` or `epics get --fields planning_contexts`, record its source in the review inputs, and report missing pieces as a tooling gap.",
	}, nil)
}

// TestCase 157c914b-695f-4583-ad09-dca847698c28
func TestColdReviewerSamplesTheReconnaissanceLines(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Sample `Reconnaissance` entries against code (a missing entry for a touched area is a note).",
	}, nil)
}

// TestCase 618f0d1e-42b4-427f-8edb-952c5704c9ba
func TestColdReviewerNamesAnOmittedBundlePartOnce(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Name any part the server omitted from the bundle (such as TestCase titles or planning contexts) once under limitations without raising a finding for its absence.",
	}, nil)
}

// TestCase c7c8e23b-e061-4d01-b767-baae3309f848
func TestColdReviewerListsTheDetailsThatAreNotes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Anything else is a note or closing observation—including test wiring/grouping details settled by build/tests, unless no planned test or check would catch a wrong implementation (`build` note naming the weak test; an expected RED that won't fail is material).",
	}, nil)
}

// TestCase 4df4815e-3c67-4110-885b-c67ee3f51de9
func TestProcessCapsAPlanningCycleAtThreePlanReviews(t *testing.T) {
	root := planningLoopInstall(t)
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{
		"**Cycle cap (three reviews):** The full review before approval is one of the three",
		"Once a cycle has three or more plan reviews (in a round, counted for each Epic on its own), the full review before approval is not due: present the plan, reviews, and open findings, note when the full review was skipped due to the cap, and let the human choose: approve as-is (recording human resolutions for open material findings), request one more revision with review, split the Epic, or reject. If the latest review is out of date, state that approval requires a renewed review.",
	}, nil)
}

// The cap sentence of the process keeps approval as reviewed open for a
// current review, as review-of-the-change.md does.
func TestProcessCapSentenceKeepsApprovalOfACurrentReview(t *testing.T) {
	root := planningLoopInstall(t)
	process := planningLoopFiles(t, root, "assets/rdd/AGENTS.md", ".modernpath/rdd/AGENTS.md")
	requirePlanningLoopText(t, process, []string{
		"leaves the Epic unapproved while its last plan review failed or is no longer current; a current review that passed, or whose material findings the person resolved, can still be approved as reviewed.",
	}, []string{"say that keeping the cap without another review leaves the Epic unapproved."})
}

// TestCase 5798d95b-ef03-40ae-b0b4-592c4972fc3a
func TestColdReviewSkillCountsThePlanReviews(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Count plan reviews in this planning cycle (`reviews` with `phase == \"plan\"`). A cycle has a cap of three plan reviews",
		"Only the human's choice for this plan, made at this time, starts a revision after a failed review or a plan review beyond the cap",
	}, nil)
}

// TestCase 0a5bdbd0-e78d-4617-b6d9-6db8cbaeae51
func TestEntryReviewSkillPresentsTheChoicesOfTheCap(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"If the 3-review cap is reached, do not offer or request a further review on your own; present the cap choices of [review of the change](references/review-of-the-change.md): approve as-is (recording human resolutions for open material findings), request one more revision with review, split the Epic, or reject. The cap stops the agent, not the person: a revision or review beyond the cap starts only on the person's word for this plan, recorded with its `USER:` source.",
	}, nil)
}

// SR-5513 (criterion 4e69a5c7-9c1d-4d62-9f4b-8a6b0d2c7e31)
// TestCase fda48101-1b3e-4233-9e23-93da6dde88ce
func TestHumanRequestedPlanRevisionImpliesFollowUpReview(t *testing.T) {
	root := planningLoopInstall(t)

	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"When the human instructs you to update or revise this plan, that choice includes running and recording the resulting independent plan review (including beyond the cap); do not pause after saving to ask permission to review again.",
		"Run the post-revision review without asking again: a human instruction to update or revise the plan implies running and recording its independent plan review (following [review of the change](references/review-of-the-change.md), including the automatic full review before approval when due), even when that review crosses the three-review cap. Do not pause after saving a requested revision to ask whether to review it again.",
		"otherwise never revise or request another review before the human decides.",
	}, nil)

	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".claude/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{
		"A human instruction to update or revise this plan includes running and recording the resulting plan review (including beyond the cap) without pausing after saving to ask whether to review again.",
	}, nil)

	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-start"), []string{
		"When the human has asked to update or revise the plan, apply the revision and run its independent plan review without pausing after saving to ask whether to review again.",
	}, nil)

	loopBody, err := os.ReadFile(filepath.Join("..", "..", "cmd", "reference-loop.md"))
	if err != nil {
		t.Fatalf("read cmd/reference-loop.md: %v", err)
	}
	requirePlanningLoopText(t, []planningLoopCopy{
		{name: "cmd/reference-loop.md", text: kitWhitespaceNormalised(loopBody)},
	}, []string{
		"when the human asks to update or revise the plan, run and record the resulting plan review without pausing after saving to ask whether to review again",
	}, nil)
}

// TestCase 19301ca9-fb67-4ff5-9160-276020a208fa (Epic 652, SR-5525, criterion K1 e1ff726d)
func TestEpic652K1PlanningReferencesStateTheRoundFreshnessRuleAndTheCapPerEpic(t *testing.T) {
	root := planningLoopInstall(t)
	rounds := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/initiative-rounds.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/initiative-rounds.md")
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md")
	gone := []string{
		"the three-review cap is reached when any Epic in the round has three or more plan reviews",
		"any Epic in a round reaching three",
	}
	requirePlanningLoopText(t, rounds, []string{
		"the three-review cap is reached for an Epic when that Epic has three or more plan reviews of its own",
		"name in its `epic_ids` the Epics the reviewer reviewed: at least every Epic with `review_needed` true in the round review bundle and every Epic whose full review before approval is due",
		"The write records a review for exactly those Epics and keeps the other Epics' latest reviews; it refuses a finding on an Epic it does not name (`round_review_findings_not_recorded`)",
		"Round approval accepts each Epic's current passed round review of the same Initiative",
		"a refusal of the whole file, such as `round_review_invalid_selection`, names no Epic. A plan review whose file names `epic_ids` records reviews only for those Epics",
	}, append(gone, "and any refusal identifies the blocking Epic"))
	requirePlanningLoopText(t, reviewRef, []string{
		"`other_epic_build` leaves out a partner of the same round review (an Epic its round names whose plan is unchanged since the review) and counts only files whose trace the build wrote, or every listed file for a build recorded before builds named the files they wrote.",
		"A partner's build or completion makes a review out of date only through a requirement both plans change, or through a trace that an older build, restoration or completion wrote",
	}, gone)
}
