package kit

import (
	"path/filepath"
	"strings"
	"testing"
)

// Epic 432: the planning loop in the kit. A later plan review reads the
// change, one more full review comes before approval after a change of plan
// content, the entry review checks a note before leaving it to the build and
// lists the changes made after the review, and the planner keeps the plan
// small and sourced. Each test reads the packaged asset and the copies
// installed to a temporary directory, with whitespace folded.

type planningLoopCopy struct{ name, text string }

func planningLoopInstall(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func planningLoopCopies(t *testing.T, root string, assetPaths []string, installed ...string) []planningLoopCopy {
	t.Helper()
	var copies []planningLoopCopy
	for _, asset := range assetPaths {
		copies = append(copies, planningLoopCopy{asset, speedRuleText(t, asset)})
	}
	for _, path := range installed {
		body := installedKitFile(t, root, filepath.FromSlash(path))
		copies = append(copies, planningLoopCopy{"installed " + path, kitWhitespaceNormalised(body)})
	}
	return copies
}

func planningLoopFiles(t *testing.T, root, asset string, installed ...string) []planningLoopCopy {
	t.Helper()
	return planningLoopCopies(t, root, []string{asset}, installed...)
}

func planningLoopSkill(t *testing.T, root, skill string) []planningLoopCopy {
	t.Helper()
	return planningLoopCopies(t, root,
		[]string{"assets/rdd/skills/" + skill + "/SKILL.md"},
		".modernpath/rdd/skills/"+skill+"/SKILL.md",
		".claude/skills/"+skill+"/SKILL.md")
}

// The plan review checklist lives in rdd-epic-plan/SKILL.md.
func planningLoopReviewer(t *testing.T, root string) []planningLoopCopy {
	t.Helper()
	return planningLoopSkill(t, root, "rdd-epic-plan")
}

func requirePlanningLoopText(t *testing.T, copies []planningLoopCopy, says, gone []string) {
	t.Helper()
	for _, c := range copies {
		for _, phrase := range says {
			if !strings.Contains(c.text, phrase) {
				t.Errorf("%s does not say %q", c.name, phrase)
			}
		}
		for _, phrase := range gone {
			if strings.Contains(c.text, phrase) {
				t.Errorf("%s still says %q", c.name, phrase)
			}
		}
	}
}

// TestCase a7e29240-bbc1-4bbf-8458-9e810fd157a6
func TestKitSaysWhatAFullReviewAndAReviewOfTheChangeRead(t *testing.T) {
	root := planningLoopInstall(t)
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".claude/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{
		"The first plan review of a planning cycle is a **full review** (reading the entire plan). A later review in the same cycle is a **review of the change**, unless it is the full review before approval, the gate names no cause, or (in an Initiative round) it is the first plan review of any Epic in the round.",
		"`plan_content`, `verification`, `decision`, `trace_removal` (and any lane-specific trace cause)",
		"`requirement_edit`:** Read every requirement field and criterion of the plan against `review.baseline`",
		"`stored_trace`:** Look up each ID in `trace_ids` in `review.baseline` traces",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-modernize"), []string{
		"`modernizes_trace`",
	}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"For a review of the change, read what [review of the change](references/review-of-the-change.md) lists for each cause and apply this method to that text.",
	}, nil)
}

// TestCase 37fc9878-7b0f-43fc-99d4-754e7e5da496
func TestKitSaysWhenTheFullReviewBeforeApprovalIsDue(t *testing.T) {
	root := planningLoopInstall(t)
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{
		"A review passes when it has zero material findings. A review is a **full review** unless its reason starts with `Review of the change.`",
		"**Full review before approval** is due when all four hold:",
		"no `plan_review_required` blocker",
		"names `plan_content` or `requirement_edit`",
		"obtain the full review before approval without pausing for a human decision between the two reviews, and present both reviews together",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"If a review of the change passed and made the full review before approval due",
		"obtain and record it before presenting to the human; otherwise never revise or request another review before the human decides.",
	}, nil)
}

// TestCase 8a7ad61d-20d1-4891-97eb-4400d6118233
func TestSkillsNameTheFullReviewBeforeApprovalAsTheExceptionToOneReview(t *testing.T) {
	root := planningLoopInstall(t)
	gone := []string{
		"Obtain one independent plan review",
		"Hand off for one independent review",
		"Review a saved Epic plan once",
		"starts another pass, which returns to the human. Do not implement",
		"another plan review or revision. Follow",
		"A requested revision gets one new review, then returns to",
		"request another review before the human decides. Keep",
		"one new independent review and another human decision",
		"its single independent review",
		"the decision point after one independent review",
		"one new review before presenting it again",
	}
	for _, c := range []struct {
		skill string
		says  []string
	}{
		{"rdd-start", []string{
			"except the automatic full review before approval when due",
		}},
		{"rdd-epic-plan", []string{
			"including the automatic full review before approval when due",
			"obtain and record it before presenting to the human; otherwise never revise or request another review before the human decides.",
		}},
	} {
		requirePlanningLoopText(t, planningLoopSkill(t, root, c.skill), c.says, gone)
	}
}

