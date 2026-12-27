---
name: rdd-epic-build
description: Implement an approved Epic red-first, run verification checks after cleanup, attest approved constraint links, push passing commits, and triage build or check failures.
---

# Build and verify an approved Epic

Read `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md`, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. This skill implements an approved Epic (`IN_PROGRESS`), runs its minimal tests and required checks, records link evidence, keeps commits ready under project Git rules, and routes discoveries or check failures. Never edit product code or executable tests before reading back recorded human implementation approval. Only approved Epic work runs here; to classify non-Epic work or another lane, use `rdd-start`.

## Prepare approved scope

1. Read back the current implementation approval, approved plan, requirement identities, criteria, TestCases, Traces, and exclusive ownership. The approved plan and owned requirements are read-only while `IN_PROGRESS` or `IN_REVIEW`.
2. Read the Release and Initiative planning contexts (`epics get <id> --fields planning_contexts --json`), Active Engineering Constraints of the System and its Workspace (`constraints list --state active`, opening touched ones with `constraints get <ref>`; Active text is `current_revision`), `changes_since_approval` (`epics gates presentation <id> --json`), the live Initiative description, and plan-review build notes left to the build.
   - Tell the approver about any planning-context changes the plan did not account for, take open Release/Initiative questions to the human (continuing independent work), and keep to Active constraints as written.
3. **Existing-behavior Epic:** If the approved plan explicitly declares existing-behavior verification, do not change product or test code or fabricate RED. Run only required tests lacking applicable passing proof (once per distinct test), record actual outcomes, read back results and Traces, note the tested commit and tests in the build summary, and proceed to `rdd-epic-complete`.
4. **Removal scope:** For retirement targets, retain required project checks and checks of affected retained behavior without manufacturing proof of behavior being retired.
5. **Scope conflict:** If existing behavior contradicts an approved outcome or scope/acceptance must change, disclose the conflict and wait for the human's explicit decision to return to planning (`rdd-epic-plan`; the member recording the return must hold every affected active requirement's write lock).

## Build red-first in slices

Build on a clean branch under project Git rules (`AGENTS.md` defines branch roles and verification), following `.modernpath/rdd/references/shared-gates.md` §Shared verification and evidence rules. Do not push the Epic's commits before its minimal tests pass. Never disable or weaken tests to get past a project check. Rely on existing test infrastructure and conform with existing testing patterns.

### Red-first implementation loop

For each changed clause:

1. Write or select a focused assertion and run it before implementation. Confirm the expected assertion failure (compile, setup, or unrelated failures are not RED). Keep a record of the assertion, command, and observed failure.
2. Implement the smallest passing change. Run focused tests and the project's quick checks. Preserve security, authorization, tenant isolation, and atomic data integrity from the first slice.
3. **Stale code Trace:** When an implementation Trace of one of the Epic's requirements points to code that is gone or is marked stale, and the approved plan names it neither in `traces` nor in `remove_traces`, the work-lock holder removes it with `traces remove <TRACE-UUID> --requirement <UUID> --kind user|system --reason <REASON>`; no return to planning and no replacement Trace is needed. A Trace that is not stale or that the plan names is refused with `trace_removal_needs_planning`: the plan's removals happen at completion, and any other removal needs a return to planning.

### Verify test strength and coverage

1. **Test strength:** After a test passes, verify strength by making a brief hand-made behavioral break to implemented code, confirming the test fails, removing the break before committing, and rerunning without recording the broken run. Strengthen any weak test under its `TestCase` or raise it with the approver.
2. **Clause and diff coverage:** Ensure every changed criterion clause, edge case, state transition, recorded planning assumption, and changed product function is exercised by assertions before wrapping up the build (also after any post-review fix). Re-test criteria whose proof was cleared on a return to planning after reapproval.

### Other Epics' tests and compatibility

1. **Other Epics' tests:** Do not change a test of another Epic that the plan does not list as changed: stop and raise it with the approver.
   - When you stop at such a test because the change makes it fail, report the test, its file, and its `TestCase` (if named) with the failing outcome.
   - Find each stored criterion that test verifies (`traces list`) and record the failing outcome for it at once, so that the store does not keep showing an earlier pass. If the server refuses because another member holds that requirement, tell that member and the approver which test fails and why, and record nothing for it.
   - Record the test as passing again only after the approver's decision is carried out and the test has run again.
2. **Compatibility and user-flow checks:** Check backward compatibility and migration/rollout ordering when changing external contracts or schemas. If the user flow fails while lower-level or component tests pass, keep the user requirement open, diagnose the failing flow, and record its actual result while retaining applicable lower-level results.

