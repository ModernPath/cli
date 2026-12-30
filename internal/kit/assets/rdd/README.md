# Requirement-driven delivery

Reusable agent instructions for sourced requirements, authorized implementation, actual test evidence, and explicit human completion.

## Read first

1. [AGENTS.md](AGENTS.md): universal delivery rules, authority boundaries, item glossary, workflow routing, and package maintenance.
2. [shared-gates.md](references/shared-gates.md): shared verification, evidence, constraint, independent review, and record-closure rules used across all four lanes.
3. [rdd-start](skills/rdd-start/SKILL.md): inspect scope, current authority, and state, and select the matching lane or workflow skill.
4. `.modernpath/cli-reference.md`: exact CLI commands, flags, payloads, and refusal formats.

## Delivery lanes and shared workflows

- **Session entry & routing:** [rdd-start](skills/rdd-start/SKILL.md) — inspect scope and route to the right lane.
- **Four delivery lanes** (all utilizing [shared-gates](references/shared-gates.md)):
  - **Delivery lane:** standard planned Epic delivery running the shared Epic lifecycle below.
  - **Modernization lane:** [rdd-modernize](skills/rdd-modernize/SKILL.md) — stages, captures, replays, differences, proof, and Release close layered over [rdd-reverse-engineer](skills/rdd-reverse-engineer/SKILL.md) and the shared Epic lifecycle.
  - **Autopilot lane:** [rdd-autopilot](skills/rdd-autopilot/SKILL.md) — bounded sprint execution under an explicit human autopilot grant layered over the shared Epic lifecycle and narrow fixes.
  - **Small-change lane:** [rdd-small-change](skills/rdd-small-change/SKILL.md) — narrow standalone requirement changes without an Epic.
- **Shared generic Epic lifecycle:** [rdd-epic-plan](skills/rdd-epic-plan/SKILL.md) (discover, plan, constraint review, cold review, entry decision, retirements) → [rdd-epic-build](skills/rdd-epic-build/SKILL.md) (red-first build, verification checks, attest links, triage) → [rdd-epic-complete](skills/rdd-epic-complete/SKILL.md) (Trace audit, implementation review, `IN_REVIEW`, human completion, record closure).
- **Existing-behavior workflow & cross-cutting tasks:** [rdd-reverse-engineer](skills/rdd-reverse-engineer/SKILL.md) → [rdd-reverse-engineer-verify](skills/rdd-reverse-engineer-verify/SKILL.md) → [rdd-reverse-engineer-accept](skills/rdd-reverse-engineer-accept/SKILL.md), [rdd-proof-set](skills/rdd-proof-set/SKILL.md) (setup, baseline and runs of a Release's Proof Set), [rdd-constraint](skills/rdd-constraint/SKILL.md) (author a Proposed System or Workspace Engineering Constraint), and [rdd-pr-review](skills/rdd-pr-review/SKILL.md) (chat-only pull request review against delivered Epics and Active Engineering Constraints).

Product documents remain in their project repository; the authoritative delivery records remain on the server.

## Distribution and maintenance

The `modernpath` CLI bundles this package. Rebuild it and run `modernpath install` to refresh `.modernpath/rdd/` and the byte-identical agent-discovery copies in `.agents/skills/` and `.claude/skills/`. `modernpath install --check` compares installed files against the embedded source. These mirrors are distribution outputs, not separate places to maintain rules.

Claude Code loads the delivery rules and project instructions through `@.modernpath/rdd/AGENTS.md` and `@AGENTS.md` in the root `CLAUDE.md`. The CLI creates a regular file if needed. When `CLAUDE.md` and `AGENTS.md` share a file through a link, the CLI keeps the link and writes only the `AGENTS.md` block.

Follow [package maintenance](AGENTS.md#working-conventions-and-maintaining-this-package). Keep project-specific instructions outside managed blocks in root `AGENTS.md`.

License: MIT.
