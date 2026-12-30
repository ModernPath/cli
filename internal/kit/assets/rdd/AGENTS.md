# Requirement-driven delivery: agent entry

Read the consuming project's root `AGENTS.md` and this file before planning, changing, reviewing, or delivering product work, or answering what to work on next. Look up exact CLI commands, flags, payloads, and refusals in `.modernpath/cli-reference.md` as needed rather than reading it whole. In a connected repository the CLI is `modernpath`.

## Instruction ownership

- **This file** owns universal delivery rules, authority boundaries, human-approval briefing, item glossary, workflow routing, and package maintenance.
- **`.modernpath/rdd/references/shared-gates.md`** owns cross-lane verification, evidence, constraint compliance, independent review, and post-publication closure rules utilized across all four delivery lanes (**delivery**, **modernization**, **autopilot**, and **small change**).
- **Claude Code** loads these rules and the project instructions through `@.modernpath/rdd/AGENTS.md` and `@AGENTS.md` in the root `CLAUDE.md`. Where the root files are linked, the shared file carries the `AGENTS.md` block.
- **Workflow skills** under `.modernpath/rdd/skills/` (with byte-identical discovery copies under `.agents/skills/` and `.claude/skills/`) own either a dedicated delivery lane (`rdd-modernize`, `rdd-autopilot`, `rdd-small-change`), a shared generic Epic lifecycle stage (`rdd-epic-plan`, `rdd-epic-build`, `rdd-epic-complete`), session routing (`rdd-start`), or a supporting workflow (`rdd-reverse-engineer*`, `rdd-proof-set`, `rdd-constraint`, `rdd-pr-review`). (The commands `modernpath focus` and `modernpath backlog create --focus` control which items a person watches.)
- **`.modernpath/cli-reference.md`** owns exact commands, flags, payloads, and refusal formats.
- **Project root `AGENTS.md`** owns architecture, stack, runtime, Git policy, and local verification: quick checks, full-run command and where it runs, max concurrent long runs per machine, sprint branch, release branch, and known flakes.

On delivery-contract conflicts, the shared kit wins; report genuine conflicts rather than editing installed copies.

## Authority and CLI

### Server authority, read-back, and refusals

- **Server authority:** The server holds the authoritative delivery records and their identities.
  - The `modernpath` CLI is the only process-store interface. Never invent local ledgers, snapshots, fingerprints, or generic gates, and never bypass the CLI with private credentials, raw API calls, or database edits.
  - Report missing reads or writes through the project's tooling-gap channel and leave the step incomplete.
- **Read-back after writes:** A write whose answer holds the stored record counts as its read-back: compare the answer with what was sent before the next step, without a separate read. These writes are `epics gates review` (the stored review with its `resolutions` and `next_gate`), `epics gates resolve`, `epics gates decision`, `epics gates declare-decision`, `epics gates confirm-removal`, `epics build record` (with its `next_gate`), `evidence record` and `backlog update`. A fresh read is still required after an uncertain outcome (a timeout or another non-2xx answer: read before retrying), when the answer differs from what was sent, after `epics plan save`, and after the lifecycle transitions `approve-implementation`, `submit-review`, `approve-completion`, `return-to-implementation` and `return-to-planning`: read the record back and confirm the expected Epic, saved/approved content, approval, requirement links or completion state. Read `next_gate` instead of running a gate check or fetching a review bundle only to learn what is still missing; when the answer of `epics gates review` or of an `epics build record` that is not a dry run has no `next_gate`, an older server handled it: run the gate check; the recorded `completion-review` gate check before submit stays. When the answer of `epics gates review` does not list every resolution it sent, a server without review resolutions handled it: record each missing one with `epics gates resolve`.
- **Ground claims in evidence:** Ground product claims in product documents, code, tests, or observed runs; when a document supplies a claim, read the relevant passage and quote or faithfully summarize it with the file and section. A valid Trace proves a relationship, not the truth of a claim; code proves existing behavior, not intended behavior. Competing authoritative sources require a human decision.
- **Independent read-only reviews:** An independent plan, implementation, or PR review runs from a context separate from the author or builder, reads only the supplied inputs and local sources without editing files or writing to the store, and returns its findings and verdict for the session or human to act on. Do not infer implementation, completion, or merge approval from a review verdict.
- **Refusals:** On any permission, authentication, or process-tool refusal, stop and report it verbatim; never reformulate, split, or retry it.

### CLI isolation and work classification

- **CLI `.modernpath` isolation:** The CLI keeps its credential and server address in the nearest `.modernpath` folder at or above the working folder, and a sign-in replaces both in that folder. In a linked git worktree of a bound checkout whose nearest `.modernpath` folder, if any, holds no binding, the CLI uses the main checkout's folder instead.
- **Product work vs meta-work:** Product work changes what a customer can do or observe and uses the delivery loop. Repository layout, build/review tooling, CI, deployment identity, and agent instructions are meta-work unless they change customer-visible behavior; meta-work is a regular repository change explaining why the product loop does not apply and creates no delivery records.

