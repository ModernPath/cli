---
name: rdd-epic-plan
description: Discover existing context and codebase documentation, design and save a reviewable Epic implementation plan, offer constraint linking on request, run independent plan review, obtain human implementation approval, and handle revisions, retirements, and return to planning.
---

# Plan an Epic and obtain implementation approval

Read `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md`, and look up command formats and CLI flags in `.modernpath/cli-reference.md` as needed. This skill owns generic Epic discovery, technical planning, constraint review, independent plan review, human entry review, retirement planning, and return to planning. Do not edit product code or executable tests during planning. Only planned Epic work runs here; to classify non-Epic work or another lane, use `rdd-start`.

New Epics and requirements start in Draft. Propose with `modernpath epics propose <id>` to move the Draft Epic and its Draft plan requirements to Proposed. Planning commands accept Draft, Proposed or In planning. A requirement outside an Epic can start from Draft or Proposed. Entry approval makes an Epic Ready for implementation with nobody assigned. Start building with `modernpath epics start-building <id>` to take the work. Hand back with `modernpath epics hand-back <id>` to release the assignment and return to Ready for implementation.

## Establish scope, existing context, and reconnaissance

### Confirm Epic, briefing, Roadmap, and planning contexts

1. Confirm the exact Epic ID, lifecycle, and intended outcome. Read the Epic briefing first (`modernpath epics briefing <id>`).
   - Draft or revise a plan while the Epic is Draft, Proposed or In planning. Use `epics start-planning <id>` to pick up a Draft or Proposed Epic and become its planner. Saving a Draft keeps it Draft. Saving a Proposed Epic moves it to In planning. Hand back planning with `epics hand-back <id>` to return to Proposed and keep the plan.
   - When creating a new Epic from a selected Initiative, read `initiative get <uuid> --json` before `epics create` with its `line_id` and use the live Initiative description as the business and UX specification.
2. Read the Roadmap (`modernpath roadmap show`), which lists each Initiative with the Epics it covers.
   - Place the Epic's requirements in the context of its linked Initiative and name in the plan any requirement that falls outside it.
   - For any Roadmap change, preview with `roadmap apply --dry-run`, show what it changes, obtain the human's decision, apply with `--agent`, and read back.
3. Read the Release and Initiative planning contexts (`epics get <id> --fields planning_contexts --json`) and the Active Engineering Constraints of the System and its Workspace (`constraints list --state active`, opening touched ones with `constraints get <ref>`; the Active text is `current_revision`, not a pending edit).
   - Both System (`scope: system`) and Workspace (`scope: workspace`) constraints apply as written; no System rule overrides a Workspace rule unless its own text says so.
   - Name touched constraints by `EC-<number>` in reconnaissance; a conflict with one is a question for the human.
   - **Planning-context locks:** A Release or Initiative planning context locks when the business owner agrees the Now plan on the Roadmap and on first approval of an Epic reading it (an empty context stays unlocked). While no business owner is named, the agreement of the Now plan by a member of the team locks a planning context in the same way. Nobody can edit a locked planning context until a team member reopens it with a reason on the Release/Initiative page or with `modernpath roadmap open-for-change` (which reopens the Now plan agreement and shows the reason on the Roadmap; approving another Epic does not re-lock an opened context until the next agreement).
4. **Use the Epic briefing for reconnaissance:** Before reconnaissance, read the Epic briefing (`modernpath epics briefing <id>`), and read it again with `--path` for each file once you know which files the change touches.
   - Its records (`files`, `traces`, `epics`, `impact_assessment`, `planning_contexts`, `engineering_constraints`) are process records: for the files it lists they give the active traces that the process-records area asks for, and the `Reconnaissance` section cites the briefing for them.
   - Its `leads` are places to read, found by similarity: a lead is not scope, not a trace and not a fact, and nothing goes into the plan from a lead before you have read the code it points at.
   - When `traces_truncated` is true, read again with fewer paths. The Epic's own files are part of every read, so when it stays true, read the traces of the file of the last listed trace and of each file after it in `files` with `modernpath traces list --entity-type source_file --entity-id <file id>`, following `--cursor`. When `files_truncated` is true, `files` holds only the first 500 records and the briefing does not cover the rest.
   - A server without the read is a tooling gap, and the reads of the areas stay as they are.

