package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The sprint verification rule of Epic 444: an Epic runs its minimal tests,
// the full run is on the sprint pull request, and review and completion come
// after a passing full run. Phrases are compared with whitespace folded and
// Markdown code ticks removed.

func sprintRuleText(t *testing.T, path string) string {
	t.Helper()
	return buildRecordText(t, path)
}

func sprintProcessSection(t *testing.T, heading string) string {
	t.Helper()
	body, err := assets.ReadFile("assets/rdd/PROCESS.md")
	if err != nil {
		t.Errorf("the kit must embed PROCESS.md: %v", err)
		return ""
	}
	return processSection(t, string(body), heading)
}

func requireSprintPhrases(t *testing.T, name, text string, phrases []string) {
	t.Helper()
	for _, phrase := range phrases {
		if !strings.Contains(text, foldBuildRecordText(phrase)) {
			t.Errorf("%s is missing %q", name, phrase)
		}
	}
}

func forbidSprintPhrases(t *testing.T, name, text string, phrases []string) {
	t.Helper()
	for _, phrase := range phrases {
		if strings.Contains(text, foldBuildRecordText(phrase)) {
			t.Errorf("%s still contains %q", name, phrase)
		}
	}
}

// TestCase 61b527b8-f65f-42d9-add8-272d10556543
func TestProcessDefinesTheSprintTermsAndAnEpicsMinimalTests(t *testing.T) {
	requireSprintPhrases(t, "rdd-epic-build", sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md"), []string{
		"Run the Epic's **minimal tests** after cleanup:",
		"TestCases of the changed criteria (unit-level first, integration-level where the boundary requires it)",
		"the project's named quick checks (run them locally even when CI also runs them)",
		"any check the plan names that the full run does not run.",
	})
}

// TestCase 84817f24-116b-4796-8771-e6457e747e85
func TestProcessBuildsAnEpicFromTheSprintBranchTipAndNoLongerPinsTheBase(t *testing.T) {
	build := sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md")
	requireSprintPhrases(t, "rdd-epic-build", build, []string{
		"Build on a clean branch under project Git rules",
		"Do not push the Epic's commits before its minimal tests pass.",
		"If the target or release branch moved before pushing and integrating it causes no conflict in the Epic's files, integrate it and rerun affected deterministic checks without returning to planning",
		"a conflict changing behavior or scope requires returning to planning",
	})
	forbidSprintPhrases(t, "rdd-epic-build", build, []string{
		"Pin the base",
		"do not stack an Epic on an open pull request",
		"Rebase once before implementation review",
		"sprint branch",
		"start or queue the full run",
	})
	auto := sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md")
	requireSprintPhrases(t, "rdd-autopilot", auto, []string{
		"Build each Epic from the tip of the sprint branch",
		"Bringing the release branch into the sprint branch with no conflict in the Epic's files is not a return to planning",
		"a conflict changing behavior or scope requires returning to planning",
	})
}

// TestCase 7aeecdcd-5115-4e4d-bf40-c1d12fa5aaf5
func TestProcessSaysWhereTheFullRunRunsAndThatCodingNeverWaits(t *testing.T) {
	requireSprintPhrases(t, "rdd-autopilot", sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md"), []string{
		"Do not run the full suite locally between Epics: it runs on the sprint pull request.",
		"never wait idle for it: continue with the next approved Epic or other authorized work.",
	})
}

// TestCase 476b9e44-a239-4cbc-ac88-2aa63472feb3
func TestProcessSaysHowAFullRunFailureIsHandled(t *testing.T) {
	requireSprintPhrases(t, "rdd-epic-build", sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md"), []string{
		"If project instructions list it as a **known flake**, rerun it alone three times; when all three pass, record the note and rerun the failed part of the full run (or whole run if indivisible) — the full run has not passed until every part passes on the same commit.",
		"Caused by this Epic or another non-DONE Epic on the same pull request: fix red-first under the responsible Epic.",
		"Owned by another non-DONE approved Epic: report it as a blocker naming that Epic as owner; do not fix it outside that Epic.",
		"Caused by a DONE Epic, or already failing on the release branch tip with no approved Epic owning it: file a discovery or handle as a separate standalone fix outside this Epic once authorized through rdd-start",
	})
	requireSprintPhrases(t, "rdd-autopilot", sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md"), []string{
		"If project instructions list it as a **known flake**, rerun it alone three times; when all three pass, list it in the sprint report and rerun the failed part of the full run (or whole run if indivisible) — the full run has not passed until every part passes on the same commit.",
		"If caused by a non-DONE sprint Epic, fix red-first under that Epic on the same pull request; if owned by another non-DONE approved Epic outside the sprint, report it as a blocker naming that Epic; if caused by a DONE Epic or already failing on the release branch tip with no approved Epic owning it, fix red-first as a small change (rdd-small-change) on the same pull request without waiting for the human",
	})
}

