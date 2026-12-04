---
name: rdd-plan
description: Prepare and save a reviewable plan and proposed content for a human-selected Epic before implementation approval. Use for new or materially changed scope, acceptance, or technical context.
---

# Prepare the Epic plan

Start the saved plan with a short, plain-language summary of what will change,
why it is needed, and its expected impact on users and affected parts of the
product. Put this before the detailed scope, requirements and implementation
approach so the human can quickly understand the proposed change.

For a small change, follow `PROCESS.md` §Small changes; this Epic planning
procedure does not apply.

Read `PROCESS.md`, the selected Epic and its requirement links. Inspect
relevant product documents, code and tests; do not treat repository state as
process authority. A delegated author gets the store reads it needs in its
brief and hands back the store writes and the questions for the human
(`PROCESS.md` §Delegated passes).

Before planning, read the Roadmap with `modernpath roadmap show`, which lists
each Initiative with the Epics it covers. Place the Epic's requirements in the
context of the Initiative its Epic is linked to, and name in the plan any
requirement that falls outside it.

If the plan already has an independent review, present the plan and that review
to the human through `rdd-entry-review`. Revise a reviewed plan only when the
human requests it. A requested revision gets one new review and, when it is
due, the full review before approval, then returns to the human; do not start
an autonomous revision-and-review loop.

A fix is a design change, and in practice fixes cause many of the findings of
the review that follows them. Before the new review of a requested revision:
- Make the smallest change that removes each finding. Add no name, folder,
  flag, general claim or record shape that the finding does not need.
- Change only what the material findings and the human's request need. Fix no
  other note in the same revision: each further fix adds text for the next
  review to fault. Propose to the human only the notes that `PROCESS.md`
  §Planning and readiness does not let you leave to the build, and leave the
  rest to the build or a follow-up record.
- Treat a correction a reviewer suggests, and each option you offered the
  human, as a claim to check, not as a verified fix.
- Give every claim, path, name, tool and record shape a fix adds the same
  reconnaissance as the first draft: a question for the code, answered with
  the file and the function or module. Run any tool a fix names. Follow a changed record shape, such
  as a trace, an obligation, a test link or an id, through approval, evidence
  recording and completion; a passing plan-ready check does not show that it
  works there.
- Check each change for side effects: search the plan body, every requirement
  field, the criteria and the test titles (stored with the test cases, not in
  the plan) for the old wording, and inspect what else reads the changed
  behavior, including code that reads any path, folder or name the change
  introduces and the actual output of any tool it names.
- Check each sentence the revision writes or changes, including one that
  carries an answer and one that a split moves, for each state in which it
  would be false, as step 8 says. Read every field and criterion of a
  requirement the revision corrects, and make them agree with each other
  before the save.
- Write a fix into the text it corrects. Keep review markers, round numbers
  and finding ids out of requirement fields and criteria as well as the plan
  body; the review record holds them.
- Give each plan save after a review a `--reason` that names the finding or
  decision each change answers. The plan history records which parts,
  requirements and criteria the save changed; the reason says why. When a save
  changes the plan body, name in the `--reason` the exact heading of every
  section it changed.
- Then give the changes to a read-only agent that did not write them, to check
  each fix against the code in the same way, and correct what it finds in those
  fixes. This
  check records no review. The read-only check reads the text you will save.
  Check a correction you make after the check once more, reading only the
  corrected text. A plan revision gets at most two such checks, a check of a
  correction included. When the second check still finds a problem, stop
  checking: give the human the open findings in the brief, and the human
  decides whether to save the plan as it stands for its review or to fix and
  check once more.

1. Confirm the exact Epic, its lifecycle and intended outcome. Preserve
   IDs and identify included requirements and explicit exclusions.
   Create or revise its plan only while it is `PROPOSED`. Once implementation
   is approved, use `PROCESS.md` §Returning to planning with an explicit human
   decision before changing the plan. Read back PROPOSED and withdrawn approval,
   then prepare the revision for fresh independent review and implementation
   approval. DONE stays closed; changed work needs a follow-up Epic.
   Include one or more UR/SR requirements covering all in-scope
   behavior, with explicit criteria and planned code/test traces. Use each
   kind as applicable for Epic work; plan-only acceptance checks do not
   substitute for requirements.
