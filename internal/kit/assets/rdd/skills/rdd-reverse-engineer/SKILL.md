---
name: rdd-reverse-engineer
description: Read existing code and documentation and record requirements with typed traces to source files.
---

# Record requirements from existing code

Read `.modernpath/rdd/AGENTS.md` and the project's root `AGENTS.md`, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. Establish the requested repository and behavior scope; this pass records observed existing behavior without verification or acceptance.

## Record requirements and source-file Traces

Keep reverse-engineered requirements outside Epics. The discovery filter `requirements list --without-epic` excludes them.

1. Inspect code, tests, and documents. Describe observed actor, outcome, limits, and side effects using established domain terms and meaningful criteria.
2. Read and reuse existing requirements by identity and kind, preserving their content. Link serving system requirements to the user outcomes they implement.
3. **Bounded context:** Read the System's list of contexts before recording. Take a matching listed code (leaving its name to the list), or add a new context only when none fits using a code and name no listed context has. A requirement sent with no context and no name is recorded as `Unclassified` until regrouped; the store refuses a context name without a code or a disagreeing code/name. Regroup an existing requirement through its supported update.
4. **What it has (`what_it_has`):** Decide from the code you read (not file names alone): an interface when behavior is seen in requests/responses, messages, or jobs at the system boundary; stored data when it creates, changes, or deletes data the system keeps; a screen when a person sees or uses it on a screen; none of these, an empty list. Leave `what_it_has` out only when the read code does not say. For a requirement already recorded, supply a reference entry (`kind`, `id`, `what_it_has`), which updates current metadata without changing its revision or content.
5. **Atomic recording:** Record requirements, source-file references (actual endpoint IDs and repository/path references; known revision is optional descriptive context), and typed Traces atomically. New requirements start `PROPOSED` (retired `DERIVED` and `PENDING_VERIFICATION` states are outside this workflow). Do not hash files, capture source snapshots, or require clean checkouts, coverage gates, or as-built acceptance before recording; source changes do not invalidate recorded requirements or Traces. Local working-set files may hold store projections and development inputs without becoming a second authority. Read back requirements, criteria, files, and Traces, confirming `PROPOSED` for new requirements.
6. Report created/reused records, inspected scope, unresolved questions, and remaining work. Missing tests do not block recording. Route requested verification to `rdd-reverse-engineer-verify` and subsequent acceptance to `rdd-reverse-engineer-accept`. If behavior or tests need to change, return to `rdd-start`.

Apply [requirement quality](references/requirement-quality.md). For a sweep across contexts use [batch](references/batch.md); for a requested coverage report use [coverage reporting](references/coverage.md).
