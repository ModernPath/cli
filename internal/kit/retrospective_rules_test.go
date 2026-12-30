package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rules from #1348 for the plan review loop, the work before the first review,
// the plan body, the reviewer, asking a person, and build and proof, carried
// into the lane-based kit. Each test reads the packaged asset and the copies
// installed to a temporary directory, with whitespace folded, and asserts a
// short distinctive phrase of the rule in the lane file that owns it.

func planningLoopAgents(t *testing.T, root string) []planningLoopCopy {
	t.Helper()
	return planningLoopFiles(t, root, "assets/rdd/AGENTS.md", ".modernpath/rdd/AGENTS.md")
}

func planningLoopReviewRef(t *testing.T, root string) []planningLoopCopy {
	t.Helper()
	return planningLoopFiles(t, root,
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".modernpath/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		".claude/skills/rdd-epic-plan/references/review-of-the-change.md")
}

func TestReviewCapHoldsWhateverAGrantOrAnEarlierAnswerSays(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Only the human's choice for this plan, made at this time, starts a revision after a failed review or a plan review beyond the cap",
		"are not that choice).",
	}, nil)
	requirePlanningLoopText(t, planningLoopReviewRef(t, root), []string{
		"Only the human's choice for this plan, made at this time, starts a revision after a failed review or a plan review beyond the cap",
		"are not that choice.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"The grant changes neither the cap on plan reviews",
	}, nil)
}

func TestRevisionChangesOnlyWhatTheFindingsAndTheRequestNeed(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Change only what material findings and the human's request require",
		"Record each build note as left to the build unless the human chose to fix it",
	}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"a change answering only an unrequested note is a note (or material if the change itself is).",
	}, nil)
}

func TestRecommendedOptionKeepsALimitTheProcessSets(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"the option you recommend keeps the limit and says what keeping it costs",
	}, nil)
}

func TestPlanAsksItsQuestionsWithATableOfStatesBeforeDrafting(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"ask remaining open questions (conflicts, scope boundaries, new user-visible labels/terms, failure/edge cases, compatibility) together before drafting",
	}, nil)
}

func TestReconnaissanceNamesEveryWriterReaderCallerAndPlaceShown(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"mp-knowledge-search",
		"**Interfaces & contracts:**",
		"**Data, concurrency & jobs:**",
		"**Shared mechanisms, config & dependencies:**",
		"**Existing behavior & tests:**",
		"runtime limits",
	}, nil)
}

func TestPlanChecksACriterionWithStatesAgainstATableOfItsCases(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"verify every criterion covers its normal, boundary, empty, and failure cases deterministically (keeping any case/state tables in working notes, not the plan body), with canonical acceptance rules held in the criteria;",
	}, []string{
		"two reads agree only where one function computes both",
	})
}

func TestPlanStatesEachBehaviorOnceBeforeEverySave(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before first review and before saving revisions:",
		"canonical acceptance rules held in the criteria",
	}, []string{
		"hold no condition of their own",
	})
}

func TestPlanSearchCoversCompletedEpicsAndOtherEpicsTests(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"`requirements search` / `epics search` to locate affected subsystems, patterns, schemas, and reusable requirements",
		"stored requirements, existing test suites, repository checks, and other Epics' tests or whole-body comparisons affected by changed behavior or shared interfaces.",
		"each external document/requirement made untrue or other-Epic test changed is named with what updates it;",
	}, nil)
}

func TestRevisionCarriesOnlyTheWordsOfAnAnswer(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Store each human answer the plan depends on as a declared decision",
		"Record planning interpretations as assumptions in `shared_context` (`epics update` — `shared_context` does not lock and is omitted from the review bundle).",
	}, nil)
}

func TestPlanBodyStatesWhatIsTrueOfThePlanNow(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"State what is true of the plan now (no revision history, change marks, size history, delivered backlog IDs, or quoted answers)",
		"Store each human answer the plan depends on as a declared decision",
		"Refer to it in the plan body by title without quoting answers.",
	}, nil)
}