// TestCase 652fe2cd-720a-4349-8a43-b0061f040d51
func TestKitSaysHowAReviewOfTheChangeFindsTheChange(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"saving with a clear `--reason` naming the human's request, resolved findings/decisions, and changed sections.",
	}, nil)
	reviewRef := planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md")
	requirePlanningLoopText(t, reviewRef, []string{
		"`modernpath epics plan history <epic-id> --limit 50 --json` fetched after the last change (paging `--offset` while `has_more` is true; for a round, every Epic's history).",
		"When `causes` names `stored_trace`: `modernpath traces list --entity-type <kind> --entity-id <id> --status all --limit 200 --json`",
	}, nil)
}

// TestCase f52ed879-eb27-4329-b12e-112a81d6dc2a
func TestKitMarksAReviewOfTheChangeInItsReason(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"In a review of the change, still list every criterion and obligation, because the server refuses a review that leaves one out. Start `reason` with `Review of the change. Causes: ` and the causes read separated by commas and a space and ended with a full stop, then `PASS.` or `FAIL.` (as in `Review of the change. Causes: decision, plan_content. PASS.`), followed by `Criteria not read again: ` and their ids or `none.` Start a full review's `reason` with `PASS.` or `FAIL.`",
	}, []string{
		"separated by commas. Then name in the reason the criteria you did not read again.",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Record the returned verdict, coverage, findings, and reason (keeping its opening words verbatim, without uploading a presentation)",
	}, nil)
}

// TestCase f52ed879-eb27-4329-b12e-112a81d6dc2a
func TestReviewerKeepsTheMarkerForAReviewOfTheChangeAndNamesUnreadTraceIds(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"plus any trace id that could not be read",
	}, []string{
		"Start the reason of a full review or of an implementation review in any other way.",
	})
}

// TestCase 66ece9ae-38ee-4143-b0f9-e5620edf06fe
func TestKitDoesNotOfferForTheBuildANoteThatWouldChangeBehavior(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"do not offer to leave to the build a note that would change behavior, requirement content the plan would publish, or a file that other work reads or generates",
	}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"false published content, changed promised behavior, or shared/generated files; put to the human",
	}, nil)
}

// TestCase 2a9ee09e-2874-488a-b9f2-77e249d4f7e5
func TestEntryReviewGivesCheckedWordingForNotesAndNoRuleThatNeedsAReviewWithNoNotes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Group notes into `requirement text` (with code-checked proposed wording",
		"Do not propose an approval rule requiring zero notes.",
	}, nil)
}

// TestCase 842d4e68-82bb-4484-8bc3-698d5d6e7078
func TestEntryReviewListsTheChangesRecordedAfterTheCurrentPlanReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before asking for approval, read `epics plan history <epic-id> --limit 50 --json` (paging `--offset` while `has_more`) and list every change recorded after the current plan review (`changed` parts and `comment`, or edited Epic `fields`)",
	}, nil)
}

// TestCase 905545c8-c30c-4507-99de-3473909a4774
func TestPlanSkillAsksForASplitDecisionWhenThePlanIsLong(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"above ~25,000 (or >15 criteria as a split signal), tell the human its size in the presentation (not in the plan body) and ask whether to split or keep whole as a declared decision.",
	}, []string{
		"If the plan grows beyond about 15 criteria, offer the human a split.",
	})
}

// TestCase fb3b2f70-a2a7-4928-b21e-b034df24cb9d
func TestPlanSkillKeepsReviewMarkersOutOfRequirementFieldsAndCriteria(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Write fixes cleanly into the corrected text (keeping review markers and finding IDs out of plan body and criteria)",
	}, nil)
}

// TestCase 99d44d98-06ab-4b5a-b24d-562ebd7fcd97
func TestPlanSkillQuotesEachHumanDecisionInTheHumansOwnWords(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Refer to it in the plan body by title without quoting answers.",
	}, []string{
		"Write each human decision into the plan in the human's own words, in quotation marks.",
	})
}

// TestCase 0659ba2d-dee4-4cbc-bb23-d8df29ca44d8
func TestPlanSkillAsksThreeMoreQuestionsAndDefinesEachTermOnce(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"failure/edge cases",
		"compatibility",
		"with canonical acceptance rules held in the criteria",
	}, nil)
}

// TestCase bb59068c-8676-4398-9772-7f433430d32f
func TestPlanSkillLooksForAnAnswerInASourceBeforeAskingTheHuman(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before asking the human a product question, check recorded human decisions (including Release or Initiative planning-context decisions — ask only if they disagree), published requirements, existing system docs, and any legacy system. Name settled sources in the plan rather than re-asking; ask remaining open questions",
	}, nil)
}

// TestCase b2810a14-7c4c-4976-8e8b-be2787e8503f
func TestPlanSkillRepeatsReconnaissanceWhenAnAnswerAddsAMechanism(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"If a human answer adds a new mechanism, repeat reconnaissance for it before writing it in.",
	}, nil)
}

// TestCase 6de551df-7be1-44d0-8232-0b51d8086d9a
func TestPlanSkillSaysTheReadOnlyCheckReadsTheTextToBeSaved(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Verify each fix in the exact saved text against code from a read-only context independent of the author (not a recorded review, max two checks per revision before escalating remaining issues to the human).",
	}, nil)
}
