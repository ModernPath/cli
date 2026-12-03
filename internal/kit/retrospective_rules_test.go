package kit

import "testing"

// Rules for the plan review loop, the work before the first review, the plan
// body, the reviewer, asking a person, and build and proof. Each test reads
// the packaged asset and the copies installed to a temporary directory, with
// whitespace folded, and asserts a short distinctive phrase of the rule in the
// place that states it, and of each reference to it.

func TestReviewCapHoldsWhateverAGrantOrAnEarlierAnswerSays(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Only the human's choice for this plan, made at this time, starts a revision after a failed review or a plan review beyond the cap.",
		"are not that choice.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"The grant changes neither the cap on plan reviews",
	}, nil)
}

func TestRevisionChangesOnlyWhatTheFindingsAndTheRequestNeed(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"A revision changes only what the material findings and the human's request need, and fixes no other note and no observation in a review's closing paragraph.",
		"Record each build note as left to the build unless the human chose to fix it",
	}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"change that answers only a note or an observation in a review's closing paragraph, without the human's choice to fix it, is a note, or a material finding when the change itself is material",
	}, nil)
}

func TestRecommendedOptionKeepsALimitTheProcessSets(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"the option you recommend keeps the limit and says what keeping it costs",
	}, nil)
}

func TestPlanAsksItsQuestionsWithATableOfStatesBeforeDrafting(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"For each rule with states, such as a status, a verdict or a list with exceptions, give the human a table of its states with the questions.",
		"Start the draft after the answers.",
	}, nil)
}

func TestReconnaissanceNamesEveryWriterReaderCallerAndPlaceShown(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"names the code that decides it, each caller of that code, each writer of the data it reads and each reader of its result. It also names each place the result is shown or sent",
		"run that search again after each fix",
		"runtime limits, when the change adds reads or writes inside a transaction or a request: transaction, connection pool and gateway timeouts;",
	}, nil)
}

func TestPlanChecksACriterionWithStatesAgainstATableOfItsCases(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"taken from the branches of the code that decides it or, for a new rule, from the table of its states in step 3; each user-visible sentence is true for each row",
		"the plan promises that two reads agree only where one function computes both",
	}, nil)
}

func TestPlanStatesEachBehaviorOnceBeforeEverySave(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Before every plan save, check in the text the save adds or changes that each behavior is stated once, in its criterion",
		"hold no condition of their own and refer to the criterion",
	}, nil)
}

func TestPlanSearchCoversCompletedEpicsAndOtherEpicsTests(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"the published requirements of completed Epics on the same behavior and other Epics' tests that assert text or behavior the change alters",
		"Plans cut from one larger plan keep each definition they share in one of them, and the others refer to it.",
	}, nil)
}

func TestRevisionCarriesOnlyTheWordsOfAnAnswer(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Record your reading of an answer as an assumption in the Epic's planning context (`epics update`, `shared_context`), where the human can correct it.",
		"A revision that carries an answer changes only what the words of the answer cover; a reading that changes behavior is a declared decision for the human.",
	}, nil)
}

func TestPlanBodyStatesWhatIsTrueOfThePlanNow(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"The plan body states what is true of the plan now.",
		"no change marks, no size history and no quoted answers.",
		"A human answer that the plan depends on is stored as a declared decision",
		"The plan body refers to a declared decision by its title",
	}, nil)
}

func TestPlanBodyDoesNotListTheRecordsThePlanDelivers(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), nil, []string{
		"List those records in the plan body.",
	})
	requirePlanningLoopText(t, planningLoopProcess(t, root), nil, []string{
		"a plan only lists the records it delivers",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-entry-review"), []string{
		"the backlog, gap and tooling records routed to the Epic, read from the server",
	}, nil)
}

func TestPlanSizeIsGivenInThePresentationNotInThePlanBody(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Give the size in the presentation",
		"not in the plan body.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-entry-review"), []string{
		"the plan's size when",
	}, nil)
}

func TestDesignClaimsCiteTheFunctionOrModuleWithNoLineNumbers(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"A design claim cites the file and the function or module, and the section names the commit that was read, once; the saved plan carries no line numbers.",
		"Line numbers stay allowed in a reviewer's findings and in working notes.",
	}, []string{
		"what was read, with file and line",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"every design claim cites the file and the function or module you read",
	}, []string{
		"every design claim cites a file and line you read",
		"file and line",
	})
	requirePlanningLoopText(t, planningLoopReviewer(t, root), nil, []string{
		"file and line claims",
	})
}