func TestPlanBodyDoesNotListTheRecordsThePlanDelivers(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"the backlog/gap/tooling records routed to the Epic (read from the server)",
		"never list delivered records in the plan body",
	}, []string{
		"List those records in the plan body.",
	})
}

func TestPlanSizeIsGivenInThePresentationNotInThePlanBody(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"tell the human its size in the presentation (not in the plan body)",
		"the plan's size when above ~25,000",
	}, nil)
}

func TestDesignClaimsCiteTheFunctionOrModuleWithNoLineNumbers(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Write a `Reconnaissance` section naming the commit read once, the Knowledge Core or project docs used (`DOC:`), existing patterns/components/requirements reused, and each verified code entry by file and function or module (no line numbers in the saved plan; line numbers stay allowed in review findings and working notes).",
		"verify every design claim cites code read (`file` + `function/module`)",
	}, []string{
		"what was read, with file and line",
		"every design claim cites a file and line you read",
	})
	requirePlanningLoopText(t, planningLoopReviewer(t, root), nil, []string{
		"file and line claims",
	})
}

func TestReviewerAsksForNoCopyOfRequirementContentInThePlanBody(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"do not ask to copy criterion text into the plan body",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"each user-facing sentence needing human approval (such as UI or documentation wording) from its criterion or requirement field",
	}, nil)
}

func TestReviewerMarksEachCorrectionAsCheckedOrUnchecked(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Verify suggested fixes against code first (`checked` with file and function, or `unchecked`)",
		"for requirement content, state what must hold rather than replacement wording",
	}, []string{
		".claude/agents/rdd-cold-reviewer.md",
	})
}

func TestReviewerKeepsTheSeverityOfAnEarlierFindingOfTheSameKind(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"otherwise unchanged recurring findings keep earlier severity and cite the earlier finding.",
	}, nil)
}

func TestAgentWritesABriefBeforeItAsksAHuman(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"write a brief in the conversation, in plain words: what was built or found, what is being decided, what each option changes and which option you recommend.",
		"The question prompt only collects the answer; its question must make sense without the brief.",
		"Name each record by what it is; an id is at most a trailing reference.",
	}, nil)
	reference := "Before you ask and again before you run the approval, follow `.modernpath/rdd/AGENTS.md` §Human approvals."
	for _, skill := range []string{"rdd-epic-plan", "rdd-epic-complete"} {
		requirePlanningLoopText(t, planningLoopSkill(t, root, skill), []string{reference}, nil)
	}
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"nor how you ask the human (`.modernpath/rdd/AGENTS.md` §Human approvals)",
	}, nil)
}

func TestAgentSaysWhatAPromptWillAskBeforeItRunsTheCommand(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"say in the conversation what the human is about to be asked to allow, for which Epic, named by what it does, on whose word, and what happens if they decline.",
		"Such a command is never your first action after the human's message.",
	}, nil)
}

func TestAutopilotChecksForPromptsBeforeTheHumanLeaves(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"check that each command the grant covers runs without a permission prompt from your tool: read the tool's permission settings, and use a dry run where the command has one. Tell the human which commands will still ask.",
		"Keep one list of what waits for the human and show it first when the human returns.",
	}, nil)
}

func TestBuildKeepsATableOfEachCriterionsClauses(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"Ensure every changed criterion clause, edge case, state transition, recorded planning assumption, and changed product function is exercised by assertions before wrapping up the build",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"assumed default, and changed product function is exercised by assertions",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), []string{
		"note any changed criterion clause without test coverage.",
	}, nil)
}

func TestAssumedDefaultNeverContradictsAnApprovedCriterion(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"An assumed default never contradicts the words of an approved criterion: when the two conflict, stop and ask the approver.",
	}, nil)
}

