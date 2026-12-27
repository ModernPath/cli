---
name: rdd-reverse-engineer-verify
description: Verify reverse-engineered requirements against existing behavior and real test executions before human acceptance. Use when implementation already exists; route missing behavior or tests to normal development.
---

# Verify existing behavior

Read `.modernpath/rdd/AGENTS.md` and the project's root `AGENTS.md`, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. Start from the selected System and requirement IDs. Keep product and test code unchanged; needed behavior or test changes return to `rdd-start` (`rdd-small-change` or `rdd-epic-plan`).

1. Read current requirement content, active criteria, source/test Traces, and verification status. Skip `DONE` targets; active Epic-owned work keeps its Epic path. Inspect the actual assertions for each required TestCase.
2. Confirm required tests have scoped Traces to executable source in the same tenant/System and TestCase-to-criterion Traces. Record missing relationships through the supported operation. Group shared tests for execution while retaining each criterion/TestCase pair's own result links.
3. Reuse complete applicable passing proof (revisions, source hashes, and historical outcomes do not determine applicability; identical retries retain result/Trace identities; updating one pair leaves others unchanged). Otherwise execute required tests and record each actual criterion/TestCase outcome (`PASS`, `FAIL`, `ERROR`, `SKIP`, `INCONCLUSIVE`). Distinguish executed assertion failures (`FAIL`) from setup/build errors (`ERROR`). Do not manufacture RED for unchanged behavior, treat skipped tests as passing, or upload commands, raw output, or copied definitions.
4. Read the `evidence record` answer as the read-back of the stored results and Traces (read `evidence latest` only after an uncertain outcome or an answer that differs from what was sent). Inspect missing, nonpassing, or inapplicable pairs; reverify criteria whose meaning changed (changing a criterion's meaning clears its current results and proof Traces; TestCase title or unrelated metadata edits do not).
5. Report criterion status, result identities, missing links, failures, and limits. Hand complete verification to `rdd-reverse-engineer-accept` for a separately requested human decision. No lifecycle change occurs in this pass.

If evidence cannot be stored or read back, retain actual results as reviewable observations, report the tooling gap, and distinguish them from persisted proof. A verification gap does not undo the separate recording pass.