func TestReviewerAsksForNoCopyOfRequirementContentInThePlanBody(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Do not ask for requirement content or screen sentences to be copied into the plan body",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-entry-review"), []string{
		"each sentence that needs the human's approval, such as a screen or Help sentence, from its criterion or requirement field",
	}, nil)
}

func TestReviewerMarksEachCorrectionAsCheckedOrUnchecked(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Mark each correction as checked in the code, with the file and function, or as an option you did not check.",
		"A note states the case and what must hold, and gives no replacement text for requirement content.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"A review run without the delegated reviewer follows the reviewer's definition (`.claude/agents/rdd-cold-reviewer.md`) as its checklist.",
	}, nil)
}

func TestReviewerKeepsTheSeverityOfAnEarlierFindingOfTheSameKind(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"a finding about the same rule or gap as one recorded earlier in the planning cycle keeps that finding's severity unless the text it concerns changed",
	}, nil)
}

func TestAgentWritesABriefBeforeItAsksAHuman(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"write a brief in the conversation, in plain words: what was built or found, what is being decided, what each option changes and which option you recommend.",
		"The question prompt only collects the answer; its question must make sense without the brief.",
		"Name each record by what it is; an id is at most a trailing reference.",
	}, nil)
	reference := "Before you ask and again before you run the approval, follow `PROCESS.md` §Human approvals."
	for _, skill := range []string{"rdd-entry-review", "rdd-completion-review"} {
		requirePlanningLoopText(t, planningLoopSkill(t, root, skill), []string{reference}, nil)
	}
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"nor how you ask the human (`PROCESS.md` §Human approvals)",
	}, nil)
}

func TestAgentSaysWhatAPromptWillAskBeforeItRunsTheCommand(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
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
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"keep a table of its clauses and qualifiers",
		"with the assertion that observes each one and the change that breaks it",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"Check the build's table of the criterion's clauses",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"the build's table of each changed criterion's clauses",
	}, nil)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"List in one review every clause of a changed criterion that no assertion observes.",
	}, nil)
}

func TestAssumedDefaultNeverContradictsAnApprovedCriterion(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"An assumed default never contradicts the words of an approved criterion: when the two conflict, stop and ask the approver.",
	}, nil)
}

func TestBuildStopsAtATestOfAnotherEpic(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"Do not change a test of another Epic that the plan does not list as changed: stop and raise it with the approver.",
	}, nil)
}

func TestUserFlowTestRunsOnceBeforeTheImplementationReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"A browser or user-flow TestCase reaches the implementation review only after one run at the commit the review reads; report one that has not run as a gap, not as proof.",
	}, nil)
}

// Second round: the text review's findings 7 to 17, then the rules from the
// first planning trial under this text.

func TestKitStatesOnceWhichNotesAreNotBuildNotes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"or a file that other work reads or generates (`rdd-entry-review`). Such a note is not a build note, whatever its mark: put it to the human.",
	}, []string{
		"A note that would change behavior or requirement content the plan would publish is not a build note",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Propose to the human only the notes that `PROCESS.md` §Planning and readiness does not let you leave to the build",
	}, nil)
}

func TestReviewerDefinitionHoldsTheRuleOnChangesSinceThePreviousReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Each change since the previous review answers a material finding or the human's request; a change that answers only a note",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"follows the reviewer's definition (`.claude/agents/rdd-cold-reviewer.md`) as its checklist",
	}, []string{
		"each change since the previous review answers a material finding",
		"Mark each correction as checked in the code",
		"A note states the case and what must hold",
	})
}

func TestReviewerCorrectionForRequirementContentSaysWhatMustHold(t *testing.T) {
	root := planningLoopInstall(t)
	phrase := "a concrete correction; for requirement content, the correction says what must hold, not the replacement text."
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{phrase}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{phrase}, nil)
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
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"An implementation review after a fix reads the previous implementation review, the difference since the commit that review's reason names and each touched criterion, and keeps that review's reading for the rest; it still lists every criterion and obligation.",
	}, []string{
		"A review after a fix reads only the fix.",
		"reads the fix and the previous implementation review",
		"the difference since the commit that review read and each criterion the difference touches",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"After a fix, supply also the previous implementation review, the difference since the commit its reason names and the criteria whose recorded evidence changed since that review.",
	}, []string{
		"the fix's diff",
		"After a fix, supply also the previous implementation review and the difference since the commit it read.",
	})
}

