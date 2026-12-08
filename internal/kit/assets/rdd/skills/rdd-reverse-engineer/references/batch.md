# Batch sweep

A sweep of a system with several bounded contexts runs as a chunked batch in one session: ask once, record each context's plan, process bounded file slices into staged groups, and record context by context.

## The batch question

Read the System's list of contexts before the batch question, and start the question from it. Ask once, for the whole batch: the repositories; the contexts, each with a code, a name, and the directories and shared mechanisms it owns; an id prefix per context for titles and file names; exclusion globs, each with one reason (generated, vendor, fixtures); the stored requirements to keep, by id; and unattended: yes or no. A context on the list keeps its code and the list's name; a new context needs a code and a name that no listed context has. Write the answer to `batch-plan.md`. It is never asked again: a resumed session reads the batch folder instead. The context code and name fill every requirement's `context` and `context_name`.

## Batch folder and slices

`.modernpath/reverse-engineering/<batch>/` holds `batch-plan.md` and `batch-summary.md` and, per context, `<context>/notes.md` (covered surface units, remaining files, near-matches reused or replaced with `replaces: <stored id>`), `<context>/groups/*.json`, `<context>/open-questions.md`, and `<context>/groups/recorded/` (written by `record --dir`: the copy and receipt of each recorded file, the note of each refused file).

Work in bounded slices (groups of files implementing related behavior, small enough to read whole) using the rules of [requirement quality](requirement-quality.md), including the rule for what each requirement has, with what each value means, and `requirements search` for reuse. Stage `<context>/groups/*.json` in the record input shape, noting surface units covered out of total, reused/replaced near-matches, and open questions in `<context>/notes.md` and `<context>/open-questions.md`. Each staged file refers only to itself, earlier files in lexical order, or the store through reference entries.

## Check and record

Run `modernpath reverse-engineer check --dir <context>/groups` and rewrite what fails from the code. The store does not enforce this. Then record each context with one call: `modernpath reverse-engineer record --dir <context>/groups`. Never loop over `record` in the shell: one store command per shell call. The folder is not atomic, only each file's request. Classify the result:

- Sign-in, permission, server-request or binding failure: stop the batch and tell the person. Long runs outlive tokens; sign in again and rerun.
- `local-write` or `local-read`: the batch folder could not be written, or a staged file could not be read; stop and tell the person.
- Content refusal: the file wrote nothing. Fix it in place from the code and rerun, or note it in `open-questions.md` and move on. When the refusal names no content problem, rerun with `--retry-refused`.
- Check failure: rewrite from the code, check again, and record with an open question when it still fails. A file left out of slice notes is still staged work: ground it the same way and never delete it. Never hold a staged file back or move it out of `groups/`: the server refuses what it cannot accept, and `record --dir` notes the refusal.
- Server, unknown-outcome, rate-limit or connection failure: wait and rerun, which resumes, at most 3 times for the same file and reason; then log the context unfinished and go on.
- Changed after record: never edit a recorded file. Make a new file with new UUIDs, list it with the old id under `Replacements:` and make the old record obsolete in the end order below.
- To add what a requirement has to requirements already recorded, stage a new file of reference entries `{kind, id, what_it_has}` under their stored ids, never with new UUIDs. When the server refuses the file with `requirement_in_progress` or `requirement_owned` for one of them, remove that entry, record the file again and record the entry in a later file once its Epic is done. List the entry in `open-questions.md`.

Receipts only help resume; the store is the authority. Read back with `requirements get` and `traces list`.

## Stop list

The batch stops only for a sign-in, permission, server-request, binding, `local-write` or `local-read` failure, a refusal (`.modernpath/rdd/AGENTS.md`), or a question only the person can answer that blocks a whole context. Every other gap goes to `open-questions.md` and the batch continues.

## Sample read and merge

Run [Independent sample read](requirement-quality.md#independent-sample-read) from a read-only context independent of the author on each context's records and cited code. For each weak, wrong or not-a-requirement verdict, correct the record from the code and the reasons given and obtain a fresh read. Apply the [rules for reused records](requirement-quality.md#identities-and-links) to any kept or reused record in the sample. The summary reports the first read's counts beside the final ones. Run `modernpath reverse-engineer check --dir <context>/groups --repo <key>=<dir>` for each context and copy its linked, excluded and unresolved counts into the summary. `<dir>` is the context's own directory, never the repository root (repeat `--repo` for each directory the context owns), with one `--exclude` per exclusion glob of `batch-plan.md`. The end order is fixed: record every context, run the sample read and record its fixes, make replaced stored records obsolete with each result under `Replacements:`, all before writing `batch-summary.md`. On a refused obsolete call, stop further obsolete calls, write `batch-summary.md` with the refusal verbatim, then end the batch; every other field is still filled. Then merge: link shared system requirements to the user requirements they serve, list duplicates by outcome, combine the open questions, and write `batch-summary.md` with, per context, the check result, linked, excluded and unresolved file counts, system requirements without a verifies trace and user requirements without a serving system requirement, each by id, the sample verdicts, refused files, `Replacements:` (new id, the stored id it replaces, and whether the stored record was made obsolete or the refusal verbatim), open questions, and finished or unfinished under [coverage](coverage.md), including the linked sample-quality thresholds. The batch is not done until `batch-summary.md` has every field for every context; a session that resumes a batch whose summary lacks one finishes it.