// SR-5515 (criterion 9b8c7d6e-5f4a-4b3c-8d2e-1f0a9b8c7d6e)
// TestCase 6347c09b-2f27-4180-9340-8dafde0e2497
func TestBuildOmitsOtherEpicsTestBlockingRule(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"Never disable or weaken tests to get past a project check.",
		"Compatibility and user-flow checks",
	}, []string{
		"Do not change a test of another Epic that the plan does not list as changed: stop and raise it with the approver.",
		"Other Epics' tests",
		"Find each stored criterion that test verifies",
		"Record the test as passing again only after the approver's decision is carried out",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), nil, []string{
		"If a lock refuses another Epic's failing test",
		"another Epic's unlisted test",
	})
}

func TestUserFlowTestRunsOnceBeforeTheImplementationReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), []string{
		"Any required end-to-end or user-flow `TestCase` runs at the commit the review reads; report one that has not run as a gap, not as proof",
	}, nil)
}

func TestKitStatesOnceWhichNotesAreNotBuildNotes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"do not offer to leave to the build a note that would change behavior, requirement content the plan would publish, or a file that other work reads or generates — such a note is not a build note, whatever its mark: put it to the human",
	}, nil)
}

func TestReviewerDefinitionHoldsTheRuleOnChangesSinceThePreviousReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"a change answering only an unrequested note is a note (or material if the change itself is).",
	}, []string{
		".claude/agents/rdd-cold-reviewer.md",
	})
}

func TestReviewerCorrectionForRequirementContentSaysWhatMustHold(t *testing.T) {
	root := planningLoopInstall(t)
	phrase := "a concrete fix (for requirement content, state what must hold rather than replacement wording, and do not ask to copy criterion text into the plan body)"
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{phrase}, nil)
}

func TestAutopilotReadsTheToolsPermissionSettings(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"runs without a permission prompt from your tool: read the tool's permission settings, and use a dry run where the command has one.",
	}, []string{
		"by a read or a dry run",
	})
}

func TestImplementationReviewAfterAFixReadsTheFixAndThePreviousReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), []string{
		"An implementation review after a fix reads the previous implementation review, the difference since the commit that review's reason names and each touched criterion, and keeps that review's reading for the rest; it still lists every criterion and obligation.",
		"After a fix, include also the previous implementation review, the difference since the commit its reason names",
		"and the criteria whose recorded evidence changed since that review.",
	}, []string{
		"A review after a fix reads only the fix.",
		"reads the fix and the previous implementation review",
		"the difference since the commit that review read and each criterion the difference touches",
		"the fix's diff",
	})
}

func TestCaseTableOfANewRuleComesFromItsStatesAndStaysInWorkingNotes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"verify every criterion covers its normal, boundary, empty, and failure cases deterministically (keeping any case/state tables in working notes, not the plan body)",
	}, nil)
}

func TestBuildKeepsAClauseTableForCriteriaWithSeveralClauses(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"**Clause and diff coverage:** Ensure every changed criterion clause, edge case, state transition, recorded planning assumption, and changed product function is exercised by assertions before wrapping up the build",
		"confirming the test fails, removing the break before committing, and rerunning without recording the broken run.",
	}, []string{
		"Write the table where you write the assertion and the change.",
	})
}

func TestReconnaissanceNamesTheCommitOnceAndADocumentClaimItsSection(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"naming the commit read once, the Knowledge Core or project docs used (`DOC:`)",
	}, []string{
		"at the commit that was read;",
	})
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"quote or faithfully summarize it with the file and section.",
	}, []string{
		"with the file and location",
	})
}

func TestDecisionIdGoesInPlanVerificationDecisions(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"list its id in `plan.verification.decisions` and record the answer with its `USER:` source",
	}, []string{
		"record the answer there with its source",
	})
}

func TestSentenceForApprovalComesFromItsCriterionOrRequirementField(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"do not ask to copy criterion text into the plan body",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"the assumptions in the Epic's own planning context (`shared_context`), each user-facing sentence needing human approval (such as UI or documentation wording) from its criterion or requirement field",
	}, nil)
}

