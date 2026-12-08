---
name: rdd-constraint
description: Turn a rule in a person's words into a Proposed Engineering Constraint a reviewer can apply to a change. Use when a person states a rule about how a System, or every System of the Workspace, is built; creates the Proposed record on their word and leaves acceptance to them.
---

# Record an Engineering Constraint

Read `.modernpath/rdd/AGENTS.md` and the project's root `AGENTS.md`. An Engineering Constraint is a human-owned rule of the System, or of every System of the Workspace (a Workspace constraint, written once at the Workspace), ref `EC-<number>`, Proposed until a person accepts it and effective from accept to deactivate. The rule's text is the product: no engine evaluates it, every pass reads it as written and every review cites it as written. This skill is where a rule is made judgeable before a person accepts it.

## Purpose and limits

Turn the rule as the person says it into a constraint a reviewer can apply to a diff, and create the Proposed record on the person's word, nothing more. The skill never accepts, never deactivates, and never edits an Active rule's effective text.

## Inputs

- The rule in the person's words.
- The System's Active and Proposed constraints and the Workspace's: `modernpath constraints list` (`--state active`, `--state proposed`; each row carries its scope, `system` or `workspace`; `--workspace` lists the Workspace's alone).
- The repository files the person names, such as agent instructions or an ADR, read for wording and for the reason.

## Steps, in order

1. Restate the rule in one sentence and confirm it with the person. A rule with "and" in it is usually two records.
2. Pick the shape with the person: target platform (a file and a value), sanctioned mechanism (a forbidden thing and its substitute), design rule (a question the reviewer asks) or change obligation (an artifact the change must carry). The shape is writing guidance, not a stored field. Ask with the shape whether the rule binds one System or every System of the Workspace: a rule of every System is a Workspace constraint, written once at the Workspace and read on every System's face. No System rule overrides a Workspace rule; a System's own rule that departs from one says so in its own text.
3. Write the statement as a sentence a reviewer can test on a change, naming the thing forbidden or required.
4. Decide whether the statement already says how a reviewer decides. When it does (a forbidden call, a named file and value, an artifact a change must carry), leave the verification method empty: a second text that restates the statement is read in every review bundle and decides nothing. Write one only for what the statement leaves open: a measure and its threshold, a script or check in the repository to run, or where a reviewer sees that a behavior did not happen. Write it for the change, not for the codebase. A rule that cannot be judged on a change either way goes back to the person as a question.
5. Write the reason in the person's words, naming the document when there is one, such as the ADR or the instruction file it comes from.
6. Check the list for a duplicate or a conflict in both scopes and report what it found, with refs. Use `--json` on the list or read `modernpath constraints get <ref> --json` for the statements. Compare the Proposed text and each Active constraint's current accepted revision, including when titles differ. A pending edit takes effect only after acceptance.
7. Show the constraint file and, on the person's word, run `modernpath constraints create --file <file>`, adding `--workspace` when the person said the rule binds every System of the Workspace. Read back the ref and the Proposed state with `modernpath constraints get <ref>`.
8. Draft the acceptance reason the person can reuse, and say that acceptance is the person's. Acceptance and deactivation of a Workspace constraint are a Workspace admin's act, on the Workspace's Constraints page or with `modernpath constraints accept <ref> --workspace --reason "USER:<date>: ..."` and `modernpath constraints deactivate <ref> --workspace --reason "USER:<date>: ..."`.

## Writing guidance per shape

| Shape | Write it as | Good | Bad, and why |
| --- | --- | --- | --- |
| Target platform | a named file and the value it must hold | "`config/runtime.toml` pins `runtime_version = \"3.2\"`; a change to it is a decision, not a bump." | "We run on the current runtime." No file, no value, nothing to judge. |
| Sanctioned mechanism | the forbidden thing, the sanctioned one and what to scan for | "Application caches use the shared cache store. A diff that adds module-level maps or local process state holding request data is a cache in disguise; name the file and the shared cache substitute." | "Use the shared cache for caching." Nothing forbidden, so nothing to find. |
| Design rule | the question the reviewer asks of the change | "Does every new or changed query name its columns, and is each preload used by the face that triggers it?" | "Keep queries efficient." An adjective, not a question. |
| Change obligation | the artifact the change must carry with it | "A change to a route under `/api/v1` updates `docs/api-contracts.md` in the same pull request." | "Keep the API docs current." No change, no artifact, no moment. |

## Refusals

The skill does not file:

- a rule it cannot make judgeable on a change: say which part no reviewer could decide on a diff, and ask for the file, the forbidden thing, the question or the artifact;
- a rule that restates an Active one, of the System or of the Workspace: name the Active ref with its scope and ask whether the person wants a revision of that rule instead;
- a rule that contradicts an Active or Proposed one without the person deciding which stands: name both refs and ask which stands before any write.

In each case say why and ask; do not file a weaker rule to get past the refusal.

## Interfaces

In: the rule, the list, the named files. Out: the constraint file and one `constraints create`. `modernpath constraints create --file <file>` is the skill's only store write. Accept and deactivate are the person's acts, `modernpath constraints accept <ref> --reason "USER:<date>: ..."` and `modernpath constraints deactivate <ref> --reason "USER:<date>: ..."`, and are forbidden for the skill, as is editing an Active rule's effective text. `--workspace` on the one write makes the record a Workspace constraint: it changes the route, not the rule that the write is the skill's only one; the same flag on accept and deactivate is the Workspace admin's.

The constraint file is one JSON object:

```json
{"title": "...", "statement": "...", "rationale": "...", "verification_method": "...", "rulebook": "..."}
```

`title` and `statement` are required; `rationale` and `verification_method` are optional, and an absent or blank one is stored as empty. When the person names a Rulebook, the file carries `"rulebook": "<name>"`, a name from `modernpath rulebooks list`; a Rulebook is a list for reading, not a scope, so it changes neither the rule nor the route; an absent key sends no Rulebook (a new rule is then Not in a Rulebook). Any other key is refused.

Report the ref and the state read back, the refs of any duplicate or conflict found, and the drafted acceptance reason. Acceptance stays with the person.