func TestCaseTableOfANewRuleComesFromItsStatesAndStaysInWorkingNotes(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"or, for a new rule, from the table of its states in step 3",
		"the table stays in working notes, not in the plan body;",
	}, nil)
}

func TestBuildKeepsAClauseTableForCriteriaWithSeveralClauses(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"For each changed criterion with more than one clause or qualifier, keep a table",
		"Write the assertion and the change, and the table, in the PR notes",
	}, []string{
		"Write the table where you write the assertion and the change.",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"(`rdd-build`) where it has more than one clause or qualifier:",
	}, nil)
}

func TestReconnaissanceNamesTheCommitOnceAndADocumentClaimItsSection(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"and the section names the commit that was read, once",
		"quote or faithfully summarize it with the file and section.",
	}, []string{
		"at the commit that was read;",
		"with the file and location",
	})
}

func TestDecisionIdGoesInPlanVerificationDecisions(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"list its id in `plan.verification.decisions` and record the answer with its `USER:` source",
	}, []string{
		"record the answer there with its source",
	})
}

func TestSentenceForApprovalComesFromItsCriterionOrRequirementField(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"the criterion or requirement field holds them.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-entry-review"), []string{
		"the assumptions in the Epic's own planning context. Show each sentence that needs the human's approval, such as a screen or Help sentence, from its criterion or requirement field.",
	}, nil)
}

func TestFirstRoundWordingIsPlain(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Your tool may ask the human to allow a command before it runs, such as approving a plan or an Epic's completion, returning an Epic to planning, retiring requirements or running `modernpath install`.",
		"The question prompt only collects the answer",
		"Approvals and the dispositions of assumed defaults stay in their own records, not in the body.",
		"It names the search that found them; run that search again after each fix.",
		"with one entry for each area",
	}, []string{
		"A dialog only collects the answer",
		"An approval and the disposition of an assumed default are stored with their own records",
		"with one line for each area",
	})
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"A missing entry for an area the change touches is a note.",
		"a finding about the same rule or gap as one recorded earlier",
	}, []string{
		"A missing line for an area",
		"a finding of the same kind as one recorded earlier",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"the plan body, including its opening summary,",
	}, []string{
		"its points for the human",
		"a table of the states of each rule the plan depends on that has states",
	})
}

func TestPlanBodyListsEachFactOnce(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"It does not list the criteria the plan changes, because the stored plan shows them against the published content.",
		"Apart from `Reconnaissance`, the body states each fact in one section only.",
		"Among what the stored plan cannot show, the body names the requirements and documents outside the plan that the change makes untrue, each with what corrects it (this plan or a Backlog record), and the tests of other Epics that change.",
		"It names the expected RED of a changed criterion only where the criterion does not make it plain.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"The plan body lists none of the criteria the plan changes and, apart from `Reconnaissance`, states each fact in one section only (`PROCESS.md` §Planning and readiness).",
		"each such test and each such requirement that stays outside the plan.",
		"each requirement and document outside the plan that the change makes untrue is named once, with what corrects it.",
		"apart from `Reconnaissance`, the plan body states each fact in one section only.",
	}, []string{
		"failing run",
		"names only what the stored plan cannot show",
		"list each such requirement and test in the plan.",
		"documented behavior the change alters is named.",
	})
}

func TestLaterReviewNamesUnchangedHandledNotesByTheirIds(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Do not restate a note of an earlier review in the planning cycle when the text it concerns did not change and its disposition is recorded as its resolution.",
		"End the reason with `Notes not restated: ` and their ids, separated by a comma and a space and ended with a full stop, or leave the line out when there are none; the line is part of the review recorded on the store and is not written into the plan. Restate one only when a change makes it material.",
	}, []string{
		"Name such notes in one line by their ids in the review you return",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"Keep review results out of the saved plan body. That includes the `Notes not restated:` line that ends the reason of a later review (the reviewer's definition): it is part of the review you record; do not record those notes again as findings.",
	}, nil)
}

