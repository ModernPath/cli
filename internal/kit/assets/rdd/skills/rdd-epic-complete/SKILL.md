---
name: rdd-epic-complete
description: Audit Epic Traces, obtain independent implementation review, submit IN_REVIEW, present completion evidence for separate human approval, and close delivered records after publication.
---

# Review and complete an Epic

Read `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md`, and look up exact command syntax in `.modernpath/cli-reference.md` as needed. This skill verifies full-run evidence, audits Traces, obtains independent implementation review, submits the Epic to `IN_REVIEW`, presents completion evidence for separate human approval, and closes delivered records after publication. Keep PR review (`rdd-pr-review`) distinct from Epic implementation review.

Entry approval makes an Epic Ready for implementation with nobody assigned. Start building with `modernpath epics start-building <id>` to take the work. Hand back with `modernpath epics hand-back <id>` to release the assignment and return to Ready for implementation. Submit only work already picked up and verified.

## Resume check and return to implementation

1. Read the Epic's current lifecycle, approved plan, proposal, published baseline, ownership, and evidence from `rdd-epic-build` (including retirement targets).
2. **Return to implementation:** If the Epic is `IN_REVIEW` and the human has already said "not yet" with a reason, apply the CLI return-to-implementation transition immediately (available even when readiness fails or evidence changed; ask for the reason if missing). Read back `IN_PROGRESS` with the plan, implementation approval, ownership, and retirement target statuses retained, then resume in `rdd-epic-build` to address the reason and renew review if reviewed inputs changed.
3. On resume: a published `DONE` Epic continues at **Close delivered records**; an `IN_REVIEW` Epic with a current implementation review and applicable evidence continues at **Present for human completion approval**; changed or missing inputs return to the affected build, audit, or review step.

## Verify full-run evidence, audit Traces, and obtain implementation review

### Full run, user-flow checks, and Trace audit

1. **Wait for full run and end-to-end / user-flow runs:**
   - Unless the Epic changes no code or tests, wait for a passing full run containing the Epic before requesting independent implementation review (a criterion outcome changing afterward outdates the review; a `governed_by` trace and its link evidence do not). Keep a current passing result without re-recording it when the full run executed its owning tests and they passed. Record any owning test failure in a full run as the criterion's current outcome, and its pass after the fix or rerun. Run and record owning checks for any remaining criteria first.
   - Any required end-to-end or user-flow `TestCase` runs at the commit the review reads; report one that has not run as a gap, not as proof, and re-run it after fixes touching those flows before requesting renewed review. Disclose failures caused by authorized deletion without restoring removed machinery.
2. **Reuse current review, or audit Traces before obtaining a new one:** Check whether an applicable current implementation review already exists.
   - If a current implementation review already covers the unchanged evidence, code, and Traces, reuse it directly without re-running the Trace audit.
   - Otherwise, **before obtaining a new implementation review**, audit the Epic's Traces and evidence:
     1. Enumerate Traces for every in-scope UR, SR, criterion, and retirement target (following pagination to completion). Verify both endpoints, kinds, relationships (`relates` and any active lane-specific link constraints), and System scope.
     2. Compare both directions: requirements without implementation/test support and relevant changed code or tests without requirement coverage. Open actual code, callers, and assertions to confirm each criterion is exercised (counts, test metadata, or file links alone do not prove execution; distinguish `PASS`, `FAIL`, and `SKIP`).
     3. Route any missing Trace, coverage gap, or failing evidence back to `rdd-epic-build` before requesting review.

### Post-review fixes, implementation review, and submission

3. **Fixes after an implementation review:**
   - The implementation review reads the build as recorded: its review bundle shows each criterion's stored outcomes. So a fix after a failed implementation review means that the build and its evidence are recorded again at the new head before the next review, and that any required end-to-end or user-flow `TestCase` runs again at that head.
   - A fix after a passed implementation review is recorded the same way, and it needs a new review: the code changed, and a changed outcome, trace or TestCase recorded after an implementation review puts it out of date (a `governed_by` trace and its link evidence do not). When a post-review fix changes traced files or `HEAD`, refresh any session attestation with `constraints link attest <id>` (`rdd-epic-build`).
   - Gather the fixes before the next review: make every fix the review's material findings need and every fix of a note the human chose, and add every missing assertion the review names.