func TestFirstRoundWordingIsPlain(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"Your tool may ask the human to allow a command before it runs, such as approving a plan or an Epic's completion, returning an Epic to planning, retiring requirements or running `modernpath install`.",
		"The question prompt only collects the answer",
	}, []string{
		"A dialog only collects the answer",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"State what is true of the plan now (no revision history, change marks, size history, delivered backlog IDs, or quoted answers)",
		"explicit per-area summary; note `none` where untouched",
		"Plan body structure (technical specification for implementation):",
	}, []string{
		"with one line for each area",
	})
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"a missing entry for a touched area is a note",
		"otherwise unchanged recurring findings keep earlier severity and cite the earlier finding.",
	}, []string{
		"A missing line for an area",
		"a finding of the same kind as one recorded earlier",
	})
}

func TestPlanBodyListsEachFactOnce(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Outcome, scope & deferrals:",
		"Change surface (explicit per-area summary; note `none` where untouched):",
		"each external document/requirement made untrue or other-Epic test changed is named with what updates it;",
		"note expected RED only where the criterion does not make it plain.",
	}, nil)
}

func TestLaterReviewNamesUnchangedHandledNotesByTheirIds(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Do not restate resolved earlier-cycle notes whose text did not change; end `reason` with `Notes not restated: ` and their ids separated by commas and a space and ended with a full stop (or omit when none), and never copy that line into the plan. Restate a note only when a change makes it material.",
	}, []string{
		"Name such notes in one line by their ids in the review you return",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Keep review results out of the saved plan body — that includes the `Notes not restated:` line that ends the reason of a later review (it is part of the review you record; do not record those notes again as findings).",
	}, nil)
}

func TestPlanAsksQuestionsBeforeDraftingWithNoDelegation(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"ask remaining open questions (conflicts, scope boundaries, new user-visible labels/terms, failure/edge cases, compatibility) together before drafting",
	}, []string{
		"delegated agent",
	})
}

func TestDeferralsHaveAStoredHomeBeforeTheReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before the plan save, give each piece of work the plan leaves for later, not each exclusion, a Backlog record, and name it by what it holds in the deferred-item section of the plan body.",
		"Check on the store that each Backlog record the plan names for work it leaves for later exists before requesting review.",
	}, nil)
}

func TestCapLeavesRoomForOneRevision(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewRef(t, root), []string{
		"The full review before approval is one of the three, so a planning cycle has room for the first review, the review of one revision and the full review before approval.",
		"Do not count on a second revision inside the cap: its review would take the place of the full review before approval. Only the human's choice for this plan, made at this time, starts a revision",
	}, nil)
}

func TestEveryNoteDispositionIsRecordedOnTheStore(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Record the disposition of every note as the resolution of its finding on the store, with the human's words where the human decided it: fixed on the human's choice, left to the build, or kept as it stands on the human's word.",
		"only a build note is left to the build without the human.",
	}, nil)
}

func TestPlanningUnderAGrantAnswersOnlyWhatASourceBacks(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"Look first for a source that backs the default, and choose it when one does (the planning context of the Initiative or the Release, a recorded decision, a published requirement, the knowledge core or the code; a question that a source settles is not open; before recording a default that only the knowledge core backs, check it in the code via `mp-knowledge-search`).",
		"A question no source backs waits for the human; work that does not depend on it goes on, and the plan is not reviewed before the answer.",
	}, nil)
}

func TestPlanningDefaultIsAnAssumptionInTheEpicsPlanningContext(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"Record such a default, with its source, as an assumption in the Epic's planning context (`shared_context`), not as a declared decision, and put it on the list of what waits for the human.",
		"An assumed default chosen during the build is recorded as a backlog record of kind `assumption`",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"Apply `rdd-epic-plan` for Epic discovery and drafting.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"the assumptions in the Epic's own planning context",
	}, nil)
}

