# Requirement retirement in an Epic

An Epic may deliver requirements, retire published requirements, or do both. A retirement target is a published UR or SR whose behavior the Epic ends. Retirement targets are separate from delivery requirements; one requirement cannot be in both sets. A retirement-only Epic may have an empty delivery requirement set and empty verification criteria, and still requires independent plan review, human implementation approval, independent implementation review, and separate human completion approval.

## Planning a retirement

1. List each retired published requirement in the saved plan's `retire` array (`{kind, id, reason}`), naming the reason its behavior ends.
2. List every active implementation Trace from each retirement target or its criteria to code in the plan's `remove_traces` array. The plan must not leave a live requirement derived from a retired target.
3. **Workspace-member confirmation:** Any authorized workspace member acting on the Epic may confirm a requirement's retirement (`modernpath epics gates confirm-removal` or Your move's Removal card) with a `USER:` source before implementation approval. Record each target, reason, authorized workspace member confirmation (the `confirm-removal` answer holds the stored confirmation and counts as its read-back), and required Trace removal before review; report missing confirmations for the human to resolve. A confirmation counts only while the saved plan holds a `retire` entry with the same kind, ID, and reason in the current planning cycle.

## Ownership, readiness, and completion

- Implementation approval acquires exclusive Epic ownership of retirement targets without changing their published content, revision, or prior lifecycle status. Submission (`IN_REVIEW`) and return to implementation preserve that status and ownership; return to planning releases ownership while keeping their prior status (retirement targets do not become `PROPOSED`).
- Retirement readiness checks confirmations, approved removal scope, required Trace removals, and ownership. It does not require passing proof of the behavior being retired or invented delivery criteria. Mixed plans still require complete passing evidence for every active delivery criterion. Required project checks and checks of affected retained behavior still apply; disclose failures caused by authorized removal without restoring removed machinery.
- Human completion approval atomically publishes each retired requirement as a new `OBSOLETE` accepted version (retaining its criteria and verification Traces), applies `remove_traces`, and releases ownership in the same transaction as delivery publication. Completion read-back distinguishes delivered `DONE` requirements from retired `OBSOLETE` requirements.
