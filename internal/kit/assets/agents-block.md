## Read this first (binding, all agents)

The `modernpath` CLI installs the delivery process and agent instructions.
Read and follow these before starting product work:

1. `.modernpath/rdd/AGENTS.md` — binding shared agent rules;
2. `.modernpath/rdd/PROCESS.md` — the canonical process: authority, items,
   traces, lifecycles, planning, development, evidence and human completion. It defines the four Epic gates and required exits;
3. the procedures under `.modernpath/rdd/skills/` — the path is not
   agent-specific: follow them as checklists whatever agent you are (Claude
   Code also discovers byte-identical copies under `.claude/skills/`).
   Enter a session with `rdd-start`; `rdd-deliver` runs the complete loop;
   use a focused one when the request explicitly ends at a single pass:
   - `rdd-start` — session entry: read the selected Epic, saved plan and human approvals,
     confirm scope and route to the needed phase;
   - `rdd-discover` — turn raw requirements into canonical design sources;
   - `rdd-plan` — save the Epic plan and exact proposed requirement content;
   - `rdd-entry-review` — obtain human implementation approval for the saved plan;
   - `rdd-build` — implement the approved behavior red-first;
   - `rdd-verify` — verify the implementation with actual test evidence;
   - `rdd-cold-review` — review a change without its authoring context;
   - `rdd-completion-review` — review evidence for human completion approval;
   - `rdd-triage` — route discoveries, blockers and deferrals;
   - `rdd-constraint` — turn a rule in a person's words into a Proposed
     Engineering Constraint of the System or of every System of the Workspace;
     acceptance stays the person's;
   - `rdd-pr-review` — review a pull request against the Epics it delivers and
     the Active Engineering Constraints of the System and its Workspace; the
     review stays in chat, nothing is recorded;
   - `rdd-deliver` — deliver the approved Epic through verification and human completion;
   - `rdd-autopilot` — a sprint under a human's autopilot grant: product
     questions asked without waiting, process refusals cleared or logged, one
     pull request for the sprint; implementation review and the human's
     completion approvals after its full run passes;
   - `rdd-reverse-engineer` — read existing behavior and record requirements
     with typed traces to source files;
   - `rdd-reverse-engineer-verify` — verify existing behavior with criterion-level execution evidence;
   - `rdd-reverse-engineer-accept` — obtain explicit human acceptance and publish verified existing behavior;
   - `rdd-audit` — shared utility the other passes invoke: inspect Traces,
     diff inventories both directions, judge whether a measurement is real;
   - `rdd-modernize` — the stages of a modernization, and the capture steps
     that record how the legacy system behaves and link each replay test to
     its capture.
4. `.modernpath/cli-reference.md` — the installed `modernpath` binary's commands,
   flags, JSON file shapes, the pass-to-command map of the loop and the refusal
   glossary, rendered by `modernpath install` from the binary itself. The
   skills say what a pass records; this says how. Look a command or a file
   format up there rather than guessing it.

The project's session preparation command is `modernpath prepare`, run from
the connected repository root. Its checks and output are documented in
`.modernpath/cli-reference.md`.

The CLI ships `mp-knowledge-search` for reading local analysis and live
knowledge documents. The delegated cold review runs in
the agent definition the CLI installs at `.claude/agents/rdd-cold-reviewer.md`
(Claude: Read, Grep, Glob; Codex: inherited shell for read-only local file
inspection when separate read tools are unavailable); it returns findings and a verdict, and the
session records them. The reviewer is installed for Claude Code
(`.claude/agents/*.md`) and Codex (`.codex/agents/*.toml`), which Cursor also
reads; its role is written for any harness. The delegated PR review runs the
same way in `.claude/agents/rdd-pr-reviewer.md` (Codex:
`.codex/agents/rdd-pr-reviewer.toml`). The former workspace `rdd-audit` and `rdd-reverse-engineer` are
now package skills; `rdd-audit` inspects Traces, endpoints and evidence.

Project instructions may add stack, commands, architecture, domain, and safety
rules. On conflict the process wins (see "Instruction ownership" in
`.modernpath/rdd/AGENTS.md`); report genuine conflicts rather than editing
installed copies. Update the CLI and run
`modernpath install` to refresh the managed process.

## Codebase knowledge (binding, all agents)

This repository is analyzed into a **knowledge core** — per-subsystem
architecture, module docs, data model, patterns. Run `modernpath docs sync` explicitly when the local export needs refreshing.

Search locally first: search the repository for the requirement id, code and
tests; then search the docs export under
`.modernpath/<system-slug>/` — `rg -n "authentication" .modernpath/<system-slug>/`
followed by `cat <matching-document>` needs no further ModernPath API call; then
`modernpath ask "<question>"` for why and how questions the local search cannot
answer.

Use `modernpath search "<terms>"` or `modernpath read-doc --id=<id>` when the
export lacks the material or a live answer is needed. The context hook also
provides live pointers. **If the export and the API disagree, the API is right**
— the export is a cache, and a stale cache answers confidently. If only the
export is missing, `modernpath docs sync` can refresh it.

Cite what you actually used as a `DOC:` source. Generated docs describe modules
rather than lines, so verify a specific claim against the code before recording
it as fact.
