## Read this first (binding, all agents)

The `modernpath` CLI installs the delivery process and agent instructions. Read and follow these before starting product work:

1. `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md` — binding universal delivery rules, authority boundaries, shared cross-lane gates, item glossary, and lane routing;
2. the workflow skills under `.modernpath/rdd/skills/` — enter with `rdd-start` to route cleanly into a lane (`delivery` via the shared Epic lifecycle, `rdd-modernize`, `rdd-autopilot`, or `rdd-small-change`) or supporting task:
   - `rdd-start` — session entry: read the selected Epic or requirement, confirm scope, and route to the right lane or skill;
   - **Shared generic Epic lifecycle (used by delivery, modernization, and autopilot):**
     - `rdd-epic-plan` — generic Epic discovery, planning, constraint review, independent plan review, human implementation decision, retirement, and return to planning;
     - `rdd-epic-build` — generic approved Epic red-first implementation, verification checks, attest approved constraint links, and triage build or check failures;
     - `rdd-epic-complete` — generic Trace audit, independent implementation review, submit `IN_REVIEW`, separate human completion approval, and close delivered records;
   - **Lanes layering on top of shared lifecycle & gates:**
     - `rdd-modernize` — legacy modernization stages, captures, replays, differences, proof, and Release close;
     - `rdd-autopilot` — a sprint under a human's autopilot grant: reversible defaults recorded without waiting, one pull request for the sprint, implementation review and human completion after the full run passes;
     - `rdd-small-change` — deliver a narrow standalone change without an Epic (red-first build, verification, and separate human requirement completion);
   - **Supporting workflows:**
     - `rdd-reverse-engineer` — read existing behavior and record requirements with typed Traces to source files;
     - `rdd-reverse-engineer-verify` — verify existing behavior with criterion-level execution evidence;
     - `rdd-reverse-engineer-accept` — obtain explicit human acceptance and publish verified existing behavior;
     - `rdd-proof-set` — set up the steps that must stay green in a modernization in place, have a person confirm their baseline, and run and record them;
     - `rdd-constraint` — turn a rule in a person's words into a Proposed Engineering Constraint of the System or of every System of the Workspace; acceptance stays the person's;
     - `rdd-pr-review` — review a pull request against the Epics it delivers and the Active Engineering Constraints of the System and its Workspace; the review stays in chat, nothing is recorded.
3. `.modernpath/cli-reference.md` — the installed `modernpath` binary's commands, flags, JSON file shapes, the workflow-to-command map of the loop, and the refusal glossary, rendered by `modernpath install` from the binary itself. The skills say what a step records; this says how. Look a command or a file format up there rather than guessing it.

The project's session preparation command is `modernpath prepare`, run from the connected repository root. Its checks and output are documented in `.modernpath/cli-reference.md`.

The CLI ships `mp-knowledge-search` for reading local analysis and live knowledge documents.

Project instructions may add stack, commands, architecture, domain, and safety rules. On conflict the shared delivery kit wins (see "Instruction ownership" in `.modernpath/rdd/AGENTS.md`); report genuine conflicts rather than editing installed copies. Update the CLI and run `modernpath install` to refresh the managed process.

## Codebase knowledge (binding, all agents)

This repository is analyzed into a **knowledge core** — per-subsystem architecture, module docs, data model, patterns. Run `modernpath docs sync` explicitly when the local export needs refreshing.

Search locally first: search the repository for the requirement id, code and tests; then search the docs export under `.modernpath/<system-slug>/` — `rg -n "authentication" .modernpath/<system-slug>/` and read the matching documents directly (no further ModernPath API call needed); then `modernpath ask "<question>"` for why and how questions the local search cannot answer.

Use `modernpath search "<terms>"` or `modernpath read-doc --id=<id>` when the export lacks the material or a live answer is needed. The context hook also provides live pointers. **If the export and the API disagree, the API is right** — the export is a cache, and a stale cache answers confidently. If only the export is missing, `modernpath docs sync` can refresh it.

Cite what you actually used as a `DOC:` source. Generated docs describe modules rather than lines, so verify a specific claim against the code before recording it as fact.