2. Ground claims in source passages, code, tests or observed runs. Verify
   important source references by reading the source; a path alone is insufficient.
   An approved handoff or specification is a source, not an answer to every
   question. Read it for the cases it leaves open, such as what happens on a
   failure, who may start an action and what counts as done, and put those to
   the human in step 3.
   Before writing the design, turn each claim it depends on into a question
   for the code, such as which transaction a write runs in and who calls it,
   and record the answer with the file and the function or module. Delegate
   many such reads to a read-only agent that returns the answers. Also search
   the stored requirements and the kit's own rules (`PROCESS.md`, the skills and
   the CLI reference) for anything the change would contradict. The search also
   covers the published requirements of completed Epics on the same behavior
   and other Epics' tests that assert text or behavior the change alters; name
   in the plan body, as `PROCESS.md` §Planning and readiness says, each such
   test and each such requirement that stays outside the plan.
   Find those tests by a search of every test file, the browser specs and the
   repository's own checks, such as those of its documentation. Search them for
   the words of each sentence the change rewords, each key or field it adds to
   an answer that a test compares exactly, and each element that a test counts
   or expects once. Find also every test that compares a whole request,
   answer, read or printed output to which the change adds a key, a field or a
   line. Such a test does not name what the change adds. Look for it among the
   tests that call each changed endpoint, command or read, or send each changed
   request: it compares the whole result, for example by an equality on the
   whole body, a snapshot or a golden file.
   Read the Epic briefing first (`modernpath epics briefing <id>`);
   `PROCESS.md` §Planning and readiness says how to use its records and its
   leads.
   Read each reconnaissance area of `PROCESS.md` §Planning and readiness that
   the change touches, in the files the project's instructions name for it,
   before you write the design, and write the plan's `Reconnaissance` section
   from what you read.
   Record the impact assessment before the plan save
   (`modernpath epics impact add`); `PROCESS.md` §Planning and readiness says
   what a finding is.
3. Before you put a product question to the human, look for its answer in a
   recorded human decision, then in a published requirement, then in the
   legacy system. When a source answers it, name the source in the plan: a recorded
   decision by its title, a requirement by its reference, or the file and the
   function or module. Do not ask or declare it again. Ask the human only what no source answers.
   A decision in the planning context of the Epic's Release or Initiative
   counts as a recorded human decision here, whether or not the context is
   agreed or locked. Apply it, name it in the plan as the source, and do not
   ask the human what it decides. When a Release decision and an Initiative
   decision disagree, ask.
   Then, still before drafting, list the questions only the human can answer
   and ask them in one batch:
   - conflicts with stored requirements, documented behavior or the kit's own rules;
   - which entry points, callers and paths are in scope;
   - names for any new user-visible label or term;
   - behavior at the largest expected input, such as bulk operations,
     notification volume, locks and timeouts;
   - how earlier answers apply after later changes;
   - data that is stale or partly written when the change runs;
   - the platforms and CI images the change runs on, and how its tests stay
     isolated;
   - who reads or generates each output and document the change alters.

   For each rule with states, such as a status, a verdict or a list with
   exceptions, give the human a table of its states with the questions. Start
   the draft after the answers. An author that cannot ask the human, such as a
   delegated agent, drafts only what the sources decide and returns the open
   questions with their options to the agent handling the task; the resumed
   author, or the agent handling the task, finishes the draft after the
   answers. Under an autopilot grant,
   `PROCESS.md` §Autopilot says which of the questions you may answer yourself
   and where you record those answers. If the prompt you ask through holds fewer questions than you have, ask the
   ones that change scope first and the rest in a next prompt. Declare each question as a decision through the CLI and name it in
   the plan's verification decisions. Give each question a one-line title that
   names the choice, and put its alternatives in `options`, with the
   recommended one marked; the background stays in the question text. Mission
   Control shows the title on a short card and the rest when the card is opened.
   Record the answer after the plan save,
   because the server accepts an answer only for a decision the saved plan lists.
   When a human answer adds a mechanism the plan did not have, such as a
   record, a command, a time limit or a file, do the reconnaissance for that
   part again before you write it into the plan.