func TestDelegatedAuthorReturnsTheQuestionsBeforeItDrafts(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Start the draft after the answers. An author that cannot ask the human, such as a delegated agent, drafts only what the sources decide and returns the open questions with their options to the agent handling the task; the resumed author, or the agent handling the task, finishes the draft after the answers.",
	}, nil)
}

func TestDeferralsHaveAStoredHomeBeforeTheReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Before the plan save, give each piece of work the plan leaves for later, not each exclusion, a Backlog record (`rdd-triage`); a small change that does the work closes the record (`PROCESS.md` §Small changes).",
		"Name the record, by what it holds, in the section of the plan body that names the deferred item.",
	}, []string{
		"a problem it leaves out of scope",
		"give each thing the plan defers",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"Check also on the store that each Backlog record the plan names for work it leaves for later exists",
	}, []string{
		"Backlog record or small change the plan names",
	})
}

func TestCapLeavesRoomForOneRevision(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"The full review before approval is one of the three, so a planning cycle has room for the first review, the review of one revision and the full review before approval.",
		"Do not count on a second revision inside the cap: its review would take the place of the full review before approval. Only the human's choice for this plan, made at this time, starts a revision",
	}, nil)
}

func TestEveryNoteDispositionIsRecordedOnTheStore(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Record the disposition of every note as the resolution of its finding on the store, with the human's words where the human decided it: fixed on the human's choice, left to the build, or kept as it stands on the human's word. Only a build note is left to the build without the human.",
	}, []string{
		"kept as an assumption",
	})
}

func TestPlanningUnderAGrantAnswersOnlyWhatASourceBacks(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"While planning, the grant lets the agent answer such a question itself when a source backs the answer without settling the question.",
		"The agent looks for that source first: the planning context of the Initiative or the Release, a recorded decision, a published requirement, the knowledge core or the code.",
		"A question that a source settles is not open (`rdd-plan` step 3).",
		"Before it records a default that only the knowledge core backs, the agent checks it in the code (`mp-knowledge-search`).",
		"A product question it cannot back with such a source waits for the human.",
	}, []string{
		"the grant's directions",
		"in the Ledger",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"While planning, do so as `PROCESS.md` §Autopilot says: look first for a source that backs the default, and choose it when one does.",
	}, []string{
		"the grant's directions",
	})
}

func TestPlanningDefaultIsAnAssumptionInTheEpicsPlanningContext(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"A default chosen while planning is not declared as a decision. The agent records it, with its source, as an assumption in the Epic's own planning context (`rdd-plan` step 7) and puts it on the list of what waits for the human (`rdd-autopilot`).",
		"Work that does not depend on the waiting question goes on, and the plan is not reviewed before the answer.",
		"An assumed default chosen during the build is recorded as a backlog record of kind `assumption`",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"Record such a default as an assumption in the Epic's planning context, not as a declared decision. A question no source backs waits for the human; work that does not depend on it goes on, and the plan is not reviewed before the answer.",
		"An assumed default chosen during the build is recorded as a backlog record of kind `assumption`",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"`PROCESS.md` §Autopilot says which of the questions you may answer yourself and where you record those answers.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-entry-review"), []string{
		"the assumptions in the Epic's own planning context",
	}, nil)
}

// Third round: the first reflection on one Epic built under this text (items
// A to I), and the second text review's findings 7 to 10 (item J).

func TestPlanSaysHowToFindOtherEpicsTestsTheChangeMakesFalse(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Find those tests by a search of every test file, the browser specs and the repository's own checks, such as those of its documentation.",
		"Search them for the words of each sentence the change rewords, each key or field it adds to an answer that a test compares exactly, and each element that a test counts or expects once.",
	}, nil)
}

func TestClauseTableCoversEachStateTheBuildAddsAndEachAssumedDefault(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"The table also has a row for each state or mark the build adds, set at one event and cleared at another, with how it is set, each way it can end and an assertion for each;",
		"Each assumed default you take that states a behavior gets an assertion too.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"Check also that each state or mark the build added has an assertion for how it is set and for each way it can end, and that each assumed default that states a behavior has one.",
	}, nil)
}

func TestAFixAfterAFailedImplementationReviewIsRecordedAgain(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"The implementation review reads the build as recorded: its review bundle shows each criterion's stored outcomes.",
		"So a fix after a failed implementation review means that the build and its evidence are recorded again at the new head before the next review, and that each browser or user-flow TestCase runs again at that head (`rdd-completion-review` step 1).",
	}, []string{
		"each browser test of a page the fix touches",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"Fetch and retain the authoritative review bundle after current results are recorded, also after a fix (`PROCESS.md` §Evidence and completion).",
	}, nil)
}