func TestPlanSaysHowToFindOtherEpicsTestsTheChangeMakesFalse(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"stored requirements, existing test suites, repository checks, and other Epics' tests or whole-body comparisons affected by changed behavior or shared interfaces.",
		"each external document/requirement made untrue or other-Epic test changed is named with what updates it;",
	}, nil)
}

func TestClauseTableCoversEachStateTheBuildAddsAndEachAssumedDefault(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"edge case, state transition, recorded planning assumption, and changed product function is exercised by assertions",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"edge case, state transition, assumed default, and changed product function is exercised by assertions",
	}, nil)
}

func TestAFixAfterAFailedImplementationReviewIsRecordedAgain(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), []string{
		"The implementation review reads the build as recorded: its review bundle shows each criterion's stored outcomes.",
		"So a fix after a failed implementation review means that the build and its evidence are recorded again at the new head before the next review, and that any required end-to-end or user-flow `TestCase` runs again at that head.",
		"Fetch and retain the authoritative implementation review bundle (`epics gates review-bundle <id> --phase completion-review --json`) after current results are recorded (also after a fix).",
	}, nil)
}

func TestPlanThatChangesAnOwnedRequirementWaitsForItsFirstReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"When the plan changes a requirement that another Epic owns, request its first review only after that Epic's completion, unless the human chooses an earlier review. The implementation gate refuses the plan while the other Epic owns the requirement (`requirement_owned`).",
		"After that completion, read the published requirement again and bring the plan's proposed content up to date before you request the review: this plan's completion publishes the requirement as the plan holds it, so a stale plan would undo the other Epic's changes to its fields and retire the criteria that Epic added.",
	}, nil)
}

func TestReviewWritesANoteOnlyWhenSomeoneMustAct(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Write a note only when the builder or human must act; put no-action observations in one closing paragraph of `reason` before any `Notes not restated:` line.",
		"Anything else is a note or closing observation",
		"Classify every non-blocking note as `requirement text`",
	}, []string{
		"Anything else is a note. When",
	})
}

func TestProcessKeepsSingleSessionStoreAuthorityWithoutDelegatedHandbacks(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"The `modernpath` CLI is the only process-store interface.",
		"Independent read-only reviews",
	}, []string{
		"delegated author or builder",
		"delegated passes",
	})
	for _, skill := range []string{"rdd-epic-plan", "rdd-epic-build"} {
		requirePlanningLoopText(t, planningLoopSkill(t, root, skill), nil, []string{
			"delegated author",
			"delegated builder",
		})
	}
}

func TestEveryStoreWriteIsReadBackAndComparedBeforeTheNextStep(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		// Epic 622 (SR-5400): a write whose answer holds the stored record is its own read-back.
		"A write whose answer holds the stored record counts as its read-back: compare the answer with what was sent before the next step",
		"read the record back and confirm the expected Epic",
	}, nil)
}

func TestALocalFailureOutsideTheChangeIsCheckedBeforeItIsCalledUnrelated(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"When a test that is not a test of the change fails in a local run, run it alone and at the commit the build started from before you call it unrelated; report what those runs established and what they did not, with the same suite's result in the full run beside them.",
	}, nil)
}

func TestBuildCoversUserFlowsAndStateTransitionsWithoutRepoSpecifics(t *testing.T) {
	root := planningLoopInstall(t)
	for _, skill := range []string{"rdd-epic-plan", "rdd-epic-build", "rdd-small-change"} {
		requirePlanningLoopText(t, planningLoopSkill(t, root, skill), []string{
			"existing test infrastructure and conform with existing testing patterns",
		}, nil)
	}
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"If the user flow fails while lower-level or component tests pass, keep the user requirement open, diagnose the failing flow, and record its actual result while retaining applicable lower-level results.",
		"state transition, recorded planning assumption, and changed product function",
	}, []string{
		"if no stack is available",
		"copy of its module alone",
		"older server",
	})
}