4. Inspect affected control/data flow, persistence, interfaces, integrations,
   failure modes, dependencies and project test gates. For shared or persisted
   state, identify actual writers, readers, existing shapes, partial-failure
   behavior and recovery. Read the planning contexts of the Epic's Release and
   Initiative again before planning (`epics get <id> --fields planning_contexts --json`),
   plan within them, and name in the plan the decisions and assumptions it
   relies on and any it conflicts with. Read the System's Active Engineering
   Constraints at the same moment with `constraints list --state active`, open
   each one the change may touch with `constraints get <ref>` (the Active text
   is the current revision, not the row text when a change is pending), and
   name in the reconnaissance each Active constraint the change touches by its
   EC ref; a change that contradicts one is a question for the human.
   Use the live Initiative description as
   the business and UX specification. Keep technical detail specific to the Epic
   in its plan. Before drafting a new Epic from a selected Initiative, read
   `initiative get <uuid> --json` before `epics create` with its `line_id`.
5. Define behavior boundaries, acceptance scenarios, code/test targets,
   expected RED assertions, focused and proportional regression checks,
   operational and security risks, and the requirement content that completion would publish.
   The plan body lists none of the criteria the plan changes and, apart from
   `Reconnaissance`, states each fact in one section only (`PROCESS.md`
   §Planning and readiness).
   When the change is process or prompt text, state each rule in one place and
   let the other files name that place. A rule that several files repeat must
   change in all of them at once, so the plan lists every file that repeats it.
   A removal Epic retires published requirements through `retire` and
   removes their traces through `remove_traces`.
6. Create or reuse test definitions before readiness review. Declare
   every active criterion as a verification obligation,
   with test identity, boundary and expected observation. Identify changed
   criteria requiring RED, applicable boundaries and exclusion reasons, author
   context, and required human decisions using IDs issued through the CLI.
   Retain each declared question beside its effective human answer.
   This creates test definitions, not executable tests before approval.
   Retain criterion identities when their behavior remains the same; link the
   TestCases required to verify each criterion.
   Write criteria as observable behavior, with kit or prompt wording checked
   by phrase tests. State only what a test observes, not how the code gets
   there. A criterion may promise less than the code does: when a sentence
   keeps drawing findings because it describes more of the code than a test
   observes, promise less. Gate only on deterministic tests; plan a model-dependent
   run as a measurement reported at the end.
7. Record open questions, conflicts, assumptions, deferred scope and risk in
   plain language. Name each human answer in the plan by its declared
   decision, without quoting it (`PROCESS.md` §Planning and readiness). Record
   your reading of an answer as an assumption in the Epic's planning context
   (`epics update`, `shared_context`), where the human can correct it. A
   revision that carries an answer changes only what the words of the answer
   cover; a reading that changes behavior is a declared decision for the
   human. Do not invent a CLI command or local plan format.
