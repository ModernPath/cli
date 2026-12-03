---
name: rdd-autopilot
description: Run a bounded implementation sprint under an explicit human autopilot grant. The grant may authorize implementation within saved Epic plans but never completion, merge, deployment, or release.
---

# Run an autopilot sprint

Read `PROCESS.md`, confirm the grant through the CLI, and verify its Epic scope, end date and excluded areas. Stop if the
grant is missing, expired or ambiguous. Before the human leaves, check that
each command the grant covers runs without a permission prompt from your tool:
read the tool's permission settings, and use a dry run where the command has
one. Tell the human which commands will still ask.
Keep one list of what waits for the human and show it first when the human
returns. The grant changes neither the cap on plan reviews (`PROCESS.md`
§Planning and readiness) nor how you ask the human (`PROCESS.md` §Human
approvals).

1. Confirm each selected Epic and its current saved plan. Do not expand scope.
2. Review sources and plan changes. For an ordinary, reversible product
   question nobody has answered, choose a default for a person to confirm
   later. While planning, do so as `PROCESS.md` §Autopilot says: look first for
   a source that backs the default, and choose it when one does. Record such a default as an
   assumption in the Epic's planning context, not as a declared decision. A
   question no source backs waits for the human; work that does not depend on
   it goes on, and the plan is not reviewed before the answer. An assumed default chosen during the build is
   recorded as a backlog record of kind `assumption` with its question: the default as its title and the question
   as its observation. It is routed once to the Epic being built and never
   written into the approved plan. The server refuses any later change of its
   disposition without a `USER:` source, and the agent writes that source only
   from the person's own words, never from a template. During a delegated
   build, the assumed defaults go into the build handoff and are recorded with
   the build. Unless already
   explicitly authorized, stop for hard-to-reverse decisions: existing-data
   deletion or migration, security or authorization, billing or legal terms,
   or an external-party contract.
3. Follow `rdd-build` for every slice and `rdd-verify` for each Epic, not for each slice. Record actual current
   criterion outcomes and read them back using an authorized account. The grant
   does not confer another account's authority. Work red-first in
   bounded slices. Each new behavior gets an expected
   failing assertion before implementation, then focused checks and the project's quick checks; the Epic's minimal tests run once, after its cleanup. Keep security, tenant isolation and data
   integrity from the first functioning slice.
4. Use one pull request for the sprint. Build each Epic from the tip of the
   sprint branch; when its minimal tests pass, push it to the sprint branch
   under the project's rules for pushing and start the next Epic from the tip.
   Start or queue the full run during the sprint, not only at closeout, and
   never wait idle for it. Give the pull request description one section for
   each Epic: its record, criteria, minimal-test evidence and changed files. Do
   not skip project commit checks. After each push, read the state of the pull
   request's checks for the new head. While they still run, you may go on, but
   a running check is not a result. Read them again before you record the next
   Epic's build, before you request a review and before you submit an Epic, and
   after the last push read them until their result is in. When a check fails,
   record each owning test's failure as its criterion's current outcome
   (`rdd-completion-review` step 1), and send the failure to `rdd-triage`
   (`PROCESS.md` §Minimal tests and the full run). The description also states
   the order in which the parts of the pull request must be deployed, or that
   any order works, from what each build says about older servers and clients
   (`rdd-build`). Where two Epics need opposite orders, it says that their parts
   go out together.
5. At closeout, after a full run of the sprint pull request has passed, or at once when no Epic of the sprint changes code or tests, finish evidence collection, then follow `rdd-completion-review`
   to retain and record the independent implementation review, resolve findings,
   submit and retain the human completion presentation. Audit its
   Epic/requirement/code/test traces. Record tested code revisions through
   version control and present the changes since approval, the assumed
   defaults not yet confirmed, findings, evidence and unfinished scope. Keep
   published requirement content and ownership unchanged in review.
   List each full run with its result and link, and each fix, in the sprint
   report.
6. Obtain explicit human completion approval, then read back atomic requirement
   publication, revision increments, immutable versions, audit and released
   ownership. The grant is never that answer.
   Merge, deployment and release remain human acts.

Record skipped checks, unresolved findings, assumptions and impediments in the
CLI when it supports them. If it does not, report the
gap; never invent a local record format or bypass a refusal.
