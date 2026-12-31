---
name: rdd-start
description: Enter a product-delivery session, confirm scope and current authority, and route work to the right workflow skill. Use when starting, resuming, or asking what delivery work is active.
---

# Enter the delivery session

Read the consuming project's root `AGENTS.md`, `.modernpath/rdd/AGENTS.md`, and `.modernpath/rdd/references/shared-gates.md`, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. Run the project's session preparation command (such as `modernpath prepare`) from the connected repository before starting delivery work. When it prints a `Git:` line (the folder is not a Git checkout, or Git is not available), repeat that line once in the session report: branch, pull request and merge steps cannot run there, and never describe a local check as CI, a merge or a deployment.

Meta-work (repository layout, build/review tooling, CI, deployment identity, or agent instructions that do not change customer-visible behavior) ends this route without creating delivery records; explain why the product loop does not apply.

New Epics and requirements start in Draft. Propose with `modernpath epics propose <id>` to move the Draft Epic and its Draft plan requirements to Proposed. Planning commands accept Draft, Proposed or In planning. A small change starts from Draft or Proposed. Entry approval makes an Epic Ready for implementation with nobody assigned. Start building with `modernpath epics start-building <id>` to take the work. Hand back with `modernpath epics hand-back <id>` to release the assignment and return to Ready for implementation.

## Classify scope and read authority

Do not infer scope from a branch, worktree, latest activity, changed files, or a search result. Choosing work creates no selection record or Epic lock (requirement ownership is acquired by implementation approval).

1. **Small change lane (narrow standalone behavior/test change without an Epic):** Identify the affected requirements, narrow code/test boundary, expected observation, and completion capability. Read accepted requirements with `requirements get` and any open proposal with `requirements proposal get` (noting `proposal_generation`). Identify the same-System user outcome (`user_requirement_id`, `scenario_id`, `supporting_system_requirement_ids`) or `no_user_requirement_reason` (which never waives criterion proof). Route to `rdd-small-change` (including post-merge discovery closure for a completed small change with a pending discovery). Session entry is read-only and never runs tests or approves completion.
2. **Delivery lane & shared Epic lifecycle (`DRAFT` / `PROPOSED` / `IN_PLANNING` / `READY_FOR_IMPLEMENTATION` / `IN_PROGRESS` / `IN_REVIEW` / `DONE` Epics):**
   - For a new Epic from a selected Initiative, read `initiative get <uuid> --json` before `epics create` with its `line_id` and carry the live Initiative description into planning.
   - For an existing Epic, use the human-selected Epic ID (or ask which Epic to work on). Read the Epic, its latest saved plan, implementation approval, lifecycle, linked delivery requirements and retirement targets, recent evidence, and completion state. Read the Epic briefing first (`modernpath epics briefing <id>`); `rdd-epic-plan` says how to use its records and its leads.
   - Read Release and Initiative planning contexts (`epics get <id> --fields planning_contexts --json`), Active Engineering Constraints of the System and its Workspace (`constraints list --state active`, opening touched ones with `constraints get <ref>` — Active text is `current_revision`), each requirement's link state (`constraints review show <id>`: Never reviewed, Review proposed, Approved on `<date>` by `<person>`, or Outdated with cause), and before planning the Roadmap (`modernpath roadmap show`) to note the Initiative's bounded context.
3. **Modernization and Autopilot lanes:**
   - Legacy modernization runs in `rdd-modernize` (layering stages, captures, replays, differences, `completion_reads`, proof, and Release close around `rdd-reverse-engineer` and the shared Epic lifecycle).
   - A bounded sprint under an explicit human autopilot grant runs in `rdd-autopilot` (layering sprint branch/single PR, deferred full verification, and reversible defaults around the shared Epic lifecycle and narrow release-tip fixes).
4. **Existing-behavior pass and cross-cutting tasks (no behavior or test changes):**
   - Read the System and requirement IDs, current content, criteria, Traces, evidence, and ownership through the CLI. Active Epic-owned requirements stay on the Epic path; if behavior or tests need to change, classify under step 1, 2, or 3.
   - Route authoring a Proposed Engineering Constraint to `rdd-constraint` and chat-only PR review to `rdd-pr-review`.
   - Route the setup, baseline and runs of a Release's Proof Set to `rdd-proof-set`.

## Route to the right skill

Run `modernpath requirements list --without-epic` to find requirements in no Epic that are outside small changes. Reverse-engineered requirements stay outside Epics and are excluded from this list.

- **Small change lane:** Route to `rdd-small-change`.
- **Modernization lane:** Route to `rdd-modernize` (or to `rdd-epic-plan` / `rdd-epic-build` / `rdd-epic-complete` under it for an Initiative Epic once captures are ready).
- **Autopilot lane:** Route to `rdd-autopilot` (which runs `rdd-epic-plan`, `rdd-epic-build`, and `rdd-epic-complete` under the grant).
- **Delivery lane (and shared Epic lifecycle):**
  - **Epic — `DRAFT`, `PROPOSED` or `IN_PLANNING` (unapproved):** Route to `rdd-epic-plan`. If a plan review already exists (even if failed or stale), present it for the human's decision rather than revising or commissioning another review (except the automatic full review before approval when due). When the human has asked to update or revise the plan, apply the revision and run its independent plan review without pausing after saving to ask whether to review again. Do not start code or test changes before reading back recorded implementation approval.
  - **Epic — `READY_FOR_IMPLEMENTATION`:** Route to `rdd-epic-build` for pickup when the developer starts the work.
  - **Epic — `BLOCKED` or `DEFERRED`:** Read the suspension reason and resume with `epics resume <id>` when authorized. Route by the restored state.
  - **Epic — `IN_PROGRESS`:** Route to `rdd-epic-build` (or `rdd-epic-complete` when minimal tests and the required full run have already passed). If approved scope or acceptance must change, surface the conflict and obtain the human's explicit decision to return to planning in `rdd-epic-plan` without editing approved content in place.
  - **Epic — `IN_REVIEW` or `DONE`:** Route to `rdd-epic-complete` (explicit human completion approval is mandatory to move `IN_REVIEW` to `DONE`; this skill also covers human not-yet return to implementation and post-publication record closure). `DONE` stays closed; changed work needs a follow-up Epic.
- **Existing-behavior pass & supporting tasks:** Route to `rdd-reverse-engineer` (record), `rdd-reverse-engineer-verify` (verify), `rdd-reverse-engineer-accept` (human acceptance), `rdd-constraint`, `rdd-proof-set`, or `rdd-pr-review`.

If the CLI cannot read current state, report the tooling gap through the project's channel — never recreate state from notes, branches, local files, or memory. Report the inspected Epic or requirements, approval and evidence state, and the next skill.