func TestAFailureIsComparedWithTheWordsOfAnAcceptanceBeforeItIsCalledAccepted(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"Before you report a failing test or a defect as a case a person already accepted, quote the acceptance from its finding resolution or its Backlog record, and show that the sequence of events that fails is the one the acceptance names.",
		"The same symptom after a different sequence is a new defect: report it as one.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-modernize"), []string{
		"when the acceptance is of a difference (or a different sequence fails), record a new difference instead.",
	}, nil)
}

func TestAFixAfterAPassedImplementationReviewNeedsANewReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), []string{
		"A fix after a passed implementation review is recorded the same way, and it needs a new review: the code changed, and a changed outcome, trace or TestCase recorded after an implementation review puts it out of date (a `governed_by` trace and its link evidence do not).",
		"Gather the fixes before the next review: make every fix the review's material findings need and every fix of a note the human chose, and add every missing assertion the review names.",
		"the retained bundle, current facts, the commit the review reads, source access, Trace audit findings, and the checklist below.",
		"when that difference holds a merge of the release branch, limit it to the files the Epic's build record names",
		"Start the reason with `PASS.` or `FAIL.` and name the commit read.",
		"A criterion is touched when the difference changes its tests or a file of its code (even a file changed for another criterion), when its recorded evidence changed since that review, or when that review did not list it; when unsure, read it again, name the re-read criteria in `reason`, and say that it keeps the previous reading for the rest. When the commit the previous review read is not known, review in full and say so.",
	}, nil)
}

func TestPlanLooksForAStateThatMakesASentenceFalseAndSearchesForEveryMember(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Consult `.modernpath/` Knowledge Core and existing project materials first:",
		"verify every criterion covers its normal, boundary, empty, and failure cases deterministically (keeping any case/state tables in working notes, not the plan body)",
	}, []string{
		"not only for the callers of the helper that usually writes it",
		"phrase tests",
	})
}

func TestRevisionChecksEachSentenceItWritesForAStateThatMakesItFalse(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before first review and before saving revisions:",
		"verify every criterion covers its normal, boundary, empty, and failure cases deterministically",
		"inspect affected fields/requirements together before saving with a clear `--reason`",
	}, nil)
}

func TestPlanFindsTestsThatCompareAWholeRequestAnswerReadOrOutput(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"other Epics' tests or whole-body comparisons affected by changed behavior or shared interfaces.",
	}, nil)
}

func TestRevisionLeavesTheSizeToTheHumanAndASaveCarriesAnswersAndAgreeingRecords(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"tell the human its size in the presentation (not in the plan body) and ask whether to split or keep whole as a declared decision.",
		"do not split a plan without the human's decision",
		"(any standing grant, an answer about other plans or later reviews in general, and a prior direction are not that choice)",
		"Carry into the plan each answer the human gave while the plan was being written",
		"Read each record the plan names as the home of deferred work or of a correction, and make it agree with the plan: it holds that work in words and does not propose what the plan withdrew.",
	}, nil)
}

func TestClauseTableHasARowForEachCaseAndEachChangedFunction(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"changed product function is exercised by assertions before wrapping up the build",
		"making a brief hand-made behavioral break to implemented code, confirming the test fails, removing the break before committing, and rerunning without recording the broken run.",
	}, nil)
}

func TestUserFlowsAndCompatibilityStayGenericWhileRepoRulesLiveInRootAgents(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-build"), []string{
		"Check backward compatibility and migration/rollout ordering when changing external contracts or schemas.",
	}, []string{
		"older server",
		"older client",
		"copy of its module alone",
		"browser test",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"Note any cross-Epic dependencies or rollout ordering constraints in the pull request description when relevant.",
	}, []string{
		"older servers and clients",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), []string{
		"re-run it after fixes touching those flows before requesting renewed review.",
		"compatibility notes or rollout ordering recorded during the build (`rdd-epic-build`), when relevant;",
	}, []string{
		"shared or sprint branch head",
		"older server",
	})
	if repo := repoRoot(t); repo != "" {
		raw, err := os.ReadFile(filepath.Join(repo, "AGENTS.md"))
		if err != nil {
			t.Fatal(err)
		}
		agentsText := kitWhitespaceNormalised(raw)
		for _, want := range []string{
			"Playwright browser test",
			"isolated module copy of `modernpath-core/tools/modernpath`",
			"backward compatibility and deployment ordering",
			"Put the requirement ID (`UR` / `SR`",
		} {
			if !strings.Contains(agentsText, want) {
				t.Errorf("root AGENTS.md missing %q", want)
			}
		}
	}
}