func TestPlanThatChangesAnOwnedRequirementWaitsForItsFirstReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"When the plan changes a requirement that another Epic owns, request its first review only after that Epic's completion, unless the human chooses an earlier review. The implementation gate refuses the plan while the other Epic owns the requirement (`requirement_owned`).",
		"After that completion, read the published requirement again and bring the plan's proposed content up to date before you request the review.",
		"This plan's completion publishes the requirement as the plan holds it, so a stale plan would undo the other Epic's changes to its fields and retire the criteria that Epic added.",
	}, []string{
		"which puts an earlier plan review out of date (`requirement_edit`)",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"When the plan changes a requirement that another Epic owns, request the first review as `rdd-plan` step 9 says.",
	}, nil)
}

func TestReviewWritesANoteOnlyWhenSomeoneMustAct(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"Write a note only when the builder or the human must do or decide something because of it.",
		"Put what you checked and found in order, and observations that need no action, in one closing paragraph of the reason, before any `Notes not restated:` line, and not in notes.",
		"Anything else is a note, or an observation in the closing paragraph (below).",
		"Mark each note as requirement text",
	}, []string{
		"Anything else is a note. When",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"That definition says how to check a correction, when to write a note and how to mark it.",
	}, nil)
}

func TestDelegatedAgentHandsBackTheStepsThatNeedTheStoreOrTheHuman(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"The agent handling the task briefs a delegated author or builder with the store reads it needs: the Epic's plan, decisions and approval, the Roadmap and Initiative, planning contexts, Active Engineering Constraints, related requirements and traces, review findings with resolutions, and changes since approval.",
		"The author or builder hands back, as a list, the questions for the human and the store writes, such as saving the plan and reading it back, recording the constraint review, declaring decisions and recording the build with its assumed defaults; that agent does them afterwards.",
	}, []string{
		"does the steps it can and hands back, as a list, the steps that need the store or the human:",
	})
	for skill, phrase := range map[string]string{
		"rdd-plan":  "A delegated author gets the store reads it needs in its brief and hands back the store writes and the questions for the human (`PROCESS.md` §Delegated passes).",
		"rdd-build": "A delegated builder gets the store reads it needs in its brief and hands back the store writes (`PROCESS.md` §Delegated passes).",
	} {
		requirePlanningLoopText(t, planningLoopSkill(t, root, skill), []string{phrase}, nil)
	}
}

func TestEveryStoreWriteIsReadBackAndComparedBeforeTheNextStep(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"After each write to the store, and before the next step, read the written record back, compare it with what was sent and confirm that",
	}, []string{
		"After each process operation, read back the authoritative result",
	})
}

func TestALocalFailureOutsideTheChangeIsCheckedBeforeItIsCalledUnrelated(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"When a test that is not a test of the change fails in a local run, run it alone and at the commit the build started from before you call it unrelated.",
		"Report what those runs established and what they did not, with the same suite's result in the full run beside them.",
	}, nil)
}

func TestBuilderRunsTheBrowserTestOfAPageTheChangeTouches(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"When the change touches a page that a browser test covers, run that test before you hand the build back, and again after a fix that touches the page; if no stack is available, say so, and the agent handling the task runs it before the implementation review.",
	}, nil)
}

func TestSecondTextReviewFindingsThatCouldWait(t *testing.T) {
	root := planningLoopInstall(t)
	// 7: questions beyond one prompt go in a next prompt, not into assumptions.
	// 9: who finishes the draft of a delegated author.
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"ask the ones that change scope first and the rest in a next prompt.",
		"the resumed author, or the agent handling the task, finishes the draft after the answers.",
	}, []string{
		"record the rest as assumptions",
		"it saves nothing before then",
	})
	// 8 and 10: the cap's wording, the commit read, the question prompt.
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Do not count on a second revision inside the cap: its review would take the place of the full review before approval.",
		"and the section names the commit that was read, once;",
		"The question prompt only collects the answer; its question must make sense without the brief.",
	}, []string{
		"Do not plan a second revision",
		"names once the commit",
		"and it still reads on its own",
	})
	// 10: handled notes, and the reviewer's definition referred to, not repeated.
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), []string{
		"do not record those notes again as findings.",
	}, []string{
		"get no new finding",
		"Mark each note as requirement text",
		"Check a correction you suggest in the code before you suggest it",
	})
	// 10: the clause table, where the build keeps one.
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"the build's table of each changed criterion's clauses (`rdd-build`), where the build keeps one,",
	}, nil)
}

