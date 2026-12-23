---
name: rdd-small-change
description: Deliver a narrow, standalone behavior or test change without an Epic, including impact check, red-first build, verification, and separate human requirement completion.
---

# Deliver a small change

Read `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md`, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. A small change delivers one clear outcome within a narrow code and test boundary without an Epic plan or separate implementation-approval ceremony. It may cover several eligible unowned requirements. If scope expands beyond a narrow, verifiable boundary, stop and switch to `rdd-epic-plan` before implementing the expansion.

## Check impact and prepare requirements

1. Search the System's URs and SRs through the CLI for the behavior and related terms. Read matching requirements' current content, criteria, and ownership, and follow their Traces to check related requirements, shared implementation, and tests for overlap and downstream effects.
2. Reuse accurate requirements and criteria. Update eligible unowned unpublished drafts (`PROPOSED`) in place. An edit that would retire a criterion, remove or change a trace, or clear a current test result needs `requirements update <id> --dry-run --file <edit.json>` first: check that it names the requirement you meant and lists only what you mean to retire, remove and clear, then write the same file with `--digest <digest>`. Create a requirement only for behavior existing requirements do not cover. Active Epic-owned requirements stay on their Epic path (`rdd-epic-build`).
3. For a published unowned requirement (`DONE`) whose intent still applies, save a standalone proposal with `requirements proposal save` using the current `expected_revision` and `expected_generation` zero (accepted content stays visible while the proposal is open). Read canonical IDs with selector-free `requirements proposal get <UUID> --kind user|system`. Save edits or cancellation with its `proposal_id` and `expected_generation`. After `proposal_stale`, read the current proposal and reconcile before retrying. A cancelled proposal changes no accepted content.
4. For each new standalone completion, declare one user outcome mode: an applicable same-System `user_requirement_id`, `scenario_id`, and `supporting_system_requirement_ids`, or a nonblank `no_user_requirement_reason`. Verify actual typed supporting SR relationships and current scenario and changed-SR proof. Never invent a UR relationship; a `no_user_requirement_reason` never waives criterion proof.
5. Record implementation/test Traces and criterion-to-TestCase coverage before execution using actual server IDs and TestCase revisions. Check that the CLI supports required criteria, evidence, proposal, and completion operations; report missing capabilities through the tooling-gap channel without substituting PR-only records, fabricated RED, existing-behavior acceptance, or invented Epic approvals.
6. If the change delivers a backlog, gap, or tooling record, name the discovery and all requirements it delivers in the PR, route the discovery to one of those requirements through the CLI, and read back that routing.

## Build red-first and verify

1. Follow `.modernpath/rdd/references/shared-gates.md` §Shared verification and evidence rules: rely on existing test infrastructure and conform with existing testing patterns. For each changed clause, write or select a focused assertion and run it before implementation to observe the expected failure (setup or build errors are not RED). Keep a record of the assertion, command, and observed failure.
2. Implement the smallest passing change. Run focused tests and proportional regression checks. Preserve security, authorization, tenant isolation, and atomic data integrity from the first slice.
3. **Test strength:** After each changed criterion's test passes, verify test strength: make a brief hand-made behavioral break to implemented code, confirm the test fails, remove the break before committing, and rerun the test without recording the broken run (note the assertion and break in change notes).
4. Record current actual criterion/TestCase outcomes with `evidence record` (including `proposal_id` and `proposal_generation` for an open proposal) and read back `CriterionTestResults` and Traces. Retained accepted criteria reuse current proof read-only; never copy old proof into changed criteria.
5. Inspect assertions against criterion statements, RED/regression notes, and proportional regression checks. **If the upper or user flow fails while lower-level or component tests pass, keep the user requirement open, diagnose the failing flow, and record its actual result while retaining applicable lower-level results.** Return missing or failing proof to implementation before asking for completion.

## Obtain human completion and close discoveries

1. Reuse an available independent PR review covering implementation and requirement evidence when present (independent review is optional for standalone completion; follow project PR review rules for merge).
2. Present each requirement's exact content, criteria, user outcome mode or `no_user_requirement_reason`, readiness, tested revision, actual evidence, PR review findings, and limits. Obtain explicit human completion for each requirement.
3. Apply the supported standalone completion operation (with `proposal_id` and `proposal_generation` when completing a proposal) only after explicit human approval. Read back `DONE`, revision increment, accepted snapshot (`requirements get <UUID> --kind user|system --version <VERSION-UUID>`), and actor/reason attribution. Earlier accepted versions stay unchanged. On refusal, route blockers without substituting another path; on uncertain outcome, read stored state before retrying.
4. Retire an outdated implementation link explicitly with `traces remove <TRACE-UUID> --requirement <UUID> --kind user|system --reason <REASON>` only after a valid replacement exists (refused for active Epic or open proposal work).
5. **Post-merge discovery closure:** For a delivered discovery, confirm the PR has merged and every requirement listed in the PR is `DONE`, then close the discovery by that PR (`CLOSED by PR #<number>` or its address) per `.modernpath/rdd/references/shared-gates.md` §Shared gates, constraints, and record closure and read back its disposition. If merge or completion is pending, hand off the PR, requirements, and discovery; on resume, verify states and close once eligible. Merge authority remains the human's.
