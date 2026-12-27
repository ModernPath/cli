---
name: rdd-autopilot
description: Run a bounded implementation sprint under an explicit human autopilot grant. The grant may authorize implementation within approved Epic plans and reversible defaults, but never completion, merge, deployment, or release.
---

# Run an autopilot sprint

Read `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md` first; look up exact CLI commands, flags, payloads, and refusals in `.modernpath/cli-reference.md` as needed. Autopilot is a human-granted lane to continue implementation across a bounded sprint using the shared Epic lifecycle (`rdd-epic-plan`, `rdd-epic-build`, `rdd-epic-complete`); it never authorizes completion, merge, deployment, or release.

## Check the grant and boundaries

1. **Verify the grant:** Record a new explicit grant with `autopilot create`.
To resume, use the grant ID the person named for this session. Otherwise use
`autopilot list --json` and follow each `next_offset` with `--offset`. Read
candidate terms with `autopilot get <grant-uuid> --json`. Show who granted it
(display name and ID), the System, Epics, expiry and exclusions. Ask the person
to confirm the grant once, even if only one matches. Stop until the selection
is clear. Resume the recorded grant without creating a replacement.

   Verify the Epic's current implementation approval. Before each unit of work
   and before pushing, run `autopilot check <grant-uuid> --epic <id> --json`.
   Read the exit status before parsing stdout. A missing or expired grant ends
   the sprint under that grant. Skip an out-of-scope or missing Epic and any
   work the grant excludes. If verification is unavailable, pause dependent
   work until it succeeds. A passing check only establishes scope and expiry.
   Keep work within the approved plan.
2. **Pre-leave permission and waiting-list setup:**
   - Before the human leaves, check that each command the grant covers runs without a permission prompt from your tool: read the tool's permission settings, and use a dry run where the command has one. Tell the human which commands will still ask.
   - Keep one list of what waits for the human and show it first when the human returns.
   - The grant governs only the reversible defaults and sprint PR coordination below. The grant changes neither the cap on plan reviews (`rdd-epic-plan`) nor how you ask the human (`.modernpath/rdd/AGENTS.md` §Human approvals), and never substitutes for the human's explicit choice for a plan revision or approval.
3. **Approved scope only:** Read each selected Epic's approved plan and stay strictly within its approved scope. Autopilot never expands an Epic's scope, waives red-first testing, security, tenant isolation, data integrity, project commit checks, independent completion review, accepted-content read-back, or explicit human completion approval, or confers another account's write-lock authority.
4. **Hard stops (unless explicitly authorized in the grant):** Stop for decisions whose wrong answer is hard to undo — including deletion or migration of existing data, security or authorization, billing or legal terms, external-party contracts — and anything inside the grant's excluded areas. Send open Release or Initiative planning questions to the human and continue independent work.

## Record reversible defaults as assumptions

Under a current grant, for an ordinary, reversible product question nobody has answered:

1. **While planning under `rdd-epic-plan` (`shared_context` planning default):**
   - Apply `rdd-epic-plan` for Epic discovery and drafting. Look first for a source that backs the default, and choose it when one does (the planning context of the Initiative or the Release, a recorded decision, a published requirement, the knowledge core or the code; a question that a source settles is not open; before recording a default that only the knowledge core backs, check it in the code via `mp-knowledge-search`).
   - Record such a default, with its source, as an assumption in the Epic's planning context (`shared_context`), not as a declared decision, and put it on the list of what waits for the human.
   - A question no source backs waits for the human; work that does not depend on it goes on, and the plan is not reviewed before the answer.
2. **During the build (`backlog` `kind: assumption`):**
   - An assumed default chosen during the build is recorded as a backlog record of kind `assumption` with its question: create a backlog record of kind `assumption` through the CLI — the default as its title and the question as its observation — and route it directly to the Epic being built; the answer of the routing `backlog update` holds the record and its routing and counts as the read-back. This first routing requires no plan save or return to planning; keep the approved plan read-only.
   - Reuse an existing assumption record and routing on resume.
   - An assumed default never contradicts the words of an approved criterion: when the two conflict, stop and ask the approver.