## Human approvals

- **Human authority:** Humans decide intent, scope, architecture, acceptance, priority, and workflow. Silence, tests, commits, reviews, autopilot grants, or repository state are never approval. Only the person's explicit completion decision publishes accepted content. Merge, deployment, and release remain separate human acts; inspect external state before claiming them.
- **Brief before asking:** Before you ask the human a question or for an approval, write a brief in the conversation, in plain words: what was built or found, what is being decided, what each option changes and which option you recommend. The question prompt only collects the answer; its question must make sense without the brief. Name each record by what it is; an id is at most a trailing reference.
- **Keep limits (except regressions):** When the question is about a limit the process sets, such as the cap on plan reviews, the two read-only checks before a plan save, the plan size above which a split is asked or a required review, the option you recommend keeps the limit and says what keeping it costs. At the plan-review cap, say that keeping the cap without another review leaves the Epic unapproved while its last plan review failed or is no longer current; a current review that passed, or whose material findings the person resolved, can still be approved as reviewed. A regression is the exception: when a finding shows that the change breaks behavior another Epic delivered, the option you recommend fixes it in this Epic while it is not DONE, whatever cap or size the fix goes past; the fix still gets each required review, since filing it would ship the break. A DONE Epic's regression uses `rdd-small-change`. When the fix is outside the approved scope, say so and ask.
- **Only offer executable options:** Before you offer an option, check that the process can carry it out as worded. Requirement content that a plan would publish changes only through a revision of the plan, before approval or after a return to planning, or after completion through a small change (`rdd-small-change`) or a later Epic. A builder cannot change it, so do not offer to approve a plan and leave a correction of that content to the build.
- **Command-permission disclosure:** Your tool may ask the human to allow a command before it runs, such as approving a plan or an Epic's completion, returning an Epic to planning, retiring requirements or running `modernpath install`. Before you run one, say in the conversation what the human is about to be asked to allow, for which Epic, named by what it does, on whose word, and what happens if they decline. Such a command is never your first action after the human's message.

## Items and lifecycle