// TestCase f575b7ba-12dd-47b4-b772-4c76e17f0739
func TestProcessPlacesReviewAndCompletionAfterAPassingFullRun(t *testing.T) {
	requireSprintPhrases(t, "rdd-epic-complete", sprintRuleText(t, "assets/rdd/skills/rdd-epic-complete/SKILL.md"), []string{
		"Unless the Epic changes no code or tests, wait for a passing full run containing the Epic before requesting independent implementation review",
		"human approval waits for a passing full run unless no code or tests changed — no gate checks this",
	})
}

// TestCase 7c1c3148-356c-4f42-aa8e-ed1c80db500b
func TestProcessLoopInnerLoopAndPhaseTableNameTheMinimalTestsAndTheFullRun(t *testing.T) {
	requireSprintPhrases(t, "rdd-epic-build", sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md"), []string{
		"Run focused tests and the project's quick checks.",
		"Run the Epic's **minimal tests** after cleanup:",
	})
	requireSprintPhrases(t, "rdd-small-change", sprintRuleText(t, "assets/rdd/skills/rdd-small-change/SKILL.md"), []string{
		"Run focused tests and proportional regression checks.",
	})
}

// TestCase 3089ae60-07f6-4e1a-b91e-6a9cd0b530ad
func TestProcessSaysAnAutopilotSprintIsOnePullRequest(t *testing.T) {
	requireSprintPhrases(t, "rdd-autopilot", sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md"), []string{
		"Use **one pull request** for the sprint. Build each Epic from the tip of the sprint branch; when its minimal tests pass, push its commits to the sprint branch under project Git rules, open the sprint pull request if not yet open, start or queue the full run (when code or tests changed), and start the next Epic from the tip.",
		"Start or queue the full run during the sprint (not only at closeout) and never wait idle for it",
		"Give the pull request description one section per Epic: its record, criteria, minimal-test evidence, and changed files.",
	})
}

// TestCase 0677d7ef-f675-4975-bfe1-6423e955a280
func TestVerifyRunsTheEpicsMinimalTestsAndNotTheFullSuite(t *testing.T) {
	build := sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md")
	requireSprintPhrases(t, "rdd-epic-build", build, []string{
		"Run the Epic's **minimal tests** after cleanup:",
	})
	forbidSprintPhrases(t, "rdd-epic-build", build, []string{
		"proportional boundary and regression checks",
		"runs on the sprint pull request",
	})
	requireSprintPhrases(t, "rdd-autopilot", sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md"), []string{
		"Do not run the full suite locally between Epics: it runs on the sprint pull request.",
	})
}

// TestCase ca599c09-de7d-4c39-83a9-b804de0642d3
func TestBuildStartsFromTheSprintBranchTipAndDeliverPushesTheLandedEpic(t *testing.T) {
	build := sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md")
	requireSprintPhrases(t, "rdd-epic-build", build, []string{
		"Implement the smallest passing change.",
		"Build on a clean branch under project Git rules",
		"Once minimal tests pass, push the Epic's commits under project Git rules and ensure required full verification runs when code or tests changed.",
		"Once minimal tests pass and (where code or tests changed) required full verification passes, proceed to rdd-epic-complete.",
	})
	forbidSprintPhrases(t, "rdd-epic-build", build, []string{
		"Build on the main revision the Epic started from and rebase once",
		"proportional boundary and regression checks",
		"sprint branch",
		"start or queue the full run",
	})
	requireSprintPhrases(t, "rdd-autopilot", sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md"), []string{
		"Build each Epic from the tip of the sprint branch; when its minimal tests pass, push its commits to the sprint branch under project Git rules, open the sprint pull request if not yet open, start or queue the full run (when code or tests changed), and start the next Epic from the tip.",
	})
}

// TestCase 32eac4b9-78df-4279-add5-b3beef7e9436
func TestAutopilotUsesOnePullRequestAndRunsTheFullRunDuringTheSprint(t *testing.T) {
	auto := sprintRuleText(t, "assets/rdd/skills/rdd-autopilot/SKILL.md")
	requireSprintPhrases(t, "rdd-autopilot", auto, []string{
		"Follow rdd-epic-build for each selected Epic",
		"run each Epic's minimal tests once after cleanup (not per slice).",
		"Use **one pull request** for the sprint.",
		"Never skip project commit checks.",
		"run rdd-epic-complete for the Trace audit, independent implementation review, and separate human completion decision.",
		"full-run results and links, every fix",
	})
	forbidSprintPhrases(t, "rdd-autopilot", auto, []string{
		"reserve required full verification and hardening for closeout",
		"focused and proportional regression checks after cleanup",
	})
}

