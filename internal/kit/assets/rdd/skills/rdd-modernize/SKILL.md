---
name: rdd-modernize
description: Take a modernization through its stages, from recording the legacy requirements to closing the Release, and record how the legacy system behaves for each kept or changed legacy requirement. Use when an Initiative replaces part of a legacy system.
---

# Modernize a legacy system

This procedure gives the stages of a modernization and the steps an agent takes in each. Read the project's `AGENTS.md`, `.modernpath/rdd/AGENTS.md`, and `.modernpath/rdd/references/shared-gates.md` first, and look up command syntax on demand in the `Modernize a legacy system` row of section `Operation lookup` in the CLI reference. This procedure names no command: the commands are in the CLI reference.

## The stages

A modernization goes through five stages in order: Get ready, Plan Initiatives, Deliver an Initiative, Prove and accept, and Close the Release.

- In Get ready, reverse engineering records the legacy requirements with `rdd-reverse-engineer`.
- Plan Initiatives has no skill of its own. An Initiative that replaces part of the legacy system has a selection: keep, change and drop rows, a reason on each drop, and one row per legacy requirement for each System. An agent may propose a selection at volume, including a selection that has no Epic: read the context's selection, propose each keep/change/drop outcome with its reason, summarize it for the human, preview the proposed application through the CLI before requesting that person's word, and apply only their decision with agent attribution and read back the result.
- In Deliver an Initiative, the capture steps below come first, and each Epic then runs the shared Epic lifecycle (`rdd-epic-plan`, `rdd-epic-build`, `rdd-epic-complete`).
  - An Epic drafted from an Initiative that replaces part of the legacy system links each new requirement to the legacy requirement it modernizes with a `modernizes` trace in its saved plan. The platform admits that trace only for a keep or change decision of the Epic's own Initiative; a later Epic carries it unchanged or retires it by holding its source, and reverse engineering never records it. Changing `modernizes` traces on a saved plan outdates an existing plan review with `causes` naming `modernizes_trace` (checked as a review-of-the-change trace cause), whereas a selection change leaves the plan review current. Such an Epic's implementation approval waits until the business owner's agreement holds its Initiative unchanged; the agent reports the gate's blocker and asks the business owner rather than working around it. While no business owner is named, the agreement that counts is the latest one, which a member of the team gave, and the agent asks a member of the team.
  - In place, `rdd-proof-set` sets up the Release's Proof Set and its baseline before the first Epic changes anything.
  - In place, the plan takes the requirements it changes with their revised statements and links tests to kept requirements under their keep decisions, and the agent presents the kept requirements at risk with a fallback for each before asking for approval.
- Prove and accept and Close the Release have no skill of their own.

Stop where the business owner agrees the selection: the agent never agrees it. The business owner agrees it with the Now plan on the Roadmap. While no business owner is named, a member of the team agrees the Now plan. On the explicit word of the person who agrees, the agent records their agreement with the agreement command, after it shows them that command's dry run. The agent never agrees on its own. Tell the person what waits for that agreement, and continue only once it is recorded.

## Start the proof

Before the capture steps, do these three things in this order.

1. The agent commits the capture scripts to the legacy repository. A capture is a recording of the legacy system's behaviour, and the platform accepts a capture only when it was made at the reference revision: the commit of the legacy system that every proof compares against. So the scripts must be in the commit that becomes the reference revision. When the modernization goes onto a new system, the platform also accepts a capture made at a later commit of the legacy repository, if that commit is in its analysed history and the reference revision is in it too.
2. At that commit, the agent runs the legacy system's own tests and records their results under the Release with the capture command. The agent runs the command from a folder that is bound to the new system. When the modernization goes onto a new system, the agent also gives the command the path of the legacy checkout, so that the platform keeps the commit's message, author and date.
3. The agent asks a person on the team to choose that commit as the reference revision, on the Modernization tab of the Release page. On that person's explicit word, the agent instead records their choice with the reference revision command, after it shows them that command's dry run. The agent never chooses it.

When a legacy test fails at the newest commit of the legacy repository, the agent commits the scripts on a branch made from the last commit at which every legacy test passed, records the results at the commit on that branch that holds the scripts, and tells the person who chooses the reference revision that the commit is on that branch and why.

## The capture steps

A capture is a recording of the legacy system's behaviour, not the source capture the process removed. Record a capture only for a kept or changed legacy requirement whose proof needs one. A replay test in the new system runs the capture again and compares the new system's answer with it; its break test gives the replay an altered copy of the capture and passes when the replay reports the difference.

Record the legacy runs and the captures at a commit that is not a merge commit, because the platform's history of the legacy repository holds no merge commit, so it can place no later capture or legacy change against one.

### On the legacy system