### Consult `.modernpath/` documentation and verify touched areas in code

5. **Consult `.modernpath/` Knowledge Core and existing project materials first:** Before searching files cold, use `mp-knowledge-search` (the local export under `.modernpath/<system-slug>/`: `README.md`, `architecture/`, `datamodel/`, `patterns/`, `BLUEPRINT.md`; or `modernpath docs sync`, `search`, `read-doc`, and `ask` when missing or stale), existing architecture docs and ADRs, and `requirements search` / `epics search` to locate affected subsystems, patterns, schemas, and reusable requirements. Treat generated docs, `leads`, specifications, and valid Traces as navigational pointers—verify every cited claim in actual code before recording it. An approved handoff or specification is a source, not an answer to every question — read it for cases it leaves open (failures, authority, done conditions) and ask the human.
6. **Verify touched code and write `Reconnaissance`:** Read the code, schemas, config, tests, and stored Traces (`traces list` and the review bundle) for each area the change touches (starting from `.modernpath/<system-slug>/` and project root `AGENTS.md`):
   - **Interfaces & contracts:** public endpoints, CLI commands, events, schemas, serializers, UI views, or docs where inputs or outputs cross boundaries;
   - **Data, concurrency & jobs:** tables, columns, indexes, migrations, database upgrade paths, locks, transactions, scheduled jobs, cron, or background workers;
   - **Shared mechanisms, config & dependencies:** authorization, tenant isolation, env/config flags, runtime limits, external APIs, and third-party libraries;
   - **Existing behavior & tests:** stored requirements, existing test suites, repository checks, and other Epics' tests or whole-body comparisons affected by changed behavior or shared interfaces.
   - Write a `Reconnaissance` section naming the commit read once, the Knowledge Core or project docs used (`DOC:`), existing patterns/components/requirements reused, and each verified code entry by file and function or module (no line numbers in the saved plan; line numbers stay allowed in review findings and working notes).

## Resolve questions and write the technical plan

### Collect answers and store decisions

1. Before asking the human a product question, check recorded human decisions (including Release or Initiative planning-context decisions — ask only if they disagree), published requirements, existing system docs, and any legacy system. Name settled sources in the plan rather than re-asking; ask remaining open questions (conflicts, scope boundaries, new user-visible labels/terms, failure/edge cases, compatibility) together before drafting (if prompt capacity is bounded, ask scope-deciding questions first).
2. **Declared decisions and Planning interpretations (`shared_context`):** Store each human answer the plan depends on as a declared decision with a one-line title naming the choice, alternatives in `options` (recommended marked), and background in the question text; list its id in `plan.verification.decisions` and record the answer with its `USER:` source (`epics gates declare-decision` and `epics gates decision`). Refer to it in the plan body by title without quoting answers. Record planning interpretations as assumptions in `shared_context` (`epics update` — `shared_context` does not lock and is omitted from the review bundle). If a human answer adds a new mechanism, repeat reconnaissance for it before writing it in.

### Write the plan body, requirements, and obligations

For discovery, run `modernpath requirements list --without-epic`. Add each relevant requirement to the plan. Create a user requirement with `modernpath requirements create --kind user --epic <id> --file <file>`. Keep the membership in the next plan save by including its kind and UUID. Entry approval needs at least one system requirement and an active criterion on every requirement. A retire-only plan is exempt from the count.