### Record build proof

1. Record actual current criterion/`TestCase` outcomes (`evidence record`, or `epics build record <id> --file <handoff>` with `--dry-run` first when bulk-recording from test result files); the answer holds the stored `CriterionTestResults` and Traces and counts as the read-back, and the build record's `next_gate` says what the completion-review gate still misses, per `.modernpath/rdd/references/shared-gates.md` §Shared verification and evidence rules.

## Run verification checks, attest links, and integrate changes

### Clean up, run minimal tests, and isolate unrelated failures

1. Clean up and inspect every changed criterion's statement against its assertions before review; close any coverage gap under the plan's `TestCase`s or raise it with the approver.
2. Run the Epic's **minimal tests** after cleanup:
   - `TestCase`s of the changed criteria (unit-level first, integration-level where the boundary requires it);
   - the project's named quick checks (run them locally even when CI also runs them);
   - any check the plan names that the full run does not run.
   - Run or trigger the required full verification suite under root `AGENTS.md` when code or tests changed (via CI or the project's full-run command, unless the active execution lane explicitly coordinates full verification on a combined pull request). Reuse a current passing result only when build notes name its owning tests and tested commit, the branch was not rebased since, and the owning app/package, dependencies, lockfiles, and config did not change (`git diff --name-only <commit>` and `git status --porcelain`).
3. **Unrelated local failures and prior acceptances:**
   - When a test that is not a test of the change fails in a local run, run it alone and at the commit the build started from before you call it unrelated; report what those runs established and what they did not, with the same suite's result in the full run beside them.
   - Before you report a failing test or a defect as a case a person already accepted, quote the acceptance from its finding resolution or its Backlog record, and show that the sequence of events that fails is the one the acceptance names. The same symptom after a different sequence is a new defect: report it as one.
4. Record actual current criterion outcomes (the answer is the read-back of results and Traces; read `next_gate` instead of a gate check), treat model-dependent runs as reported measurements (never gates), and note tested commit, commands, outputs, and limits in the build summary.

### Attest approved constraint links

1. **Record link evidence:** Then read the Epic's link states (`constraints review show <id> --json`).
   - For each attestation-kind link, read the constraint's current text (`constraints get <ref>`; its verification method, when written, says what evidence it expects) and the code the requirement's traces name, and record the session's attestation with `constraints link attest <id> --file evidence.json --agent <slug>`: the model, the HEAD the checks ran at, the files read, the rationale and a confidence high, medium or low with its one line; the slug is the one the session uses for its other `--agent` writes.
   - Refresh that attestation when a post-review fix changes traced files or `HEAD`, so `HEAD`, files read, and rationale reflect the final delivered code.
   - For a measurement-kind link, record the value against the target when the plan says how it is measured; otherwise report that it is not measured.
   - Never attest a test-kind link: its criteria prove it.
   - A person's attestation is theirs: on their words, `constraints link attest <id> --file evidence.json --reason "USER:<date>: ..."`. Nothing gates on evidence.

### Keep the branch current

1. Once minimal tests pass, push the Epic's commits under project Git rules and ensure required full verification runs when code or tests changed.
   - If the target or release branch moved before pushing and integrating it causes no conflict in the Epic's files, integrate it and rerun affected deterministic checks without returning to planning; a conflict changing behavior or scope requires returning to planning (`rdd-epic-plan`).

## Triage build discoveries and full-run failures

- **Defect within approved scope:** Fix red-first inside this Epic, push when the red-first test and quick checks pass, and update current outcomes.
- **Full-run failure:** Keep the link to its output.
  1. If project instructions list it as a **known flake**, rerun it alone three times; when all three pass, record the note and rerun the failed part of the full run (or whole run if indivisible) — the full run has not passed until every part passes on the same commit.
  2. Otherwise it is a **defect**:
     - Caused by this Epic or another non-`DONE` Epic on the same pull request: fix red-first under the responsible Epic.
     - Owned by another non-`DONE` approved Epic: report it as a blocker naming that Epic as owner; do not fix it outside that Epic.
     - Caused by a `DONE` Epic, or already failing on the release branch tip with no approved Epic owning it: file a discovery or handle as a separate standalone fix outside this Epic once authorized through `rdd-start` without expanding this Epic's scope. A fix that changes a published requirement/criterion or is not narrow needs its own (or follow-up) Epic.
- **Out-of-scope work or external blockers:** Disclose with owner and next action; never silently widen Epic scope or invent a local record.
- Once minimal tests pass and (where code or tests changed) required full verification passes, proceed to `rdd-epic-complete`.
