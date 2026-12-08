---
name: rdd-reverse-engineer-accept
description: Present verified existing behavior for explicit human acceptance and apply an atomic PROPOSED-to-DONE transition through a supported server operation. Use after reverse-engineering verification, without inventing implementation work.
---

# Accept verified existing behavior

Read `.modernpath/rdd/AGENTS.md`, the project's root `AGENTS.md`, and the verification handoff, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. This is the direct unowned-requirement path for behavior that already exists; changed code or tests and active Epic-owned work use `rdd-small-change` or the Epic workflow (`rdd-epic-plan`, `rdd-epic-build`, `rdd-epic-complete`).

1. Select 1–1,000 distinct requirement identities for each review and acceptance request. If the scope exceeds 1,000, present the proposed selections and explain that each publishes atomically on its own; if the human requires one atomic publication for the whole scope, stop and report the limit. Follow the remaining steps separately for each exact selection.
2. Read the current check for the selected requirement identities and current content as needed. Reuse recorded results and Traces. Confirm eligible unowned `PROPOSED` targets with complete applicable passing proof; skip already-`DONE` targets (the operation rejects ineligible content, incomplete or failing evidence, and active Epic-owned requirements).
3. Present exact targets, assertions, actual outcomes, tested revisions, exclusions, and risks. Obtain an attributable explicit human acceptance for this exact scope and evidence (approval to record or verify, or acceptance of different content, cannot supply it; reuse an already supplied answer only for unchanged inputs). Missing proof or rejection leaves targets `PROPOSED`.
4. Apply only that explicit decision through the supported acceptance operation without uploading a review or presentation body. The operation atomically and idempotently publishes accepted versions, increments each revision once, retains immutable accepted versions with criteria, trace meaning, and evidence links, and records actor, time, and reason with no originating Epic or ownership lock (leaving targets unchanged on refusal).
5. Read back `DONE`, accepted revisions, and actor/reason attribution, confirming skipped targets stayed unchanged. Resolve an uncertain result by reading stored state before retrying. Changed content or evidence returns to `rdd-reverse-engineer-verify` and a fresh human decision over the changed scope.

If acceptance is unavailable, report the tooling gap and leave targets `PROPOSED` (never substitute a generic status update or another write channel). Report accepted/skipped targets and outstanding work; merge, deployment, and release retain separate human authority.
