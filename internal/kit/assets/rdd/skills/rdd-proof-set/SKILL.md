---
name: rdd-proof-set
description: Set up the Proof Set of a modernization in place, have a person confirm its baseline, and run and record its steps until the Release closes. Use when a Release modernizes its own System, when a step is red or not up to date, and after each merged Epic of such a Release.
---

# Prove what must stay green

A Proof Set is the list of steps that show that the kept behaviour of a System still works while its code is modernized in place. A step is a test suite, or a comparison of output, data or screens. A person confirms one run of the steps on the old code as the baseline, and every later run is compared with it.

The project's own rules come before this skill. Read the project's `AGENTS.md`, `.modernpath/rdd/AGENTS.md` and `.modernpath/rdd/references/shared-gates.md` first. This skill names no command: the commands are in the `Proof Set` row of section `Operation lookup` in the CLI reference.

Start every session with the status of the Proof Set. It says at which stage the Proof Set is and what comes next.

| Stage | What it means | Part of this skill |
|---|---|---|
| Not defined | The Release has no Proof Set | Setup |
| Not run | A step has no run that a baseline can take | Baseline |
| Waits for a person | The runs are there, and no person confirmed them | Baseline |
| Confirmed | Every run is compared with the baseline | Runs |

## Setup

1. Read the Release, its keep, change and drop decisions, a Proof Set it already has, and the project's tests and scripts.
2. Ask whether the kept requirements were rechecked against the code at this commit. The answer informs the person and blocks nothing.
3. Sort the kept requirements by context into three groups: proven by tests, tests exist but are not linked, and no tests. Show the person the numbers.
4. For each context ask the person once how to prove what has no proof: add tests, add a golden or screen comparison, or review only. A review cannot be recorded yet, so such a requirement stays Not proved yet, with the person's reason.
5. Propose the steps. Start with the whole test suites that exist, and add a comparison only for what they do not show. Say for each step what it proves, how it runs, what it needs, whether it is required and what it covers. A required step holds the close of the Release until it is green. Name the tests of each dropped requirement too, with their own text: the drop decision then accepts that they are missing, and nobody is asked again.
6. Ask once for each comparison step whether its files and its log may be stored. Everyone in the workspace can read them.
7. Name golden files and compare scripts by the places the project itself keeps them. A golden file is a saved expected output. When a named file changes, a person has to confirm the change.
8. Commit the scripts before the baseline, in the commit that becomes the reference revision. When a reference revision that does not hold them is already chosen, ask the person to change it.
9. Show the person the dry run before you store the Proof Set. A Proof Set without a baseline is a draft: it can be stored again or deleted.

## Baseline

1. Run every step at one commit: the reference revision, or, while none is chosen, the commit of the old code that holds the scripts. Nothing is modernized yet at that commit. Follow the part One run.
2. When a test is red, say what failed. The person decides whether it is fixed now or accepted. When you fix a red in a new commit and a reference revision is already set, ask the person to make that commit the reference revision, and run every step at it. Without that, the platform keeps asking for a run at the old commit.
3. Show the person the dry run of the baseline: each step with its numbers, the accepted reds, the kept requirements that no step covers, and the commit that becomes the reference revision.
4. Stop there until they confirm it. Then record the baseline with their own words.

A changed step needs a new confirmation of the baseline. The runs that are already recorded can serve for it.

## Runs

- During an Epic, run the steps its change touches as often as it helps. Record a run when the person or the team wants to see it.
- An Epic that removes a dropped requirement lists it under `retire` in its plan. Without that its missing tests stay red.
- When an Epic removes every test of a step, the step cannot be green again. Take it out on the person's word.
- After an Epic is done and its merge commit is recorded, run every step at that commit or a later one. Until then its steps read not up to date.
- Before the close every required step is green. Read the status once more and tell the person which steps are not, and why.

For a red, say what failed and propose a fix or an acceptance. The person decides. Accept a red when the change was meant, such as a new total that an Epic asked for. The acceptance ends by itself when the test passes or fails in another way.

A changed golden file keeps its step from green although every test passes. Show the person what changed and why. They confirm it, or you restore the file and record the step again.

## One run

1. Use a clean checkout of the commit and write the output outside it. The checkout holds the full history, because the platform checks that the commit contains the baseline and the merged Epics.
2. Check what the steps need before you start. Ask once for everything that is missing: a tool, a service, an environment variable, a test account.
3. Run each step's own command in full, and keep its result files, its log and, for a comparison, the expected, actual and difference files.
4. Retry a flaky test before you record, and name it in the note.
5. Record a step that could not run as such, with the reason. Never leave it out silently.
6. Look at the dry run before each record. A missing or skipped test shows there. Look also at the lines it names as a possible secret.
7. Write in the note what a reader cannot see: where the step ran, what differed from its usual way, and which test was retried.
8. Read the status back and tell the person: which steps are green, which are not and why, and what comes next.

## Where a person decides

Five things are a person's: removing stored files, the baseline, an accepted red, a confirmed golden file, and taking out a confirmed step or changing its kind.

- Record each of them only on the person's explicit word, after they saw the dry run, with their own words.
- Otherwise stop and tell the person what waits for them. A general approval to build, to merge or to go on is not such a word.
- When stored files should not have been sent, tell the person which runs hold them. A removal takes all files of a step in each named run, for good. The results stay. The person says why in their own words, and any reason will do.
- When something changed since the dry run, the platform refuses the write. Show the new dry run and ask again.

## Rules

- Never edit a result, remove a test, or loosen a comparison or a baseline to get green.
- Never write a person's words for them.
- Put no secret in a Proof Set, a run or a note. Name the environment variable that holds it.
- Use test data only, never production data.
- Green steps prove requirements. They do not say that the Release is finished: its unfinished Epics are listed when it closes.