func TestAnOptionIsCheckedForWhetherTheProcessCanCarryItOut(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"Before you offer an option, check that the process can carry it out as worded.",
		"Requirement content that a plan would publish changes only through a revision of the plan, before approval or after a return to planning, or after completion through a small change (`rdd-small-change`) or a later Epic.",
		"A builder cannot change it, so do not offer to approve a plan and leave a correction of that content to the build.",
	}, nil)
}

func TestScratchRepositoryForACLITestLiesOutsideEveryModernpathFolder(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"The CLI keeps its credential and server address in the nearest `.modernpath` folder at or above the working folder, and a sign-in replaces both in that folder.",
		"In a linked git worktree of a bound checkout whose nearest `.modernpath` folder, if any, holds no binding, the CLI uses the main checkout's folder instead.",
	}, []string{
		"sample repository or scratch checkout for a test of the CLI",
	})
}

func TestPullRequestChecksAreReadAfterEachPush(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"After each push, read the state of the pull request's checks for the new head.",
		"While they still run, you may go on, but a running check is not a result.",
		"Read them again before you record the next Epic's build, before you request a review and before you submit an Epic, and after the last push read them until their result is in.",
		"When a check fails, record each owning test's failure as its criterion's current outcome (`rdd-epic-complete`), and triage the failure (`rdd-epic-build`, respecting hard stops and the grant's excluded areas).",
	}, nil)
}

func TestReadOnlyChecksBeforeAPlanSaveHaveABudget(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Verify each fix in the exact saved text against code from a read-only context independent of the author (not a recorded review, max two checks per revision before escalating remaining issues to the human).",
	}, nil)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"such as the cap on plan reviews, the two read-only checks before a plan save,",
	}, nil)
}

func TestACriterionMayPromiseLessThanTheCodeDoes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"State what a test observes rather than internal wiring, and note expected RED only where the criterion does not make it plain.",
	}, []string{
		"promise less",
	})
}

func TestAFixALaterReviewConfirmsIsResolvedWithThatReview(t *testing.T) {
	root := planningLoopInstall(t)
	says := []string{
		"When a review confirms that a finding of an earlier review is fixed, record that finding's resolution when you record the review, not when the completion gate finds it missing",
	}
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), says, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-complete"), says, nil)
}

func TestARegressionIsNotFiledToKeepALimit(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopAgents(t, root), []string{
		"A regression is the exception: when a finding shows that the change breaks behavior another Epic delivered, the option you recommend fixes it in this Epic while it is not DONE, whatever cap or size the fix goes past; the fix still gets each required review, since filing it would ship the break. A DONE Epic's regression uses `rdd-small-change`. When the fix is outside the approved scope, say so and ask.",
	}, nil)
}

func TestPlanBodyCoversKnowledgeCoreAndSevenChangeSurfaceAreas(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"the local export under `.modernpath/<system-slug>/`: `README.md`, `architecture/`, `datamodel/`, `patterns/`, `BLUEPRINT.md`; or `modernpath docs sync`, `search`, `read-doc`, and `ask` when missing or stale",
		"*Features added or modified*",
		"*Database & schema changes*",
		"*Public interfaces*",
		"*Scheduled jobs & background workers*",
		"*Configuration & environment*",
		"*External dependencies*",
		"*Deletions, deprecations & affected external artifacts*",
	}, []string{
		"phrase tests",
		"hold no condition of their own",
		"two reads agree only where one function computes both",
	})
}