1. Work from a folder bound to the legacy system: at the reference revision, or, onto a new system, at a later legacy revision for one requirement fixed on the legacy system; in place, at the reference revision before anything changes.
2. Capture where the legacy system's own tests run, on their test data and with their stand-ins for outside systems, never on production data.
3. Create one capture test case per requirement, trace it to its capture script and to the legacy files it exercises, and link it to the requirement with `relates`, never `verifies`.
4. Capture twice, naming the values that change on every run as masks before the second capture.
5. Write in the capture's procedure what it ran on: its starting data, its clock, the outside systems it stubbed with their recorded calls, and the class of the data, and where a stored capture lives when it stays outside the platform.

### Recording the capture

6. Record the second capture as the capture test case's run with the capture command, from a folder bound to the new system, which in place is the same folder, under the Release; the command passes when the two captures match. Give the capture test case's entry no criterion, because the platform takes such an entry only for a capture test case, and a capture test case that verifies a criterion stops being one. In place the folder holds the run's commit, so the command also sends the chain of commits the platform checks and keeps with the run; onto a new system the capture is recorded without a chain, and the command says so.
7. Link no capture that did not match, but tell the person. Read the capture back in the requirement's recording before you go on.

Each historical result has a TestCase Trace and the criterion Traces its entry names; a capture test case's result names none. Runs have no pre-registration or finalization lifecycle. Historical capture runs and modernization captures (`modernization record`) are separate history and never replace current criterion proof (`evidence record`, or `epics build record <id> --file <handoff>`) or ordinary readiness.

### On the new system

8. In the new system's repository, create the replay and its break test, and trace each to its files with `relates`: the replay to its test file, its stored capture, its masks and its data mapping.
9. Link both to the capture before either runs, so that the masks are named before the replay first fails. Work from a folder bound to the new system, check the links before you write them, and read them back.
10. When the capture runs again and the replay is linked to its newer passing result (a move), the platform clears the replay's current results, so run the replay and its break test again and record their results after the move. A replay keeps its break test's results when its link moves.

The replay and its break test are tests of an Epic of the Initiative. Plan them as tests of each criterion that the capture records, and of no other, in each requirement that proves the legacy requirement: onto a new system each new requirement that modernizes it, in place the legacy requirement itself, kept or changed. The capture records a criterion when the behaviour the criterion states is in the capture's recorded answers, so that the replay fails if the new system breaks it. A requirement reaches Compared or Screens compared only when the tests of each of its criteria include both, so when the capture does not record every criterion of such a requirement, tell the person that the legacy requirement can reach no level above Tests only. Keep the replay's first failing run in the pull request's notes, and record the passing outcomes of the replay and its break test with the evidence command as the current results of each criterion they are tests of.

## Differences

A difference is a place where the new system behaves differently from the legacy system on a kept or changed legacy requirement.

- Record a difference with the backlog command, as a gap of kind difference that names the kept or changed legacy requirement, what changed and the evidence.
- Never accept a difference: a person on the team accepts it by name on the Initiative's Proof tab, in their own words, and sets its classification and whether it changes stored values there. A difference that changes stored values or fails a write is fixed as a defect, never accepted.
- Before treating a build failure or failing test as an already-accepted case, confirm the acceptance matches the exact failing sequence; when the acceptance is of a difference (or a different sequence fails), record a new difference instead.
- Close a difference only by the done Epic that fixed it or by the merged pull request that fixed it, written PR #<number> or its address.
- In a mask added to a replay after its first failing run, cite an accepted difference by its reference, read in the Initiative's proof.

## Prove and accept

Once an Epic is done and its change is merged, prove the kept and changed requirements it took or replayed on the merged code, then record the domain expert's acceptance of the Initiative.

### Epic completion presentation and post-merge capture

When completing a Modernization Epic under `rdd-epic-complete`:

- During the Trace audit, verify `modernizes` links against the Initiative's modernization selection alongside the Epic's other Traces.
- Present **Modernization Release `completion_reads`** (informational, never blocking) alongside the completion presentation before asking for the completion answer: `revisions` (reference revision, baseline totals, captured runs, notice that no run counts until the Epic's merge commit is recorded and then only runs at or containing it count for requirements the Epic takes or reaches — an Epic reaches a requirement when its saved plan holds a `verifies` trace to it or its criterion — with Proof tab reasons in that tab's words), `kept_touched` (in-place kept requirements whose files changed, with newest replay results), and `suite_comparison` (in-place legacy tests vs reference revision; onto a new system, each replay vs its previous capture).
- After publication, merge, and recording the Epic's merge commit, capture every test of the criteria of each kept requirement in the Release's scope that `kept_touched` listed (replays and break tests included, all tests of one requirement in one run, respecting the 500-test / 50-criterion capture limit) following `### Prove` below. If the PR or merge commit is pending, hand off the pending capture and finish once recorded.