// Fourth round: the second reflection on an Epic built under this text
// (items K, L and M).

func TestTableOfWaysAStateEndsComesBeforeASecondFix(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"When a fix after a review changes code that sets a state or mark at one event and clears it at another, and that code was already fixed once in this Epic, write the table first.",
		"In it, list every way the state can end, what the product does in each and the assertion that observes it; change the code only then.",
		"A way with no assertion gets one, or you report it as open.",
	}, nil)
}

func TestAFailureIsComparedWithTheWordsOfAnAcceptanceBeforeItIsCalledAccepted(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"Before you report a failing test or a defect as a case a person already accepted, quote the acceptance from its finding resolution or its Backlog record,",
		"and show that the sequence of events that fails is the one the acceptance names.",
		"The same symptom after a different sequence is a new defect: report it as one.",
		"When the acceptance is of a difference, record a new difference instead (`rdd-modernize` §Differences).",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"Before you report a failure as a case a person already accepted, compare it with the acceptance as `rdd-verify` says.",
	}, nil)
}

func TestAFixAfterAPassedImplementationReviewNeedsANewReview(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"A fix after a passed implementation review is recorded the same way, and it needs a new review: the code changed (§Epic gates, verification and review), and a changed outcome, trace or TestCase recorded after an implementation review puts it out of date (a `governed_by` trace and its link evidence do not).",
		"So gather the fixes before the next review: make every fix the review's material findings need and every fix of a note the human chose, and add every missing assertion the review names.",
	}, []string{
		"anything recorded after a passed implementation review",
		"Anything recorded after a passed implementation review",
		"in one round, not one by one",
	})
	requirePlanningLoopText(t, planningLoopReviewer(t, root), []string{
		"The reason of every implementation review names the commit it read, which the agent handling the task gives in the brief.",
		"A criterion is touched when the difference changes its tests or a file of its code, even a file changed for another criterion, when its recorded evidence changed since that review, or when that review did not list it.",
		"When you cannot tell whether a criterion is touched, read it again.",
		"Its reason names the criteria it read again and says that it keeps the previous reading for the rest.",
		"When the commit the previous review read is not known, review in full and say so.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"Supply its current facts, the commit the review reads and the build's table of each changed criterion's clauses (`rdd-build`), where the build keeps one, to a review context independent of the author.",
		"When that difference holds a merge of the release branch, limit it to the files the Epic's build record names.",
	}, nil)
}

// Fifth round: the third reflection on a sprint of eight Epics built under
// this text (items A to K).

func TestPlanLooksForAStateThatMakesASentenceFalseAndSearchesForEveryMember(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"for each sentence of a rule that has states or cases, in a criterion, a requirement field or the plan body, name each state you can find in which the sentence would be false. Check in the code whether that state can occur, in the table of cases or outside it, and where it can, correct the sentence or the plan;",
		"where a criterion or the plan body says \"every command that\", \"each place that\", \"all tests that\" or the like, find the members by a search of the code for the write, the call or the comparison itself.",
		"A search for a write looks for each place that writes the file or record by its name or path, not only for the callers of the helper that usually writes it.",
		"Name the search in `Reconnaissance`; a list of the members you already know is not that search;",
	}, []string{
		"name a state in which the sentence would be false.",
		"and name that search in `Reconnaissance`;",
	})
}

func TestRevisionChecksEachSentenceItWritesForAStateThatMakesItFalse(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Check each sentence the revision writes or changes, including one that carries an answer and one that a split moves, for each state in which it would be false, as step 8 says.",
		"Read every field and criterion of a requirement the revision corrects, and make them agree with each other before the save.",
	}, nil)
}

func TestPlanFindsTestsThatCompareAWholeRequestAnswerReadOrOutput(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Find also every test that compares a whole request, answer, read or printed output to which the change adds a key, a field or a line.",
		"Look for it among the tests that call each changed endpoint, command or read, or send each changed request: it compares the whole result, for example by an equality on the whole body, a snapshot or a golden file.",
	}, []string{
		"so a search for the key, the field or the line does not find it.",
	})
}

