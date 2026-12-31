# Initiative rounds

An Initiative may be delivered in rounds. A round is an explicit list of Epics named by a CLI command.

## Planning and approval in a round

1. Fetch the explicit round's review bundle, supply the plan history and post-review branch changes of every Epic in the round for a review of the change, and run one independent review covering every criterion, obligation, and retirement target of every named Epic.
2. Record one review for all named Epics and run the `plan-ready` check on the same round once. A round review is a full review when it is the first plan review of any Epic in the round; the full review before approval is due when due for any Epic in the round; the three-review cap is reached for an Epic when that Epic has three or more plan reviews of its own (the gate checks print each Epic's `plan reviews: <count> of 3 (<remaining> left)`). A round review takes no resolutions and no note `resolution`: record each disposition after a round review with `epics gates resolve`.
3. The round review file lists every Epic of the round. For a plan review, name in its `epic_ids` the Epics the reviewer reviewed: at least every Epic with `review_needed` true in the round review bundle and every Epic whose full review before approval is due. The write records a review for exactly those Epics and keeps the other Epics' latest reviews; it refuses a finding on an Epic it does not name (`round_review_findings_not_recorded`) and an Epic not named that needs a review at the write (`round_review_selection_stale`). A file without `epic_ids` records a review for every Epic.
4. A build or completion of another Epic of the same round review, whose plan is unchanged since the review, does not make an Epic's plan review out of date, unless it publishes or traces a requirement both plans change; such a shared requirement asks a review of the change of the other Epic only (see [review of the change](review-of-the-change.md)).
5. Present every named Epic in the round with its review, findings, and blockers, and apply the human's single implementation-approval answer to that explicit round using the round check and approval commands. Round approval accepts each Epic's current passed round review of the same Initiative, from this round or an earlier one, and refuses any other Epic with `round_review_required`; the round `implementation` check names the same blocker.

## Atomic guarantees and completion in a round

- Round operations apply each Epic's ordinary records atomically: every Epic passes or none changes. A refusal of one Epic identifies it by index and ID; a refusal of the whole file, such as `round_review_invalid_selection`, names no Epic. A plan review whose file names `epic_ids` records reviews only for those Epics and keeps the others' latest reviews.
- Each Epic keeps its own approvals, reviews, checks, and lifecycle and can be returned alone.
- The workspace member who submits a round (`modernpath initiative submit-review`) must hold the write lock on every affected active requirement across the round.
- At completion, fetch `modernpath initiative presentation <initiative-id> --epics <ids>`, present every Epic in the round, and apply the human's single completion decision with `modernpath initiative approve-completion`. Any one authorized person may approve a round's completion, writing each Epic's completion records all or nothing.
