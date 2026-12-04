---
name: rdd-start
description: Enter a product-delivery session, confirm Epic scope or an explicit existing-behavior pass, and route work to the next needed phase. Use when starting, resuming, or asking what delivery work is active.
---

# Enter the delivery session

Read the consuming project's root instructions and `.modernpath/rdd/PROCESS.md`
(or this repository's `PROCESS.md`). Use the project's CLI for all process reads.

Before starting delivery work, follow the project's session preparation
instructions. If they provide a preparation command, run it from the connected
repository.

1. Determine whether the user explicitly requests changed behavior/tests or a
   pass limited to existing behavior. Do not infer this from the branch or
   worktree. For a small change, follow `PROCESS.md` §Small changes: state
   its scope and expected observation, then execute and retain RED/GREEN
   evidence linked to requirements, criteria and source/test Traces.
   Read or create the required records and check CLI capability before testing.
   No Epic or its approval steps below are required; separate human requirement
   completion still applies. Other
   changed behavior or tests use the Epic path. Explicit
   recording, verification or acceptance of existing behavior needs no
   implementation Epic.
2. For the Epic path, confirm the user-selected Epic by its ID. If none
   is selected, ask which one to work on. When the user selected an Initiative to
   draft from, read the live Initiative description with
   `initiative get <uuid> --json` before `epics create` with its `line_id`. Use
   it as the business and UX specification. Read the Epic, its latest saved plan, implementation approval,
   lifecycle, linked requirements, recent evidence and completion state.
   Read the Epic briefing first (`modernpath epics briefing <id>`);
   `PROCESS.md` §Planning and readiness says how to use its records and its
   leads.
   Read the planning contexts of the Epic's Release and Initiative with
   `epics get <id> --fields planning_contexts --json`; the Epic is planned and
   built within them. The handoff includes the live Initiative description.
   Read the System's Active Engineering
   Constraints at the same moment with `constraints list --state active`; the
   Epic is held to them as written, by ref and revision. Open each one the
   change may touch with `constraints get <ref>`; the Active text is the
   current revision, not the row text when a change is pending.
   Read each requirement's link state with `constraints review show <id>`:
   Never reviewed, Review proposed, Approved on <date> by <person>, or
   Outdated with its cause; while the System has Active constraints, a
   missing or outdated one holds the plan-ready gate until the person
   approves it.
   Before planning, read the Roadmap with `modernpath roadmap show`: it lists
   each Initiative with the Epics it covers. Note the context of the
   Initiative the Epic is linked to; the Epic's requirements share it.
   If a draft Epic has no requirements, or its requirements lack
   behavior coverage, criteria or planned code/test traces, route to
   `rdd-plan` before its first review. If already reviewed, present these gaps
   with that review for a human decision. If already approved with these gaps, surface
   the conflict for a human decision; do not silently edit approved content
   or treat plan-only checks as sufficient. If the human requests an active Epic
   return to planning, follow `PROCESS.md` §Returning to planning through the
   CLI with the explicit human decision and reason against current server state. Read back PROPOSED, withdrawn
   approval and released ownership before revising the draft. If unsupported,
   report the tooling gap; do not edit active records through another channel.
3. For an explicit existing-behavior pass, read the System and
   requirement IDs, current content, criteria, traces, evidence and ownership
   from the CLI. Route recording to `rdd-reverse-engineer`,
   verification to `rdd-reverse-engineer-verify`, or requested human
   acceptance to `rdd-reverse-engineer-accept`. Active Epic-owned requirements
   remain on the Epic path. If behavior or tests need to change, stop this
   route and classify the change under step 1.
4. If Epic implementation is not approved for the current saved content, route to
   `rdd-plan`, `rdd-cold-review` or `rdd-entry-review`, whichever is first
   incomplete. If a plan review already exists and awaits a human decision,
   route to `rdd-entry-review` with its findings and blockers, even if it failed
   or became stale. Resuming a session does not authorize another plan review
   or revision, except the full review before approval when it is due. Follow
   an explicit human request to revise or review again. Do not start
   implementation or test changes before approval.
5. If Epic implementation is approved, route to `rdd-build` or `rdd-verify` based
   on current evidence. If ready for delivery, route to
   `rdd-completion-review`.
6. If scope or acceptance changes while the Epic is PROPOSED, route back to
   planning before its first review. After review, present the change and wait
   for the human to direct a revision. Obtain human approval before implementation. Once implementation
   is approved, keep the active plan and owned requirements read-only until
   an explicit human return to planning is applied. Then require fresh review,
   implementation approval and verification. DONE uses a follow-up Epic.

If the CLI cannot read the current state, report the missing capability
through the project's tooling-gap channel. Do not recreate state from notes,
branches, local files or memory. Report the selected Epic, saved plan,
proposed content, approval state and evidence, or the selected System,
requirements and evidence for an existing-behavior pass, then identify the
next phase.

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