func TestRevisionLeavesTheSizeToTheHumanAndASaveCarriesAnswersAndAgreeingRecords(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Whether a plan that grew is kept whole or split is the human's decision: tell the human its size (`rdd-plan` step 8), and do not split the plan, or have an author split it, without that decision.",
		"An answer about what to do with named plans, such as a revision, a review or their size, covers only those plans, not a plan made after the answer, such as one split off from a named plan.",
	}, []string{
		"An answer about named plans covers only those plans",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"Before every plan save, carry into the plan, as step 7 says, each answer the human gave while the plan was being written.",
		"The agent handling the task gives an answer it received to the resumed author, or carries it in itself before the save.",
		"Read also each record the plan names as the home of deferred work or of a correction, and make it agree with the plan: it holds that work in words and does not propose what the plan withdrew.",
	}, []string{
		"including one given to the agent handling the task.",
	})
}

func TestClauseTableHasARowForEachCaseAndEachChangedFunction(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"In the table, each case a clause names, such as \"both\", \"each\", \"either way\", every kind or every command, is a row of its own with its own assertion.",
		"So is each value of a parameter that the code treats differently, such as each requirement kind, with the values taken from the code.",
		"Where a rule picks one of several records or orders them, a test gives it records that the rule orders differently from the order they were created in, where the rule does not order by that.",
		"When the build replaces or re-routes the function that serves an unchanged criterion, check that the criterion's declared test observes the function the product now calls; when it does not, strengthen it under its TestCase, or raise it with the approver.",
		"Assert each sentence that a criterion requires in Help text, a guide or a document in every place the criterion names.",
		"At the end of the build, go through the diff and give each product function it changes a row under each criterion it serves, whatever that criterion's number of clauses and whether it changed.",
		"A function the diff changes is never marked as unchanged code.",
		"A change by hand counts only when it changes the behavior: read the edited code before you count its result.",
	}, []string{
		"every command or every state it lists",
		"differently from their ids",
	})
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"Check also the rows `rdd-build` asks for whatever a criterion's number of clauses: each case a clause names, each value of a parameter the code treats differently, each product function the diff changes and each function re-routed under an unchanged criterion.",
	}, nil)
}

func TestStopAtAnotherEpicsTestRecordsItsFailingOutcomeAtOnce(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"When you stop at such a test because the change makes it fail, name in the PR notes, and in what a delegated build returns, the test, its file and, where the test names it, its TestCase, with the failing outcome.",
		"The agent handling the task finds each stored criterion that test verifies (`traces list`) and records the failing outcome for it at once, so that the store does not keep showing an earlier pass.",
		"Record the test as passing again only after the approver's decision is carried out and the test has run again.",
	}, []string{
		"each stored criterion that test verifies, with the test's failing outcome.",
	})
}

func TestATestThatDependsOnWhereItRunsRunsTheWayTheFullRunRunsIt(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"Before you hand the build back, run each test whose result depends on where it runs once the way the full run runs it, for example from a copy of its module alone or as the user the full run uses.",
		"Such a test reads a file outside its own package or module, depends on the home folder or a terminal, or depends on the user it runs as, for example through file permissions.",
		"When you cannot, say in the PR notes, and in what a delegated build returns, that it did not run that way, and why.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-verify"), []string{
		"Check that each test whose result depends on where it runs ran once the way the full run runs it (`rdd-build`), or that the PR notes say why it did not.",
	}, nil)
}

func TestBrowserTestCasesRunAgainAtTheCommitTheReviewOfAFixReads(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"After a fix, run the Epic's browser and user-flow TestCases again at the commit the review of the fix reads before you request that review, whatever the fix touched.",
		"One run at the head of the sprint branch can serve several Epics whose reviews read that head, when it holds the browser and user-flow TestCases of each of them.",
	}, []string{
		"serves every Epic whose review reads that head.",
	})
}