### Prove

- Record on the Epic the merge commit of the last pull request that carried the change, with the merge-commit command; recording it again replaces it.
- Run every test of the criteria of each kept or changed requirement the Epic took or replayed on the merged code, the replay and its break test among them.
- Capture their outcomes under the Release with the capture command, from a folder bound to the new system, in a full-depth checkout at the merge commit or at a commit that contains it, in runs of at most 50 criteria and 500 tests, all the tests of one requirement in the same run.
- Also capture every test of the criteria of each kept requirement in the Release's scope that the completion presentation listed as touched by the change, its replay and break test among them. Put all the tests of one requirement in one run, with the runs that prove the Epic's requirements, or in runs of their own when the capture's limits of 500 tests and 50 criteria in one run require it. A touched kept requirement outside the Release's scope (the legacy contexts the Release covers) is left out, because the capture refuses a whole run that holds one criterion outside it.
- In place, also run the steps of the Proof Set at that commit with `rdd-proof-set`.
- Read the Initiative's proof with the proof command.
- Record an acceptance of a lower level of proof, with the accept-lower-level command, only on the person's explicit word, with the person's own words as the USER: source and as the words, never from a template; otherwise ask the person to accept the lower level on the Initiative's Proof tab.

Only a run of the modernized system captured at the commit that merged the change, or at a commit whose verified chain of commits reaches it, counts, and only when it holds a passing result for every test of the requirement's criteria; the newest run that counts decides.

Until a run counts, the proof gives each row's reason in these words; each says what to do next:

- "waiting for a run captured after {Epic}": the Epic is in progress or in review; finish it, and once it is done record its merge commit.
- "waiting for the merge commit to be recorded on {Epic}": record the Epic's merge commit with the merge-commit command.
- "waiting for a run at the merge commit or later": capture a run at the merge commit or at a commit that contains it.
- "does not contain the change: this run's commit does not contain the merge commit of {Epic}": capture a run at a commit that contains the merge commit.
- "the commits sent with this run do not reach the merge commit of {Epic}; record a run at a commit that contains it, from a full-depth checkout": capture the run again from a full-depth checkout.
- "no chain of commits came with this run; record it again from a full-depth checkout": capture the run again from a full-depth checkout that holds its commit.
- "no result in the latest run captured after the change for {tests}": capture a run that holds every test of the requirement's criteria.
- "its test fails": fix the new system; when a replay fails because the new system behaves differently from the legacy system, record a difference.
- "no passing result": the criterion has no test, or a test of it neither passed nor failed; give it a test and capture a run in which it passes.
- "no run captured after the change yet": deliver the Epic whose saved plan takes or reaches the requirement.
- "not drafted yet": no Epic's saved plan takes or reaches the requirement yet.

A requirement that the done Epic only took, without a replay, reads Reviewed only when an implementation review of the Epic names its criteria and no run decides or the run lacks a passing result.

### Accept

- Refresh the Initiative's specs and open its acceptance report with the acceptance commands.
- Record each result only on the domain expert's word, with notes for Fail, Blocked and Not run.
- Sign the report off only with a USER: reference to the domain expert's decision as the source and their words as the note.
- A sign-off with a Fail on a requirement's spec raises a difference on each legacy requirement that the spec's requirement modernizes, with the notes as what changed, unless one that an earlier test raised for it is still open, deferred or routed; resolve it as the Differences section says.
- A sign-off with a Fail, Blocked or Not run on a requirement's spec leaves the Initiative not accepted. It becomes accepted only once a new report, opened with a new test, is signed off with every requirement passed. A Fail raises no second difference while one an earlier test of the same Initiative and Release raised for it is open, deferred or routed.
- When a spec moved after the sign-off, open a new report with a new test.

Stop where the domain expert accepts the Initiative and where a person accepts a difference: the agent records neither on its own. Tell the person what waits for them, and continue only once it is recorded.

## Close the Release

An Initiative stays in its stored Release. When a Modernization Release closes, a close continues a partly done Initiative in a linked Initiative of the next Modernization Release: a partly done Initiative has a done Epic in the closing Release or continues another, and the linked Initiative takes the Epics carried to that Release and the decisions that are not yet proved. A close is refused when no Release can take them. In place, a green required step of the Proof Set that covers a kept requirement settles it at the close, unless an unfinished Epic that goes on still needs it.

Outside an Epic, one more human act ends published behavior: the close of an active in-place Modernization Release, by the person who closes it, sets to `OBSOLETE` each published requirement that an Initiative of that Release, done apart from proof when the close plan is read, dropped, unless active work owns it, a small change is open for it or it is unfinished work of that Release. The close page lists each one before the close, and the close is refused unless its request names each one. The close raises each one's revision once and keeps an immutable version of kind `release_close` with that person, the time and the drop's reason.