8. Before the first review, check the draft:
   - every design claim cites the file and the function or module you read,
     as `PROCESS.md` §Planning and readiness says;
   - each expected RED says what the code does at the first commit and which
     assertion fails because of it;
   - the plan states behavior at the largest expected input, and the
     privileges and bypasses of any database or security mechanism it relies on;
   - every screen, serializer and other reader of changed data is covered;
   - each criterion that defines states, a verdict or a list holds for every
     row of a table of its cases, taken from the branches of the code that
     decides it or, for a new rule, from the table of its states in step 3;
     each user-visible sentence is true for each row, and the table stays in
     working notes, not in the plan body;
   - for each sentence of a rule that has states or cases, in a criterion, a
     requirement field or the plan body, name each state you can find in which
     the sentence would be false. Check in the code whether that state can
     occur, in the table of cases or outside it, and where it can, correct the
     sentence or the plan;
   - where a criterion or the plan body says "every command that", "each place
     that", "all tests that" or the like, find the members by a search of the
     code for the write, the call or the comparison itself. A search for a
     write looks for each place that writes the file or record by its name or
     path, not only for the callers of the helper that usually writes it. Name
     the search in `Reconnaissance`; a list of the members you already know is
     not that search;
   - the plan promises that two reads agree only where one function computes
     both;
   - each requirement and document outside the plan that the change makes
     untrue is named once, with what corrects it.

   Before every plan save, check in the text the save adds or changes that each
   behavior is stated once, in its criterion: requirement descriptions, boundaries and titles, test case
   titles and the plan body, including its opening summary, hold no condition
   of their own and refer to the criterion; apart from `Reconnaissance`, the
   plan body states each fact in one section only. Define each term the criteria rely on once, and use only
   the term elsewhere.

   Before the first review, count the characters of the saved plan body and of
   the criteria the plan adds or changes. Above about 25,000 in total, ask the
   human to split the Epic or keep it whole, as a declared decision. More than
   15 criteria is a reason to consider a split, not a limit. Count again after
   a revision, and tell the human the size when it is above about 25,000.
   Give the size in the presentation (`rdd-entry-review`), not in the plan
   body. Plans cut from one larger plan keep each definition they share in one
   of them, and the others refer to it.
9. Before the plan save, give each piece of work the plan leaves for later, not
   each exclusion, a Backlog record (`rdd-triage`); a small change that does
   the work closes the record (`PROCESS.md` §Small changes). Name the record,
   by what it holds, in the section of the plan body that names the deferred
   item. Before every plan save, carry into the plan, as step 7 says, each
   answer the human gave while the plan was being written. The agent handling
   the task gives an answer it received to the resumed author, or carries it in
   itself before the save. Read also each record the plan names as the home of deferred work
   or of a correction, and make it agree with the plan: it holds that work in
   words and does not propose what the plan withdrew. Save the plan through the CLI and read back the exact
   saved content. Then use the CLI to mark each backlog, gap or tooling
   record the plan delivers as routed to the Epic, with a reference to this
   plan save, and read the record back. Do the same when a later plan save adds
   a record. Obtain and record
   answers to declared decisions. Inspect the CLI's read-only phase readiness
   and correct structural blockers before retaining the review bundle; a missing
   independent review is expected at this point. When the plan changes a
   requirement that another Epic owns, request its first review only after that
   Epic's completion, unless the human chooses an earlier review. The
   implementation gate refuses the plan while the other Epic owns the
   requirement (`requirement_owned`). After that completion, read the published
   requirement again and bring the plan's proposed content up to date before
   you request the review. This plan's completion publishes the requirement as
   the plan holds it, so a stale plan would undo the other Epic's changes to its
   fields and retire the criteria that Epic added. When the System has Active
   Engineering Constraints, record the constraint review of the saved plan:
   judge each requirement of the plan against each Active constraint, write
   the links you propose (constraint, reason, evidence kind) and the gaps into
   a file and run `constraints review record <id> --file run.json`; show the
   person its proposals and gaps (`constraints review show <id>`) and ask the
   person to approve each requirement's link state with
   `constraints link approve <id> --file approve.json --reason "USER:<date>: ..."`
   before you delegate the independent review. The approval is the person's;
   a later plan save that changes a requirement's text outdates its link
   state, so record the review and ask last. Hand off for independent
   review, then present the saved plan and findings to the human. Do not change
   tests or product code in this pass.

Report the Epic ID, saved plan and proposed content, material decisions, sources and the
next phase. If saving or reading back is unsupported, surface that tooling gap.