func TestBuildSaysWhatOlderServersAndClientsDoAndThePullRequestGivesTheDeployOrder(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-build"), []string{
		"When the build adds a field to a request or an answer, or a new kind of item to a list that an older client reads, read in the code what older versions do with it.",
		"Say in the PR notes, and in what a delegated build returns, what an older server answers to the new client and what an older client shows from the new server.",
		"Say also in which order the parts must be deployed, or that any order works.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"The description also states the order in which the parts of the pull request must be deployed, or that any order works, from what each build says about older servers and clients (`rdd-build`).",
		"Where two Epics need opposite orders, it says that their parts go out together.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), []string{
		"Where the Epic adds a field to a request or an answer, or a new kind of item to a list, show also what an older server and an older client do with it.",
		"Show the order of deployment as the pull request description or the PR notes state it (`rdd-build`).",
	}, nil)
}

func TestAnOptionIsCheckedForWhetherTheProcessCanCarryItOut(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"Before you offer an option, check that the process can carry it out as worded.",
		"Requirement content that a plan would publish changes only through a revision of the plan, before approval or after a return to planning, or after completion through a small change (§Small changes) or a later Epic.",
		"A builder cannot change it, so do not offer to approve a plan and leave a correction of that content to the build.",
	}, nil)
}

func TestScratchRepositoryForACLITestLiesOutsideEveryModernpathFolder(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"The CLI keeps its credential and server address in the nearest `.modernpath` folder at or above the working folder, and a sign-in replaces both in that folder.",
		"In a linked git worktree of a bound checkout whose nearest `.modernpath` folder, if any, holds no binding, the CLI uses the main checkout's folder instead.",
		"So make a sample repository or scratch checkout for a test of the CLI a separate repository, not a linked worktree of a bound checkout, with no `.modernpath` folder above it, and brief a delegated agent to do the same.",
	}, []string{
		"The CLI takes its sign-in and binding from the nearest",
		"in a folder with no binding of its own, uses the checkout's sign-in and binding",
	})
}

func TestPullRequestChecksAreReadAfterEachPush(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-autopilot"), []string{
		"After each push, read the state of the pull request's checks for the new head.",
		"While they still run, you may go on, but a running check is not a result.",
		"Read them again before you record the next Epic's build, before you request a review and before you submit an Epic, and after the last push read them until their result is in.",
		"When a check fails, record each owning test's failure as its criterion's current outcome (`rdd-completion-review` step 1), and send the failure to `rdd-triage` (`PROCESS.md` §Minimal tests and the full run).",
	}, []string{
		"a state read after an earlier push does not hold for the new head.",
	})
}

// Feedback of 30 Nov: the read-only checks before a plan save have a budget,
// as plan reviews have a cap.
func TestReadOnlyChecksBeforeAPlanSaveHaveABudget(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), []string{
		"A plan revision gets at most two such checks, a check of a correction included.",
		"When the second check still finds a problem, stop checking: give the human the open findings in the brief, and the human decides whether to save the plan as it stands for its review or to fix and check once more.",
	}, nil)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"such as the cap on plan reviews, the two read-only checks before a plan save,",
	}, nil)
}

// Feedback of 30 Nov: a criterion may promise less than the code does.
func TestACriterionMayPromiseLessThanTheCodeDoes(t *testing.T) {
	root := planningLoopInstall(t)
	says := []string{
		"State only what a test observes, not how the code gets there.",
		"A criterion may promise less than the code does: when a sentence keeps drawing findings because it describes more of the code than a test observes, promise less.",
	}
	requirePlanningLoopText(t, planningLoopProcess(t, root), says, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-plan"), says, nil)
}

// Feedback of 30 Nov: a fix a later review confirms is resolved when that
// review is recorded, not at the completion gate.
func TestAFixALaterReviewConfirmsIsResolvedWithThatReview(t *testing.T) {
	root := planningLoopInstall(t)
	says := []string{
		"When a review confirms that a finding of an earlier review is fixed, record that finding's resolution when you record the review, not when the completion gate finds it missing",
	}
	requirePlanningLoopText(t, planningLoopProcess(t, root), says, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-cold-review"), says, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-completion-review"), says, nil)
}

// Feedback of 30 Nov: keeping a limit never files a regression of another
// Epic's behavior by default.
func TestARegressionIsNotFiledToKeepALimit(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopProcess(t, root), []string{
		"A regression is the exception: when a finding shows that the change breaks behavior another Epic delivered, the option you recommend fixes it in this Epic, whatever limit the fix passes, since filing it would ship the break; when the fix is outside the approved scope, say so and ask.",
	}, nil)
}
