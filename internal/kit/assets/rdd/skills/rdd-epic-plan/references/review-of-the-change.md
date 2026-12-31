# Review of the change and full review before approval

This reference defines plan-review freshness causes, review-of-the-change inputs, the full review before approval, and the three-review cycle cap for `rdd-epic-plan`.

## Plan review freshness and causes

A plan review goes out of date when:
- the plan's content changes (`plan_content`) or a requirement edit changes stored content (`requirement_edit`);
- verification declarations or which test proves a criterion change (`verification`), or a decision answer changes (`decision`);
- the Release or Initiative planning context or link changes (`planning_context`, `release`, `initiative`);
- `remove_traces` changes (`trace_removal`), a stored trace touching the plan's requirements, criteria, retirement targets, or test-to-code links changes (`stored_trace`, with changed IDs in `trace_ids`), another Epic records a build on a file the plan names (`other_epic_build`, with the other Epics in `epic_ids`), or a lane records a lane-specific trace cause in `causes` (see the owning lane skill and `.modernpath/cli-reference.md`);
- another Epic's completion publishes or retires a requirement the plan also changes or retires (`requirement_edit`): a requirement both plans change is a shared contract.

`other_epic_build` leaves out a partner of the same round review (an Epic its round names whose plan is unchanged since the review) and counts only files whose trace the build wrote, or every listed file for a build recorded before builds named the files they wrote. A partner's build or completion makes a review out of date only through a requirement both plans change, or through a trace that an older build, restoration or completion wrote (one recorded before they stored the trace's `updated_at`); a later write of that trace by anyone counts as before.

These leave a plan review current: a trace added, changed, or omitted in the plan's `traces` that is neither a test `verifies` link nor a lane-tracked trace cause; a renamed test; requirement grouping; repeating the same decision answer; gate checks; finding resolutions; and `governed_by` traces written by link-state approval.

## Preparing a review of the change

The first plan review of a planning cycle is a **full review** (reading the entire plan). A later review in the same cycle is a **review of the change**, unless it is the full review before approval, the gate names no cause, or (in an Initiative round) it is the first plan review of any Epic in the round.

For a review of the change, assemble these inputs:
1. The `--phase plan-ready` review bundle (holding earlier reviews, findings, resolutions, and `readiness` blocker `plan_review_required` with `causes`, `review_id`, `trace_ids` when `stored_trace`, and `epic_ids` when `other_epic_build`); for a round, the round review bundle, whose `review_needed` names the Epics that need a review.
2. `modernpath epics plan history <epic-id> --limit 50 --json` fetched after the last change (paging `--offset` while `has_more` is true; for a round, every Epic's history).
3. When `causes` names `stored_trace`: `modernpath traces list --entity-type <kind> --entity-id <id> --status all --limit 200 --json` (paging `--cursor` while `next_cursor` is non-null) for each requirement, criterion, and test of the plan and each retirement target with its criteria, noting any list that could not be read.
4. Changes (with content) that reached the checkout's branch after the previous review was recorded in files named by the plan's traces or `Reconnaissance` (commits authored earlier that reached the branch later count; say when nothing landed).

## What a review of the change reads per cause

The review reads every earlier finding and recorded resolution, every criterion/obligation/requirement field/plan section/test title using a changed term, rule, or record, and branch changes in traced/reconnaissance files:
- **`plan_content`, `verification`, `decision`, `trace_removal` (and any lane-specific trace cause):** `changed` parts/IDs and `comment` of each plan save with `at >=` the previous review's `inserted_at` (and decision records with `inserted_at >=` it). For a changed `body`, read sections whose headings `comment` names word for word, or the whole body if `comment` names no heading.
- **`requirement_edit`:** Read every requirement field and criterion of the plan against `review.baseline`.
- **`decision`:** Also read answers recorded since the previous review.
- **`planning_context`, `release`, `initiative`:** Read the planning contexts in the bundle.
- **`stored_trace`:** Look up each ID in `trace_ids` in `review.baseline` traces, then in the supplied trace lists (absent from both means removed).
- When no plan save explains a cause, read in full the part of the plan the cause names. For `other_epic_build` it reads the supplied changes that reached the branch in the files the plan's traces and its `Reconnaissance` section name; when none were supplied, it says so under limitations and names the Epics of `epic_ids`.
- Read the `impact_assessment` of the review bundle: a finding of the assessment that the plan contradicts, and a published requirement, test case or file the plan changes that no finding of the assessment names, is a note.

## Full review before approval and cycle cap

- A review passes when it has zero material findings. A review is a **full review** unless its reason starts with `Review of the change.`
- **Full review before approval** is due when all four hold:
  1. The latest plan review is a review of the change, has no material findings, and is current (a bundle fetched after recording it has no `plan_review_required` blocker);
  2. The planning cycle has only one full review so far (count plan reviews in the bundle's `reviews`; return to planning starts a new cycle);
  3. The reason of a review of the change in this cycle names `plan_content` or `requirement_edit`;
  4. The cycle has fewer than three plan reviews total.
- When due, obtain the full review before approval without pausing for a human decision between the two reviews, and present both reviews together. In a round, it is due when due for any Epic in the round.
- **Cycle cap (three reviews):** The full review before approval is one of the three, so a planning cycle has room for the first review, the review of one revision and the full review before approval. Do not count on a second revision inside the cap: its review would take the place of the full review before approval. Only the human's choice for this plan, made at this time, starts a revision after a failed review or a plan review beyond the cap; any standing grant, an answer about other plans or later reviews in general, and a direction given before the human went away are not that choice. Once a cycle has three or more plan reviews (in a round, counted for each Epic on its own), the full review before approval is not due: present the plan, reviews, and open findings, note when the full review was skipped due to the cap, and let the human choose: approve as-is (recording human resolutions for open material findings), request one more revision with review, split the Epic, or reject. If the latest review is out of date, state that approval requires a renewed review. A human instruction to update or revise this plan includes running and recording the resulting plan review (including beyond the cap) without pausing after saving to ask whether to review again.
