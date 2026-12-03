---
name: rdd-verify
description: Verify implementation under an approved Epic plan with the Epic's minimal tests and current criterion evidence.
---

# Verify approved work

Read `PROCESS.md`, the approved plan and its requirement, code and test Traces.
For each criterion, verify that every required TestCase has a current passing
`CriterionTestResult` linked to that criterion and a scoped source Trace. Record
actual direct outcomes with `modernpath evidence record`, or
`modernpath epics build record` after a delegated build, and read back the
current results and Traces. Revision differences and prior outcomes do not
determine proof applicability.

For each changed criterion, read its statement against its tests, also after a
fix that changed a test. A test that proves less than the criterion states is a
gap: close it under the TestCases of the approved plan before the independent
implementation review, or raise it with the approver. Check the build's table
of the criterion's clauses (`rdd-build`) where it has more than one clause or
qualifier: each clause has an assertion that observes it and a change that
breaks it. Check also that each state or mark the build added has an assertion
for how it is set and for each way it can end, and that each assumed default
that states a behavior has one. Check also the rows `rdd-build` asks for
whatever a criterion's number of clauses: each case a clause names, each value
of a parameter the code treats differently, each product function the diff
changes and each function re-routed under an unchanged criterion.

`ModernizationTestRun` and `ModernizationTestResult` are historical outcomes
captured with `modernpath modernization record` under a Modernization Release.
They do not satisfy, replace or invalidate current criterion proof or ordinary
readiness.

Run the Epic's minimal tests after cleanup (`PROCESS.md` §Minimal tests and the
full run): the TestCases of the changed criteria, mutation testing of the
changed code where the project instructions name a mutation tool, the project's
quick checks, and any check the plan names that the full run does not run. Do
not run the full suite here: it runs on the sprint pull request. Report runtime observations and limits. A run whose outcome depends on a language model is a measurement; report its result
without presenting it as a deterministic test outcome. Do not reconstruct results or mark skipped tests
as passing. Keep commands and output in PR notes, and name in the PR notes the commit your checks ran at and the tests they ran.
Check that each test whose result depends on where it runs ran once the way
the full run runs it (`rdd-build`), or that the PR notes say why it did not.
When a test that is not a test of the change fails in a local run, run it
alone and at the commit the build started from before you call it unrelated.
Report what those runs established and what they did not, with the same
suite's result in the full run beside them. Before you report a failing test
or a defect as a case a person already accepted, quote the acceptance from its
finding resolution or its Backlog record, and show that the sequence of events
that fails is the one the acceptance names. The same symptom after a different
sequence is a new defect: report it as one. When the acceptance is of a
difference, record a new difference instead (`rdd-modernize` §Differences).

Then read the Epic's link states (`constraints review show <id> --json`). For
each attestation-kind link, read the constraint's current text
(`constraints get <ref>`; its verification method, when written, says what
evidence it expects) and the code the requirement's traces name, and record
the session's attestation with
`constraints link attest <id> --file evidence.json --agent <slug>`: the model,
the HEAD the checks ran at, the files read, the rationale and a confidence
high, medium or low with its one line; the slug is the one the session uses
for its other `--agent` writes. For a measurement-kind link, record the value against
the target when the plan says how it is measured; otherwise report that it is
not measured. Never attest a test-kind link: its criteria prove it. A person's
attestation is theirs: on their words,
`constraints link attest <id> --file evidence.json --reason "USER:<date>: ..."`.
Nothing gates on evidence.

For existing behavior, verify the selected current facts without changing code or
fabricating failures. Route missing behavior or tests to normal development. A
material scope change requires an explicit return to planning and fresh approval.
Retest each published criterion whose approved meaning differed from its published
meaning after reapproval; its current proof was cleared on return to planning.
Finish evidence collection before independent implementation review. A material current criterion outcome change in review scope outdates the Epic review; an identical retry does not.
Changes to reviewed content, code or structural relationships require renewed review.

Do not claim completion here. Hand current results and limits to
`rdd-completion-review`, which reuses them; report a tooling gap if required evidence cannot be
stored or read back.

## Standalone small changes

For new standalone completion, retain one applicable same-System
`user_requirement_id`, `scenario_id` and `supporting_system_requirement_ids`,
or one nonblank `no_user_requirement_reason`. Verify the actual typed
relationships and current scenario and changed-SR proof. The no-UR reason
never waives criterion proof. Use focused RED/GREEN and proportional regressions.
Explicit human completion remains separate from implementation and evidence.

For published unowned content, use `requirements proposal save`, then discover
canonical IDs with selector-free `requirements proposal get`. After a stale
mutation, read the current proposal and reconcile before retrying. Select its
exact `proposal_id` and `proposal_generation` on each evidence operation and
approved DONE update. Retained accepted criteria reuse current proof read-only.
Ordinary reads show accepted content while the proposal is open. Cancellation
preserves it. Active Epic work stays on its approved Epic path.
After publication, use `requirements get <UUID> --kind user|system --version
<VERSION-UUID>` to inspect the immutable accepted snapshot. Missing historical
versions remain unavailable. Use `traces remove` only for a named outdated
implementation link with a valid replacement and an attributed reason.