| Item | Meaning |
|---|---|
| `EPIC` | Human-readable outcome, scope, saved plan, proposed content, decisions, and approvals (`PROPOSED` -> `IN_PROGRESS` -> `IN_REVIEW` -> `DONE`). |
| `UR` / `SR` | User Requirement (actor, outcome, acceptance scenarios) and System Requirement (implementable system behavior, boundary, criteria, code and test links). Both keep their server UUIDs, with stored Traces authoritative for code and test links. |
| `TEST_CASE` / `TEST_RESULT` | `CriterionTestResult` holds one current actual outcome (`PASS`, `FAIL`, `ERROR`, `SKIP`, `INCONCLUSIVE`) per criterion/TestCase pair; only executed assertion failures are `FAIL` (setup/build errors are `ERROR`). `ModernizationTestRun` is separate history and never replaces current proof. |
| `EC` | Engineering Constraint record, ref `EC-<number>`: a human-owned rule of the System or of every System of the Workspace (System or Workspace scope, Proposed/Active/Deactivated; Workspace constraint: `system_id` null, scope `workspace`), effective from a person's accept to a person's deactivate (a Workspace admin's for a Workspace constraint), authored through `rdd-constraint`; its own item, never a requirement kind. |
| `Constraint review` | One recorded judgement of an Epic plan's requirements against System and Workspace Active Engineering Constraints (`constraints review record`): proposed links (constraint, revision, reason, evidence kind) and gaps; writes no Trace and supersedes an earlier unapproved review. |
| `Link state` | A requirement's standing against Active constraints: Never reviewed, Review proposed, Approved on `<date>` by `<person>`, or Outdated with its cause; a person's approval with a `USER:` reason (`constraints link approve`) writes the `governed_by` Traces (which never outdate a plan review or implementation review) and retires links left out. |
| `Link evidence` | An attestation by a person (their `USER:` words and the commit) or by an agent (model, commit or files, rationale, confidence high, medium or low), or a measurement (value, unit, target), recorded as audit events on the `governed_by` Trace through `constraints link attest` by the session at verify, or by the chat; the mark Met by test, Attested, Measured or No evidence yet is derived; no review writes it and nothing gates on it. |
| `Declared decision` | A human answer that an approved plan depends on, stored via `epics gates declare-decision` + `epics gates decision` (`USER:` source) and listed in `plan.verification.decisions`. |
| `Planning interpretation` (`shared_context`) | Planner reading of a human answer or source-backed planning default stored on the Epic via `shared_context` (`epics update`); editable while `PROPOSED`, never locks, not in the review bundle, and distinct from `Assumed default` backlog records. |
| `Assumed default` | A reversible default chosen under an active autopilot grant during a build and recorded as a `backlog` record of `kind: assumption` (`assumed_defaults` in completion presentation); stays routed until a person accepts or rejects it in their own words. |
| `Planning cycle` | One planning pass of an Epic while `PROPOSED`, capped at three plan reviews; returning an active Epic to planning starts a new planning cycle. |
| `Plan / Implementation review` | Independent review recorded at `phase: plan` (**full review** on the whole plan, or **review of the change** after plan/requirement/decision/trace/other-Epic changes) or `phase: implementation` (recorded at completion, and read with the completion-review bundle: `epics gates review-bundle <id> --phase completion-review --json`). |
| `Review note` | Non-blocking review finding marked `requirement text` (false published content, changed promised behavior, or shared/generated files; put to the human) or `build` (test detail, plan wording, or disclosure; may be left to the build). |

- **Locks and states:** No `READY`/`TODO` step or requirement stage. Moving a requirement to `IN_PROGRESS` write-locks it to that workspace member; takeover needs separate confirmation against the displayed holder and lock revision, and leaving `IN_PROGRESS` releases it. `BLOCKED`, `DEFERRED`, and `OBSOLETE` keep history and never erase accepted versions.

## Workflows and skills

Enter with [rdd-start](skills/rdd-start/SKILL.md) to confirm scope and state before entering one of the four clean delivery lanes (**delivery**, **modernization**, **autopilot**, **small change**) or a supporting workflow. All lanes utilize shared rules in [AGENTS.md](AGENTS.md) and [shared gates](references/shared-gates.md); **delivery**, **modernization**, and **autopilot** also share the generic Epic lifecycle skills below:

| Role / lane | Skill or reference | Purpose |
|---|---|---|
| Session entry & routing | [rdd-start](skills/rdd-start/SKILL.md) | Inspect scope, authority, and state, then route to the matching lane or workflow |
| Shared cross-lane gates | [shared-gates](references/shared-gates.md) | Red-first verification, test strength, user-flow checks, Trace/evidence rules, constraint compliance, review boundaries, and closure shared by all four lanes |
| Delivery lane | Shared Epic lifecycle | Standard planned Epic flow (`rdd-epic-plan` -> `rdd-epic-build` -> `rdd-epic-complete`) |
| Modernization lane | [rdd-modernize](skills/rdd-modernize/SKILL.md) | Legacy modernization stages, captures, replays, differences, proof, and Release close over `rdd-reverse-engineer` and the shared Epic lifecycle |
| Autopilot lane | [rdd-autopilot](skills/rdd-autopilot/SKILL.md) | Bounded implementation sprint across Epics under an explicit human grant over the shared Epic lifecycle and narrow release-tip fixes |
| Small change lane | [rdd-small-change](skills/rdd-small-change/SKILL.md) | Deliver a narrow, standalone change without an Epic using shared gates |
| Shared Epic lifecycle — plan | [rdd-epic-plan](skills/rdd-epic-plan/SKILL.md) | Generic Epic discovery, technical planning, constraint review, independent plan review, human entry approval, retirement, and return to planning |
| Shared Epic lifecycle — build | [rdd-epic-build](skills/rdd-epic-build/SKILL.md) | Generic approved-Epic red-first implementation, minimal checks, link evidence attestation, and build triage |
| Shared Epic lifecycle — complete | [rdd-epic-complete](skills/rdd-epic-complete/SKILL.md) | Generic Trace audit, independent implementation review, `IN_REVIEW` submission, human completion approval, and record closure |
| Existing-behavior workflow — record | [rdd-reverse-engineer](skills/rdd-reverse-engineer/SKILL.md) | Record `PROPOSED` requirements and source-file Traces from existing code |
| Existing-behavior workflow — verify | [rdd-reverse-engineer-verify](skills/rdd-reverse-engineer-verify/SKILL.md) | Verify existing behavior with criterion-level test evidence |
| Existing-behavior workflow — accept | [rdd-reverse-engineer-accept](skills/rdd-reverse-engineer-accept/SKILL.md) | Present verified existing behavior for explicit human acceptance |
| Proof Set task | [rdd-proof-set](skills/rdd-proof-set/SKILL.md) | Set up the steps that must stay green in a modernization in place, have a person confirm their baseline, and run and record them until the Release closes |
| Engineering constraint task | [rdd-constraint](skills/rdd-constraint/SKILL.md) | Turn a person's rule into a Proposed System or Workspace Engineering Constraint |
| Pull request review task | [rdd-pr-review](skills/rdd-pr-review/SKILL.md) | Review a PR against delivered Epics and Active Engineering Constraints (chat-only, no writes) |

## Working conventions and maintaining this package

Be terse and factual. Use the project's established domain vocabulary and simple, robust changes. Report observed commands, outcomes, limits, and the next required action.

If you find an error in the shared delivery instructions, report it to ModernPath with the instruction, what you were trying to do, and how it affected your work (when an agent finds an error, give the customer those details to report). Keep project-specific rules in root `AGENTS.md` outside managed blocks. Maintainers edit packaged sources, refresh via `modernpath install`, check internal links and handoffs, and run `modernpath install --check`, `git diff --check`, and the owning tests.