3. **Disposition authority:** Never change an already-routed assumption's disposition without the person's own words as its `USER:` source (`ACCEPTED with USER:` and their words, `REJECTED with USER:` and their words, or their words in `disposition_ref` for move/defer/reopen/close — never a template such as `USER:<date>:completion`). Epic completion leaves unconfirmed assumptions routed to the Epic until a person decides each one.

## Deliver the sprint on one pull request

1. **Build in red-first slices from the sprint branch:** Follow `rdd-epic-build` for each selected Epic, starting from the tip of the **sprint branch** (`AGENTS.md` defines sprint and release branches) and overriding full-suite timing to run on the combined pull request: work red-first in bounded slices (expected failing assertion before implementation, focused checks, and quick checks), then run each Epic's minimal tests once after cleanup (not per slice). Ensure every changed criterion clause, edge case, state transition, assumed default, and changed product function is exercised by assertions. Do not run the full suite locally between Epics: it runs on the sprint pull request. Record current criterion outcomes and read them back under an authorized account.
2. **If a lock refuses another Epic's failing test:** When building reveals a failure in another Epic's unlisted test and the store refuses recording that failing outcome because another member holds that requirement (`rdd-epic-build`), inform that member and the approver, record nothing for that held requirement, and add the failure, test, and holder to the waiting list (treating the affected Epic as blocked at completion until resolved).
3. **One sprint pull request and deploy order:**
   - Use **one pull request** for the sprint. Build each Epic from the tip of the sprint branch; when its minimal tests pass, push its commits to the sprint branch under project Git rules, open the sprint pull request if not yet open, start or queue the full run (when code or tests changed), and start the next Epic from the tip.
   - Start or queue the full run during the sprint (not only at closeout) and never wait idle for it: continue with the next approved Epic or other authorized work. If the sprint branch moved before pushing, integrate the new tip and rerun affected checks. Bringing the release branch into the sprint branch with no conflict in the Epic's files is not a return to planning (rerun affected deterministic checks); a conflict changing behavior or scope requires returning to planning (`rdd-epic-plan`).
   - Give the pull request description one section per Epic: its record, criteria, minimal-test evidence, and changed files.
   - Note any cross-Epic dependencies or rollout ordering constraints in the pull request description when relevant. Never skip project commit checks.
4. **Check PR runs and triage full-run failures:** After each push, read the state of the pull request's checks for the new head. While they still run, you may go on, but a running check is not a result. Read them again before you record the next Epic's build, before you request a review and before you submit an Epic, and after the last push read them until their result is in. When a check fails, record each owning test's failure as its criterion's current outcome (`rdd-epic-complete`), and triage the failure (`rdd-epic-build`, respecting hard stops and the grant's excluded areas). Keep the link to the failing run's output:
   - If project instructions list it as a **known flake**, rerun it alone three times; when all three pass, list it in the sprint report and rerun the failed part of the full run (or whole run if indivisible) — the full run has not passed until every part passes on the same commit.
   - If caused by a non-`DONE` sprint Epic, fix red-first under that Epic on the same pull request; if owned by another non-`DONE` approved Epic outside the sprint, report it as a blocker naming that Epic; if caused by a `DONE` Epic or already failing on the release branch tip with no approved Epic owning it, fix red-first as a small change (`rdd-small-change`) on the same pull request without waiting for the human (unless it hits an autopilot stop or excluded area) and list it in the sprint report.
5. **Closeout:** Once a full run of the sprint pull request has passed (or immediately if no Epic changes code or tests), finish evidence collection and run `rdd-epic-complete` for the Trace audit, independent implementation review, and separate human completion decision. Disclose `assumed_defaults` (unconfirmed autopilot defaults) in the completion presentation as non-blocking information, and never close an assumed default (`assumption`) automatically — leave assumed defaults routed until a person accepts (`ACCEPTED with USER:` and their words) or rejects (`REJECTED with USER:` and their words) each one in their own words. Supply the sprint's unconfirmed assumed defaults, findings, tested revisions, full-run results and links, every fix, exclusions, failures, and unfinished scope in the sprint report. Inspect publication and closure read-back before reporting `DONE`. The grant is never the completion answer; merge, deployment, and release remain human acts.

Report skipped checks, unresolved questions, and impediments through supported CLI records (or report a tooling gap if unsupported).