1. **Plan body structure (technical specification for implementation):** State what is true of the plan now (no revision history, change marks, size history, delivered backlog IDs, or quoted answers) so an AI builder or reviewer can understand and implement the design directly:
   - **Outcome, scope & deferrals:** Plain-language summary of what changes, why, exclusions, and named Backlog records for work left for later (confirm each named deferred Backlog record exists and matches the plan).
   - **Existing context (`Reconnaissance`):** Verified code paths, reused patterns/components/requirements, authoritative sources, `EC-<number>` constraints, and declared decision titles.
   - **Change surface (explicit per-area summary; note `none` where untouched):**
     - *Features added or modified* (concise summary aligned with proposed URs and SRs);
     - *Database & schema changes* (new or modified tables, columns, indexes, migrations, upgrade path);
     - *Public interfaces* (new or modified endpoints, CLI commands, events, schemas, or UI flows);
     - *Scheduled jobs & background workers* (new or modified cron jobs, queues, async workers);
     - *Configuration & environment* (new or changed env vars, secrets, feature or config flags);
     - *External dependencies* (new external services, APIs, or third-party libraries);
     - *Deletions, deprecations & affected external artifacts* (retired URs/SRs via `retire`/`remove_traces`, removed code/config/interfaces, and external docs, published requirements, or other Epics' tests that need updates).
   - **Design mechanics & risks:** Core architecture, state transitions, concurrency/transaction/error-handling rules, backward/forward compatibility constraints, regression boundary, and security/isolation/scale risks, plus exact proposed requirements, criteria, and traces.
2. **Criteria and obligations:** Write criteria as observable behavior and gate only on deterministic tests. State what a test observes rather than internal wiring, and note expected RED only where the criterion does not make it plain. Model-dependent runs are measurements run near the end and reported, never RED/GREEN obligations; prompt and model tuning is research outside Epic gates. Unchanged behavior needs no return to planning merely for a wording change. Prepare or reuse `TestCase`s before review, rely on existing test infrastructure and conform with existing testing patterns, declare every active criterion as a verification obligation (`test_case_id`, boundary, `changed` flag, author context, decisions), follow [retirement](references/retirement.md) for `retire` and `remove_traces`, and set the explicit existing-behavior verification declaration when applicable.
3. **Pre-save checks:** Before first review and before saving revisions:
   - verify every design claim cites code read (`file` + `function/module`) and each external document/requirement made untrue or other-Epic test changed is named with what updates it;
   - verify every criterion covers its normal, boundary, empty, and failure cases deterministically (keeping any case/state tables in working notes, not the plan body), with canonical acceptance rules held in the criteria;
   - check the character count of the saved plan body plus added/changed criteria: above ~25,000 (or >15 criteria as a split signal), tell the human its size in the presentation (not in the plan body) and ask whether to split or keep whole as a declared decision.

## Save the plan and route records

### Impact assessment, deferred backlog items, and saving

1. Record the Epic's impact assessment while the Epic is Draft, Proposed or In planning, before the plan save: one finding for each published requirement, test case or code file that the change alters, replaces or removes, with what the plan proposes to do with it (`modernpath epics impact add <id> --file`). The Epic briefing and the review bundle show the assessment as stored. A missing impact assessment blocks nothing.
2. Before the plan save, give each piece of work the plan leaves for later, not each exclusion, a Backlog record, and name it by what it holds in the deferred-item section of the plan body.
   - Carry into the plan each answer the human gave while the plan was being written.
   - Read each record the plan names as the home of deferred work or of a correction, and make it agree with the plan: it holds that work in words and does not propose what the plan withdrew.
3. Save the plan through the CLI and read back exact saved content. Use the CLI to mark each backlog, gap, or tooling record the plan delivers as routed to the Epic (`ROUTED to <epic id>`, `disposition_ref: "USER:<date>:plan-save"`); the `backlog update` answer holds the routing and counts as its read-back (repeat when a later save adds one; read disposition from the server, never list delivered records in the plan body). Record answers to declared decisions and inspect read-only phase readiness to fix structural blockers before fetching the review bundle.

### Owned requirements and optional constraint links

1. When the plan changes a requirement that another Epic owns, request its first review only after that Epic's completion, unless the human chooses an earlier review. The implementation gate refuses the plan while the other Epic owns the requirement (`requirement_owned`).
   - After that completion, read the published requirement again and bring the plan's proposed content up to date before you request the review: this plan's completion publishes the requirement as the plan holds it, so a stale plan would undo the other Epic's changes to its fields and retire the criteria that Epic added.
2. When the System or Workspace has Active Engineering Constraints, check the plan against the current rules and cite the ones it touches before requesting independent cold review. Linking them to requirements is optional. During planning, edits and resaves, do not initiate a link review, suggest links, ask for approval or record empty approvals. Missing, proposed and outdated link states never block independent review or implementation approval.
3. Review links only when the person explicitly asks. For a saved plan with Active constraints, record requested proposals and gaps with `constraints review record <id> --file run.json` and show `constraints review show <id>`. Only on the person's explicit approval, submit the requirements they chose with `constraints link approve <id> --file approve.json --reason "USER:<date>: ..."`. Include only those requirements and all links to keep for each. An empty list retires that requirement's links and requires a deliberate decision. A request to review links does not authorize approval.

## Independent plan review and revisions

### Fetch bundle, track cap, review, and record

1. Fetch the review bundle with `--phase plan-ready` (for a round, see [initiative rounds](references/initiative-rounds.md)).
   - Confirm it carries every linked TestCase title and Release/Initiative planning contexts; supply any missing piece via `test-cases get` or `epics get --fields planning_contexts`, record its source in the review inputs, and report missing pieces as a tooling gap.
   - Include also the Epic's own planning context (`epics get <epic-id> --fields shared_context --json`), which the bundle does not carry.
   - Check on the store that each Backlog record the plan names for work it leaves for later exists before requesting review.
2. Count plan reviews in this planning cycle (`reviews` with `phase == "plan"`). A cycle has a cap of three plan reviews (the full review before approval is one of the three, leaving room for the first review, the review of one revision, and the full review before approval — do not count on a second revision inside the cap).
   - Only the human's choice for this plan, made at this time, starts a revision after a failed review or a plan review beyond the cap (any standing grant, an answer about other plans or later reviews in general, and a prior direction are not that choice). When the human instructs you to update or revise this plan, that choice includes running and recording the resulting independent plan review (including beyond the cap); do not pause after saving to ask permission to review again.
3. Run an independent read-only review from a context separate from the author using the retained bundle, source access, and the checklist below (no file edits, store writes, test/build runs, Git writes, or network calls; read only supplied inputs and local sources). First review of a cycle is a full review; later reviews follow [review of the change](references/review-of-the-change.md), including the automatic full review before approval when due. Return one review for the human-decision handoff in `rdd-epic-plan`, then hand the plan, verdict, and all findings to the human; do not request an automatic revision or another review to obtain PASS (the full review before approval is not a review to obtain PASS).
4. Record the returned verdict, coverage, findings, and reason (keeping its opening words verbatim, without uploading a presentation) and run the `plan-ready` gate check once.
   - When a review confirms that a finding of an earlier review is fixed, record that finding's resolution when you record the review, not when the completion gate finds it missing (it records what the review found, not a decision for the human).
   - Keep review results out of the saved plan body — that includes the `Notes not restated:` line that ends the reason of a later review (it is part of the review you record; do not record those notes again as findings).
   - Follow `.modernpath/rdd/references/shared-gates.md` §Shared gates, constraints, and record closure for independent read-only review boundaries and `EC-<number>` handling.
   - If a review of the change passed and made the full review before approval due, obtain and record it before presenting to the human; otherwise never revise or request another review before the human decides.

### Plan review checklist

Check the selected Epic, exact saved plan and proposed requirement content, relevant human decisions, sources, outcome, scope, exclusions, change surface, requirement identities, criteria, and traces against authoritative product sources and actual code. Verify source claims by reading code (a Trace's existence does not establish support). For a review of the change, read what [review of the change](references/review-of-the-change.md) lists for each cause and apply this method to that text.

- **Bundle constraints and link states:** Read the bundle's `engineering_constraints` (the System's and Workspace's Active Engineering Constraints: ref, revision, title, statement, rationale, and verification method) beside the planning contexts and hold the plan to them as written (the PR-review read belongs to `rdd-pr-review` and is outside this review). Read `link_states` beside `engineering_constraints` (one row per requirement with its link state — never_run, proposed, approved, outdated with causes — and approved links; link state alone warrants no finding, note or request for approval). Cite a constraint finding as `EC-<number>` with the revision read and say what the plan does against it; a finding whose only ground is a constraint is recorded with severity `note` (information, not a verdict, and blocks no gate). Name any part the server omitted from the bundle (such as TestCase titles or planning contexts) once under limitations without raising a finding for its absence.
- **Evaluation order:** Sample citations rather than confirming every one mechanically, and focus in order on:
  1. **Specification completeness:** Are rules in criteria deterministic and unambiguous so two builders implement the same behavior? Do plan body, requirements, criteria, and `TestCase` titles align with human decisions and origin intent, and does every actor/system get the needed behavior?
  2. **System consequences:** Existing persisted state, downstream gate/lifecycle readers, existing helper/rule functions in code, naming/matching collisions, largest inputs, retry/dry-run/locks/audit, and backward/forward compatibility across versions or empty inputs.
  3. **Verification readiness:** Each expected RED fails on its assertion at first commit, refusals name clear outcomes/errors, and planned tests exercise changed behavior using existing test infrastructure.
- **Reconnaissance and impact:** Sample `Reconnaissance` entries against code (a missing entry for a touched area is a note). Read the bundle's `impact_assessment`: a finding it contradicts, or a published requirement, test case, or file the plan changes without an impact entry, is a note.

### Materiality, notes, and finding format

- **Materiality vs non-blocking notes:** A plan finding is material when the plan would ship or publish wrong behavior or wrong requirement content, break data integrity, a contract, or traceability, mislead a person at a human gate, or omit a mechanism/deferred home for a promised rule; state the wrong outcome in each material finding (otherwise record it as a note). Anything else is a note or closing observation—including test wiring/grouping details settled by build/tests, unless no planned test or check would catch a wrong implementation (`build` note naming the weak test; an expected RED that won't fail is material).
- **Note classification (`requirement text` vs `build`):** Classify every non-blocking note as `requirement text` (false published content, changed promised behavior, or shared/generated files; put to the human) or `build` (test detail, plan wording, or disclosure that changes neither behavior nor published requirement content).
- **Finding format and corrections:** Use established product vocabulary; report material issues with file and line, consequence, and a concrete fix (for requirement content, state what must hold rather than replacement wording, and do not ask to copy criterion text into the plan body). Write a note only when the builder or human must act; put no-action observations in one closing paragraph of `reason` before any `Notes not restated:` line. Verify suggested fixes against code first (`checked` with file and function, or `unchecked`); a change answering only an unrequested note is a note (or material if the change itself is).

### Review response and reason format

Return findings and a PASS/FAIL verdict followed by verification limitations (naming the supplied bundle, reviewer context, every reviewed criterion, verification obligation, and retirement target, plus any trace id that could not be read).

In a review of the change, still list every criterion and obligation, because the server refuses a review that leaves one out. Start `reason` with `Review of the change. Causes: ` and the causes read separated by commas and a space and ended with a full stop, then `PASS.` or `FAIL.` (as in `Review of the change. Causes: decision, plan_content. PASS.`), followed by `Criteria not read again: ` and their ids or `none.` Start a full review's `reason` with `PASS.` or `FAIL.` An earlier-finding kind raised after a non-change human resolution is a note naming that finding; otherwise unchanged recurring findings keep earlier severity and cite the earlier finding. Do not restate resolved earlier-cycle notes whose text did not change; end `reason` with `Notes not restated: ` and their ids separated by commas and a space and ended with a full stop (or omit when none), and never copy that line into the plan. Restate a note only when a change makes it material.

### When the human requests a revision

1. Keep revisions tightly scoped and verified:
   - Change only what material findings and the human's request require (no unrequested names, folders, flags, or record shapes, and do not split a plan without the human's decision).
   - Verify reviewer suggestions against code (`file` + `function/module`) and check the actual output of any tool or command a fix names; trace changed IDs or record links through downstream approval, evidence recording and completion.
   - Write fixes cleanly into the corrected text (keeping review markers and finding IDs out of plan body and criteria) and inspect affected fields/requirements together before saving with a clear `--reason` naming the human's request, resolved findings/decisions, and changed sections.
   - Verify each fix in the exact saved text against code from a read-only context independent of the author (not a recorded review, max two checks per revision before escalating remaining issues to the human).
2. Run the post-revision review without asking again: a human instruction to update or revise the plan implies running and recording its independent plan review (following [review of the change](references/review-of-the-change.md), including the automatic full review before approval when due), even when that review crosses the three-review cap. Do not pause after saving a requested revision to ask whether to review it again.

## Present for human entry approval and return to planning

### Post-review change check and presentation

1. Run the `implementation` gate check once after review. Before asking for approval, read `epics plan history <epic-id> --limit 50 --json` (paging `--offset` while `has_more`) and list every change recorded after the current plan review (`changed` parts and `comment`, or edited Epic `fields`), plus any commits that reached the checkout's branch after the review in files named by the plan's traces or `Reconnaissance` (say when none).
2. Before you ask and again before you run the approval, follow `.modernpath/rdd/AGENTS.md` §Human approvals. Present in plain language (record IDs trailing):
   - user outcome, included requirements/retirements, exclusions, sources, risks, tests, decisions, verdict, material findings, notes, limitations, gate blockers;
   - the backlog/gap/tooling records routed to the Epic (read from the server);
   - the plan's size when above ~25,000;
   - the assumptions in the Epic's own planning context (`shared_context`), each user-facing sentence needing human approval (such as UI or documentation wording) from its criterion or requirement field (these `shared_context` entries are Planning interpretations in the glossary);
   - on request, each requirement's link state from `constraints review show <id>` as information only.
3. Group notes into `requirement text` (with code-checked proposed wording; do not offer to leave to the build a note that would change behavior, requirement content the plan would publish, or a file that other work reads or generates — such a note is not a build note, whatever its mark: put it to the human) and `build`.
   - Propose to the human only notes that cannot be left to the build. Do not propose an approval rule requiring zero notes.
   - If the 3-review cap is reached, do not offer or request a further review on your own; present the cap choices of [review of the change](references/review-of-the-change.md): approve as-is (recording human resolutions for open material findings), request one more revision with review, split the Epic, or reject. The cap stops the agent, not the person: a revision or review beyond the cap starts only on the person's word for this plan, recorded with its `USER:` source.

### Record resolutions, entry approval, and return to planning

1. Record the disposition of every note as the resolution of its finding on the store, with the human's words where the human decided it: fixed on the human's choice, left to the build, or kept as it stands on the human's word. Get a review file the server accepts from `modernpath epics gates schema review --phase <phase> <id>`: its example holds the current criterion and obligation ids, and the reviewer fills its `reviewer_context`, `reason` and findings. When recording a review, record the resolutions of earlier findings it confirms and the dispositions of its build notes in the review write (`resolutions` and a note's `resolution` in `epics gates review`); compare the answer's resolutions with what was sent and record each missing one with `epics gates resolve`. A disposition the human decides after the review is recorded with `epics gates resolve`. Read the answer's `next_gate` for what the implementation gate still misses.
   - Record each build note as left to the build unless the human chose to fix it, so the build finds it in the review bundle; only a build note is left to the build without the human.
   - Record actual resolutions for material findings (including older reviews; never mark promised corrections resolved).
   - Create/reuse backlog items for out-of-scope defects and report their IDs.
   - If eligible and approved, record the human's implementation approval. Read back `READY_FOR_IMPLEMENTATION` on the Epic and delivery requirements, exclusive ownership of delivery and retirement targets, retirement targets' prior status and an empty assignment. Route to `rdd-epic-build` for a separate pickup.
2. **Return to planning (active Epic):** Approved plan and owned requirements are read-only while `READY_FOR_IMPLEMENTATION`, `IN_PROGRESS` or `IN_REVIEW`. Only on the human's explicit decision and reason — and when the recording member holds every affected active requirement's write lock — apply the CLI return-to-planning operation, passing `--carry-decision <decision-id>` for each answered decision of the current plan that still holds (a decision not carried must be declared and answered again in the new cycle), and read back `IN_PLANNING`, withdrawn approval, released ownership, preserved retirement statuses, carried decisions (`carry_decisions`), and the Audit Trail snapshot. For Epics with saved baselines, return to planning discards pending results for the withdrawn approval. The server keeps accepted results even when the approved meaning differs from its published meaning. Unchanged criterion proof remains current for the published revision. After a new plan review and implementation approval, retest every required TestCase for each active criterion. `DONE` stays closed; changed work uses a follow-up Epic.