// TestCase a22ea814-c602-4837-ad0d-6d1ff1469d56
func TestTriageHandlesAFullRunFailure(t *testing.T) {
	requireSprintPhrases(t, "rdd-epic-build", sprintRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md"), []string{
		"Keep the link to its output.",
		"rerun it alone three times",
		"A fix that changes a published requirement/criterion or is not narrow needs its own (or follow-up) Epic.",
	})
}

// TestCase ecc33e70-4d6c-42ce-9c01-7ea8a3b5f960
func TestCompletionReviewShowsTheFullRunAndApprovesEpicsOneByOne(t *testing.T) {
	complete := sprintRuleText(t, "assets/rdd/skills/rdd-epic-complete/SKILL.md")
	requireSprintPhrases(t, "rdd-epic-complete", complete, []string{
		"an IN_REVIEW Epic with a current implementation review and applicable evidence continues at **Present for human completion approval**",
		"**before obtaining a new implementation review**, audit the Epic's Traces and evidence",
		"the full run's result and link plus every fix made after a full-run failure (state clearly if the full run has not passed; human approval waits for a passing full run unless no code or tests changed — no gate checks this)",
		"Epics outside an Initiative round are approved one by one",
	})
}

// TestCase 07c3f709-4bb6-4094-a411-7117fba943e4
func TestInstructionFilesAndCliReferenceNameTheVerificationRoles(t *testing.T) {
	t.Run("rdd/AGENTS.md", func(t *testing.T) {
		text := sprintRuleText(t, "assets/rdd/AGENTS.md")
		requireSprintPhrases(t, "rdd/AGENTS.md", text, []string{
			"quick checks, full-run command and where it runs, max concurrent long runs per machine, sprint branch, release branch, and known flakes",
		})
		forbidSprintPhrases(t, "rdd/AGENTS.md", text, []string{
			"run the focused and proportional regression checks",
		})
	})
	t.Run("agents-block.md", func(t *testing.T) {
		text := sprintRuleText(t, "assets/agents-block.md")
		requireSprintPhrases(t, "agents-block.md", text, []string{
			"rdd-autopilot — a sprint under a human's autopilot grant: reversible defaults recorded without waiting, one pull request for the sprint, implementation review and human completion after the full run passes",
		})
		forbidSprintPhrases(t, "agents-block.md", text, []string{
			"one review and one completion page at sprint end",
		})
	})
	t.Run("cmd/reference-loop.md", func(t *testing.T) {
		loop, err := os.ReadFile(filepath.Join("..", "..", "cmd", "reference-loop.md"))
		if err != nil {
			t.Fatalf("read cmd/reference-loop.md: %v", err)
		}
		verify, review := "", ""
		for _, line := range strings.Split(string(loop), "\n") {
			if strings.HasPrefix(line, "| Epic build and verify |") {
				verify = foldBuildRecordText(line)
			}
			if strings.HasPrefix(line, "| Epic completion |") {
				review = foldBuildRecordText(line)
			}
		}
		requireSprintPhrases(t, "the Epic build and verify row", verify, []string{
			"Run the Epic's minimal tests; record actual criterion outcomes: the answer of `evidence record` or `epics build record` counts as the read-back, and the build record's `next_gate` says what the completion-review gate still misses. The full run is the pull request's CI or the project's full-run command. Builds and regressions are development checks.",
		})
		forbidSprintPhrases(t, "the Epic build and verify row", verify, []string{
			"Run proportional checks and user scenarios",
		})
		if want := foldBuildRecordText("| Epic completion | [rdd-epic-complete](rdd/skills/rdd-epic-complete/SKILL.md) | Wait for a passing full run for the change when code or tests change, then finish evidence before independent code review;"); !strings.HasPrefix(review, want) {
			t.Errorf("the Epic completion row does not begin %q: %.200s", want, review)
		}
	})
	t.Run("cli-guide/cli.md", func(t *testing.T) {
		text := sprintRuleText(t, "assets/cli-guide/cli.md")
		requireSprintPhrases(t, "cli-guide/cli.md", text, []string{
			"After implementation, run the focused checks and the Epic's minimal tests and record",
		})
		forbidSprintPhrases(t, "cli-guide/cli.md", text, []string{
			"run focused and proportional checks",
		})
	})
	t.Run("docs/cli.md", func(t *testing.T) {
		// The guide's source lies outside the Go module, so it is absent from an exported CLI repository.
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "docs", "cli.md"))
		if os.IsNotExist(err) {
			t.Skip("docs/cli.md is outside this checkout")
		}
		if err != nil {
			t.Fatalf("read docs/cli.md: %v", err)
		}
		text := foldBuildRecordText(string(body))
		requireSprintPhrases(t, "docs/cli.md", text, []string{
			"After implementation, run the focused checks and the Epic's minimal tests and record",
		})
		forbidSprintPhrases(t, "docs/cli.md", text, []string{
			"run focused and proportional checks",
		})
	})
}