4. **Obtain and record implementation review:**
   - Fetch and retain the authoritative implementation review bundle (`epics gates review-bundle <id> --phase completion-review --json`) after current results are recorded (also after a fix).
   - Run an independent read-only review from a context separate from the author and builder using the retained bundle, current facts, the commit the review reads, source access, Trace audit findings, and the checklist below.
   - After a fix, include also the previous implementation review, the difference since the commit its reason names (when that difference holds a merge of the release branch, limit it to the files the Epic's build record names), and the criteria whose recorded evidence changed since that review.
   - Record the reviewer's verdict, coverage of every active delivery criterion and verification obligation, `scope_implemented`, findings, and `reason` using only the schema fields of `epics gates review` (`phase`, `reviewer_context`, `criteria`, `obligations`, `reason`, `findings`, `scope_implemented`; upload no presentation and add no extra JSON keys — summarize inspected requirements, retirement targets, Traces, and audit gaps in `reason` prose). Get a review file the server accepts from `modernpath epics gates schema review --phase <phase> <id>`, whose example holds the current ids; fill its `reviewer_context`, `reason`, findings and `scope_implemented`.
   - When a review confirms that a finding of an earlier review is fixed, record that finding's resolution when you record the review, not when the completion gate finds it missing: record the resolutions of earlier findings it confirms in the review write (`resolutions` of `epics gates review`); compare the answer's `resolutions` with what was sent and record each missing one with `epics gates resolve`. Read the answer's `next_gate` for what the gate still misses instead of a gate check or a new bundle. Resolve and record material findings (retaining earlier findings) and renew review if code, content, structural Traces, or material outcomes change.
5. **Submit `IN_REVIEW`:** Run the `completion-review` gate check (`epics gates check <id> --phase completion-review`), resolve any blockers through the responsible pass, submit the `IN_PROGRESS` Epic to `IN_REVIEW`, and read back `IN_REVIEW` with proposal, published baseline, retirement statuses, and ownership intact.

### Implementation review checklist

- **Independent read-only boundary:** Follow `.modernpath/rdd/references/shared-gates.md` §Shared gates, constraints, and record closure: review from a context separate from authoring and building; read supplied inputs and local sources only, without modifying files, running builds/tests, making Git writes, calling process-store commands, or inferring completion/merge approval from the verdict.
- **Bundle constraints and link states:** Read `engineering_constraints` beside the planning contexts and `link_states` (including each link's `evidence`); cite any constraint finding as `EC-<number>` with its revision read (a finding whose only ground is a constraint is `note` and blocks no gate; an attestation-kind link with no evidence or a weak one is a finding of severity note, since its only ground is a constraint). The PR-review read of constraints belongs to `rdd-pr-review` and is outside this review. Name any part omitted from the bundle once under limitations without raising a finding for its absence.
- **Code, evidence, and scope:** Check authorization, tenant isolation, atomic ownership, accepted-content preservation, immutable versions, and audit history where relevant. Identify what each executed test proves and what remains untested, and note any changed criterion clause without test coverage. A compile error is not RED, and code inspection is not a passing test. Honor explicit deletion scope and excluded consumers; never recommend compatibility machinery merely to conceal intentionally accepted breakage. State whether all approved scope is implemented (`scope_implemented`); do not claim this if evidence is incomplete.
- **Commit, incremental scope, and output:** Start the reason with `PASS.` or `FAIL.` and name the commit read. An implementation review after a fix reads the previous implementation review, the difference since the commit that review's reason names and each touched criterion, and keeps that review's reading for the rest; it still lists every criterion and obligation. A criterion is touched when the difference changes its tests or a file of its code (even a file changed for another criterion), when its recorded evidence changed since that review, or when that review did not list it; when unsure, read it again, name the re-read criteria in `reason`, and say that it keeps the previous reading for the rest. When the commit the previous review read is not known, review in full and say so. Return PASS/FAIL, findings (material vs note) with file, line, consequence, and concrete fix, reviewed criteria/obligations/retirements, `scope_implemented`, and verification limitations.

## Present for human completion approval

1. Run the `completion` gate check in `IN_REVIEW`. Once eligible, fetch the current completion presentation (`epics gates presentation <id> --json`).
2. Before you ask and again before you run the approval, follow `.modernpath/rdd/AGENTS.md` §Human approvals. Present to the human:
   - approved proposal beside the still-published baseline, delivered requirements, and retirement targets;
   - actual criterion evidence, implementation review verdict/findings, risks, and unfinished scope;
   - for approved links, show the link state (`constraints review show <id>`) and evidence. Skip unlinked requirements and never request link approval at completion. Show `Approved on <date> by <person>` and its `governed_by` links (an Epic in review keeps its approved states; a newer constraint revision is a note, not a blocker), and each link's mark beside its link state (`Met by test`, `Attested`, `Measured`, `No evidence yet`; `constraints review show <id>` prints one line per link, and the completion presentation carries `review.link_states[].link_state.links[].evidence`). The implementation reviewer raises a finding of severity `note` for an attestation-kind link with no evidence or a weak one, as it does for a criterion with thin proof; no review records evidence; a person who agrees with a reviewer attests on their own words;
   - the full run's result and link plus every fix made after a full-run failure (state clearly if the full run has not passed; human approval waits for a passing full run unless no code or tests changed — no gate checks this);
   - compatibility notes or rollout ordering recorded during the build (`rdd-epic-build`), when relevant;
   - `changes_since_approval` (planning-context edits since approval) and any unconfirmed assumption records disclosed in presentation — informational, never blocking;
3. Obtain the human's separate, explicit completion answer (Epics outside an Initiative round are approved one by one; never infer completion from implementation approval, a standing grant, tests, review, commit, merge, or silence). For an Initiative round, follow [initiative rounds](../rdd-epic-plan/references/initiative-rounds.md) (`initiative submit-review`, `initiative presentation`, `initiative approve-completion`).
4. Apply only the human's actual decision and reason:
   - **On approval:** Read back atomic publication — Epic and delivered requirements `DONE`, retired requirements `OBSOLETE`, revisions incremented once, immutable accepted versions, attribution, and released ownership. On an uncertain response, read state and Audit Trail before retrying.
   - **On not-yet:** Apply return to implementation with the human's reason and read back `IN_PROGRESS` with retained approval and ownership before returning to `rdd-epic-build`.

## Close delivered records

1. After publication read-back, close every delivered backlog, gap, or tooling record by the Epic (the `backlog update` answer holds its disposition and counts as the read-back) per `.modernpath/rdd/references/shared-gates.md` §Shared gates, constraints, and record closure. Leave any unconfirmed `assumption` record routed until a person decides it in their own `USER:` words. Keep open any record the human asked to keep open with their reason.

When the Epic's Release has a Proof Set, run its steps at the merge commit or a later one with `rdd-proof-set` once the change is merged.

Merge, deployment, and release remain separate human acts. Report publication read-back, record closures, and any pending human decision.
