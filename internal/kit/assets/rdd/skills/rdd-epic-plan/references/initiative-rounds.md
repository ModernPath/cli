# Initiative rounds

An Initiative may be delivered in rounds. A round is an explicit list of Epics named by a CLI command.

## Planning and approval in a round

1. Fetch the explicit round's review bundle, supply the plan history and post-review branch changes of every Epic in the round for a review of the change, and run one independent review covering every criterion, obligation, and retirement target of every named Epic.
2. Record one review for all named Epics and run the `plan-ready` check on the same round once. A round review is a full review when it is the first plan review of any Epic in the round; the full review before approval is due when due for any Epic in the round; the three-review cap is reached when any Epic in the round has three or more plan reviews. A round review takes no resolutions and no note `resolution`: record each disposition after a round review with `epics gates resolve`.
3. Present every named Epic in the round with its review, findings, and blockers, and apply the human's single implementation-approval answer to that explicit round using the round check and approval commands.

## Atomic guarantees and completion in a round

- Round operations apply each Epic's ordinary records atomically: every Epic passes or none changes, and any refusal identifies the blocking Epic.
- Each Epic keeps its own approvals, reviews, checks, and lifecycle and can be returned alone.
- The workspace member who submits a round (`modernpath initiative submit-review`) must hold the write lock on every affected active requirement across the round.
- At completion, fetch `modernpath initiative presentation <initiative-id> --epics <ids>`, present every Epic in the round, and apply the human's single completion decision with `modernpath initiative approve-completion`. Any one authorized person may approve a round's completion, writing each Epic's completion records all or nothing.
