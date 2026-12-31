# Changelog

## Unreleased

- **A round review records for the Epics that need one.** `initiative
  review-bundle` gives each Epic `review_needed` at `plan-ready` and
  `implementation`. A plan review file for `initiative review` may name in
  `epic_ids` the Epics reviewed: the write records a review for exactly those
  and keeps the others' latest reviews, answering `recorded` and `kept`. It
  refuses `round_review_invalid_selection`, `round_review_findings_not_recorded`
  and, with 409, `round_review_selection_stale`. Round approval accepts each
  Epic's current passed round review of the same Initiative from any round,
  and refuses another Epic with `round_review_required`, which the round
  `implementation` check also names. A build or completion of a partner of the
  same round review no longer outdates the plan review unless it touches a
  requirement both plans change; a trace that an older build, restoration or
  completion wrote, before they stored the trace's `updated_at`, still counts.
  A completion of another Epic that publishes or retires a requirement of the
  plan is `requirement_edit`; a standalone requirement completion is not.
  `epics gates check` and `initiative check` print `plan reviews: <count> of
  3 (<remaining> left)` for a PROPOSED Epic; the cap counts each Epic on its
  own. After an uncertain round answer, read the round review bundle before
  retrying. Deploy the server first: an older server refuses a file with
  `epic_ids` as `invalid_review` and serves no `plan_reviews`, which prints as
  before (Epic 652, UR-1056, SR-5521 to SR-5525).

- **A Release closes on what it delivered.** Activating the next Release no
  longer refuses to close the current one only because an Epic of a later
  Release revises a requirement the current one delivered through DONE Epics;
  the close keeps that requirement's placement and the later Epic's lock. The
  Release page reads it as done, with `Being revised in Epic <n>`
  (`revised_in_epic` on the item). An open Release's empty Additional work
  reads done in `roadmap show`, Chat and the Release page; Chat's Roadmap
  reads give each Initiative `done`, the HTTP summary is unchanged (Epic 647,
  SR-5507, SR-5508).
- **A criterion held elsewhere is named.** `epics plan save`, its
  `--dry-run` and `epics plan approve-implementation` print `criterion <id> at
  <path> is held by <owner>.` when a criterion belongs to another requirement,
  an Epic or another Epic's plan; an owner in another System reads `a
  requirement in another System`. With `--json` the refused save or approval
  writes the server's error object and exits non-zero. The server's 422 body
  changes from `{error: "criterion has other owner"}` to `{error: {reason,
  message, criterion_id, path, in_file, owner}}`, and the dry run's conflicts
  gain `path`, `in_file`, `message` and `owner.ref`; `owner.epic_id` of a
  stored criterion is now the Epic changing that requirement. Deploy the server
  first; an older CLI prints the reason and message, and prints an empty
  holder for a dry-run conflict whose owner is in another System (Epic 639, SR-5504,
  SR-5506).
- **Completion takes the person's words once.** `requirements update
  <ref> --file done.json --reason "USER:<their words>"` completes a
  requirement or a standalone proposal with `work_status` `DONE` and no
  `source` in the file: the server takes the `--reason` as the source. A
  `source` in the file still wins. Rollout: the server first. An older server
  still refuses the reason alone (`attributable_decision_required`, and the hint
  now says to put the same words in the file as `source`). An older CLI against
  the new server completes the requirement but reports a failed receipt check,
  so use this CLI for the reason-only form (Epic 648, SR-5511).
- **The Roadmap dry run refuses what the apply refuses.** `roadmap apply
  --dry-run` checks an approved Epic's move against its approval Initiative and
  Release as the plan's earlier operations leave them (a planning context set,
  an Initiative archived, a Release made a Modernization Release), so the dry
  run and the apply give the same `approved_epic_placement_locked` refusal at
  the same index. Server change only (Epic 648, SR-5509).
- **The plan review bundle holds every planned TestCase.** `epics gates
  review-bundle` lists in `review.test_cases` each TestCase a `verifies` trace
  of the plan names, and in `review.missing_test_cases` each one it cannot
  read, as `obligation` `trace` with the trace's place in `plan.traces`. Gate
  reports do not change. `requirements get --fields` is documented as it
  prints, the fields in alphabetical order of their keys (Epic 648, SR-5510,
  SR-5512).
- **The files behind each step are stored and can be downloaded.**
  `modernization record` also sends the result files of a step, its `log` and the
  `files` the run file names, whether the step is green, red or could not run. It
  asks for a dry run first, refuses what passes a limit before it sends anything,
  and warns about lines that look like a secret without printing them.
  `modernization proof --step <key> --files` lists them, `--run`, `--test` and
  `--role` choose, and `--save-to` saves them below a folder or in one new zip;
  `--all --save-to` saves every run of the Release. `proof`, the baseline's dry
  run and the readiness in `roadmap` name steps without output files. An older
  server takes the record without files, and the command says so (Epic 641,
  SR-5454, SR-5455, SR-5458).
- **Steps say which requirements they cover.** A step of a Proof Set can state
  `covers`: requirements and contexts, with all its tests or with those whose
  names start with a text. `modernization baseline --dry-run` names the kept
  requirements that no step covers. `modernization proof` gives the numbers, and
  `--coverage` lists each kept requirement with what its steps say, limited by
  `--step` or `--uncovered`. `modernization record` names a text that no test
  starts with. `roadmap proof` prints, for example, `Covered by 2 steps, all
  green` beside the level, which does not change. A file without `covers` takes
  the statement out, and the answer says so. Needs a server with the same
  change; an older one refuses the field (Epic 633, SR-5459 to SR-5461).
- **Files sent by mistake can be removed.** `modernization remove-files` removes all
  files of one step in 1 to 50 named runs for good, on a person's word after a dry
  run, also of a baseline and after the close. The results stay, and `proof`, its
  file lists, the baseline's dry run and `record` say who removed the files, when
  and why. `modernization proof --all --files` lists every run of the Release that
  has files. `--save-to --json` reports `removed` or `runs_removed`. Needs a server
  with the same change; an older one says `This server cannot remove proof files
  yet` (Epic 644, SR-5543).
- **What comes next for a Proof Set.** `modernization proof` ends with a `Next:`
  line in the words of the platform, and the kit holds the skill `rdd-proof-set`,
  which sets a Proof Set up and runs it. An older server gives no such line
  (Epic 634, SR-5462).
- **The tests of a dropped requirement need no second word.** When `covers` names
  tests for a requirement decided as drop and a done Epic retired it, its missing
  tests are no red. `modernization proof`, `record` and `baseline --dry-run` print
  how many, with the requirement and the Epic, and the dry run says beforehand for
  how many tests a person is still asked. Needs a server with the same change; an
  older one keeps the tests red (Epic 651, SR-5526, SR-5459).

## v0.34.0 — Modernization Proof Sets, build records and requirement reads

Released on 2026-12-30 from monorepo commit `0e5ad57528`.

- **Reads show in-flight criteria and test links.** `requirements list
  --criteria --json` and `requirements get` carry `criteria_source`
  (`published`, `recorded` or `none`) and `planned_in_epic` (the Epic changing
  the requirement, with role `revises` or `retires`); in text `requirements
  get` names the Epic and the command that shows its planned criteria. The
  criteria shown stay the stored ones. `requirements list --criteria` refuses
  a server that serves criteria without `criteria_source`; `requirements get`
  prints nothing for the fields against an older server. Each `test_cases`
  entry of `epics gates review-bundle` lists its `code_traces`, the source
  files it is linked to with repository key and path. Needs a server with the
  same change for the new fields (Epic 638, backlog 1974, 1903, 1975).
- **Open standalone proposals block approval by name.** `epics gates check
  --phase implementation` reports an `open_standalone_proposal` blocker for
  each requirement of the plan an open standalone proposal holds: the
  requirement, the proposal, its generation, who saved it and when, and how to
  cancel or complete it. Implementation approval with an open proposal now
  answers 409 `epic_gate_blocked` with that blocker instead of 422 "proposal
  conflict"; the rare refusal inside approval's lock answers 409
  `proposal_conflict` with the same fields (Epic 637, backlog 1953).
- **Planning-field refusals say what is wrong.** A refused `shared_context`
  lists the unexpected, missing and accepted keys, or names the key whose
  value is wrong. A refused impact assessment names the item (`items[i]`) and
  the field, lists the accepted values for a field or `target_type`, and names
  a finding id an earlier item already uses (Epic 637, backlog 1976).
- **`constraints link attest` in a linked worktree.** The commit is now the
  HEAD of the linked worktree the command runs in, not the main checkout's, so
  attestations made from a worktree name the code they are about. Another
  repository nested in the workspace still never supplies the commit
  (SR-5193, backlog 1961).
- **Proof Set of a modernization in place.** `modernization proof-set
  set|show|copy|delete` keeps the steps, such as a test suite, that must stay
  green; `set` warns about text that looks like a secret. `modernization record`
  also takes `steps`: it reads every test from TRX, JUnit and `go test -json`
  files, and names each test that is red, missing or newly skipped against the
  baseline. `--dry-run` shows this and stores nothing, `--agent` names the agent.
  `modernization baseline` records a person's confirmation, after a dry run with
  a digest. `modernization proof` reads each step as green, red or not up to
  date, and `--step` lists its differences. Files without steps work as before.
  Needs a server with the same change; an older one stores nothing and the
  command says so (Epic 630, SR-5444 to SR-5449).
- **Accept a red test in a person's own words.** `modernization except` records,
  after a dry run with a digest, that a person accepts named red tests of a step
  (`--test`, repeatable, or `--file`; `--epic` names the Epic that changed them
  on purpose). The first later run in which a test is not as accepted ends its
  exception. `--withdraw` takes it back. `modernization proof`, `record` and
  `baseline` print exceptions. `modernization proof-set set` and `copy` take
  `--words`, `--reason` and `--digest` to take out a confirmed step or change its
  kind. `releases activate` names the Release and the steps when the Proof Set
  refuses the close (`proof_set_not_green`). `releases set-reference-revision`
  also works when only a baseline of a Proof Set is recorded. Needs a server with
  the same change; an older one stores nothing and the command says so (Epic 631,
  SR-5450 to SR-5452).
- **Changed golden files wait for a person.** A step of a Proof Set can name its
  golden files, the saved expected outputs, and its compare scripts
  (`golden_files`, `compare_scripts`). `modernization record` sends Git's id of
  each. A file that changed since the baseline keeps the step from green until
  a person confirmed it with `modernization golden`, which lists the changes in
  groups of the same change with their differences. `--group` and `--path`
  choose what to confirm, and `--withdraw` takes a confirmation back.
  `modernization baseline`, `proof` and `proof-set show` print the files. A
  step that names nothing works as before. Needs a server with the same change;
  an older CLI is refused for a step that names golden files (Epic 632,
  SR-5453, SR-5495).
- **`roadmap apply` names who holds a requirement that refuses a
  `move_epic`.** With and without `--dry-run`, each `requirement_locked`
  entry of the server's answer prints as `operation <n> (<op>):
  requirement_locked — <requirement> is held by <name> in Epic <id>.`, `in
  standalone work.` when no Epic holds the lock, or with the server's sentence
  when the lock has no current holder. The apply now reads the entries the
  server nests under `error` when a lock is the first refusal, so it prints the
  operation number too; other entries keep their line and order, and an older
  server's answer without entries prints as before; `roadmap apply --help`
  says which locks refuse a `move_epic` and how the entries read. A server with the same
  change no longer refuses a `move_epic` for the moving Epic's own locks held
  by the person applying the plan, and its dry run refuses at the index the
  apply does (Epic 628, UR a36e185a, SR-5338, SR-5337).
- `epics gates declare-decision --help` shows the question file, the rule for
  each field and an example refusal. Until now it listed only the flags, and the
  rules were only in `epics gates --help`. It also says where the decision ID
  is: `content.id` of a single reply, each item's `id` in a batch reply. Run
  `modernpath install` to refresh the CLI reference (SR-4625).
- Server: a refused `epics gates declare-decision` says what to fix in the
  field at fault, and names an option by its place, for example
  `options: The first option has the key "tested_no_cap". Use a key of 1 to 8
  ASCII letters or digits, such as A or B.` It used to print the message for
  answering a decision. A key that is not a string, such as `1`, is refused as
  such, and a single question that is not a JSON object gets the message a batch
  item gets. The code and the field are unchanged; scripts that match the exact
  refusal text see the new message (SR-4625).
- **`epics build record` revives a held trace and names the one it cannot
  revive.** A stale or deleted trace of the same System and link kind that
  already joins a TestCase or requirement and its file in the same direction,
  and that the approved plan does not remove, no longer refuses the build
  record with `trace_endpoints_held`: the server makes it active again, audits
  it and lists it as `restored` (a dry run answers the same). Any other holder
  is still refused, and the printed message now names its id, link kind and
  status; a holder of another System is not named. `traces list
  --entity-type <type> [--entity-id <id>] --status deleted` lists deleted
  traces, and its `--json` rows keep each trace's `deleted_at`; `--status all`
  still leaves them out. Needs a
  server with the same change: an older one refuses the revival with
  `trace_endpoints_held` and `--status deleted` with a 400 (Epic 629,
  SR-5441, SR-5442, SR-5443).
- `epics build record` sends the outcome and the test-file trace of every
  TestCase the plan's `verifies` traces link to a criterion of its
  verification, not only the declared one, so a criterion with several tests
  no longer stays `criterion_coverage_incomplete` at completion review. A
  TestCase it leaves out is reported with the reason that applies. These tests
  now follow the rules of a declared one, so the command refuses, sending
  nothing, a result of one with no test file, with its UUID in several files
  and nothing to choose one, or with uncommitted changes in its file. The
  server refuses one that also verifies an in-progress requirement another
  member holds (`requirement_locked`), until that requirement leaves
  IN_PROGRESS or is taken over. Needs a server with the same change: an
  earlier one refuses the whole request with `trace_not_in_plan` or
  `test_case_not_obligation` for such a plan (Tooling 1587, SR-4875, SR-4876).
- **`epics build record`: a test that did not run no longer takes a same-named
  test's pass.** A `tests` entry of the build handoff matched by test name
  alone. A pass now counts for an entry only when it comes from the entry's
  file (for Go, its package) and every test of that name in the file has a
  result. When the result file does not say where a test is, the name decides
  if no other test can claim it, and the output says "Matched by name only". A
  TestCase with a listed result that does not count is not recorded as a pass,
  with the reason; a failure that may be its own still counts. A
  listed pass that carries another TestCase's UUID is skipped. A result that
  two tests of one file could have given, such as `loads` in two suites, is
  refused instead of passing the one with the UUID comment, or both. This also
  applies to declared tests, so a handoff that recorded before can now leave a
  test out or be refused; for an inherited test, name the file of the class
  that runs it. A UUID in the test name or a `test_case_id` trait always
  decides (Tooling 1878, SR-4875).

## v0.33.0 — Roadmap, Rulebooks and agent workflows

Released on 2026-12-28 from monorepo commit `05832963f8`.

- `traces list` shows the repository and path for source files when Core
  supplies them. Use `--json` for the file ID and the new `repository_key`,
  `path` and `label` fields. Older servers continue to show file IDs.
- `autopilot list`, `get` and `check` recover and verify recorded grants in a
  fresh CLI session. They require a Core version serving the corresponding grant
  read routes. Confirm a discovered grant before resuming under it.
- `modernpath install` writes matching skill copies to `.agents/skills/` and
  `.claude/skills/`. It tracks references across both directories and
  `.modernpath/rdd/skills/` in `.modernpath/skill-references.json`.
  It creates or updates the managed blocks in `AGENTS.md`, `CLAUDE.md` and
  `.github/copilot-instructions.md`. A missing `CLAUDE.md` becomes a regular
  file that imports `@.modernpath/rdd/AGENTS.md` and `@AGENTS.md`. Existing
  links between the two root files keep one `AGENTS.md` block. The JSON
  preview lists created, merged and aliased instruction files.
  Install and preview stop before writing if a new copy conflicts with a
  custom skill or a link redirects the write outside the repository.
  `modernpath hooks install --pi` now points `.pi/settings.json` at
  `../.agents/skills`, migrating exact legacy `../.claude/skills` entries and
  removing only exact managed entries on `modernpath hooks uninstall` so user
  entries such as `~/.claude/skills` and `~/.agents/skills` stay untouched.
  `modernpath init` and `modernpath install` now un-ignore
  `!/.modernpath/skill-references.json`. **Upgrade note:** once
  `.modernpath/skill-references.json` carries `.agents/skills/` entries, older
  CLI versions refuse that manifest until upgraded; have every teammate upgrade
  their CLI before committing the new install (Epic 576, UR-1010, SR-5254,
  SR-5256, SR-5119).
  Upgrade CI at the same time. Run `modernpath install --check` after installation
  and before `modernpath hooks install --pi`. Pi keeps a working legacy setup
  if the new mirror is incomplete. Current Pi extensions prefer the workspace
  CLI. Use the new CLI for hook removal, which leaves installed skills intact.
  Installation protects hard-linked copies and checks instruction links and
  shared directories. It stops before deleting a retired skill if a customer
  file link in the other skill directory still points to it.
  Existing links between matching skill folders work in either direction.
  The manifest also records both `mp-knowledge-search/SKILL.md` paths so
  upgrades can refresh a shared copy. Hook settings and ignore files keep
  their in-repository links. A service can share the Git root's `AGENTS.md`.
  `prepare` reports kit check errors.

- Process kit: retired `.modernpath/rdd/PROCESS.md`, ten fragmented phase
  skills (`rdd-discover`, `rdd-plan`, `rdd-cold-review`, `rdd-entry-review`,
  `rdd-build`, `rdd-verify`, `rdd-completion-review`, `rdd-deliver`,
  `rdd-triage`, `rdd-audit`), standalone reviewer agent definitions, and
  `delegated-build.md` in favor of a concise `.modernpath/rdd/AGENTS.md`,
  `.modernpath/rdd/references/shared-gates.md`, and twelve self-contained
  workflow skills (`rdd-start`, `rdd-small-change`, `rdd-epic-plan`,
  `rdd-epic-build`, `rdd-epic-complete`, `rdd-autopilot`,
  `rdd-reverse-engineer`, `rdd-reverse-engineer-verify`,
  `rdd-reverse-engineer-accept`, `rdd-modernize`, `rdd-constraint`,
  `rdd-pr-review`) organized around four clean delivery lanes sharing generic
  Epic lifecycle skills (`rdd-epic-plan`, `rdd-epic-build`,
  `rdd-epic-complete`) and shared gate rules. `modernpath install` removes the
  retired files on upgrade while preserving client files. Authorized workspace
  members can confirm requirement retirement, `rdd-epic-plan` documents
  `roadmap open-for-change`, and `rdd-epic-plan`, `rdd-epic-complete`, and
  `rdd-pr-review` carry their read-only review checklists (including the
  note-classification rubric) inline (Epic 568, UR-977, SR-5188, SR-5189,
  SR-5190, SR-4653).

- New: `modernpath roadmap agree` records the agreement of the Now plan of the
  person signed in to modernpath, on their explicit word: `--dry-run` first,
  which writes nothing and prints whose agreement a write records, the Status
  page's "You agree to" sentence, each Initiative in Now with its rows, their
  agreed levels of proof and what changed since the latest agreement, the
  planning context the agreement locks and the plan's digest; then, on the
  person's yes, `--words "<their words>" --reason "USER:<date>: <their
  words>" --agent <slug> --digest <the digest>`. While a business owner is
  named it records only the business owner's own agreement, from their own
  sign-in. It records a yes only. It refuses before sending a missing flag, a
  `--reason` that is not `USER:` followed by text and a bad agent name.
  Server: `POST /api/roadmap/agreement/decision`, which refuses
  `nothing_to_agree`, `business_owner_session_required`, `forbidden` and
  `plan_changed` (Now changed since the dry run), and whose agreed event keeps
  the source and the agent; `GET /api/roadmap/agreement` answers
  `agreement_summary`, the sentence the Status page shows beside Agree to Now.
  The CLI guide has a section "Record the agreement of the Now plan on a
  person's word" and no longer says that no agent or command records the
  agreement. Run `modernpath install` to refresh the CLI reference.

- Changed: while no business owner is named, any member of the team agrees
  the Now plan, not only a workspace admin. `roadmap show` names `A member of
  the team` on an Initiative's agreement line while none is named (it named `A
  workspace admin`), and the help of `roadmap show`, `roadmap open-for-change`
  and `epics plan` and the CLI guide speak of the latest agreement, which the
  business owner gives, or a member of the team while none is named. Server:
  `POST /api/roadmap/agreement` records a member's agreement while no business
  owner is named, checks who may agree under the Roadmap's lock, and
  `GET /api/roadmap/agreement?view=state` answers `for_you`; the approval
  check's messages speak of the latest agreement. Run `modernpath install` to
  refresh the CLI reference.

- Process kit: `rdd-modernize` says that an agent records a person's choice of the reference revision, or their agreement of the Now plan, only on their explicit word and after showing them the command's dry run, and never chooses or agrees on its own; that while no business owner is named a member of the team agrees the Now plan; and that the latest agreement, a member of the team's, then counts for implementation approval. `rdd-epic-plan` says that such an agreement locks a planning context (small change). Run `modernpath install` to refresh the installed skills.

- New: `modernpath releases set-reference-revision --release-id <id> --commit
  <commit> --words "<the person's words>" --reason "USER:<date>: <their
  words>" --agent <slug>` records the signed-in person's choice of a
  Modernization Release's reference revision, on their explicit word, with
  `--dry-run` first, which needs none of `--words`, `--reason`, `--agent` and
  `--digest`, as the dry run of `roadmap agree` does, and prints the message
  and a digest, and then, once the
  person confirms what it showed, the write with `--digest <the digest the dry
  run printed>`, which every write needs. It sends the commit as its full lower-case id, resolving a short id, a
  branch or a tag with git in the folder it runs in (in place) or in
  `--legacy-checkout` (onto a new system), and refuses before sending a
  missing flag, a `--reason` that is not `USER:` followed by text, a bad agent
  name and a commit it cannot resolve. `roadmap show --readiness` names the
  command in the reference revision's Next line, and the CLI guide has a
  section "Set the reference revision on a person's word". Server: `PUT
  /api/compliance/releases/:id/reference-revision/decision`, whose events keep
  the person's words, the source and the agent. A set reference revision can
  be changed while the Release is open, in place as onto a new system, and the
  dry run's message says what the write does (in place: the Releases that move
  together, by name, the replay tests that stop counting and what they need,
  the lower levels accepted by name and the Epics with a recorded merge
  commit; onto a new system: the replay tests that stop and start counting,
  whether the new commit is in the analysed history and the lower levels
  accepted by name; on a first setting in place the other Releases it sets).
  A write without `--digest` is refused before sending, the server refuses
  one without a digest with `digest_required`, and a digest that no longer
  matches what the write would do with `dry_run_outdated`: run the dry run
  again and show the person what it says now. `--confirm` is not a flag of
  the command. A `--reason` over 2,000 characters is refused with
  `source_too_long`. Run `modernpath install` to refresh the CLI reference.

- `modernpath roadmap show` and `modernpath roadmap proof` print an
  Initiative's Reference revision lines (`Record the legacy test results`,
  then `Set the Release's reference revision`) after the lines of its planning
  steps and before every other line of what it waits for, the lines of its
  linked work and its acceptance and open-difference lines included, in the
  order the server now gives `waiting_for`. The help of `roadmap show` and the
  CLI guide say so. Server: `proof_waits_for_legacy_results` and
  `proof_waits_for_reference_revision` come first in `waiting_for`; the other
  proof items stay after the acceptance and the open differences. Run
  `modernpath install` to refresh the CLI reference.

- `modernpath roadmap apply` sets up and changes a Modernization Release.
  `create_release` takes `release_type`, `legacy_system_id`, `scope` and
  `confirm_overlap`, and the new `update_release` changes an open Release
  (`release_id`; `name`, `target_period`, `deadline`, `roadmap_horizon`,
  `release_type`, `legacy_system_id`, `scope`, `confirm_new_work`,
  `confirm_overlap`), through the writes of the web app's New release and
  Edit release. `--help` lists every field of each operation. The receipt
  prints each result's summary on a line of its own under the result (a
  receipt saved before prints as before). An error that carries a message
  prints it after its reason and no other sentence, after `scope_overlap` and
  `replacing_initiatives` the command prints the confirmation to add on the
  person's word, and `unknown_field` prints the allowed fields. Server: the
  new refusals `release_created_in_plan`, `same_legacy_system_twice` and
  `release_change_not_first`, and the dry run says what a horizon move or a
  new target date does to the agreed Now plan.
  The CLI reference's refusal table has a row for each refusal of
  `create_release` and `update_release`. Run `modernpath install` to refresh
  the CLI reference.

- `modernpath roadmap show --readiness` prints `Nothing to close yet · This
  Release holds no Epic.` and nothing after it for a Modernization Release
  that holds no Epic and for which the close page would list nothing to do
  (the close readiness read's `nothing_to_close`), in place of `Can close:
  yes · No blocker.`. A Core without `nothing_to_close` gets the Can close
  line as before. Under a Release in place with no test result recorded, the
  Next line reads `Next: record this System's test results under this Release
  with modernpath modernization record, run in a checkout of this System,
  then a person chooses the reference revision on the Release page's
  Modernization tab, or an agent records their choice with modernpath releases
  set-reference-revision.`, with no `--legacy-checkout`. Server: the refusal that
  asks for the next Modernization Release names the System it belongs to and
  the legacy System it replaces ("for New orders that replaces Legacy orders
  and covers Orders"). Run `modernpath install` to refresh the CLI
  reference.

- `modernpath epics impact list|add|update|remove <epic-id>` list and change
  single findings of an Epic's impact assessment: what the planned change
  does to the published requirements, test cases and code files that already
  exist. `add --file` takes one finding (`target_type`, `target_id`,
  `display_ref`, `description`, `proposed_action`) or `{"items": [...]}`,
  keeps the stored findings with their ids and order, and prints the new
  findings with the ids the server assigned. `update <finding-id> --file`
  changes `description`, `proposed_action` or both; `remove <finding-id>`
  takes one finding out. A finding with an `id` or an unknown key, and a
  finding id the assessment does not hold, are refused before any write. The
  Epic must be PROPOSED. The commands read and then write the whole
  assessment, so of two writers at the same moment one change can be lost.
  The installed `.modernpath/rdd/AGENTS.md`, `rdd-epic-plan`, and the CLI
  reference ask the planner to record the impact assessment before the plan
  save, and the plan review checklist in `rdd-epic-plan` reads the
  `impact_assessment` that the review bundle now carries (needs a Core with that
  change). A missing impact assessment blocks nothing. Run `modernpath install`
  to refresh the process and the CLI reference.

- Server: an Epic created in Chat, by promotion from an idea or a finding, or
  by the pull request linker now gets its embedding at creation, and a daily
  job fills the Epics that have none, so the Epic briefing can give leads for
  them.

- `modernpath epics briefing <id>` reads the Epic briefing: what the store
  already knows about an Epic and its files before planning starts. It prints
  one JSON object with the stored records (`files`, `traces`, `epics`,
  `impact_assessment`, `planning_contexts`, `engineering_constraints`) and, as
  a separate key, `leads`: code files and analysis documents similar to the
  Epic, found from stored embeddings without an AI call. `--path <p>`
  (repeatable, at most 50) adds the records of the source files with exactly
  that path. More than 50 paths, and a request over 8,000 bytes once encoded,
  are refused before any request. `--json` is accepted and changes nothing.
  The installed `.modernpath/rdd/AGENTS.md`, `rdd-start`, `rdd-epic-plan`, and the
  CLI reference tell the planner to read the briefing first and that a lead is
  not scope, not a trace and not a fact. Needs a Core that serves
  `GET /api/work/epics/:id/briefing`; an older server answers 404 and the
  command says so. Run `modernpath install` to refresh the process and the
  CLI reference.
- A plan review of a PROPOSED Epic now also goes out of date when another Epic
  records a build on a file the plan names. The gate names the cause
  `other_epic_build` and lists the other Epics in `epic_ids`; `epics gates
  check` prints them on an `epics:` line after the `causes:` line, and
  `--json` passes `epic_ids` through. The server reads the `build_recorded`
  events, which now list the source files a build implemented
  (`source_file_ids`), so a build recorded before this change is not seen and
  a build record that writes nothing gives no cause. `rdd-epic-plan`
  (`references/review-of-the-change.md`) names the cause and what the reviewer
  reads for it. Needs a Core that returns `epic_ids`. Run `modernpath install`
  to refresh the process and the CLI reference.
- `roadmap show --readiness` says whether each open Modernization Release can
  close and what stops it (Epic 563). Under each planned or active
  Modernization Release whose legacy system exists, after its Readiness
  block, it prints `Can close: yes` (with the number of carries) or `Can
  close: no`, how many blockers stop the close, and one line per blocker with
  its remedy, from the read behind Ready to close? on the Release page. It
  sends one more request per such Release; when that request is refused or
  fails, one line says that whether the Release can close could not be read,
  and why. `--json` and a run without `--readiness` are unchanged.
- The `rdd-modernize` skill says where the capture scripts go and which
  criteria a replay verifies (Epic 550). When a legacy test fails at the
  newest commit of the legacy repository, the agent commits the capture
  scripts on a branch made from the last commit at which every legacy test
  passed, records the results at that branch's commit, and tells the person
  who chooses the reference revision. The capture steps plan the replay and
  its break test for each criterion the capture records and for no other;
  when a capture does not record every criterion, the agent tells the person
  that the legacy requirement reaches no level above Tests only.
- The first commands say where a new checkout stands and what comes next
  (Epic 547). Without a terminal and without `--system-id` or `--system`,
  `init` no longer binds the workspace's only System by itself: it lists it,
  writes no binding and exits non-zero naming `--system-id <id>`, so a script
  that ran `init` unattended in a one-System workspace now passes
  `--system-id`. Where the current folder is its own binding folder, `init`
  also names `modernpath import --yes --api-url <server>` before its error,
  and the `System:` line of `status`, `env --set` and `auth status` names
  both `modernpath init` and `modernpath import`; where the binding is read
  from another folder it names that folder, or the workspace above. In its
  own binding folder `import` names the System the binding it replaces names
  and the Systems of the same name, and ends with the `modernpath install`
  line. `prepare` says `Kit: not installed` (`kit` `not_installed`) where no
  kit file exists, and `Docs: missing` for an export folder of the bound slug
  that the binding records as extracted for another System: `init` and
  `docs sync` record that System as `docs_export` in `.modernpath/config.json`.
  A first `install` into a git checkout ends by naming the commit.
- `requirements proposal save --help` documents its file: every top-level
  field, the content fields of each kind, the fields of a criterion and of a
  trace, what a sent or a left-out list does, and an example of a later save.
  Before it sends anything, `save` refuses an unknown top-level field with the
  fields it takes (and `cancel` with its two), `context` or `context_name` in
  `content` (`requirements set-context` changes a context) and
  `repository_key`, `path` or `revision` in a trace (`reverse-engineer
  record`). A `requirements update` refused with
  `attributable_decision_required` says what the file and the command need.
  The loop reference's glossary has rows for a pending change's completion
  refusals. A server with Epic 545 gives the receipt's `saved_by`, `saved_at`
  and `reason` (Epic 545).
- `roadmap show` and `roadmap proof` print an Initiative's waits in one way, in
  the Initiative page's words: a proposed Epic whose plan cannot go to the
  Entry gate's check yet reads `Plan being prepared, The team`, a difference
  recorded as a defect `Defect: waits for a fix, The team`, and under a
  planned or active Release the acceptance line of a person's turn ends with
  `<name> (acceptance tester)` while the Initiative names its tester.
  `roadmap proof` prints the proof route's `planning_waits` and `waiting_for`
  after its Done when lines; only from an answer with no `waiting_for`, from
  an older server, does it build them from Done when as before. `backlog get`
  of a difference prints its `gap_kind` and `difference` by default (Epic 546).
- `roadmap show --readiness` prints the latest replays in the counts of the
  Release page's Progress box: `<c> of <n> replays captured, <m> match`,
  counting every replay of the Release, then `no earlier capture to compare
  with yet` while each replay with a captured result was captured at one
  commit only, in place of `0 changed since the capture before` (SR-4495-2,
  Epic 543). `modernization history --commit` prints the commit's `subject`,
  `author` and `committed_at` that a server with Epic 543 gives beside its
  results.
- `roadmap show` and `roadmap proof` print the proof's two new waits in the
  web app's words: `Reference revision: Record the legacy test results, The
  team` before the reference revision's line while no legacy test result is
  recorded, and `<n> proved below the agreed level: Waits for the run at the
  merge commit, The team` in place of the person's step while every row below
  the agreed level only waits for the merge commit to be recorded or for a run
  at it. A read from an older server, without `legacy_results_recorded` or
  `below_waits_for_run`, prints as before. The help of `roadmap accept-lower-level`
  says that the Proof tab offers no Accept on a row that only waits for a run
  (SR-4986-1, Epic 548).
- `roadmap show --readiness` prints `accepted: <k> of <n> kept or changed user
  requirements` in place of `accepted by a domain expert: …`: any member can
  sign a report off, and the count is of the user requirements every
  requirement that modernizes them passed in a signed-off acceptance report for
  the Release. The help and the CLI guide say so (Epic 540).
- `acceptance report open --retest` also starts a new test on a signed-off
  report that holds a `fail`, `blocked` or `not_run` result, beside one a moved
  spec no longer covers; `retest_not_needed` says both conditions. The help
  says that for an initiative that replaces part of the legacy system the
  replaced report no longer meets its acceptance, so a done initiative is not
  done until the new report is signed off. The help of `record` and `sign-off`
  says that a repeated Fail raises no second difference while one an earlier
  test raised is open, deferred or routed, and that a sign-off with a fail,
  blocked or not_run on a requirement's spec leaves the initiative not
  accepted (Epic 540).
- `constraints link attest` reads the commit and the dirty flag at the connected repository's root (the workspace the CLI is bound to), whatever the current directory, so a run from a nested checkout records the right HEAD (small change after Epic 557, SR-5193).
- `constraints link attest <epic-id> --file evidence.json [--requirement <ref>]
  [--agent <slug>] [--reason "USER:<date>: ..."] [--git-sha <sha>] [--json]`
  (Epic 557, SR-5193) records the evidence behind a requirement's approved
  link to an Engineering Constraint through
  `POST .../epics/:id/constraint-review/attest` and
  `.../requirements/:kind/:id/constraint-review/attest`. The file is
  `{"evidence":[{"requirement","constraint","kind":"attestation"|"measurement",...}]}`;
  any other top-level key is refused locally, as are a requirement outside
  `UR-<n>`/`SR-<n>`, a constraint outside `EC-<n>`, a kind outside the two and
  a confidence outside high, medium and low. Without `--agent` the entry is the
  person's attestation and needs `--reason "USER:..."`; with `--agent <slug>`
  it is the agent's, and an attestation entry needs model, rationale,
  confidence and confidence_reason, a measurement entry value and target
  (refused locally as `attestation entry <i> needs "<key>"`). The commit is
  the checkout's HEAD with its dirty flag, or `--git-sha`; neither is refused
  as `no commit: run inside the repository or pass --git-sha`. The receipt is
  one line per link the file named, `<ref>  governed by EC-<n> rev <r>  <mark>`.
- Each link's mark, derived by the server from the recorded evidence, is
  printed on three surfaces with the same words: Met by test, Attested by
  <person> on <date> · agent <slug> (<confidence>) (the person first; only the
  forms recorded), Measured <value> <unit> against <target>, No evidence yet
  (for a test-kind link with the pointed criteria's states counted, `1 pass,
  1 missing`, or `no criteria named`). `requirements get --fields link_state`
  appends it after the kind, `governed by EC-7 rev 2 (test · Met by test)`;
  `constraints review show` prints one indented line per link under each
  approved or outdated requirement, `  EC-7 rev 2  <kind>  <mark>`; `--json`
  passes the served `evidence` through. A link served without `evidence` keeps
  the earlier form.
- The reference's Epic build and verify, Epic complete, and Constraints rows
  name the command and the marks; the glossary gains `link_not_approved`,
  `evidence_kind_mismatch`, `attestation_incomplete`, `invalid_confidence`,
  `invalid_commit`, `evidence_too_large`, `constraint_not_found`, the local
  attest refusals and the `--agent mp-cli` case (a CLI-constant slug records
  the person's form). The kit: `rdd-epic-build` records the session's
  attestation after the minimal tests, and `rdd-epic-complete` presents each
  link's mark, says no review records evidence, and reads each link's
  `evidence` in an implementation review to raise a note for an
  attestation-kind link with no evidence or a weak one; `.modernpath/rdd/AGENTS.md`
  defines Link evidence. `rdd-pr-review` is unchanged.
- `rulebooks list [--workspace] [--json]`, `rulebooks create <name>`,
  `rulebooks rename <name> <new name>`, `rulebooks reorder <name>...` and
  `rulebooks delete <name>` manage the Rulebooks of the bound System and, with
  `--workspace`, of its Workspace through `/api/v1/systems/:id/engineering-rulebooks`
  and `/api/v1/workspace/engineering-rulebooks`. A Rulebook is a
  customer-named, ordered list of Engineering Constraints for reading; `list`
  prints `name  scope  rules` in the server's order, `delete` prints the count
  of rules it unfiled. A name is resolved case-insensitively through the list
  read of the commanded route (the System's own Rulebooks first, then the
  Workspace's; `--workspace` the Workspace's alone); an unknown name is
  refused locally as `unknown rulebook "<name>"` and nothing is sent; a
  Workspace Rulebook named by a System write is sent and the server answers
  `scope_mismatch`. Every write takes `--agent` and `--json`.
- The constraint file of `constraints create` and `update` takes the optional
  key `rulebook`: the Rulebook's name, resolved the same way and sent as
  `rulebook_id`, or `null` (admitted for this key alone), which on update
  unfiles the rule; an absent key sends nothing. `constraints list` prints the
  Rulebook's name after the revision (`-` when the rule is in none) and takes
  `--rulebook <name>`, a local filter by the resolved Rulebook's id, so
  same-named Rulebooks of the two scopes never mix (`--json` prints the kept
  rows); `constraints get` prints `rulebook:` after `scope:`. The reference's
  Constraints row names the key and the group; its glossary gains
  `rulebook_name_required`, `rulebook_name_taken`, `rulebook_ids_mismatch`,
  `rulebook_not_found`, `rulebook_scope` and `unknown rulebook`, its file-key
  row lists `rulebook` and its `scope_mismatch` row covers a Workspace
  Rulebook. The kit's `rdd-constraint` carries the key in its example and
  says a Rulebook is a list for reading, not a scope; the reviewers read no
  Rulebook (Epic 556, SR-5171, SR-4918).

## v0.32.0 - Workspace Engineering Constraints and Epic constraint reviews

- `constraints create`, `update`, `discard`, `delete`, `accept` and
  `deactivate` take `--workspace`: the write goes to
  `/api/v1/workspace/engineering-constraints` with no `system_id`, for a
  Workspace constraint that binds every System of the Workspace; the bound
  System still gives the auth and the API base. `constraints list` prints the
  scope (`system` or `workspace`) after the state and lists the Workspace's
  rows alone with `--workspace`; `constraints get` prints `scope:` and
  resolves the ref across both; a served record with `system_id` null and
  scope `workspace` passes the response check. The help of `accept` and
  `deactivate` names the Workspace admin; the reference's Constraints row
  names the flag, its glossary gains `workspace_admin_required` and
  `scope_mismatch`, and the `no_active_constraints` and `constraint_review`
  rows say "the System or its Workspace". The kit's `rdd-constraint` asks
  whether a rule binds one System or every System of the Workspace and passes
  the flag on the person's word; `rdd-pr-review`, its reviewer and
  `PROCESS.md` name the two scopes (Epic 555, SR-5167).
- `constraints review record <epic-id> --file run.json`,
  `constraints review show <epic-id>` and
  `constraints link approve <epic-id> --file approve.json --reason "USER:<date>: ..."`
  record the constraint review of an Epic plan against the System's Active
  Engineering Constraints, show each requirement's link state (Never reviewed,
  Review proposed, Approved on <date> by <person>, Outdated with its cause)
  and record the person's approval of the links, the one writer of
  `governed_by` traces; `--requirement <ref>` scopes each to one requirement
  of the plan. The file shape and a reason without `USER:` are refused before
  anything is sent; the server's refusals (`epic_not_proposed`,
  `requirement_outside_plan`, `constraint_not_active`, `invalid_evidence_kind`,
  `review_too_large`, `no_active_constraints`, `requirement_owned`,
  `criterion_outside_requirement`, `human_decision_required`) print their
  words. `requirements get` prints `link_state` with `--fields link_state` or
  `--full`; `traces list --relation governed_by` lists the traces and its help
  names the link-state approval as their writer. The kit's `rdd-plan` records
  the review and asks for the approval before the independent review;
  `rdd-start`, `rdd-entry-review` and `rdd-completion-review` present the link
  states; the cold reviewer reads the bundle's `link_states`; the reference's
  loop rows and refusal glossary name the commands and codes (Epic 554,
  SR-5141).
- `roadmap open-for-change --initiative <id>` or `--release <id>` with
  `--reason <text>` opens a locked planning context for change, as Open for
  change on the Initiative's page or the Release page does, and prints the
  Initiatives whose agreement reopens and the approved Epics that read it;
  `--json` writes the server's answer. Neither or both of `--initiative` and
  `--release`, or a blank reason, are refused before anything is sent; a
  server refusal (`planning_context_not_locked`, `release_closed`,
  `not_found`) prints its code and exits non-zero (SR-5102). The CLI guide
  and the help of `roadmap` say so.
- `roadmap apply --dry-run --json` exits with an error when the server lists
  errors for the plan, as the dry run without `--json` and the apply do; the
  JSON is still written. Before, it exited 0, so an agent reading the exit
  code took a refused plan for a passing one (SR-5102).
- `roadmap apply` prints the server's reason for a 409 other than a reused
  request id: an `approved_epic_placement_locked` refusal now names its code,
  the operation, why the approved basis would change and the server's
  sentence, instead of saying the request id was already used (SR-5099). A
  reused request id still names the id and says to change it.
- A Roadmap plan's `link_epic` moves an Epic from another named Initiative
  that holds it through a link, in the plan's one write, recorded as a change
  of Initiative; the dry run says Move. An Epic that is another Initiative's
  own Epic, or that more than one other Initiative covers, is still refused
  with `already_on_roadmap` (SR-5100). The help of `roadmap apply` lists
  `link_epic` with `line_id` and `epic_id`, and the CLI guide says so.
- `requirements take-over` transfers in-progress requirement work to the
  confirming workspace member. Read the holder and revision with
  `requirements get --fields work_lock` before confirming. Recording proof,
  submitting work and returning an Epic to planning require the actor to
  hold each affected in-progress requirement.

- `reverse-engineer record` records a new requirement sent with no context, or
  a blank one, and no name without a context, as before Epic 340, and the
  server no longer refuses it with `context_required`; a `context_name` sent
  without a context is refused with `invalid_context`. A retried file with
  empty context values reuses the requirements it recorded. In the System's
  list of contexts (`requirements contexts`), a code's name is the one most of
  its requirements with a name carry, and the code itself only when none of
  them has a name, so a human name wins over requirements without one. The
  help of `reverse-engineer record` and `requirements contexts`, the refusal
  glossary and the CLI guide say so.
- The help of `roadmap show` and the CLI guide no longer say that the
  `--readiness` block uses the words of the Release page's Modernization
  panel, which the Release page no longer has, nor that the block says the
  legacy system has not been analysed yet: while the files cannot be read it
  prints the read's message, which says why. What the command prints is
  unchanged.
- `auth --local`, and `auth` for a custom `--api-url`, exits non-zero when the
  token prompt gets no token. It used to print "Continuing without
  authentication" and exit 0, so a script went on unauthenticated. The error
  says nothing was signed in and names the command with `--token=<token>`.
- `init` ends with the next step: run `modernpath install` to add the delivery
  process and agent instructions to the checkout.
- `epics plan --help` and `epics plan save --help` state the three rules the
  gates check on a plan's verification: one obligation per active criterion,
  a `verifies` trace from each declared test to its criterion, and an
  obligation for each applicable boundary. Another test may verify the same
  criterion through its own trace, and completion needs a passing result of
  each.
- `epics gates review --help` shows the review file and the shape of a
  finding, `{"severity": "material" | "note", "description": "..."}`, with an
  example. The server stores no other field of a finding.
- `epics list` with no Epics prints `No Epics in this System yet.` and the
  create command, or `No Epics match these filters.`, on standard error. It
  used to print nothing.
- Core: the completion blocker for a requirement without an implements trace
  says "Epic completion requires a current stored implements Trace" instead of
  "Existing-behavior approval requires …" on an ordinary Epic. The entry
  blocker of an existing-behavior Epic keeps its text.
- `source push`, `analysis status`, `docs preview` and `docs refresh` on a
  System with no repository, such as one made in the web app, say so and
  name `modernpath import`, which creates a new System with the directory as
  its repository. `source push` used to say the repositories were linked to a
  git provider.
- The same commands no longer advise a hand edit of `.modernpath/config.json`.
  With several upload repositories they name the checkout where
  `modernpath import` created the repository; a recorded repository the
  System no longer has names `modernpath init --force --system-id <id>`.
- A refused `releases activate` (`incumbent_has_unfinished_work`) also names
  the dropped requirements that the close of an active in-place Modernization
  Release would set obsolete: `<Release> (<slug>) still has dropped
  requirements to set obsolete; close it on its close page first.`, a line
  `<reference> <title>` for each requirement the server lists (at most 50),
  then `<N> more dropped requirements are not shown here.` for the rest. The
  unfinished-work line prints only when unfinished work or decisions that go on
  also stop activation, and then comes first. An older server sends no list,
  and the command prints the unfinished-work line as before. The refusal
  glossary and the CLI guide say what the lines mean.
- The delivery process (`PROCESS.md`, Human approvals) names the close of an
  active in-place Modernization Release as the human act outside an Epic that
  ends published behavior, with its three exceptions, and its sentence on
  human completion approval begins "Within an Epic". Run `modernpath install`
  to refresh the installed copy.

## v0.31.0 - Direct source uploads and modernization proof

Released on 2026-11-25 from monorepo commit `e7c0fd085c`.

Known limit: the server still imports or stages a directly uploaded zip
inside the complete request. When that takes longer than 120 seconds (seen
with the Linux kernel tree, a 332 MB zip), Cloudflare answers 524 although
the upload reached storage.

- `import --local` and `source push` upload the zip directly to Google Cloud
  Storage when the server offers `direct_upload` in `GET
  /api/import/capabilities` (SR-5075-0), so a codebase larger than the 90 MB
  request limit can be uploaded. The CLI builds the zip in a temporary file,
  sends its size and MD5 to `POST /api/source-uploads`, uploads it in 16 MiB
  chunks to the resumable session the server opens, resumes an interrupted
  chunk from the range storage reports, and completes the import or push with
  a JSON body naming the upload. Without `--max-size` the zip is then bounded
  by the server's `direct_upload.max_bytes` (500,000,000 bytes by default)
  instead of 100 MiB, and a larger one is refused with `the zip is {size} and
  the server accepts at most {size} for a direct upload; nothing was
  uploaded`. When the storage host cannot be reached, or something on the way
  answers for it, a zip that fits the server's upload limit is posted as
  before, with a warning; a larger one is refused. A server without
  `direct_upload` gets the multipart post as before.
- A file in the tree that cannot be read (no permission, a dangling link, or
  removed while the zip is built) now stops `import --local` and `source push`
  before anything is sent, naming the file and an `--exclude` that leaves it
  out. Before, it was packed as an empty file, and a push replaced the
  stored copy with an empty one.
- `import --local` and `source push` pack regular files only. Symbolic links,
  named pipes, sockets and devices are left out and counted under `Skipped
  (links and special files)` in the scan report (SR-3882-0). Before, a link to
  a directory stopped the zip with `is a directory` (the Linux kernel tree has
  such links), a link to a file packed whatever it pointed at, even outside
  the tree, and a named pipe blocked the zip.

- `modernization record` sends the commit's details as `commit_details`: the
  first line of its message cut to 200 characters (code points), its author's
  name cut to 255 and its author date, read with git from the folder it runs
  in when that folder holds the commit, else from the new flag
  `--legacy-checkout <path>`. With neither it sends none and prints `the run
  carries no commit details: neither this folder nor --legacy-checkout holds
  commit <sha>.`; a `--legacy-checkout` that is not a git checkout exits 1
  before anything is sent. A server that keeps no commit details yet refuses
  the key with `invalid_modernization_results`, so the command sends the
  capture once more without it and prints `the server keeps no commit details
  yet; the run was recorded without them.`; the new server's
  `invalid_commit_details` is not sent again. Release the CLI only once the
  server that stores the details is live. `modernization history` shows each
  passing revision's results, message, author and date.
- `roadmap show --readiness` ends a Modernization Release's block with the step
  its reference revision waits for: record the legacy System's test results,
  then a person chooses it on the Release page's Modernization tab. Where what
  the ledger misses cannot be read, it prints the read's message, which says
  why. `roadmap show` names an Initiative's Epics in number order with their
  count: `Epic 2 (1 Epic)`, `Epics 2, 10 (2 Epics)`.
- The `rdd-modernize` skill opens with a section, Start the proof: commit the
  capture scripts first, record the legacy System's own test results at that
  commit, and ask a person to choose it as the reference revision.

- `roadmap show` prints, under an Initiative that replaces part of the legacy
  system and is not done, its planning steps before its other lines: `Waits
  for 6 legacy requirements undecided: Decide them on the Selection tab, The
  team` and `Waits for the agreement of Now: Not agreed yet, <name> (business
  owner)` (or `Changed since the agreement`; `The business owner` when the
  owner has no name, `A workspace admin` while none is named). `--json`
  carries them as `planning_waits`, the agreement item with `all_decided`
  (true while every legacy requirement of its context is decided, those
  captured or moved in since the agreement included). Its acceptance line
  appears only once a linked item's own status is in progress, in review or
  done. The help and the CLI guide state when each line appears.
- `roadmap apply`, with `--dry-run`, prints a `set_selection` refused with
  `release_closed`, because the Initiative's Modernization Release is released
  or archived, with its sentence: `The initiative's release is closed, so this
  initiative can no longer change its decisions.` The server answered
  `release_not_modernization` there before. The CLI reference's refusal
  glossary has a row for it.
- `roadmap recording --dry-run` exits with status 1 when any recording would be
  refused, after printing each recording's result and the last line
  `<n> of <m> recordings would be refused; nothing was written.`; with `--json`
  it prints the answer and exits the same way. A dry run with no refusal, and a
  refusal of the whole request, exit as before.
- `backlog create` sends a difference's optional `legacy_answer` and
  `new_answer` (both Systems' answers, each `{"commit", "text"}`) under
  `metadata.difference`, and refuses before sending one that is not exactly a
  commit of 7 to 64 hexadecimal characters and a text of 1 to 2,000
  characters. Its help says an agent adds them when a replay or test shows both
  Systems' outputs, and that evidence alone stays the normal case. The help and
  refusals of `backlog create` and `backlog update` name the Proof tab's Decide
  and its decision panel where they named its Accept form.
- `roadmap show` prints, under an Initiative that a Release's close continued
  in a later Release, `continued in <text> (INIT-<n>)`, and under the part
  that continues it `continues: <text> (INIT-<n>)`; `--json` carries
  `continues` and `continued_by` as served. `roadmap apply`, with and without
  `--dry-run`, prints an `initiative_continued` refusal of an `archive_line`
  with the server's sentence, which names the continuation. A refused
  `releases activate` (`incumbent_has_unfinished_work`) names each release to
  close first and each Initiative whose decisions would go on, with its
  `INIT-<n>` and count, and never prints the answer's body.
- `roadmap show`, `initiative list` and `initiative get` print an
  Initiative's stage in the web app's words: `Built · waits for acceptance`,
  `Accepted` with what remains (such as `Accepted · 2 proved below the agreed
  level · 1 open difference`), `Done` or `Done · accepted`. An Initiative at an
  earlier step prints as before; a work item keeps its progress code. Under an
  Initiative that is not done, `roadmap show` prints its proof waits, such as
  `Waits for 2 proved below the agreed level: Prove it at the agreed level or
  accept the lower level by name, A person on the team`. `--json` carries
  `progress`, `accepted`, `done_when` and `waiting_for` as served.
- `roadmap proof` prints the counts and the rows in the Proof tab's words:
  `proved as agreed`, `proved below the agreed level (n accepted by name)`,
  `not proved yet` and `agreed level`; a row below its agreed level that a
  person accepted reads `accepted by <name>: <their words>`; a row not proved
  yet reads `Not proved yet`. Under Done when it prints `Proved as agreed` with
  where it stands and what it waits for. The words "proved as well as
  expected", "less well", "less than expected" and "should reach" are gone.
- `roadmap show --readiness` prints `Proved as agreed`, then `Proved below the
  agreed level: n (k accepted by name)`, and `Drafted, not proved yet` from
  `drafted_not_proved_yet`, so a requirement proved below the agreed level is
  no longer counted as not proved.
- New `roadmap accept-lower-level --file accept.json --agent <name>` records,
  on the person's explicit word and with the person's own words as the USER:
  source and the words, that a kept or changed requirement stays proved below
  its agreed level. `--agent` is required; the file's keys are checked before
  anything is sent. It prints the row's new state, or the server's code and
  sentence (a read-only workspace included) and exits non-zero; `--json` writes
  the server's answer.
- Process: the `rdd-modernize` skill records an acceptance of a lower level of
  proof only on the person's explicit word, in their own words, never from a
  template, and otherwise asks the person to accept on the Proof tab.
  These need a Core with Epic 459's proof read, done read and accept route. Run
  `modernpath install` to refresh the process and the CLI reference.
- Use `epics images` or `initiative images` to list, download, upload, and
  remove planning images in the bound System.

- Process: a PR review pass, `rdd-pr-review`, and its read-only reviewer
  `rdd-pr-reviewer` (installed for Claude Code and Codex). The pass reviews a
  pull request after one Epic or several Epics were built on its branch: the
  pull request with `gh`, each delivered Epic's approved plan and
  implementation review bundle, and the System's Active Engineering
  Constraints at their current revision, each cited `EC-<number>` with the
  revision read. The review is returned in chat; nothing is written to the
  store and nothing is posted unless the person asks. The cold review now
  names `rdd-pr-review` as the home of the PR-review read (SR-4923 revision
  2). Run `modernpath install` to refresh the process (Epic 350).
- Process: `PROCESS.md` defines an Initiative with the wording of
  `terminology.md`: the business and UX planning container for one clear,
  scoped feature or change to one bounded context. It no longer calls an
  Initiative a Roadmap item or a scope of delivery the business owner agrees.
  Run `modernpath install` to refresh the process.

- Process: the plan reviewer's severity rule is narrower in one place and
  states more. A weakness of a planned test is material only when no other
  test the plan names or its project check runs would catch the wrong
  implementation; otherwise it is a build note that names that test. An
  expected RED that does not fail for the stated reason is not such a
  weakness. Each material plan finding states the wrong outcome it leads to,
  and a finding without one is a note. The definition of a material finding is
  unchanged. Run `modernpath install` to refresh the reviewer.

- Process: four rules from delivery feedback. A review of the change also
  reads the changes that reached the branch after the previous review, in the
  files the plan's traces and its `Reconnaissance` section name, and
  `rdd-entry-review` lists those that reached it after the current plan
  review, before approval. In ordinary implementation
  the builder breaks the finished code by hand for each changed criterion to
  see its test fail, removes the change before the commit and does not record
  that run; where the project names a mutation tool, `rdd-verify` does this
  with the tool. `rdd-verify` reads each changed criterion against its tests
  and closes or raises a gap before the implementation review. An empty or
  missing result of a delegated pass is a failed run: nothing is recorded and
  it runs again once the cause is removed. `rdd-plan` and `rdd-entry-review`
  apply a decision of the Release or Initiative planning context and do not
  ask it again; it counts whether or not the context is agreed or locked, and
  a disagreement between the two contexts is asked. Run `modernpath install`
  to refresh the process.

- Process: a planning cycle has at most three plan reviews. After the third
  the agent requests no further review unless the human asks, and the human
  decides: approve the plan as it stands, one more revision with its review,
  split the Epic or reject. The full review before approval is not due when
  the cycle already has three or more.
  Before the first draft the planner reads seven reconnaissance areas
  (contracts, stored data, shared mechanisms, concurrency, composition and
  startup, existing behavior, process records) and the plan has a
  `Reconnaissance` section with one line for each. Before a plan review the
  agent checks that the bundle holds the TestCase titles and planning contexts
  and supplies a missing part. The reviewer marks details that the build
  settles, such as test wiring and test grouping, as notes when nothing in its
  definition of material applies. Name the files of each reconnaissance area
  in the project's instructions. Run `modernpath install` to refresh the
  process.

- `constraints create` and `constraints update`: the file's `verification_method`
  is optional, like `rationale`; `title` and `statement` stay required. A
  statement that says how a reviewer decides needs no second text, and every
  Active constraint's text travels in every review bundle. Requires the matching
  Core (SR-4912 revision 2). The `rdd-constraint` skill says when to write one:
  a measure and its threshold, a check in the repository to run, or where a
  reviewer sees that a behavior did not happen. Run `modernpath install` to
  refresh the process.

- Readiness and the completion reads (Epic 338). `roadmap show --readiness`
  sends `readiness=true` and prints, after each Modernization Release's
  context lines, its readiness in the words of the Release page's
  Modernization panel: Proved with its percent, or that proof is read once
  the reference revision is set; Drafted, not proved yet; Not drafted yet;
  Undecided with the dropped count; one line with how many are built, how
  many kept or changed user requirements a domain expert accepted and what
  the ledger misses (the legacy files with behaviour that no requirement
  traces); every such file by path and role under its context; and the
  latest replays against the captures before them. For a Release whose
  legacy system was deleted it prints one sentence, and without
  `--readiness` it prints none of this. The block's Built counts the kept or
  changed requirements of the Initiatives shown under the Release, as Proved
  does, while the context lines' built counts over every decided row of the
  context. In the kit, step 4 of `rdd-completion-review` presents the
  completion presentation's `completion_reads` (the revisions, the kept
  requirements the change touched and the whole-suite comparison), which
  never block the completion answer; it and the Prove step of
  `rdd-modernize` tell the agent to capture, after the merge, every test of
  the touched kept requirements in the Release's scope. Requires the
  matching server.
- Differences and acceptance (Epic 337). `backlog create` takes a gap of
  `gap_kind` `difference`, with its fields under `metadata.difference`:
  `legacy_requirement`, `what_changed` and `evidence`, which it requires, and
  `requirement`, `accepting_accepts` and `risk` when given. Before it sends
  anything it refuses a difference without one of the three, and one that sets
  `classification`, `changes_stored_values` or `accepted_words`, which a person
  sets with Accept on the Initiative's Proof tab. `backlog update` reads the
  record first only when the disposition it would send starts with
  `ACCEPTED with`, and for a difference refuses to send it, because a person
  accepts a difference by name on the Proof tab and the agent never does;
  every other disposition is sent without that read, and a `difference` object
  never. Its help gives the two forms of closing a difference by a pull
  request, `CLOSED by PR #<number>` and the pull request's address. `backlog
  get` serves the record's `difference`: `--full --json` carries it, and
  `--fields difference` is accepted.
  `acceptance specs list` prints each spec's requirement and revision, or a
  dash for a person's spec; the new `acceptance specs refresh --line` writes
  the specs of an Initiative that replaces part of the legacy system and
  prints them; `acceptance report open --retest` sends `retest` and prints the
  new draft with `replaces_report_id`. A refusal whose body is a bare code with
  a top-level `message` now prints the code and the sentence
  (`retest_not_needed`, `requirement_spec_read_only`, `notes_required`).
  `roadmap proof` prints the Initiative's Done when items, what it waits for of
  its acceptance and open differences, the acceptance with each requirement's
  state, and the differences with their references. The Initiative waits for a
  difference only while No open difference is not met, so a difference raised
  after its Release closed is listed and the Initiative does not wait for it.
  `roadmap show` prints the acceptance line as `Acceptance for <Release>` and
  each open difference by its reference and title, with their steps and turns
  in the Initiative page's words. `roadmap apply`'s help says the server refuses
  a raise to `compared` while no accepted difference names the requirement or
  one naming it is open. Requires the matching server.
- `roadmap proof --initiative <id>` prints the Proof tab of an Initiative that
  replaces part of the legacy system: for each kept or changed legacy
  requirement, the level of proof it should reach with its basis and the
  level reached with its reason, in the tab's words, with the counts; `--json`
  writes the proof route's answer (Epic 336). Only a run of the modernized
  system at the commit that merged the change, or at a commit that contains
  it, counts, and the proof is read once the Release's reference revision is
  set.

- `roadmap selection` documents the basis code `raised`, "raised by {person}"
  with the reason: a person raised the level of a row decided change to
  `compared` (Epic 336). `roadmap apply` sends such a raise as a level-only
  row, or as a row that names `change` with `compared` to keep a stored
  raise; the server refuses a raise with `raise_needs_accepted_differences` and
  a sentence while no accepted difference names the requirement or one naming it
  is open, and `roadmap apply`, with or without `--dry-run`, prints the sentence
  for the refused row.

- `epics record-merge <epic-id> --commit <sha>` records on a done Epic the
  merge commit of the last pull request that carried its change, in lower
  case, for any authorized member of the Epic's workspace; recording it again
  replaces it, and `--agent` names the agent (Epic 336). `epics plan show`
  gives the Epic's `merge_commit_sha` and `merge_commit_recorded_at`, and the
  Epic's history lists each recording. The Proof tab reads the commit as the
  floor from which a captured run of the modernized system proves the kept or
  changed requirements the Epic takes or reaches.

- `modernization record` sends the run's commit chain and takes capture-only
  entries (Epic 390). Run in the git checkout that holds the file's commit,
  the command reads the Release's `chain_stops` from the Release read (GET
  `/api/compliance/releases/:id`), lists the commits with `git rev-list
  --topo-order` from that commit until every stop commit is listed, at 2,000
  commits or before 8,000,000 bytes of commit objects, reads each object with
  `git cat-file --batch` and sends them as `commit_chain`, a list of `{sha,
  object}` entries with the object in base64, with the commit as its full id
  in lower case. It prints to standard error how many commits it sent and how
  the walk ended; an end at a limit or at a shallow checkout's edge leaves the
  chain cut. In such a checkout it refuses, before sending, a commit not given
  as its full 40- or 64-character id and, when the commit is HEAD, uncommitted
  changes to tracked files. Elsewhere it sends the file without a chain and
  says so. An entry whose `criterion_ids` is an empty list, a capture test
  case's entry, is sent; an entry without the key is still refused before
  sending. The server refuses a broken chain with 422 `invalid_commit_chain`,
  an entry with no criterion whose test case is not a capture test case with
  `not_a_capture_test_case`, and a file that mixes the legacy System's and the
  Release's own System's test cases with `invalid_verification_endpoint`;
  nothing is written. `modernization history --system-id` reads the legacy
  System or the Release's own System. The help, the CLI guide and the refusal
  glossary describe the chain and the capture-only entry; the pass-to-command
  map records the capture with `modernization record`. Requires the matching
  server.
- Captures, replays and break tests (Epic 335). Add `roadmap recording --file
  <file|-> [--release <id>] [--agent <name>] [--dry-run] [--json]`: run from a
  folder bound to the new system, it links each replay test to its capture
  test case and to the capture's passing result on the legacy system, and the
  break test to the replay, before either has run. The file is
  `{"recordings": [{"replay_test_case_id", "break_test_case_id",
  "capture_test_case_id", "capture_result_id"}]}`; another key, an empty or
  missing `recordings`, and an `--agent` name outside lowercase letters,
  digits, `.`, `_` and `-` are refused before anything is sent. The command
  prints each recording's replay and its three links, each written, kept or
  moved from an earlier result; `--dry-run` prints each recording's result
  (would link, would move, unchanged, or refused with the reason) and writes
  nothing; `--json` prints the server's answer. The whole file is refused at
  the first recording that breaks a rule, and nothing is written; the refusal
  reads `<code> — item <index> (replay <uuid>) — <reason>`: 422
  `release_not_open_modernization`, `release_required`,
  `reference_revision_required`, `not_a_capture_test_case`,
  `capture_not_selected`, `capture_result_not_passing`,
  `capture_revision_not_allowed` or `invalid_replay`, 409
  `replay_already_run`, `replay_linked_elsewhere`, `capture_result_older` or
  `break_test_taken`, and 422 `invalid_agent` or `invalid_recordings` for the
  whole request. `reverse-engineer record` refuses with 422
  `capture_link_not_recordable` a trace from a test case to a test result, and
  a `relates` trace between two test cases either of which is a capture test
  case or a replay; nothing is written. `traces list --help` says
  that a replay's links are written only by `roadmap recording`.
  `roadmap selection` writes each requirement's `recording`,
  `legacy_changed_since_recorded` and `legacy_changes` as the server serves
  them. The new rdd-modernize skill gives the five stages of a modernization,
  the stop at the business owner's agreement, and the capture steps on the
  legacy system and on the new system; the CLI guide, the pass-to-command map
  and the refusal glossary describe the command and its refusals. Run
  `modernpath install` to refresh the installed process. Requires the matching
  server.

- What a requirement has (Epic 341). A `reverse-engineer record` entry may
  carry `what_it_has`, a list of `interface`, `stored_data` and `screen` (an
  empty list for none of these), as the code read shows it; the receipt lists
  it as the server returns it, null when nothing is recorded, and
  `requirements get --full` prints it (`--fields what_it_has` selects it). It
  is current metadata, not content: a reference entry `{kind, id,
  what_it_has}` replaces the stored value without a new revision, DONE
  requirements included, with one `updated` audit event; the server refuses
  with 422 `invalid_what_it_has` a null or other value, with 422
  `requirement_deleted` a value for a deleted requirement, and with 409
  `requirement_in_progress` or `requirement_owned` one for a requirement
  active Epic work holds; nothing is written. `reverse-engineer check` adds the
  check `what-it-has`, which fails a value the server refuses, and its
  changed-after-record finding and `record --dir`'s message say to add what a
  requirement has in a new file of reference entries under the stored ids.
  `roadmap selection` writes each requirement's `what_it_has`, and the basis
  `recorded`, "recorded by reverse engineering", gives the expected level what
  was recorded gives (`compared` for an interface or stored data,
  `screens_compared` for a screen without either, `tests_only` for none of
  these), before the estimate. The rdd-reverse-engineer skill, its batch and
  requirement-quality references, the CLI guide and the refusal glossary
  describe the rule. Requires the matching server.

## v0.30.0 - Exact review of the change and trace ids

Released on 2026-11-20 from monorepo commit `f16af982c8`.

Published before production serves the Core changes of v0.29.0
(`USER:2026-11-20`). The process text needs no server change.

- `traces list` shows the id of each trace: each row of `--json` has `id`
  beside source, relation and target, and each line of the text output starts
  with `id=`. The ids a plan review's `trace_ids` name can be looked up in the
  list.
- Process: the instructions for a review of the change are exact. The reviewer
  writes `PASS.` or `FAIL.` after the marker and the causes, and
  `Criteria not read again: none.` when it read every criterion again. A review
  of the change also reads verification obligations and each text that
  describes the same behavior as a changed one. For a changed plan body the
  reviewer reads the sections whose headings the save's reason names word for
  word, and `rdd-plan` names the exact heading of every section a save changed.
  The previous review is the one the blocker's `review_id` names. A trace id
  that is not in the bundle is looked up in the supplied trace lists. A new gap
  of a kind the human resolved without a plan change is raised as a note. Run
  `modernpath install` to refresh the process.

## v0.29.0 - Sprint verification, Engineering Constraints and build recording

Released on 2026-11-20 from monorepo commit `7dd1152cf4`.

Published before production serves the matching Core changes
(`USER:2026-11-20`). Until production is promoted, the commands below that
say "Requires the matching Core" fail against production; the process text
needs no server change.

- Process: `rdd-plan` keeps a plan revision to the material findings and the
  human's request, reads an approved handoff for the cases it leaves open
  before drafting, and states a rule of process or prompt text in one place.
  Run `modernpath install` to refresh the process.
- Process: an Epic is verified with its minimal tests, and the full tests run
  on the sprint pull request. `rdd-verify` runs the changed criteria's
  TestCases, mutation testing of the changed code where the project names a
  tool, the project's quick checks and any check the plan names that the full
  run does not run. A sprint is one pull request; an Epic is built from the tip
  of the sprint branch and pushed when its minimal tests pass. The
  implementation review, the completion approval and the merge come after a
  passing full run. A confirmed known flake does not make the full run pass. A
  defect a sprint Epic caused is fixed under that Epic, and one already on the
  release branch as a small change on the same pull request. The rules "pin
  the base", "do not stack an Epic on an open pull request" and "rebase once"
  are gone. Name the quick checks, the full-run command, the sprint and release
  branches, the mutation tool and the known flakes in the project's
  instructions. Run `modernpath install` to refresh the process.
- `autopilot create --file grant.json` records the human's explicit grant and
  returns its receipt. Requires the matching Core creation route and grant
  migrations. Run `modernpath install` to refresh the CLI reference.

- A plan review now goes out of date only for a change to the plan's content,
  to something the plan relies on, or to a stored trace. It stays current for
  changes around the plan other than a change to a stored trace: a code or
  planned trace added in a plan save, a renamed test, a requirement's grouping,
  the same answer recorded again and a selection change. The rule is the
  server's; the CLI shows what the server reports:
  - `epics gates check` prints, on the line after a blocker that has `causes`,
    two spaces, `causes: ` and the names, such as
    `causes: stored_trace, verification`. The names are `plan_content`,
    `requirement_edit`, `verification`, `decision`, `planning_context`,
    `release`, `initiative`, `stored_trace`, `trace_removal` and
    `modernizes_trace`. The changed stored traces (`trace_ids`) appear only
    with `--json`.
  - `epics plan history <id> --json` has `changed` in the summary of each
    `plan_saved` item, as the server returned it: `{parts, requirement_ids,
    criterion_ids}`. It is null for a save recorded before the server wrote it.
  - The installed `PROCESS.md` and the CLI reference name the causes and what
    leaves a plan review current. Run `modernpath install` to get the new text.
  Both outputs need a Core that returns `causes` and `changed`.
- The installed planning instructions use those causes. Run `modernpath
  install` to get the new text. No command changes.
  - The cold review fetches the plan review bundle with `--phase plan-ready`,
    so the reviewer sees the earlier reviews of the planning cycle, their
    findings and resolutions, and the gate's causes.
  - A later plan review in the same planning cycle is a review of the change:
    it reads what the gate's causes and `epics plan history` name. Its reason
    starts with `Review of the change. Causes: `.
  - After a change of plan content, one more full review comes before
    approval. The agent obtains it without a further human decision and
    presents both reviews.
  - `rdd-entry-review` does not offer for the build a note that would change
    behavior, and lists the changes recorded after the current plan review.
  - `rdd-plan` asks for a split decision when the plan body and its added or
    changed criteria are above about 25,000 characters, looks for an answer in
    a source before it asks the human, quotes human decisions, and keeps
    review markers out of requirement fields and criteria.
- `constraints` records the Engineering Constraints of the bound System: a
  rule in a person's words with the ref `EC-<number>` and the states
  proposed, active and deactivated. `create --file` and `update <ref> --file`
  take one JSON object (`title`, `statement`, `verification_method`, optional
  `rationale`; `--file -` reads stdin) and are checked before the workspace is
  read; `accept <ref>` and `deactivate <ref>` are the person's decisions and
  refuse locally unless `--reason` begins `USER:`; `discard <ref>` drops a
  pending change and `delete <ref>` removes a proposed or deactivated
  constraint; `list [--state proposed|active|deactivated]` and `get <ref>`
  read them back with revisions and audit events. Every write takes `--agent
  <slug>` and every command `--json`; a server refusal prints as
  `constraints <verb> (server <status>): <reason>`. The reference gains the
  commands, the file shape, a "Constraints" pass-table row and the refusal
  glossary rows. Requires the matching Core engineering-constraints routes.
- `epics get` accepts `engineering_constraints` in `--fields` and includes it
  with `--full`: the System's Active Engineering Constraints as the Epic
  detail serves them, each with `cited_by_review` and
  `accepted_since_approval` for the Epic. The installed kit reads them where
  it reads the planning contexts: `rdd-start`, `rdd-plan` and `rdd-build` name
  `constraints list --state active` and `constraints get <ref>`, `PROCESS.md`
  names the read moments and the bundle field, and `rdd-cold-review` and the
  `rdd-cold-reviewer` agent read `engineering_constraints` from the review
  bundle and cite a constraint as `EC-<number>` with the revision read; a
  finding whose only ground is a constraint is a `note`. The pass table of the
  reference names the read in its Session entry, Plan, Cold review and
  Implement rows. Requires the matching Core Epic detail and review bundle
  field.
- `epics build record <id> --file <build handoff>` records a delegated build
  in one write: implements traces to the changed files, verifies traces to the
  test files, the plan's criterion outcomes read from TRX, JUnit XML and
  `go test -json` result files, and the build's assumed defaults. `--dry-run`
  shows the server's answer without writing. Requires the matching Core
  `build-record` route.
- `epics build record` takes three more handoff fields: `excluded` (a plan
  criterion the build left partly built: a gap record, and its stored outcomes
  replaced with `inconclusive`), `regression` (a TestCase rerun for a criterion
  of a published requirement that no Epic owns) and `unchanged_paths` (files a
  requirement uses that the build did not change). It matches a TRX result by
  its `TestMethod` name, so xUnit `DisplayName` results match their tests.
  `excluded` and `regression` need the matching Core `build-record` route.
- Store commands work in a linked git worktree that has no `.modernpath`
  folder of its own: they use the main checkout's binding and credential.
- `evidence record` names the allowed outcomes when it refuses one.
- The installed `rdd-cold-reviewer` now reviews a plan in a set order: the
  plan's own completeness first, then the consequences it did not consider,
  then its proof. It samples the plan's citations instead of confirming each
  one, and it rates a promised rule with no mechanism as material. Run
  `modernpath install` to get the new reviewer text.
- Store commands no longer list your Systems before each request. When the
  server answers 404, the refusal ends with `Run 'modernpath status' to check
  the System binding.`
- `requirements list`, `requirements search` and `epics search` report a 404
  as the server's refusal. The release commands name `system_not_found` when
  the bound System is not reachable. The "server does not support" and
  "endpoint unavailable" messages are removed. Requires the matching Core
  change for the `system_not_found` code.
- `traces list --entity-type <type>` without `--entity-id` lists the traces of
  every entity of the type in the bound System, one request per page. Requires
  Core to accept the paged `GET /api/compliance/traces` without `entity_id`.
  An empty `--entity-id` is refused. Both reads list active traces unless
  `--status stale` or `--status all` asks for stale traces; each row then
  shows its status. The read of a whole type leaves out an active trace when
  no entity of the type at its ends exists in the System.
- The CLI tells you when a newer CLI release is available and how to upgrade
  (Epic 422). In a terminal, commands end with one notice about once a day for
  each newer release, for example `⚠ modernpath 0.27.1 is available (you have
  0.26.0). Upgrade: brew update && brew upgrade modernpath`. The command matches
  a Homebrew, Scoop, install-script or PowerShell-installer install when the
  CLI can see it from the path of its own binary. Otherwise the notice points
  to `modernpath prepare`, which lists the commands.
- In a terminal, `modernpath --version` looks up the latest release on every
  run, for at most one second. After its unchanged first line it prints the
  notice, `This is the latest release.`, `No newer release is available.` or
  `Couldn't check for a newer release.`
- `modernpath prepare` names the release state on its `CLI:` line instead of
  `(latest release: unknown)`: a local build, a failed lookup or the update
  check off. The JSON report adds a `cli_release` object with `state`,
  `latest`, `checked_at` and `reason`, and keeps `cli_version` and
  `latest_cli`. `prepare` now also looks up, and lists the upgrade command
  first, when no connected repository is found or the configuration can't be
  read. After a failed lookup, a release cache under 4 hours old that shows a
  newer release still makes `prepare` list the upgrade and exit non-zero, and
  its `CLI:` line says that the lookup failed. `prepare` now waits up to 3
  seconds for its lookup, instead of one second, and runs its other checks in
  the meantime.
- The CLI keeps the latest release in `release-latest.json`, a 4-hour cache in
  a `modernpath` folder under your user cache folder, with
  `release-notice.json` and `release-attempt.json` beside it. When the cache
  has expired, a command in a terminal starts a background lookup and goes on
  without waiting for it. So ordinary commands in a terminal now contact
  `api.github.com`, which only `prepare` did before. A lookup that a command
  cancels when it ends can still count toward GitHub's limit for requests
  without a credential. If its request had already gone out, the CLI records
  the cut-off, and the next command that starts a background lookup waits up
  to 3 seconds for its own lookup after its output, so that this lookup can
  refresh the cache. After a failed background lookup, no new one starts for
  an hour.
- Set `MODERNPATH_NO_UPDATE_CHECK=1` to turn the update check off, for example
  on a network that restricts outbound traffic or when your team pins a CLI
  version. When `CI` is set to a value such as `true` or `1`, as most CI
  services do, the check is off too, and `prepare` reports it as off. No notice
  or background lookup appears when stdout or stderr is not a terminal, with
  `--json` and in hook runs. Runs with `--offline` and `reverse-engineer check`
  start no background lookup.
- The `prepare` and root command help describe the update check. Run
  `modernpath install` after upgrading to refresh
  `.modernpath/cli-reference.md`.

## v0.28.0 - Analysis preparation and team collaboration

Publish after production serves the Core changes for
[analysis preparation](https://github.com/ModernPath/modernpath-v1/pull/1210) and
[Epic collaboration](https://github.com/ModernPath/modernpath-v1/pull/1209).

- After uploaded or selected sources change, `analysis start` and
  `analysis reanalyze` automatically prepare the current materials and retry
  once. They also prepare materials that are not yet ready. No UI preparation
  step is needed. An active upload refresh must finish first; if preparation
  fails, analysis does not retry. Recovery of changed sources during reanalysis
  requires Core to return HTTP 409 with `source_materials_changed`.
- `backlog update` accepts `initiative_id` (UUID or null) to group a record
  independently of routing. `backlog list --initiative <uuid>` filters that
  association. These operations require the matching Core API.
- Automatic preparation preserves a System’s mode when `analysis start` omits
  `--mode`. A mismatch returns the original refusal with the explicit mode to
  pass, without replacing preparation. Explicit mode selections still apply.
- The analysis retry uses its normal request timeout after preparation finishes.
  Caller cancellation and deadlines still apply. Preparation errors show the
  reason code and message without repeating the generic failure prefix.
- Implementation and completion approvals through Epic and Initiative commands
  add the approved Epics to the approver's declared focus. The bundled process
  and command help explain that authorized workspace members can submit reviews
  and return Epics to planning. Run `modernpath install` after upgrading to
  refresh the installed instructions.
- `test-cases --help` explains how to link a TestCase to its source file with a
  trace-only `reverse-engineer record` request.

## v0.27.0 - Criterion proof, requirement lifecycle and workspace sign-in

Requires the matching Core release for the criterion-proof, requirement lifecycle
and Release-placement contracts below. Publish after production serves those
contracts and the workspace sign-in prerequisite below is satisfied.

- `evidence record` records current outcomes for one criterion with
  `{"criterion_id":"<UUID>","tests":[{"test_case_id":"<UUID>","result":"pass"}]}`.
  A batch takes `{"items":[<criterion update>, ...]}` with at most 50 distinct
  criteria and 500 distinct tests per criterion. `evidence latest` reads current
  criterion proof. This replaces run reservation and finalization;
  `evidence runs`, `epics gates candidate` and `epics gates start-execution`
  are removed.
  Reverse-engineering verification reads current criterion proof rather than
  run identities, tested revisions or historical applicability.
- `modernization record --release-id <id> --file <file>` captures a completed
  execution as immutable modernization history, separately from current proof.
  The file contains `sha` and `tests`, each with `test_case_id`, `result` and
  `criterion_ids`. `modernization history --system-id <id> [--commit <sha>]`
  reads a legacy System's bounded history without requiring a Modernization
  Release. Trace reads accept `criterion_test_result` and
  `modernization_test_result` instead of `evidence_result`.
- `requirements update` supports standalone start with only
  `{"work_status":"IN_PROGRESS"}` and verified completion with
  `work_status: DONE`, a `USER:` source and `--reason`. Start leaves revision 0;
  completion requires confirmed, unowned, never-published work with current
  passing criterion proof and publishes its accepted version. Unpublished
  standalone IN_PROGRESS drafts may also be edited. Optional `criteria` and
  `traces` arrays replace their editable sets; omission preserves them and
  `[]` clears them.
- Epic implementation approval, review submission and return to implementation,
  Initiative implementation approval and review submission, and standalone
  requirement start accept `--release-choice <file>`. When the server returns
  `release_choice_required`, the CLI displays the current placements and the
  move-or-keep choice. The reviewed file echoes `action`, `target_release_id`
  and each requirement's `kind`, `id` and `expected_release_id`. Base and
  unassigned requirements must move to the active Release; Keep is available
  for requirements in another delivery Release. The CLI never chooses an
  action automatically. Requirement reads no longer include `release_exempt`.
- Epic plan help documents `retire` entries for published requirements and
  their implementation-Trace removals. `epics gates confirm-removal` records
  the domain owner's confirmation for an entry in the saved plan. Completion
  publishes an OBSOLETE version; direct `requirements obsolete` refuses
  published behavior. Returning to planning preserves unchanged current proof
  and clears proof for changed published criteria.
- `source-files relocate <source-file-id> --file <file>` moves a traced
  SourceFile within its repository using `expected_path`, `path` and `reason`.
  A destination collision requires its `destination_id`; both identities and
  their Traces remain, and path resolution selects the oldest record.
- The bundled process, delivery skills, reference loop and CLI guide describe
  current criterion proof, separate modernization history, requirement
  retirement and reviewed Release placement. Run `modernpath install` after
  upgrading to refresh installed agent instructions.
- A refused `epics gates declare-decision` now names the field at fault
  (Epic 388): `<code> — <field>: <message>` for a single question and
  `<code> — item <index> (<identity>) — <field>: <message>` for a batch item.
  Scripts that match the exact refusal text see the added `<field>:` part.
- `epics gates declare-decision` takes an optional one-line `title` and
  optional `options` (Epic 382). Requires a server that includes it. The title
  is 1 to 120 characters after trimming, with no control character; options are
  2 to 6 `{key, text, recommended}` objects with unique, case-sensitive keys of
  1 to 8 ASCII letters or digits, texts of 1 to 1000 characters and at most one
  recommended. Any other shape is refused with `invalid_human_decision` and
  nothing is written. A batch declare lists each item's `title` and `options`.
  The `epics gates` help, the `rdd-plan` skill, PROCESS.md and the CLI guide
  tell agents to give each question a one-line title naming the choice, its
  alternatives as options with the recommended one marked, and its background
  in the question text.
- `modernpath auth` is one sign-in (EPIC-MCP-001, SR-MCP-001-015). A person
  in several workspaces picks one on the sign-in page; the CLI stores the
  workspace the token names. Before, the CLI listed the workspaces after the
  sign-in, asked in the terminal and signed in a second time. A bare
  `modernpath auth` no longer reuses the stored workspace, so the sign-in
  page asks every time. `--choose-workspace` is removed. `--workspace <id>`
  still signs in to one workspace without asking, and still refuses a token
  that lands elsewhere. The device flow has no workspace step, so without
  `--workspace` it keeps reusing the workspace stored by the last sign-in at
  the same server, forced or fallen back to
  (USER:2026-10-29:device-flow-reuses-stored-workspace); a stored workspace
  you no longer have access to is refused, naming `--device-flow --workspace
  <id>` and `--logout`. With none stored it keeps the workspace the sign-in
  lands in. Requires the
  forked login (`zitadel-login/`) on the server; against the stock login a
  bare sign-in lands in the workspace ZITADEL picks, usually your own.
  **Release blocker:** do not release a CLI that contains this change until
  the forked login runs in production with the CLI's client id in
  `WORKSPACE_STEP_CLIENT_IDS`.
- The sign-in no longer asks for ZITADEL's own project audience
  (`urn:zitadel:iam:org:project:id:zitadel:aud`), in the browser and the device
  flow. Only the workspace list used it, and that is gone; the CLI calls no
  ZITADEL API with its access token, so the token's `aud` now holds only the
  CLI client and the platform project (USER:2026-10-29:drop-zitadel-audience-scope).
- `auth.json` no longer stores `workspace_name`, and `auth status` no longer
  reports it in text or `--json`; `auth status` and `env` show the workspace
  id. The name came from the workspace list, which is gone, and the token
  does not carry it. A `workspace_name` left in an older `auth.json` is
  ignored.

## v0.26.0 — Signed Windows binary

- The Windows binary, `modernpath.exe`, is signed with Azure Artifact
  Signing; its publisher is ModernPath Oy. Microsoft Defender blocked the
  unsigned binary on some machines ("contains a virus or potentially unwanted
  software"). The release workflow's source moves into this repository and is
  exported with the CLI.
- The Epic's assignee may carry on an approved build (Epic 377). Requires a
  server that includes it. The implementation approver or the Epic's assignee
  may declare candidates, register executions, record their evidence and submit
  for completion review, alone and in an Initiative round; returning to
  planning and recovering a legacy plan stay the approver's. The help of `epics
  plan submit-review` and `initiative submit-review`, the Initiative round
  rules, the CLI reference loop (the registration paragraph, the submit-review
  line and the `not change owner` row, now split so that return to planning
  stays the approver's) and the CLI guide say so.
- `epics gates declare-decision` takes an optional `addressee`: the email of
  the workspace member the question waits for, matched without regard to case
  or surrounding spaces, and answered back as `addressee {id, name}`; an email
  of no member is refused with `invalid_human_decision` and nothing is written
  (Epic 377). Requires a server that includes it. The `epics gates` help names
  the field.
- `modernpath dev setup` writes ModernPath's one MCP address (EPIC-MCP-001,
  SR-MCP-001-009). On a platform API host Claude Code, Cursor and OpenCode now
  get `https://<api-host>/api/ex/mcp`, the address the platform routes;
  before, they got `<api-host>/api/mcp`, which it does not. Elsewhere the
  address stays `<api_url>/api/mcp`. The address names no workspace: the
  assistant signs in at ZITADEL itself. The prompt `modernpath dev run`
  prints names only tools an MCP client may run. Requires a server with the
  MCP endpoint.
- `modernpath dev setup claude` writes the client id Claude Code signs in
  with (`oauth.clientId` in `.mcp.json`): the test platform's MCP assistant
  app, or the local mock's `modernpath-local-claude` with callback port 4153.
  Before, `/mcp` Authenticate fell back to dynamic client registration,
  which ZITADEL does not offer. For a local core on `:4000`, every tool now
  gets the local gateway's `http://127.0.0.1:4123/api/ex/mcp`, the address
  core's sign-in metadata names.

## v0.25.0 — Roadmap planning, Initiative selection, the modernizes trace and one review per plan

Released before production serves these changes (USER:2026-10-28). Entries
marked "Requires" work against a server that includes them, such as the test
platform; against an older server those commands fail until it is updated.

- The modernizes trace and drafting from decisions (Epic 334). `epics plan
  show --fields modernization` (also under `--full`, and with `--json`) reads
  the plan's `modernization` block: the Initiative, the legacy system, the
  Release, `in_place`, each `modernizes` trace with the decision that admits
  it, and in place the taken requirements, the tests linked to kept
  requirements and the kept requirements at risk; it is null for an Epic that
  no replacing Initiative covers. `epics plan --help` describes the
  `modernizes` kind, the rule that admits it (a keep or change decision of the
  Epic's own Initiative) and the in-place `verifies` exception; `traces list
  --help` names `modernizes` among the relations. `roadmap show` ends each
  context's counts and each Initiative's `Decisions:` with `, <n> drafted, <n>
  built`.
  `roadmap apply`, with or without `--dry-run`, prints a held refused row
  (`selection_row_held`) as one sentence that names what holds its decision,
  who approved it and who can act, and for a move the Initiative that holds
  it: `row 1: Export invoices cannot change: the Epic Billing export, approved
  by Ada Lovelace, relies on its decision. Ada Lovelace can return that Epic to
  planning.` `releases move-requirements` prints the server's sentence for
  `selected_requirement_held`, with the requirement and the Epic, instead of
  only `requirement membership refused (HTTP 409)`. `roadmap selection`
  writes each row's `counterpart` and `holder` and the counts' `drafted` and
  `built` as served, and its help names them. The CLI guide describes the
  `modernizes` kind and its rule, the hold, the counts and the approval rule.
  Requires the server's modernizes trace, the plan read's `modernization`
  block, the hold and the counts.

- Process: PROCESS.md says, beside the selection text, that an Epic drafted
  from an Initiative that replaces part of the legacy system links each new
  requirement to the legacy requirement it modernizes with a `modernizes`
  trace in its saved plan, which rule admits that trace, that its
  implementation approval waits for the business owner's agreement, and how an
  in-place plan takes the requirements it changes and presents the kept
  requirements at risk with a fallback for each (Epic 334). Run `modernpath
  install` to refresh the installed process.

- The expected level of proof and At risk (Epic 333). The document that
  `roadmap selection` writes gives each legacy requirement four more fields,
  as the selection route serves them: `expected_level` (`compared`,
  `screens_compared` or `tests_only`), `expected_level_basis` (`changed`,
  `person` or `estimated`, an open list), `expected_level_files` (the roles
  and the number of files behind an estimate) and `at_risk` (in place, the
  change rows behind At risk, each with `requirement_kind`, `requirement_id`
  and `display_ref`). The command's code does not change, and it prints no
  words for these fields. Its help and the CLI guide give the words for each
  basis code: "changed requirement", "set by {person}" with the reason, and
  "estimated from its files". Requires the server's expected level and At
  risk on the selection route.

- Selection rows (Epic 332). Add `roadmap selection (--context <code or name>
  [--release <id>] | --initiative <id>) (--out <file> | --json)`: it writes the
  legacy requirements of one context of a Modernization Release, or one
  Initiative's keep, change and drop decisions, to one JSON document holding
  every page of the read; without `--release` it takes the one open
  Modernization Release whose scope holds the context. `roadmap show` prints
  each replacing Initiative's decisions (`Decisions: 2 keep, 1 change, 1
  drop`), each scope context's decided count beside its undecided one, and a
  Modernization Release's legacy requirements new since the agreement; `--json`
  carries the Initiative's `selection`, each context's `decided` and the
  Release's `new_since_agreement_count`. `roadmap apply` takes `set_selection`
  (`line_id` or `line_ref`, `rows` and `clear`; at most 1,000 rows an operation
  and 5,000 a plan, outside the 50-operation cap) and `ref` on `create_line`;
  with or without `--dry-run` it prints each refused row of a refused
  `set_selection` with its title, the reason and the Initiative that holds it,
  and the receipt gives each `set_selection`'s written, unchanged, cleared and
  moved counts. Requires the server's selection route
  `GET /api/v1/systems/:system_id/roadmap/selection` and its selection support
  on the Roadmap read and the Roadmap plan route.

- Process: PROCESS.md says what an Initiative's selection is, how an agent
  decides one at volume with `roadmap selection` and `roadmap apply --dry-run`,
  and that the business owner's agreement of the Now plan is the human stop for
  a selection.

- The Modernization Release (Epic 330). `roadmap show` prints, under a
  Modernization Release, its type with the legacy system it replaces (or "in
  place"), its reference revision ("not set" until it is), and each context of
  its scope with how many legacy requirements are undecided; `--json` carries
  the Release's `release_type`, `legacy_system_id`, `legacy_system_name`,
  `in_place`, `legacy_scope`, `legacy_reference_revision` and `modernization`
  as the Roadmap read gives them. `roadmap apply` takes `work_kind`
  (`new_work` or `replaces_legacy`) on `create_line` and `update_line`.
  Requires the server's Modernization Release support on the Roadmap read and
  the Roadmap plan route.
- Contexts from one list (Epic 340). Add `requirements contexts [--json]`,
  which prints the bound System's list of contexts: each context code with its
  name, its number of requirements and its other names, then the requirements
  without a context on a line labelled Unclassified. `reverse-engineer record`
  now needs a context on every new requirement: the server refuses one without
  a context (`context_required`), a listed code with another name
  (`context_name_mismatch`), a code that differs from a listed code only in
  letter case (`context_code_conflict`), a name another context has or its
  requirements carry (`context_name_conflict`), and a value with spaces around
  it, the code `—` or Unclassified (`invalid_context`), naming the
  requirement's position, counted from 0. `requirements set-context` and
  `requirements update` no longer send the code as the name: a requirement
  moved without a name takes the name the System's list gives that context,
  and the commands accept the name the server returns. Requires
  `GET /api/v1/systems/:system_id/requirements/contexts` and a server that
  applies the list; update the CLI after the server serves it, because an
  older `set-context` sends the code as the name.

- Process: the rdd-reverse-engineer procedure, its batch reference and
  PROCESS.md tell the agent to read the System's list of contexts before
  recording, to give every requirement a context from it, and to regroup a
  recorded requirement with a requirement update.

- `epics create` takes `line_id`, an Initiative's id (Epic 327). The server
  links the Epic to that Initiative and places it in the Initiative's Release
  unless `release_id` names another open Release, and the receipt prints the
  Release (`release_id`) and the Initiative with its context (`initiative`:
  `line_id`, `text`, `context`, `context_name`), which the agent writes into
  the requirements it creates for the Epic. `line_id` must be a string.
  Requires a server with this change: a server without it ignores `line_id`
  and writes the Epic without the link, so when the answer names no
  Initiative `epics create` prints no receipt and exits with an error that
  names the created Epic, which you link with Add on the Initiative's panel.
  `epics get --fields covered_by` prints the Initiative that covers an Epic.
  `POST /api/work/epics` now checks every request: a System outside your
  workspace answers 404; a missing `system_id`, or one that is not a positive
  integer, 422 `invalid_system_id`; a field outside `system_id`, `line_id` and
  the fields `epics update` may write, 422 `unsupported Epic fields`; a
  planning-field value `epics update` would refuse on a new Epic, 422 with the
  field named. Fields `epics create` forwarded before and the route now
  refuses include `metadata`, `evidence`, `knowledge_config`, `generated_from`
  and `tenant_id`. These checks reached the test platform and production only
  after the release whose `modernpath new` sends just the accepted fields.

- `modernpath new` posts its initial Epic with only `title`, `description` and
  `system_id` (Epic 327). It no longer sends `priority`, `project_type`,
  `project_overview`, `auto_generated` or `metadata`, which the server never
  stored (`metadata` held only `source` and `created_by`) and which
  `POST /api/work/epics` will refuse with 422 `unsupported Epic fields`. This
  release comes out before the server's field check reaches the test platform
  or production: a `modernpath new` of an earlier release creates its System
  and then fails to create its Epic ("Failed to create Epic") once a server
  refuses those fields, so upgrade before then.

- Planning contexts (Epic 325). `roadmap show` prints each Release's and each
  Initiative's planning context (decisions, assumptions, open questions and
  references) under its name, and `--json` carries `planning_context` on each.
  `roadmap apply` takes `planning_context` on `create_line` and `update_line`,
  the Initiative's whole planning context (`{}` clears it). `epics get --fields
  planning_contexts` (also under `--full`) returns the planning contexts of the
  Epic's Release and Initiative, with reference titles and who last changed
  them. Requires the server's planning-context support on the Roadmap and Epic
  reads and the Roadmap plan route.

- Process: PROCESS.md says what the Release's and the Initiative's planning
  contexts hold and that an Epic is planned and built within them; rdd-start,
  rdd-plan and rdd-build read them with `epics get <id> --fields
  planning_contexts`, and rdd-cold-review checks the plan against them. The
  context hook does not carry them.

- Add `roadmap show` and `roadmap apply --file <plan.json> [--request-id <id>]
  [--agent <name>] [--dry-run]` (Epic 324). `show` prints the bound System's
  Releases with their Initiatives, then the Initiatives with no Release by
  horizon, each with its context, kind of work and Epics, and whether the Now
  plan is agreed. `apply` applies a Roadmap plan of up to 50 operations in one
  call; the request id is the file's `request_id`, else `--request-id`, else
  derived from the operations, so applying the same file again returns the
  saved result and writes nothing. `--dry-run` prints each operation's summary
  and writes nothing. Requires `GET /api/v1/systems/:system_id/roadmap` and
  `POST /api/v1/systems/:system_id/roadmap/plan`.

- Process: PROCESS.md says what a Release, an Initiative and the Roadmap are,
  and the chain Initiative → Epic → requirement → trace; rdd-start and rdd-plan
  read the Roadmap with `modernpath roadmap show` before planning.

- Process: each plan the agent submits gets one independent review. The agent
  then presents the saved plan, the verdict, the findings and the gate
  blockers to the human, also when the review fails, and revises the plan or
  asks for another review only after the human decides. A revision the human
  asks for gets one review and goes back to the human. Before drafting, the
  planner asks the human, in one batch, the questions only the human can
  answer; before each review, it checks each design claim against the code.
  The reviewer marks each note as requirement text or build detail, and the
  human sees the notes in these two groups. A finding about behavior the Epic
  leaves unchanged becomes a Backlog record. PROCESS.md, the rdd-plan,
  rdd-discover, rdd-cold-review, rdd-entry-review, rdd-build, rdd-deliver,
  rdd-start and rdd-triage skills, the cold-reviewer agent definitions and the
  loop reference say this.

## v0.24.0 — Initiative rounds, carry across a return, and plan-ready test-link checks

Released before production serves these changes (USER:2026-10-26). Entries
marked "Requires the matching server" work against a server that includes
them, such as the test platform; against an older server those commands are
refused until it is updated.

- Plan-ready and implementation gates report `criterion_test_case_changed` when
  a kept criterion is planned for a TestCase with no active verifies trace to
  it while another TestCase has one. Such a plan could never pass
  completion-review, because the old TestCase stays required until completion.
  Give the revised criterion a new id, or plan it for a linked TestCase.
  PROCESS.md, rdd-plan, the return-to-planning help and the CLI guide now say a
  rewritten test needs a renamed TestCase or a changed criterion, and a
  criterion planned for a new TestCase needs a new criterion id. Requires the
  matching server (Epic 353).

- An Epic can verify behavior that already exists. Its verification declares
  `mode: existing_behavior` and a nonblank `existing_behavior_reason`; it needs
  no source revision, candidate or RED, requires current implementation Traces
  to code before approval, and completes on passing selected test results
  without comparing earlier runs or code revisions. PROCESS.md, the CLI guide
  and the build, verify and reverse-engineer-verify skills describe it.
  Requires the matching server.

- Small changes still need requirements. PROCESS.md and the start, build,
  verify, deliver and completion-review skills say a small change skips the
  Epic, not the requirements, observable criteria, source and test Traces,
  recorded RED and GREEN results or the human's completion decision. Recorded
  test executions are called test runs.

- A review is recorded as it is and stands until a relevant change is recorded
  after it; `epics gates review-bundle` is a plain read of the current facts.
  An `initiative review` member takes only `epic_id`, `criteria`,
  `obligations`, `findings` and `scope_implemented`; any other key is refused
  as `invalid_review`. `initiative presentation` counts a round review only
  when every Epic's latest implementation review was recorded on this
  Initiative for the same Epic list. PROCESS.md says to add no fingerprints or
  reviewed-state fields. Requires the matching server (Epic 348).

- `modernpath initiative` lists, reads, creates, links and unlinks the bound
  System's Initiatives over the existing roadmap line routes (`list`, `get`,
  `create --file`, `link` and `unlink` with `--epic` or `--requirement`), and
  runs Initiative rounds: `review-bundle`, `review --file`, `check`,
  `approve-implementation`, `submit-review`, `presentation` and
  `approve-completion` take one Initiative and `--epics <ids>`, the explicit
  list of at most 10 of its Epics. A round command writes each Epic's own
  records, all or nothing, and a refusal prints the Epic's index and ID
  (`item 1 (Epic 7)`). A round submission needs the caller to be each Epic's
  implementation approver; any one person may approve a round's completion.
  The approval leaves take `--agent`, a blocked gate prints that Epic's report
  first, and `link`/`unlink --requirement` take `--requirement-kind`. Refusals
  now print `already_on_roadmap: <ids>` and `not_linkable: <ids>`, and a
  field-error body as `field: message` lines. Requires the matching server
  (Epic 345).

- A return to planning carries unchanged work. `epics plan return-to-planning`
  takes a repeatable `--carry-decision <id>`, sent as `carry_decisions`: each
  listed decision of the current plan keeps its question and answer in the next
  planning cycle. A listed ID outside the plan's `verification.decisions` is
  refused as `carry_decision_not_in_plan`, one whose definition belongs to an
  earlier cycle as `decision_from_previous_cycle`. The return records a criteria
  snapshot; a RED stands for a criterion whose text, TestCase and TestCase
  revision are unchanged since the return. A new plan review, implementation
  approval, the candidate, GREEN and the implementation review are always
  renewed. A rewritten
  test needs a renamed or new TestCase, or a changed criterion, to require a new
  RED. Help, the CLI guide, the reference loop and PROCESS.md state the rules.
  Requires the matching server (Epic 344).

- Plan saves keep identity. A check sent without an ID keeps the ID of the saved
  check with the same name, so reviews and execution registrations that name it
  stay valid; two checks with the same name, or a repeated check ID, are refused
  as `invalid_verification_obligations`. A trace left out of a plan's `traces` is
  now kept; a plan removes a trace only by listing its ID in the new
  `remove_traces` key, and a listed ID that is not an active trace of the Epic's
  System on a plan requirement or criterion is refused with
  `trace_removal_not_found`. Approval stores the list and completion removes
  exactly those traces. Requires the matching server (Epic 342).

## v0.23.0 — native evidence, batch commands and release acceptance

- Process: gating evidence comes from deterministic tests, and a model-dependent
  run is a measurement; a criterion states observable behavior and wording is
  checked by phrase tests; pin an Epic's base and rebase once, where a clean
  rebase is not a return to planning (PROCESS.md, rdd-plan, rdd-verify,
  rdd-build).

- `epics gates declare-decision <id> --file` and `epics gates decision <id> --file`
  accept `{"items":[...]}` and post it to the new `declare-decisions` or
  `answer-decisions` endpoint: 1 to 200 distinct items, written in input order
  in one Epic transaction, all or nothing. A batch declare prints the issued ids
  in input order. A refused batch writes nothing, and the error names the item:
  `<code> — item <index> (<identity>) — <message>`. The single-object forms are
  unchanged. Requires the matching server endpoints (Epic 321).

- Add `requirements obsolete --file <path|->` to obsolete up to 200 unowned,
  unpublished requirements in one all-or-nothing request. An item's own reason
  overrides the batch reason. A refusal changes nothing and names the failing
  item's index and identity. Batch refusals of the shape
  `{"error": {"code", "message"}, "index", "item"}` now print
  `<code> — item <index> (<identity>) — <message>`. Requires
  `POST /api/v1/systems/:system_id/requirements/obsolete`.

- `epics gates start-execution <id> --file` and `evidence record --file` accept
  `{"items":[...]}` (at most 50 items) and post to the new batch routes, so a pass
  over N obligations takes two store calls instead of 2N: register the batch, run
  the tests, finalize the batch. Each batch is all-or-nothing; register items
  cannot share an obligation or a test case. A batch refusal prints
  `<code> — item <index> (<identity>)`, with the server message after it. The
  single-object forms are unchanged. Requires the matching server routes (Epic 323).

- Add `modernpath acceptance` for release acceptance of an initiative:
  `specs list/create/update/retire`, `report open/get/record/sign-off/reject`
  and `release <id>`, each with `--json` and, where it writes content, `--file`
  (or `-` for stdin). `report sign-off` and `report reject` exit before any
  request unless `--source USER:...` names the human decision; the source is
  kept on the audit event. Server-set fields in `--file` are refused before the
  workspace loads, and 404 and 409 refusals name the server code (`not_found`,
  `report_closed`). Release acceptance is not RDD evidence and is not part of
  the delivery loop. Requires a server with the acceptance routes (Epic 318).

- Add `requirements update <uuid|display-ref> --file [--reason]` for every
  draft content field and current grouping context. Any workspace member may
  edit unowned, unpublished drafts, including those in planning Epics; edits
  require fresh plan reviews and acceptance evidence. Grouping-only edits use
  the same service as `set-context` and preserve evidence and accepted content.
  Unchanged values write nothing; changed fields and an optional reason are
  audited. Requires the matching System-scoped PATCH endpoint.

- Preserve draft evidence when a grouping update also supplies unchanged
  content fields. Both grouping commands reject explicitly blank context names;
  only omitted names default to the context. Non-object JSON input now reports
  `input must be a JSON object` without Go type details.

- Fix MCP/chat listing of TestCases after the schema reduction. Adding a Trace
  preserves recorded results; removed structural links are hard-deleted so
  replacements are not blocked. Add a scoped current-result lookup index and
  document the test/code Trace prerequisite before execution.

- `modernpath install` keeps the ModernPath block in `.gitignore` where it is
  and rewrites it in place when it is outdated. It used to move the block to the
  end of the file on every run, which left `.gitignore` modified whenever other
  entries followed the block.
- `epics update --help`, the CLI reference and the CLI guide give the entry
  format for an Epic's decisions, assumptions and open questions: an object with
  a non-empty `statement`, or `question` for an open question, with a
  `shared_context` input example. A plain string entry is refused
  (`each decision needs a non-empty statement`).
- `modernpath status` shows the revision the bound server runs again, as
  `Serving:       revision <sha>`, read from the `x-modernpath-store-revision`
  header Core puts on every response. It prints `unknown` with the reason when
  the workspace has no valid sign-in, the server does not answer, or the server
  does not send the header. Requires a server that sends the header.

- Bound current evidence reads to selected requirements, criteria and TestCases,
  selecting one current result per test. Shared tests supersede earlier evidence
  across tested code revisions. Acceptance checks current traced facts without
  comparing execution timestamps to content timestamps. Epic RED/GREEN checks
  retain their explicitly registered execution identities.

- Add `reverse-engineer check`, an offline check of staged record files: it
  fails on missing or conflicting UUIDs, repeated statements, shared criterion
  templates, missing or catch-all actors and over-long fields, warns on user
  requirements no system requirement serves, reports file and test coverage
  with `--repo`, and proves itself with `--self-test` (Epic 315). An id must be
  a UUID; a repository key no trace uses still gets its linked, excluded and
  unresolved counts; the self-test prints each seeded finding.
- Add `reverse-engineer record --dir`, which records a folder of staged files
  with one request per file, keeps a copy and receipt of each recorded file,
  notes content refusals and goes on, stops on run-wide failures with a
  `stopped_reason`, and resumes on rerun, counting refusals that still stand
  (Epic 315).
- The reverse-engineering kit gains requirement-quality and batch-sweep
  references (Epic 315).
- Reduce Epic verification to native TestCase identities/revisions, scoped
  executions, actual outcomes and criterion/code Traces. Remove procedures,
  runners, output, copied definitions, candidate author context and saved
  presentations. Reviews retain findings and coverage. Approval and return
  actions carry only the reason and existing attribution and check current
  server state atomically. This is a coordinated breaking server/CLI/UI cut;
  old evidence producers must stop before the destructive migration. Accepted
  requirement content and approval facts survive. Unmappable legacy conclusion
  rows require native re-verification. See `docs/data/minimal-rdd-evidence.md`.

- Bundle the delivery process and skills with the CLI. `modernpath install`
  removes retired provenance files while retaining process installation,
  drift checks and custom workspace files.

## v0.22.0 — native Epics, requirements and evidence replace the legacy process commands

- `epics plan return-to-planning` lets the current implementation approver return
  IN_PROGRESS or IN_REVIEW work to PROPOSED with the exact plan and explicit human
  decision. It withdraws approval, releases ownership and records the return in
  the Audit Trail. Optional `--agent` retains agent attribution on the Epic and
  requirement events. Previous reviews and executions remain history; fresh review,
  approval and registered RED/GREEN evidence are required. DONE needs a follow-up
  Epic. Requires a server serving `/api/work/epics/:id/return-to-planning`.

- Add `modernpath prepare` for a read-only session check before `rdd-start`,
  covering authentication, System access, installed instructions, documentation
  metadata and analysis status, with actionable next steps and JSON output.
- `prepare` checks the public latest CLI release in one bounded read. When a
  newer release exists, it names the Homebrew or Scoop upgrade before
  `modernpath install`, with official install-script alternatives. An
  unavailable lookup stays unknown; local builds retain source-build advice.
  `hooks doctor` names the release install route when no CLI is on PATH.
- Keep backlog routing truthful (Epic 298). The CLI reference's phase map names
  `backlog update` in the Plan and Discoveries rows (`ROUTED to <epic id>` at
  plan save) and in the Completion row (`CLOSED by <epic id>` after completion
  approval); the installed process is re-pinned to the req-driven-dev revision
  whose rdd-plan, rdd-triage, rdd-completion-review, rdd-deliver and PROCESS.md
  carry the routing and closing steps. `epics get <id> --fields backlog --json`
  (also under `--full`) serves the records routed to or closed by the Epic.
  Backlog links carry `title`, `display_ref` and `available`; `backlog list`,
  `get` and `update` text print the target's title as `ROUTED to 288 — <title>`.
  Requires the matching server: a `ROUTED to` target that is not an Epic id or
  a requirement UUID of the bound System is now refused with 422, and the
  routing or closure link is written with the disposition.

- Update the process snapshot to allow small changes without an Epic while
  retaining the existing RED/GREEN TDD loop and verification evidence. A change
  may relate to one system requirement; that relationship is optional.
  Run `modernpath install` to refresh the installed instructions.

- Restore native `releases list/activate` and compliance PIN setup/status, with thin `factory release activate` and `factory pin` compatibility. Activation uses the compliance API, validates System and target receipts, and binds incumbent close consent to an exact release ID; PINs use hidden prompts/stdin. Requires the restored server activation endpoint.


- Add `backlog update <uuid> --file` for scoped notes and disposition updates,
  with server-owned latest-update attribution and retained original raiser.
  Requires the matching Backlog PATCH endpoint to be deployed before CLI release.
  Backlog detail fields now include disposition references, source references and links.

- Fix Epic reads sending a JSON `null` request body: `epics get` and
  `epics list`, `epics plan show`, and specification reads now send bodyless
  GET requests accepted by the gateway. Read callers use a payload-free GET
  interface; writes use a separate POST/PUT/PATCH/DELETE interface.

### Workspace binding, local history and the context hook

- `backlog list` lists every valid record and names each row it skipped on
  stderr (`not an object`, `invalid native identity`, `different System`);
  `--json` carries them under `skipped` and `total` counts the listed rows.
  One bad row used to abort the whole listing. A null column renders as `—`
  and a multi-line title on one line.
- `init` with `--system-id` or `--system` naming a different System rebinds the
  current directory and reports `rebound` with `previous_system_id` and the
  kept `previous_export` folder; the same System, by id or by name
  case-insensitively, is still `unchanged` with no download. `environments`
  is carried from the directory's own config; `repository_id`,
  `current_release` and the epic fields are cleared. The `--force` help says
  what it replaces.
- `install`, `init` and `init workspace` run below an already bound workspace
  are refused and name its root, where `init` used to answer `unchanged` for
  the ancestor's binding and `install` wrote a second process package.
  `init --force` is the deliberate nested binding; `install` stays allowed at
  a linked git worktree root, `init` there is refused without `--force`.
  `--check` and `--dry-run` are never refused.
- `.modernpath/cli-history.log` keeps every invocation up to 1 MiB, then is
  rotated to `cli-history.<UTC second stamp>.log` (a numeric suffix when that
  name exists, never a rename over a file); rotated files older than 30 days
  are pruned. The 32-entry cap, which held less than one delivery loop, is
  gone.
- The context hook skips a Claude Code subagent hand-back (logged
  `empty · hand-back`), answers a server 5xx with a one-line `systemMessage`
  so the failure is visible to the person waiting, and writes
  `context-hook.log` beside the binding (a linked worktree's own
  `.modernpath`) whatever the current directory; `hooks doctor` reads it
  there. A 401, a failed 200, a transport error and the deadline stay `{}`.
- `install` on a bound System that was never synced hints
  `modernpath docs sync`.

### Upgrade and command changes

- `epics gates review-bundle --phase` reads the Epic, exact review snapshot,
  phase reviews and readiness in one request without recording a gate check.

- `reverse-engineer schema` reads the recording input JSON Schema from the bound
  server. Recording instructions now query it instead of duplicating fields.
  Deploy the matching schema endpoint before publishing this CLI.

- Requires the matching server changes from ModernPath/modernpath-v1#936.
  Publish this CLI only after supported servers include those changes.
- After upgrading, run `modernpath install` and `modernpath install --check`
  from each connected repository root. Run `modernpath hooks install` to refresh
  hooks and `modernpath hooks doctor` to check for retired hook entries.
- The legacy `factory`, `process`, `working-set`, `author`, `work`, `tasks`
  and `your-move` command groups are retired. Update automation to use the
  native requirement, Epic, trace and evidence workflows in the
  [CLI guide](../../docs/cli.md).
- Epics use integer IDs; requirements and test cases use native UUIDs.
  Requirement and test-case reads also accept current display references such
  as `UR-6-0` and `TC-6-0`. Display references include a revision; use UUIDs for
  stable identity. Legacy requirement external IDs and Epic codes are retired.

### Epic plans and requirement publication

- `epics plan history <epic-id>` lists the Epic's saved plan revisions, both
  human approvals and every content edit from the store, newest first; the
  default view summarizes each item by counts and the delta against the
  previous plan, `--full` prints the stored bodies. `epics update` accepts
  `outcome_source`, `impact_assessment` and `shared_context` next to the
  content fields; the server accepts the three only while the Epic is
  `PROPOSED`, refuses server-assigned fields and audits every edit. Both
  require the matching server changes.
- `epics plan show` and `epics plan save` read and save the live Epic plan.
  `approve-implementation`, `submit-review` and `approve-completion` provide
  the implementation and completion review workflow.
- Implementation approval records the exact reviewed plan and locks requirement
  ownership. Completion approval publishes the approved requirement content,
  advances its revision and records immutable accepted versions.
- `epics plan return-to-implementation <id> --file <presentation.json> --reason "USER:<date>: <answer>"`
  records the human's "not yet" at completion review with the completion
  bundle they declined, as `epics gates presentation` returned it: the Epic
  and its owned requirements move from `IN_REVIEW` back to `IN_PROGRESS` with
  the plan, the implementation approval and the ownership kept, and the
  Epic's audit keeps the bundle. A blank reason is refused with "Give the
  human's answer as a non-empty reason, such as a USER: source."; a missing
  bundle with "Present the exact completion bundle the human answered."; a
  bundle that is no longer current with "The completion bundle changed after
  the human saw it. Present the current bundle and record the human's answer
  to it." Every plan write takes `--agent <slug>`, the agent that ran it; the
  signed-in person is the human behind it and both are written on the
  transition audit. A malformed actor is refused with "Name an agent with a
  non-empty agent slug, or send no actor so the signed-in person is the
  actor." A slug is trimmed before attribution, so a padded CLI slug is
  still the person. `epics plan save` now refuses a trace edit that adds,
  changes or drops a link to a requirement outside the plan
  (`trace requirement outside plan`, `trace criterion has other epic`)
  instead of leaving it to approval. Requires the matching server changes
  (the return-to-implementation route with the completion bundle, the
  structured refusals, the save-time trace check and the actor on plan
  transitions); publish this CLI only after supported servers include them.
- `requirements create --file` creates native requirements in the connected
  System with server-assigned identity and an initial `PROPOSED` state.
- `reverse-engineer record --file` records requirements and typed traces
  atomically. `reverse-engineer review --file` returns the complete review
  bundle; `reverse-engineer accept --file` accepts that exact bundle with an
  explicit human source and reason. The server rechecks the reviewed content
  before publishing verified existing behavior.

### Command reference and help

- The generated `.modernpath/cli-reference.md` now opens with "Operating the
  delivery loop": the rules every command shares, the map from each `PROCESS.md`
  phase and rdd skill to the commands that serve it, the lifecycle as the commands
  see it and a refusal glossary. This replaces the retired `mp-process-cli`
  skill, which described commands that no longer exist, and the managed
  `AGENTS.md` block now points at the reference.
- `reverse-engineer record`, `reverse-engineer review`, `reverse-engineer
  accept`, `epics plan` and its operations, `evidence record` and `traces
  list` document their complete input shapes in `--help` and therefore in the
  reference: every accepted key, its allowed values, what the server reuses or
  refuses, and what to read back.
- The `reverse-engineer record` receipt lists each requirement's `kind` and
  `display_number`; it previously selected a `display_ref` key the server does
  not return.

### Reads, test cases and evidence

- Native record reads provide compact output by default, `--fields` for
  selected fields and `--full` for complete public records. List reads use
  bounded pages with `--limit` and `--after`; `--json` supports automation.
- `traces list` reads typed native associations. `test-cases` manages test
  procedures, while `evidence record`, `evidence latest` and `evidence runs`
  record and inspect execution results against native targets.
- Add `backlog create`, `backlog list` and `backlog get` for attributed, System-scoped discoveries through the authenticated Backlog API.

- `read-doc` applies cursor, order and limit validation to every paginated read,
  including calls without a filter or `--list`.

### Migration continuity

- The server migration repopulates live Epic plans from legacy authored plan
  sections. Original section content, authors, timestamps and fingerprints
  remain available in the audit archive. Existing saved plans are preserved;
  migration does not grant implementation or completion approval.
- Backlog items retain their disposition and source attribution. Resolvable
  affected-item and disposition associations become native links; unresolved
  references remain visible in metadata instead of being discarded.

## v0.21.0 — batch reverse engineering

### Upgrading from v0.20.0

- Publish this CLI only after supported servers include
  ModernPath/modernpath-v1#932 and #934. `author update --actor --outcome`
  and `reverse-engineer refresh-traces` need the server side of those
  changes; an older server refuses them.
- Run `modernpath install` from each connected repository root after upgrading
  to refresh the process kit, agent definitions and CLI guide, then
  `modernpath install --check`.

### Reverse-engineer several contexts in one session

- One orchestrating session runs a context worker per bounded context. The
  worker's instructions ship in the process kit
  (`rdd-reverse-engineer/references/context-worker.md`); `modernpath install`
  writes the adapters for Claude Code (`.claude/agents/rdd-context-deriver.md`,
  `rdd-cold-reviewer.md`) and Codex (`.codex/agents/*.toml`). Cursor reads
  both. Workers stage and hand back; only the orchestrating session writes to
  the store.
- `modernpath reverse-engineer check --file … | --dir …` checks draft groups
  offline against the content-quality rules: unique ids, distinct statements,
  required fields and citations.
- `modernpath reverse-engineer publish --run <id> --dir <folder>` publishes
  every group file in a folder in order, checking the folder first.
- `modernpath reverse-engineer read-source --capture <id> --out <dir>` writes
  a capture's files as plain files in one call, each verified against its
  captured sha256. `--prefix` and `--paths-from` narrow the selection.
- `reverse-engineer status --summary` and `coverage --summary` print a few
  lines instead of the full report. `--limit` bounds the listed files.

### Correct reverse-engineered requirements in place

- `modernpath author update --actor --outcome` sets a user requirement's
  actor and intended outcome after publish.
- `modernpath reverse-engineer refresh-traces` makes a system requirement's
  `implements` and `verifies` links match its current code and test
  citations: it adds missing links and withdraws, with an audit entry, links
  to files no longer cited. Citations to an earlier run's captures are
  rebound.

### Process kit

- Re-pinned to req-driven-dev `2490622`. Agents stop only at human
  decisions; merging, deploying and releasing still wait for an explicit
  instruction.
- Reverse-engineering rules: runs are scoped by whole repositories or
  directories, every baselined requirement cites production code, missing
  test citations are shown before publishing, URs state an outcome rather
  than a template, and the mode question is asked once.
- The publish guide names `intended_use` as the UR outcome field; an
  `outcome` key is dropped by the server.

## v0.20.0 — simpler setup and tracked documentation updates

### Upgrading from v0.19.0

- Publish this CLI only after supported servers include the analysis-run
  changes from ModernPath/modernpath-v1#887. `docs refresh` now expects the
  accepted response to include a run and job id, and directs users to track
  the update with `analysis status`. Older servers queue the update without
  those ids or a corresponding analysis run.
- Run `modernpath install` from each connected repository root after upgrading
  to refresh the process kit, agent instructions and CLI guide. Then run
  `modernpath install --check` to verify the installed files.
- Installation now needs a valid sign-in and a reachable ModernPath server.
  Use `modernpath auth` to sign in and `modernpath init` if the checkout is
  not yet connected to its system. Check the connection with
  `modernpath status`.
- For local-only kit installation, use `modernpath install --store-backed=false`.
  It does not contact the server or undo an existing store-backed declaration.
- Activation uses the existing server operation. Existing file-ledger
  migration rules are unchanged; this release does not migrate a repository's
  delivery records automatically.

### Store-backed setup is the default

- Plain `modernpath install` activates the connected system's process store
  and writes `process/store-backed.md` before installing the kit. No
  confirmation, decision date or `--source` argument is needed: the signed-in
  user and install invocation are recorded automatically. An explicit
  `--source USER:...` citation remains available.
- Repeat installs reuse the activation and restore a missing local marker
  from the server declaration. Store-backed repositories receive the kit
  without file-ledger tooling.
- Local instruction files and the reference manifest are validated before
  activation. Damaged managed blocks in `AGENTS.md`, `CLAUDE.md` or
  `.github/copilot-instructions.md`, and a malformed reference manifest,
  stop installation without activating the server store or creating the
  local marker.
- `--check` and `--dry-run` remain local and read-only.

### Track documentation updates as runs

- `modernpath docs refresh` now accepts the server's queued response, prints
  the run and job ids, and returns while the update runs in the background.
  Previously it reported the accepted response as an error. Follow the run
  with `modernpath analysis status`; run `modernpath docs sync` once
  documentation is completed.
- `modernpath docs repair` is removed. For incomplete file analyses, use
  `modernpath analysis reanalyze <repository-id>` or Re-analyze in the UI.
  `modernpath analysis status` shows the bound repository's id.
- With the updated server, `modernpath source push` stages a changed tree.
  Its run makes that tree current before refreshing the Knowledge Core.
  Cancelling before that step leaves the previous source current. A push is
  refused while the system has an active run.

### Open an epic from search results

- `modernpath epics search` prints a link to each epic and includes `url` in
  JSON items, using the server-advertised app address and workspace scope when
  available.

## v0.19.0 — development continues while the server is down

### Upgrading from v0.18.0

- Run `modernpath install` after upgrading so the embedded process kit and the
  CLI guide match this release.
- No server change is needed: outage mode is CLI-only and works against the
  served contract.

### The CLI tells an outage from a refusal

- A connection failure, a timeout, or a 502/503/504 that core did not write
  counts as an outage only after a short probe (5 s) fails too. The command
  then says the ModernPath server is unavailable since a time, that this is
  not a refusal, and exits 75. The state is kept in
  `.modernpath/server-availability.json`.
- After a confirmed outage no command or hook calls the server for 15 s; each
  further failed check doubles that, up to 5 minutes, and the first answer
  ends it. An expired sign-in that cannot be refreshed keeps outage mode until
  the server answers.
- A rate-limited request (429 without core's error body) is waited out and
  sent again: Retry-After, else 2 s doubling, each wait at most 30 s and at
  most 2 minutes per request. Hooks never wait. Then it exits 75.
- A server address that is not an `http://` or `https://` URL is a
  configuration error (exit 1), and `factory connect --api-url` refuses it.

### Reads and writes during an outage

- `your-move`, the SessionStart brief, `process next` and by-id
  `working-set pull` answer from the last local snapshot with its age, and
  warn past 24 hours.
- `factory evidence`, `author update`, `author backlog`, `process findings
  add/disposition`, `factory answer` and `working-set push` are kept on the
  machine under `.modernpath/outage-journal/` with their ids fixed, and exit
  0. Every other write says it waits for the server and exits 75.
  `modernpath outage status` lists what is kept.
- A `working-set push` or `author apply` that meets an outage partway now
  exits 75; a push is kept.

### Kept writes are recorded when the server is back

- The next write command from the main session, or `modernpath outage
  replay`, records the kept writes in order before its own request. Hooks,
  read commands and `--dry-run` never replay, and only the person who kept
  the writes can replay them.
- A write that already landed counts as recorded. A conflict or refusal is
  moved to the conflicted or refused list with the server's reason and never
  forced; writes that wait on it move with it. A write whose request gets no
  answer is kept for another try and set aside as refused after three. An
  outage, a 429 or a server error (5xx) stops the replay and keeps the rest.

## v0.18.0 — refusals name what to correct, proofs are visible, imported names hold

### Upgrading from v0.17.0

- Run `modernpath install` after upgrading so the embedded process kit, the
  reverse-engineering skill and the tooling skill match this release.
- The collision refusal details of `reverse-engineer publish` and the actor,
  intended use and release of a user requirement's read-back come from the
  server; against an older server the refusal prints its bare word and the
  read-back shows those slots as not served. Verify supported server
  deployments before publishing this release.

### A sweep's agent can act on every refusal

- `reverse-engineer publish` prints the details of a collision refusal as it
  prints a citation refusal: the requirement, the rule it broke (`id_exists`,
  `reuse_missing`, `reuse_deleted`, `reuse_fingerprint_moved`,
  `reuse_not_governed`, `missing`, `deleted`) and, for a parent rule, the
  parent and its work status. The glossary row names the remedy: correct that
  entry and publish the same group in the same run.
- `reverse-engineer execution-proof` checks the report field by field. A
  refusal names the result position, the field, the value as written and the
  values accepted (`results[3].result "ok": expected
  pass|fail|error|skip|inconclusive`); `result` is lower-cased and `role`
  upper-cased before the check and sent normalized; `inconclusive` is
  accepted; the raw report's `executed_tests[].result` is checked against the
  same lowercase vocabulary and the raw report is still sent as written.

### Every proof is visible

- `reverse-engineer delivery-proof` prints one line on stderr from the
  retained report — `delivery proof <result> at <tip> · captured <revision> ·
  ancestor: <true|false|unknown> · <n> files measured`, the later parts only
  when the report carries them — and its JSON output carries the collected
  report under `report` beside the server's receipt under `data`. The posted
  report is unchanged.
- `working-set pull` renders a user requirement's `Actor / outcome` line and
  its served release; a citation that names its test case shows it after the
  file (`test: repo@rev:path › test_case_ref`) in the item file, the review
  bundle and the per-file review copy. The editable citation list and push are
  unchanged. A system requirement whose release is served as null now reads
  "—" where it read the not-served marker.

### Imported systems keep their folder

- `modernpath import` marks the given name as person-set on the server, so
  analysis keeps it and the export folder and the binding stay the folder's
  name. `docs sync` reads the server's export slug before any download and,
  when it differs from the bound one, refuses naming both folders and
  `modernpath factory connect`; it does not rewrite the binding.
- The onboarding text shows the derived contexts in the confirmation question
  itself, each with the files and requirements it covers, and writes the same
  list to `contexts-proposed.md`; it states the execution-proof result
  vocabulary; and it says the remote tip may lie past the captured commit when
  the commits between changed none of the run's files.

## v0.17.0 — drafts survive a refresh, reviews keep their evidence, and onboarding works area by area

### Upgrading from v0.16.0

- Run `modernpath install` after upgrading so the embedded process kit,
  reviewer instructions, CLI guide and tooling skill match this release.
- `author context --file` needs a server advertising `author.set_context`;
  an older server refuses it before any requirement reads or writes.
  System-wide reverse-engineering coverage and run listing also need the
  corresponding server reads. Verify supported server deployments before
  publishing this release.

### Draft protection and review evidence

- Scoped authoring pulls stage required reads and protect edited, deleted and
  unbaselined managed files with a local hash baseline. Packet 404 preserves
  unserved and untracked drafts. Push retries reconcile already accepted
  content without rewriting authored bodies; recovery diagnostics preserve
  drafts and describe manual archive, fresh pull and reapplication.
  Accepted scaffold creates can recover missing CAS metadata on retry, and
  item-only pushes work when the optional packet endpoint returns 404.
  Pull saves baseline progress after each managed write or deletion, so a later
  file-write failure does not make completed changes look like local edits.
  Packet cleanup retains CAS pins until all deletions succeed; changed sections
  without a pull-time CAS pin require manual recovery before any store write.
  Withdrawals of absent targets are reported as no-ops when the record has not
  changed since pull; other files can still push. Ambiguous retries name their
  targets in recovery guidance. Required-section fallback uses HTTP status.
  Packet writes, retry reconciliation and restamps refresh metadata for the
  original staged filename, including aliases such as `reconnaissance.md`.
- Review pulls create isolated read-only snapshots with a manifest binding the
  store, system, scope, context, file hashes and aggregate. Findings and
  cold-review traces select them with `--review-context`, validate snapshot
  integrity, and retain the selected digest in their existing stored bodies.
  Cold-review traces no longer inherit an authoring directory's `.context`.
  The delegated reviewer uses explicit scoped snapshots while retaining the
  small-change lane's by-ID review bundle and context stamp.
  Invalid trace snapshot flags refuse before server reads. Review recording
  rechecks the originally selected digest after finding/disposition writes
  and before the trace, including replacement manifests with updated hashes.
  Explicit finding aggregate mismatches refuse the entire review before writes.
  Disposition batches validate the original snapshot before every update and
  stop remaining writes on drift; retries skip already accepted dispositions.
  Finding batches also recheck the original snapshot before each write and
  stop if its files or manifest change, including a replacement with new hashes.
- `reverse-engineer publish` prints one warning line naming the requirements
  created without a bounded context or without a test citation, and the
  working-set read-only render shows every stored citation by its typed
  identity. A new `inventory` leaves files under `.claude` out and refuses a
  named path under it, `delivery-proof` without `--run` points to `--run` for
  an older capture that holds such files, and the size refusal states the
  total counted and the largest top-level folders.


### Baseline a repository area by area

- `reverse-engineer inventory --like-run <run>` inventories again the area
  an earlier run covered and reports which files differ. It cannot be
  combined with `--path`.
- Tracked file identities use committed Git content, keeping the capture
  consistent with Git attributes and local working-tree changes.
- `reverse-engineer coverage --system` reads coverage across the system's
  runs; `--files` includes the file detail. `reverse-engineer runs` lists
  runs with pagination, and `--all` follows every page.
- At a moved tip, `reverse-engineer delivery-proof --run <run>` names the
  captured revision and whether it is an ancestor of the tested tip. It
  refuses proof when the tested commit lacks an authorized file.
- The onboarding skills describe how a multi-area sweep runs, where to keep
  verification inputs, and the publication and coverage checks.

### Assign bounded contexts in bulk

- `author context --file <entries.json>` sets the bounded context code and
  name of up to 500 requirements in one server write. Entries can give their
  own context or use `--context` and `--context-name`. If any entry is refused,
  nothing is written; pull the requirements again after an accepted write.
- `author update --context-name` sets a requirement's bounded context name.

### Delivery guidance and setup

- Updated process and tooling instructions cover parked work, blockers across
  suspension and resumption, active obligations, obsolete historical owners,
  exact reconciliation blockers and fresh entry audits.
- The canonical CLI guide is embedded in the installed kit, with installation
  channels, upgrade commands and clearer production sign-in guidance.

## v0.16.0 — the upload path fits a legacy estate

### Upgrading from v0.15.0: `import --git` is removed

- `modernpath import` no longer offers an import from a git URL, and its
  `--git` flag is gone: the server has refused that import (410) since the
  push channel shipped. A script that passes `--git` now fails with
  `unknown flag: --git`; use `modernpath import --yes` to upload the local
  files (REQ-CROSS-502).

### Import runs unattended

- `import` takes `--yes` (`-y`) to skip its confirmation. Without `--yes` and
  without a terminal it exits non-zero with `--yes is required for unattended
  runs` instead of printing "Import cancelled." and exiting 0. The method
  menu is gone; `--local` is accepted and changes nothing.
- The help labels `--exclude`, `--keep`, `--no-gitignore` and `--max-size` as
  local-upload flags, and the git remote line names `origin`.
- After an upload the next steps say the analysis is queued and name
  `modernpath analysis status`, `source push` and the other analysis verbs
  instead of `docs generate`. The View in UI link of `import`, `new` and
  `docs push` opens the app host the server names; a server that names none
  gets a link on the API host, marked as such. Every `import` error prints
  once.

### Uploads are checked against the server's limit before sending

- `import --local` and `source push` read the server's upload limit
  (`GET /api/import/capabilities`) and compare the request body with it
  before uploading. A body that does not fit is not sent: the command prints
  the zip size, the limit, the ten largest top-level directories by
  compressed size and an `--exclude` example, and exits non-zero. A server
  without the read accepts 50,000,000 bytes; when the read fails the CLI
  assumes 90,000,000. The output says which limit was used (REQ-CROSS-500).
  The read closes its connection, so a server that drops the connection
  after answering the unknown route cannot take the upload down with it.
- `--max-size` now bounds the compressed zip (MiB), not the files before
  compression.
- A `413` from the server prints one message with the same guidance instead
  of the raw JSON twice. Every `source push` error and every error of the
  `import` upload now prints once; other `import` upload refusals print as
  `code: message`, as `source push` does.

### Every upload filter is reported

- The scan report of `import --local` and `source push` now lists each
  built-in directory name and extension that dropped files (`packages/`,
  `bin/`, `*.svg`, …) with the file count and bytes, beside the `.gitignore`
  and `--exclude` drops. `source push` prints the whole report, including the
  `.gitignore` count (REQ-CROSS-501).
- New `--keep <name>` (repeatable) on both commands uploads a directory the
  built-in list skips, for example `--keep packages` in a JavaScript
  monorepo; the report names it. A name that is not on the list, the
  `.modernpath` directory and the version control directories are refused.
- `--exclude` matches the way its help says: a pattern without `/` matches a
  file or directory name at any depth (`fixtures` now also leaves out
  `src/a/fixtures/x.cs`, not only `fixtures/` at the top); a pattern with `/`
  matches the path from the top, where `*` stays within one directory and
  `**` spans any depth.
- Report sizes are exact bytes, with megabytes from one megabyte up.

### Run and follow the analysis from the CLI

- New `modernpath analysis start | reanalyze <repository-id> | reset |
  status` drive the analysis of the bound system through the lifecycle the UI
  uses. `start` and `reset` take `--mode independent_repos|unified_workspace`.
  `reset` deletes the analysis results, asks first and needs `--yes` without a
  terminal. `status` prints the repository's analysis, documentation and
  embedding status, its source revision and refresh mark, and the current run
  with its phase; with no recorded run (often the case right after an import)
  it prints `no analysis run recorded` and exits 0. A server refusal prints
  once by its error code and exits non-zero (REQ-CROSS-503).
- `docs generate` starts that same lifecycle (`--mode`, default
  `independent_repos`) instead of posting to a route the server never had, and
  no longer creates a repository.
- `docs generate` and `docs refresh` take `--yes`. Without it and without a
  terminal they exit non-zero with `--yes is required for unattended runs`
  instead of printing "cancelled" and exiting 0.
- `docs refresh`, `preview` and `repair` find an import-created repository by
  the `repository_id` that `import --local` saves, else the system's single
  upload repository, else a local-path match, and exit non-zero when none
  resolves. The config reader now loads `repository_id`, and every command
  that rewrites `config.json`, including `env --set`, keeps it; a `factory
  connect` to another system or API host clears it.

## v0.15.0 — autopilot builds connected journeys in batches, and cold review checks terms

### Upgrading from v0.14.0

- Run `modernpath install` after upgrading so the embedded process kit matches
  this release. It is synced from req-driven-dev `a4e20ec`
  (ModernPath/req-driven-dev#34 and #35):
  - `rdd-autopilot` builds connected user journeys in batches. Red-first holds
    per batch: a batch's RED commit carries its failing tests, and an
    end-to-end failing test is established in the batch that can make it
    pass.
  - Closeout adds full verification and hardening, not RED for clauses
    already built; a clause first built at closeout gets its own RED.
  - `rdd-build` and `rdd-start` point to the batch cadence under an autopilot
    grant.
  - `rdd-cold-review` checks proposed domain terms against the project's
    established vocabulary. Wording alone is a note; a term that changes a
    model, contract, user-visible concept or scope is material.
- The installed `rdd-cold-reviewer` agent states the same vocabulary check,
  so a delegated review applies it whatever the project's own instructions
  say.
- These changes need no server change and work against the production
  server of v0.14.0 (modernpath-v1@6f69ff5ec).

### Internal

- The command code is split into smaller files by workflow (working set,
  factory, process ceremony, lane, RDD sync and extract, documentation and
  work commands). Commands, flags and help text are unchanged from v0.14.0.

## v0.14.0 — baseline a large repository path by path, and authorize without a JSON file

### Upgrading from v0.13.0

- Run `modernpath install` after upgrading so the `mp-process-cli` skill and
  `.modernpath/cli-reference.md` match this release. The skill's
  reverse-engineering onboarding steps changed: an agent follows the new
  steps only after the install.
- The reverse-engineering changes need no server change and work against
  the production server of v0.13.0 (modernpath-v1@6f69ff5ec).
- The release-planning lines below, and the help text of `factory release
  activate --close-current`, describe a server that production does not
  serve yet. Against the current production server the command behaves as
  in v0.13.0.

### Baseline a large repository path by path

- `reverse-engineer inventory --path key=relative/path` (repeatable) limits a
  Git repository to the named paths. The inventory keeps the repository's commit and
  clean or dirty state, the size and file limits count the included files, and
  every file left out is listed as an exclusion. A path is a literal name; a
  path that matches no file, is not relative or ends with a slash refuses.
  Non-Git roots cannot be scoped (SR-RDD-ONBOARD-010).
- A tracked symbolic link in a Git repository no longer stops the inventory.
  It is left out, listed as an exclusion and never followed. `capture-source`
  still refuses an authorized path that has become a link, and a non-Git root
  still refuses a link (SR-RDD-ONBOARD-011).
- `reverse-engineer delivery-proof --run <run>` takes its snapshot over the
  files that run authorized, so the proof of a path-scoped run matches its
  capture. The input's `snapshot_digest` must be the one the run captured;
  any other digest refuses and records nothing. The report adds
  `authorization_run_id` and `measured_files`. Without `--run` the command
  and its report are unchanged (SR-RDD-AS-BUILT-CLI-002).
- No server change is needed: the server already accepts an authorization for
  part of a repository.

### Authorize a run without writing a JSON file

- `reverse-engineer authorize --inventory inventory.json --preflight
  preflight.json --mode … --source "USER:…" --key … --documents all|none`
  builds the authorization from the saved output of `inventory` and
  `preflight`. Every flag is required and none has a default. The command
  checks the inventory file against its digest and refuses incomplete input
  before it calls the server (SR-RDD-ONBOARD-012). `--source` and `--key`
  are at most 255 bytes each.
- When the server refuses an authorization given this way with `stale_corpus`,
  `document_not_authorized` or `document_snapshot_too_large`, the error says
  what to do next and that nothing was recorded.
- `authorize --help` describes both forms and names the fields of the file
  form. `--file` works as before; the two forms cannot be mixed. With no
  flags, `authorize` now names both forms instead of reporting a missing
  `--file`.
- The `mp-process-cli` skill leads with the new form and tells the agent what
  to show the person before authorizing. The agent saves `inventory` and
  `preflight` once and authorizes from those files, proposes the run name,
  and asks one question. After a server refusal it asks again when what the
  person saw has changed, and always before it drops the documents. It
  compares two saved preflight files, saves the authorize response to a file
  and reads the run id from it, and stops on a repeated or any other refusal.
  In PowerShell it saves the two files through `cmd /c`, because PowerShell's
  own redirect re-encodes the output (not yet verified on Windows).

### Release planning

- `factory release activate --close-current` is refused while the active
  release still holds unfinished epics or system requirements
  (`incumbent_has_unfinished_work`); the refusal names the release and points
  to Close release in the product, where each item gets a destination first.
- `factory sync` prints one `kept <item> in <release> (workspace names
  <release>)` line for each epic or system requirement that was moved on a
  release page and stays there while that release is open (SR-ROADMAP-012).
  Older servers send no such rows.

## v0.13.0 — ask waits for slow answers, and trace refresh for existing baselines

### Upgrading from v0.12.0

- Run `modernpath install` after upgrading so the `mp-process-cli` skill and
  `.modernpath/cli-reference.md` match this release.
- Both changes need a server that has them; production serves them from
  modernpath-v1@e291eda5c.

### ask waits for a slow answer instead of timing out

Needs a server with the `agentic_search_result` tool.

- The server runs each `ask` in a background job. An answer ready within 45
  seconds comes back as before. Otherwise the server returns an ask id and
  `ask` polls it, showing `Still working (m:ss)…` on stderr in pretty format,
  until the answer arrives, the ask fails, or 10 minutes pass
  (`MODERNPATH_ASK_WAIT_LIMIT`, a Go duration, overrides the limit). The
  answer prints exactly as before in every format. A failed ask, or one still
  running at the limit, prints its reason and ask id and exits non-zero
  (REQ-CROSS-490).
- Server: the job has 5 minutes and always ends with an answer, partial when
  time runs out. The tool calls of one model turn run concurrently (up to 4),
  every model call, tool call and embedding is bounded by the time left, a
  search for the question's own text reuses its embedding, and a cold source
  cache is restored at the start of the job. Only the signed-in user who asked
  can read the answer; answers are kept 7 days (REQ-CROSS-490, REQ-CROSS-468 as
  amended).
- An older CLI prints "Still working on this question (ask N)." for an ask
  that takes longer than 45 seconds, instead of the answer.

### reverse-engineer refresh-traces links existing baselines to captured code and tests

Needs a server with the `captured_trace_refresh` capability.

- New `modernpath reverse-engineer refresh-traces --run <capture-run> --group
  <retry-key> --file refresh.json`. After `author update --citations-file`
  changes the captured citations of existing pending SR baselines, it creates
  or reuses confirmed `implements` links to the captured code and `verifies`
  links to source-bound test cases. Before, those baselines stayed ineligible
  for acceptance, because `publish` reuse creates no links.
- The input is `corpus_fingerprint` from `reverse-engineer preflight` and each
  requirement's current content fingerprint; a stale fingerprint returns a
  conflict. The capture run must belong to the signed-in person and be
  baseline-authorized; a DERIVED run is refused. Rejected, stale, deleted or
  differently governed links are refused, not revived.
- Requirement content, criteria, lifecycle, baseline provenance and existing
  links stay unchanged. A refresh records no test pass and no acceptance.
- The same input and group key return the same receipt, also after
  acceptance; `reverse-engineer status --run <capture-run>` lists
  `trace_refreshes` for recovery.

## v0.12.0 — find by meaning, a small-change lane, and fewer calls per phase

### Upgrading from v0.11.1

- Run `modernpath install` after upgrading so the embedded process kit
  (now with the `rdd-autopilot` skill), the managed `AGENTS.md` block and
  `.modernpath/cli-reference.md` match this release.
- Release repository history: v0.11.0 and v0.11.1 were made directly in
  `ModernPath/cli`; their migration fixes are listed first below.
- The search commands need a server that has the new search routes.

### Migration fixes first shipped in v0.11.0 and v0.11.1

These changes were made directly in `ModernPath/cli` and are imported here so
this release keeps them.

- `migrate report` and `migrate run` compare gate state before writing and
  stop if the gates read from the store changed between reads.
- A dismissed store gate that the corpus still holds open can be preserved with
  `--residue-manifest` and `--residue-gate`. The gate must be an answered human
  `migration_residue` decision that carries the exact manifest, its SHA-256 and
  a `USER:` source. Only the listed gate ops are skipped.
- The retired-file check also covers the requirement ledger paths the workspace
  declared, and matches nested globs.
- The store-backed marker no longer names `scripts/check-store-backed.sh`.

### Find requirements and epics by name or meaning

Run `modernpath install` after upgrading: `.modernpath/cli-reference.md`
changes. Both commands need a server with the new search routes.

- `requirements search <query>` finds user requirements, system requirements
  and test cases of the bound system by id, display reference (`UR-5`,
  `SR-12-0`, `TC-8`), title, description or meaning, in one ranked list.
  Each hit shows its external id (or display reference), kind, work status,
  name and how it matched; `DERIVED` requirements and unconfirmed test cases
  are marked `candidate`, and `OBSOLETE` rows are never returned. It runs
  the same server search as MCP's `search_requirements` and chat
  (REQ-PLN-192, REQ-CROSS-472).
- `epics search <query>` finds epics the same way, on the engine behind
  MCP's `search_epics`, and shows each epic's code, process status, name and
  how it matched (REQ-PLN-192).
- Both take `--limit` (10 by default, at most 25) and `--json`. A 404 says
  whether the system is unknown to the server or the server has no search
  route. The subagent guard lets a delegated agent run both, as reads.
- Server: MCP offers `search_requirements` next to `search_epics`
  (REQ-CROSS-473); chat's `search_requirements` uses the same engine
  (REQ-PLN-191); a daily job embeds eligible requirements and confirmed test
  cases whose embedding failed (REQ-CROSS-474).

### ask covers patterns and capabilities; the review packet shows what a chat found

- `ask`'s help says that the agentic search also covers the curated patterns
  and capabilities the system uses. The server names each source's kind and
  id; `--format=json` sources keep the keys title, type and path
  (REQ-CROSS-469, REQ-CROSS-470, server change).
- An epic created from a chat carries what the chat's agentic search found.
  `working-set pull --scope` shows these in a read-only `found_in_chat` block
  in the epic file, and `--for-review` lists them under "Found in chat" in
  `REVIEW.md`, each as its kind and name (REQ-CROSS-471).

### search finds code files; ask names its sources and answers within 90 s

- `search --files-only` returns the code files that match again: the
  server kept a code result's path and classified it as code, and a files
  search no longer spends its limit on source documents or data-model rows
  (REQ-CROSS-466).
- `ask` prints a file source's path when it has no title, in every format,
  and lists each source once. `--format=json` sources keep the keys title,
  type and path (REQ-CROSS-467).
- The server's agentic search behind `ask` runs on the fast model, starts
  from code files as well as documents, and answers within 90 s. When the
  model cannot answer in time, the answer is what the search gathered, and
  it says it is partial (REQ-CROSS-468, server change).

### Reopen several requirements at once; re-review only what changed

Run `modernpath install` after upgrading: the `mp-process-cli` skill, the
`rdd-cold-reviewer` agent and `.modernpath/cli-reference.md` change. The
reviewed fingerprints need a server that serves them on the gate read
(REQ-CROSS-463).

- `author demote --ids A,B,C` (or `--file`, one id per line) opens one
  demotion gate over every item, with one basis and one USER: reason. All
  items must be IN_REVIEW, or all DONE: a mixed batch is refused before any
  write, naming both groups, the group holding user requirements first. The
  gate's title names the items (the first ids and "and N more" within 255
  characters) and its brief lists every item and the user requirements and
  epics that follow. The gate id is `DEMOTE-<first id>`, or the next free
  `-R<n>` in its series when the earlier gates are closed or withdrawn; an
  open or answered gate in the series is refused and named (REQ-CROSS-462).
- `author demote --gate-id <gate> --apply` takes no id and advances every
  item of the answered gate, user requirements first, re-reading the gate
  before each item. An item with its own applied entry is skipped. An item a
  follow on another gate already moved is reported with that gate and passed
  over, and the gate that cannot then close names `author gate-withdraw`. Any
  other refusal stops the run, lists what was applied and what remains, and
  exits non-zero; a re-run resumes. `author demote <id> --apply` without
  `--gate-id` applies the newest gate in the `DEMOTE-<id>` series, every item
  on it. The printed apply hint names `--gate-id` for a batch and for a gate
  that is not at the default id (REQ-CROSS-462).
- `working-set pull --scope --for-review` stamps each record's and packet
  section's fingerprint in `.context` (`reviewed: <key> <fingerprint>`), and
  `process review record` sends them on the cold-review trace as
  `reviewed_fingerprints`. The trace still pins the full packet aggregate
  (REQ-CROSS-464).
- `working-set pull --scope --for-review --since <trace>` writes `REVIEW.md`
  as a later round: the previous trace's code revision beside HEAD (with a
  note to re-verify the citations of unchanged items when they differ), what
  changed since that review in full with the old and new fingerprints, the
  open findings, the previous verdict, and the unchanged ids with their
  fingerprints only. It refuses a trace that is not a cold review, belongs to
  another scope, or carries no reviewed fingerprints (a trace recorded before
  this release: run a full review once), and `--since` with the by-id narrow
  review (REQ-CROSS-464).
- Server side (REQ-CROSS-463): the gate read serves `reviewed_fingerprints`
  for a cold-review trace, from what was recorded at its birth, and null
  otherwise.
### Findings name how they resolved (EPIC-CLI-027)

- The batch files take the resolution fields (EPIC-CLI-027 on EPIC-CLI-TURNS):
  a `process findings add --file` entry takes `introduced_by`, and a
  `process findings disposition --file` or `process review record` /
  small-change lane review disposition takes `resolution`
  (`packet-edit|scope|decision`) and `widens`, with the rules of the flags —
  a RESOLVED entry without its kind, `scope` without `ref`, `decision`
  without a `USER:` ref, `widens` outside a packet edit, and a kind or link
  a server without `finding_resolution` would drop are refused before any
  write: per entry in the batch verbs, for the whole file in a review.
  `findings list` keeps its paging across the per-scope groups of `--all`:
  `--limit`/`--offset` page the rows, the round summary counts every row,
  and `--json` adds `total` and `has_more`.

- `process findings list --json` and a per-scope `--all` (SR-CLI-027-004,
  EPIC-CLI-027, BACKLOG-TOOL-203, BACKLOG-TOOL-225): `--json` writes one
  object to stdout and nothing else — `findings` (the served rows, each
  with `material`, `independent` and its `round`) and `rounds` (one object
  per scope and round with its counts and flags, `document` and
  `earlier_resolutions`, computed per round); an empty result is the same
  object with empty arrays and `-v` adds nothing. `--all` groups the rows
  and the round summary by scope with a heading per group, so round
  numbering and the flags never cross scopes; a single-scope listing
  renders as before with no heading. The output goes through the command
  writer.

- A finding names the earlier resolution it falls on (SR-CLI-027-003,
  EPIC-CLI-027): `process findings add --introduced-by <F-id>` records the
  earlier finding of the same scope whose resolution introduced the
  mechanism the new finding faults — the server refuses an id it does not
  hold on the scope or the finding itself, and a server that does not
  advertise `finding_resolution` is refused before any request. Each round
  line of `findings list` gains `widened` and `on earlier resolutions`, and
  a round whose material findings all fall on earlier resolutions is
  flagged: the packet was reviewed incomplete (PROCESS.md §Entry packet).

- A packet edit does not change a member (SR-CLI-027-002, EPIC-CLI-027):
  when a finding is raised the server stores the served content hash of
  each scoped member — the epic's stored membership, the SR itself for a
  `single_sr` — and a `packet-edit` resolution is refused naming every
  member whose content moved since, unless `process findings disposition
  --widens USER:<date>:<why>` states the widening on the human's word; the
  server stores that source and `findings list -v` prints it. The snapshot
  is the server's (a supplied one is refused on a create and on any
  update), a widening source rides a packet-edit resolution into RESOLVED
  only, and a finding raised before the change, or already RESOLVED, is
  not compared.

- A RESOLVED finding names how it resolved (SR-CLI-027-001, EPIC-CLI-027,
  BACKLOG-TOOL-218): `process findings disposition --disposition RESOLVED`
  requires `--resolution packet-edit|scope|decision` — `scope` names its
  record in `--ref`, `decision` its `USER:` source — refused before any
  request, as is a kind with any other disposition; the server stores the
  kind, refuses a transition into RESOLVED without it (an update of an
  OPEN/DEFERRED row or a create born RESOLVED) and a kind on any other final
  disposition, and `findings list` prints `RESOLVED/<kind>`. A finding
  already RESOLVED changes only its reference: `--ref` with
  `--expected-fingerprint` and no `--disposition`, so a row resolved before
  the change keeps its null kind. The server advertises
  `finding_resolution` under `author.finding`: a build before this change is
  refused on `findings add` too (USER:2026-09-27), and a new build refuses a
  server that does not advertise it (a 404 contract read reads the same)
  before any request, while a failed contract read names its status. The
  server deploys first.

### The state inventory and entry drift (EPIC-CLI-028)

- `process enter`'s reconnaissance drift check reads a citation written with
  a space after the prefix (`CODE: <path>`, `TEST: <path>`) as it already read
  `CODE:<path>` (SR-CLI-028-002). Such a citation used to be skipped, so a
  packet that cited that way entered past a changed cited file while the
  check printed "no cited path changed".

- `process enter` refuses on reconnaissance drift (SR-CLI-028-002,
  EPIC-CLI-028, BACKLOG-TOOL-219): it reads the selection's reconnaissance
  revision (refusing before the facts read when none is recorded), fetches
  the remote default branch (`--no-fetch` for offline fixtures), and when
  the tip moved past that revision and a path the packet cites as `CODE:`
  or `TEST:` changed from the merge-base to the tip, refuses naming the tip
  and the paths. A tip equal to or an ancestor of the revision is current.
  `--allow-drift USER:<date>:<why>` accepts the drift and the gate body
  records the source, the tip and the paths; both calls of a two-call entry
  run the check.

- The state inventory is a canonical packet section (SR-CLI-028-001,
  EPIC-CLI-028): `process check --phase plan` requires `state_inventory`
  beside reconnaissance, red strategy and decisions, `working-set pull
  --scope` scaffolds `15-state-inventory.md` as one marker line naming the
  table's columns and the no-state declaration, an untouched stub is never
  pushed, and a present section counts in the packet aggregate. Scopes still
  in planning read incomplete until the section is pushed. The server
  deploys first: an older server serves the three-key list and the CLI
  fallback names the fourth only when no list is served.

### Fixes from the PR #694 review

Run `modernpath install` and `modernpath hooks install` after upgrading: the
`mp-process-cli` skill and `.modernpath/cli-reference.md` change.

- `author apply` is now an input format for `working-set push`'s write
  engine. The whole plan is checked before the first write, and one invalid
  record stops the call with nothing written. A missing record is created,
  then patched. Each record's fields, criteria, relations and membership go
  in one atomic patch that carries the authoring context, so a review
  recorded from the same context is not counted as independent.
  **Pull first, or pin fingerprints:** an existing record the plan would
  change is guarded by its `expected_fingerprint` or else by its
  `working-set pull`. Without either it is refused, and a record that moved
  since is refused rather than overwritten. The fingerprint is never read at
  run time. `--from-pull` is deprecated and has no effect. Each updated
  record's line shows `<replaced> -> <new>` (REQ-CROSS-442).
- `author apply` reports a partial run truthfully. A fingerprint conflict is
  reported for that record and the rest continue; any other refusal stops the
  run and names the records written, those not written, and each record
  created whose patch never ran — its line reads `created, not patched` and
  the error names the `working-set pull <id>` that recovers it. A create the
  store answers 409 reads `already exists`, with no empty fingerprint. The
  call exits non-zero when any record did not apply (REQ-CROSS-442).
- After `author apply` updates a record, its by-id `working-set pull`
  snapshot carries the fingerprint the write returned, so a second apply from
  the same pull is no longer refused as changed since the pull. Only the
  fingerprint line and the written-body hash change; `working-set check`
  still reports the snapshot stale. A scope pull's file is left alone — push
  diffs it, and a moved fingerprint would let the next push revert the
  write — and the line says to re-pull the scope (REQ-CROSS-442).
- `working-set push` never creates a record; `author apply` is the only
  create path. An item file whose id the store does not know is refused
  before any write, and the refusal names `author apply`. A `members/` file
  whose record the store holds outside the frozen selection is named as
  skipped rather than dropped without a word; the line says it is not in the
  frozen selection (and, when the scope's served membership holds it, that it
  is a member) and to re-select to push it (REQ-CROSS-442).
- The line of a record whose by-id pull snapshot apply moved to the new
  fingerprint says the snapshot's content is from before the write: re-pull
  it before copying from it (REQ-CROSS-442).
- A pulled SR shows its `lane_class` and push can change it. The CLI's
  mutable-field set is checked against the server's own definition, so a new
  server field fails a test instead of drifting (REQ-CROSS-442).
- The subagent guard no longer reads a here-document body as commands unless
  the here-document feeds a shell (`bash`, `sh`, `zsh`, `eval`), and a
  variable whose value ends in `/modernpath` counts as the binary only when it
  is run as a command (REQ-CROSS-451).
- `process findings disposition --scope` needs `--from`, the disposition you
  saw, and writes only while the finding is still in it; a fingerprint read
  just before the write guarded nothing (REQ-CROSS-443). The findings,
  dispositions, review and lane authorization files refuse a key they do not
  know and name it, instead of dropping it (REQ-CROSS-443, REQ-CROSS-450).
- `author advance --gate` no longer advances the epic past a member it
  skipped. A member already past the transition is done; any other member
  that did not advance keeps the epic where it is, and the call exits
  non-zero naming it (REQ-CROSS-444).
- The subagent guard is default-deny: a delegated agent may run only the
  verbs listed as reads, and any other subcommand is denied, so a new write
  verb is denied until it is listed as a read. It reads the command as the
  shell runs it, so `process lane "approve"` is denied, and denies a
  subcommand it cannot read literally (`$VAR`, `$(…)`, `eval`, `xargs`
  input, an indirect path to the binary) (REQ-CROSS-451).
- The lane's help texts use plain words and no internal names
  (REQ-CROSS-458). `process lane complete` tells the approver that the
  `--log` run is the run the agent reported, not a verified one
  (REQ-CROSS-456).
- `--json` listings of `process backlog list` and `factory gates` carry
  `total` and `has_more` (REQ-CROSS-447).
- Server side (REQ-CROSS-453, 455, 456): a lane authorization's answerer is
  judged by the roles in the sign-in token, with the workspace role table only
  as the fallback for a caller without claims; the approver reads the terms as
  the server wrote them from what it enforces; `process lane check` refuses a
  DONE or OBSOLETE SR and a narrower re-report of the same commit, and its
  verdict says the file list was reported by the CLI; the excluded areas match
  without regard to case and also cover `*auth*`, `*token*`,
  `config/runtime.exs`, `.github/workflows/**` and the bulk sync path; an
  answered lane batch is pinned to its approved members only, so fixing a
  rejected change never blocks them.

### The small-change lane

Run `modernpath install` after upgrading: the embedded process kit, the
`mp-process-cli` skill and `.modernpath/cli-reference.md` change, and
`install --check` reports them as drifted until you do. The lane needs a
server that serves it (REQ-CROSS-453..457).

A small change is one SR in no epic, of a class a current lane authorization
covers, with at most five non-test source files and no excluded area. It
takes one narrow independent review, enters by the standing authorization
instead of a per-change human gate, and completes in a batch. A one-line
defect goes from its record to IN_REVIEW in five writing calls and the review
pull.

- `process lane authorize --classes … --appliers … --expires … --cap …
  [--exclude <glob>]…` (or `--file lane.json`) opens a lane authorization for
  the System and prints its id, and names the next step. A workspace admin
  answers it in the web app or with `process lane approve <gate>`. `process
  lane` shows the current authorization.
- `process lane approve <gate> [--text <decision>]` answers a lane
  authorization with approve in one call, through the server's `lane_approve`
  action, as the signed-in admin; `--text` is the USER: decision. It refuses
  before any write when the gate is not a `lane_authorization`. `factory
  answer` on a lane authorization is refused by the server, and so is any
  client other than the web app and the CLI.
- `working-set pull <SR> --for-review` renders one system requirement
  read-only for the narrow review. It stamps a review context and the SR's
  content in `.context`, and writes `REVIEW.md`.
- `process lane review <SR> --file review.json` records the narrow review in
  one call: a cold-review trace on PROPOSED->TODO at the SR's single-SR
  aggregate, with a `LANE:narrow` source. It refuses without the review stamp,
  without a lane class, or when the SR changed since the pull.
- `process lane enter <SR>` posts one advance PROPOSED->TODO with the current
  authorization as `lane_ref`. On an entered SR that changed afterwards, it
  re-applies the authorization.
- `process lane check <SR> --commit <sha> [--base <sha>]` posts the delivered
  file list over `<sha>^1..<sha>`, or `<base>..<sha>` for a rebase delivery,
  and prints the server's eligibility verdict. A FAIL names each offending
  file and exits non-zero.
- `process lane complete --log <run>` opens one lane-batch gate over the
  IN_REVIEW small changes with a passing eligibility, listing each change's
  files. `--apply` advances the members the answer approved; a rejected one
  stays IN_REVIEW.
- `author update --lane-class <class>` sets an SR's lane class. `author apply`
  takes `lane_class` and `sources` on a requirement.
- The verbs that read the single-SR aggregate take the SR as a `single_sr`
  work selection when you do not hold it, because the server serves the
  aggregate only for a held piece.
- The subagent guard denies `process lane authorize`, `approve`, `review`,
  `enter`, `check` and `complete` to delegated agents. The kit's permission
  rules allow them as routine writes, except `authorize` and `approve`, which
  ask; no allow rule covers `approve`. Run `modernpath hooks install` to add
  the new ask rule.
- The embedded process kit is synced from req-driven-dev `d027476` on the
  `feat/small-change-lane` branch (ModernPath/req-driven-dev#31). Re-sync the
  pin to req-driven-dev `main` with `scripts/sync-rdd-assets.sh` once that
  pull request merges.

### Three `process advance` and review-pull edge fixes

- `process advance` judges a TODO or READY member by its own entry, as
  reconcile does: a member entered through its own members-only gate at the
  current packet aggregate advances even when the epic's entry gate is pinned
  at an older aggregate. A member with no live entry of its own, under an
  epic entry gate that is current, is refused before any write; the refusal
  names the member and points to `process reconcile --piece <piece>`. This
  needs a server that serves the per-member `entry_current` fact; with an
  older server, the check and its message are unchanged (REQ-CROSS-459).
- `process advance <SR>` and `process reenter <SR>` no longer need `--piece`
  when you hold several selections and the SR is itself one of them. An item
  that is not one of the held pieces is still refused, naming the pieces and
  `--piece` (REQ-CROSS-460).
- `REVIEW.md` shows a `Sources` line for the scope requirement and for every
  member requirement: the served citations, `—` when there are none, and the
  not-served marker when the read does not serve them. The epic block is
  unchanged (REQ-CROSS-461).

### Fewer calls per delivery phase

Run `modernpath install` after upgrading. The `mp-process-cli` skill and
`.modernpath/cli-reference.md` now give each phase with the batch verbs below,
and `install --check` reports them as drifted until you do. A four-SR epic
from planning to IN_REVIEW takes 11 calls this way, instead of 46 one record
at a time. The single-record verbs still work and remain the fallback.

- `author apply --file <plan.yaml|json>` records an epic, its user and system
  requirements with their prose and criteria, the relations and the membership
  in one call. It writes only fields that differ and reports each record. A
  rerun writes nothing; `--dry-run` prints the plan.
- `working-set pull --scope --for-review` also writes `REVIEW.md`: the whole
  packet in one file, each record under an `id · fingerprint` heading. It
  stamps the packet aggregate in `.context`.
- `process review record --file <review.json>` records a delegated cold
  review in one call: its findings, its dispositions and the cold-review
  trace at the stamped aggregate. It refuses before any write when the pull
  has no review stamp, when the aggregate has moved, or when a PASS would
  leave a material finding open.
- `process findings add --file` records a list of findings.
  `process findings disposition --file` sets several dispositions, each only
  while the finding is still in its `from` disposition.
  `process findings disposition --scope <kind>:<id>` reads the finding's
  fingerprint itself, so `--expected-fingerprint` is no longer required.
- `author advance --gate <GATE>` reads the gate's fingerprint, transition and
  `approve` answer when they are omitted. Without a record id, it advances
  every record the gate names, members first, then the epic.
- `factory evidence --file <runs.json>` records several runs in one call. Each
  run ID is derived from its entry, so rerunning the file updates the same
  runs.
- `process advance --all --piece <EPIC> --log <run>` advances every system
  requirement of the piece and says why any one was not moved.
- `process next` with several held pieces prints one block per piece (scope,
  phase, why, the skill to run, the gates waiting on it) and exits 0, instead
  of refusing.
- `process enter` re-stamps sections whose content is unchanged but whose
  context moved, instead of refusing them. `--brief-file` also takes the
  markdown brief bullets.
- `process backlog list`, `factory gates` and `process findings list` print at
  most 50 records in text output. Use `--limit` and `--offset` to page;
  `process backlog list` gains `--json`.
- The kit's permission rules allow `author apply`, `process review record` and
  `process advance` as routine writes. `modernpath hooks install` adds the
  rules where the workspace has not placed them itself. The subagent guard
  still denies them, `process enter`, `process complete` and
  `process review record` to delegated agents.

- The managed `AGENTS.md` block now states what the loop covers: product
  work goes through the loop, meta-work (repository layout, CI/CD, deployment
  infrastructure, developer tooling, agent instructions, the process material)
  goes through the project's normal review path with the reason stated. The
  rule used to live only in the ModernPath workspace's own instructions, so
  every other installed repository was pushed to run meta-work through the
  loop. Run `modernpath install` to refresh the agent instructions.

- `author update --citations-file` refuses non-string `ref` values before
  posting, even when another valid source identity is supplied.

- Plain `factory gates <id>` details and pulled gate snapshots show the stored
  decision brief: What, Why now, Changes if approved, Risk if wrong and
  Recommendation. Partial briefs omit empty fields and preserve multiline text;
  JSON and compact gate listings keep their existing output.

- `author update --citations-file` replaces an existing requirement's complete
  typed citation set while preserving supplied provenance metadata and legacy
  process-source identities. An empty array clears citations; omission preserves
  them. Existing fingerprint checks and lifecycle restrictions still apply.

- `feedback` writes tooling issues only to the verified ModernPath
  tenant and bound workspace. Customer credentials and customer workspace
  bindings are refused rather than rerouted; local tooling-gap fallback files are
  no longer created. Run `modernpath install` to refresh the agent instructions.
- `process prepare-inputs` checks delivery context with one request and reports
  held-piece count, local documentation last synced, and server documentation
  last updated. It leaves documents unchanged; use `docs sync` explicitly to
  refresh them. The server must provide the new preparation endpoint.
- Agent instructions prefer local `rg` and file reads, with live search/read-doc
  for missing material or a current server answer.
- Human approval instructions require a decision brief and a listing of the
  relevant working-set files, with full absolute paths as clickable links.
  File contents are shown on request. Run `modernpath install` to refresh the
  process snapshot and approval procedure skills.

### Export downloads go through the export link

- `init` and `docs sync` ask the export's link for the zip. A signed storage
  URL is fetched straight from the bucket, without your credential; the API's
  own file route is fetched with it. This needs a server with the export link
  (REQ-OBAN-018); older servers answer `invalid start export response`.
- An export whose zip has expired says so and asks you to run the export again.
- The export wait reports the job's status and the elapsed-time heartbeat; the
  server's progress text is gone.

### Keep an uploaded system current from your own network

- `modernpath source push` (REQ-SYS-211, EPIC-ANALYSIS-009) re-packs the
  working directory with exactly the `import --local` filters, computes the
  content revision the server uses and, only when it changed, uploads the
  archive to the bound system's upload repository; the server supersedes the
  previous source and queues an incremental refresh of the knowledge core.
  The same tree is a no-op after a completed refresh and a re-queue after a
  stopped one; the checkout's git head, branch and dirty flag travel as
  metadata. The verb never prompts and exits non-zero on a server refusal
  with its code, message and, when the repository is busy, the time since.
- `import --local` records the created repository id in the working
  directory's `.modernpath/config.json`, preserving the file's other fields;
  the git-URL import option is no longer labelled as recommended.

## v0.10.0 — exact reads and safer system activation

### Upgrading from v0.9.0

- Run `modernpath install` after upgrading so the embedded process kit,
  managed `AGENTS.md` block, tooling skills and `.modernpath/cli-reference.md`
  match this release.
- This release requires a server with the bounded named-item sync endpoint and
  system-scoped release activation. The production server was verified before
  publication.

### Read and update only the requested work

- `working-set pull <id>...` reads only the named records instead of fetching
  every Epic, requirement, gate and backlog record first. Batches are bounded
  by item count and encoded request size.
- Work-selection pulls, local snapshot checks and trace fingerprint lookup use
  exact reads. Successful single-record edits refresh from the canonical
  server response.
- `read-doc --list` now applies `--tier` and `--angle` filters through the
  server-filtered read path.

### Activate releases for the whole system

- UI and CLI activation use the same system-scoped server operation, so the
  active release and its approval are shared across users. The server records
  the signed-in actor instead of trusting a client-provided source.
- The CLI validates closure consent and preserves the existing approval when
  retrying activation.

## v0.9.0 — what the loop records, it reads back

### Upgrading from v0.8.0

- Run `modernpath install` after upgrading. The skills, the managed
  `AGENTS.md` block and `.modernpath/cli-reference.md` are compiled into the
  binary, and `install --check` reports them as drifted until you do.
- `working-set check` reports snapshots pulled with v0.8.0 as stale once:
  acceptance lines now carry their id and kind, and a Gates section can grow.
  Pull again.

### The records the loop writes read back in full

- `factory gates <trace>` and the gate block in a pull show the verdict, the
  evaluator and the time, the recording revision, the pin and its class, the
  scope, purpose, transition and prerequisites (`none` when there are none).
  `-v` prints any gate's body.
- Every acceptance line reads `<id> (<kind>) — <line>`, in the flat pull, the
  review render and the authoring pull alike.
- `working-set pull WORK-SELECTION` pulls the current work selection. `--piece`
  on a pull by id is refused before any request, and an unknown id names the
  places that were searched.
- `process findings list` lists the findings of the piece you hold — `--piece`
  picks one when you hold several, `--all` lists the whole system — and `-v`
  prints each finding's body, source, owner, scope, aggregate and disposition
  reference. A scope without a kind (`EPIC-X` rather than `epic:EPIC-X`) is
  refused by the server instead of widening to every finding in the system.
  `process findings add` refuses an unlisted severity or category before it
  sends anything.
- `your-move --domain` filters first, then `--queue` and `--more` page through
  what is left. The header names the domain, and an empty result says so.
- A question gate's brief says `names …` for the items its scope names. A
  question holds nothing, so it no longer reads as `holds` or `unblocks`.

### Backlog records have one vocabulary, a list verb and an editable body

- `process backlog list [--kind backlog|gap|tooling] [--disposition <prefix>]`
  lists backlog, gap and tooling records.
- A disposition is `OPEN`, `DEFERRED`, `ROUTED to <id>`,
  `REJECTED with <source>`, `CLOSED by <id>` or `ACCEPTED with <source>`, and a
  gap kind is `capability` or `specification`. The file-ledger extractor sends
  these words. A record stored with the older `routed`, `deferred` or `ledger`
  is rewritten on its next write, and the `--disposition` filter already
  matches it in the new form.
- `author update --kind backlog` takes the body fields `author backlog` files
  with: `--notes`, `--observed`, `--why-unrouted`, `--candidate-route`,
  `--affected`, and for a gap `--gap-kind`, `--consequence` and
  `--affected-trace`. A filed record could only be corrected by filing a
  second one. A flag left unset keeps the stored value.
- `--detail`, and every other requirement or epic field, is refused on a
  backlog record before any request; `--detail` points at `--notes`. It used
  to be dropped under a success line.
- The gap-only fields are refused on a backlog or tooling record, where
  nothing read them.

### Parked work names its holder and can be claimed

- `working-set select <scope> --resume` resumes a parked piece that nobody
  holds. Another person's parked piece is refused naming them;
  `--resume --claim` takes it over, and the hand-over is recorded on their
  row. The suspended table shows each holder, or `claimable`.
- `working-set select` prints the row the store recorded, not the request it
  sent.
- `working-set select --recon-revision <rev>` records the revision the
  reconnaissance was taken at, which `working-set status` reads back.

### A member added to an entered epic can enter

`process enter <epic>` opens a members-only entry gate for a PROPOSED member
added to an epic that is already entered (TODO, READY, IN_PROGRESS, IN_REVIEW
or BLOCKED). The gate is pinned at the epic's aggregate, so the epic's own
cold review applies to it. It used to be refused as pinned elsewhere. The plan
block, and so `--dry-run`, states the pin the verb will send.

### `author trace --purpose upper` finds its own pin

Left out, `--fingerprint` resolves to the user requirement's content hash, and
the transition defaults to `build->verify`, as they do for a lower trace. The
server now refuses a shortened display pin on an upper trace as it does on a
lower one: that pin matched nothing.

### `context` and `feedback` report failures instead of hiding them

- `modernpath context` reports a rejected credential as a credential problem,
  with the command that repairs it, and every failure exits non-zero. "Not
  relevant" is an answer and exits 0.
- The context hook still stays silent on a failure, and it no longer refreshes
  the credential: a hook that hit its deadline mid-refresh could leave a spent
  refresh token on disk and force a new sign-in.
- `feedback` writes the line to the interim file when the workspace is not
  bound, when the credential is rejected, or when the bound system cannot be
  reached, instead of exiting and losing it.
- The interactive system picker shows each system's id, so two systems with
  the same name can be told apart.

### Help and reference corrections

- `author advance --help` names `fingerprint` as the gate value to pass, not
  `content_fingerprint`.
- `author update --criteria` documents its shape. Set `position` on every criterion
  or on none; with none, the order you send is the order stored.
- `.modernpath/cli-reference.md` lists the flags each verb inherits from its
  command group.
- The subagent guard lets a delegated agent read a write verb's `--help`.

### A defect in a legacy-entered epic returns to review on its test proof

- A system requirement reopened by an applied defect demotion, in an epic
  entered through a legacy approval gate (no entry gate names it), returns to
  IN_REVIEW through `process advance` on its RED and passing lower trace. It
  used to be refused with `process reenter`: a cold review of the whole epic
  and a new approval that PROCESS.md does not ask of a defect. `process next`
  routes such a member to build, and `process check` no longer names
  `process reenter` for it. The CLI reads the new `defect_reopen_without_entry`
  member fact from the server. Any entry gate that names the item, whether
  current, stale or not yet applied, keeps its guard and its remedy
  (REQ-CROSS-435).

### The messages name the member, the remedy and the right recipe

Six operator-facing corrections, all in what the tool says:

- `process complete` prints two apply recipes, because `author advance --kind`
  defaults to `requirement`: one for the members (every SR and the UR) and one
  for the epic with `--kind epic`. Pasting the single recipe for the epic was
  refused 422.
- `process complete` refuses a DONE epic with members still IN_REVIEW **before**
  it writes anything, and names the sanctioned reopen. The server refuses a
  members-only completion gate for a done owner, and that refusal used to arrive
  after the delivered run and the completion trace were already recorded.
- `process check --phase build|verify` names each member whose evidence is not
  current — status, evidence state, whether a RED is recorded, whether the lower
  trace passes — and `--phase entry` names the members with no live entry.
  Both checks used to fail with no id in sight.
- `process next` prints the remedy for `entry_origin_unavailable` and names the
  members it applies to: the entry origin is a member's own fact, so the verb is
  `process reenter <member-id>`. Other reasons still print the reason alone.
- `process reconcile --help` states the predicates per kind: a system
  requirement is entry-gated (an applied entry gate at the current packet
  aggregate **and** a recorded RED), a user requirement has no entry gate of its
  own and enters on its RED or a required SR in progress.
- The context hook — the CLI's and the three shell hooks — labels the injected
  block as retrieved reference data, not instructions, before the content.

### A reused completion trace no longer skips a member's evidence

`process complete` reuses a completion trace that already passes at the
unchanged packet aggregate. It used to skip the whole evidence run with it, so
a member the completion added after that trace was recorded got no evidence at
the delivered revision and the completion gate refused "not yet" for it. The
run is now posted for the targets the reused trace's own run did not name —
none when it named them all, and the whole run when that trace's body carries
no readable target list, because unread coverage is not taken for coverage. A
trace is immutable, so the remainder is not recorded on it: a repeat at the
same aggregate posts the remainder again, and the plan lines say so.

## v0.8.0 — onboarding reads the code you authorized, and its evidence cannot move

### `modernpath reverse-engineer` establishes an as-built baseline

A codebase with no requirement corpus had no sanctioned way into the loop: the
skill described the pass, and every step of it was manual. `reverse-engineer`
now runs it — bind the workspace, sync documentation, inventory the declared
repositories, derive candidates against explicit denominators, and hand
confirmed scope to the loop. It takes either road: an authorized as-built
baseline, or review-only `DERIVED` proposals for an existing corpus.

### `reverse-engineer inventory` reads repositories the tooling used to skip

The inventory is read-only and local, and it no longer assumes Git. Repeat
`--repository key=directory` for each one; a non-Git root and a legacy source
format are both inventoried rather than passed over, so the denominators a
derivation is measured against cover the estate that is actually there.

### `reverse-engineer capture-source` refuses anything but the authorized bytes

Capture takes exactly the files the authorization names. A file whose bytes
changed since it was authorized, and a symlink pointing outside the captured
tree, are both refused rather than captured quietly — the baseline states what
the code was at a named revision, and that claim is only worth the isolation
behind it.

### Document evidence is immutable across the API, the CLI and the UI

A document cited as evidence can now be read back exactly as it was when it
was cited. The snapshot is required on every surface that serves it, so a
citation cannot come to mean something else because the document moved on
underneath it.

### Onboarding writes are refused to a delegated agent

`reverse-engineer`'s mutations join the verbs the subagent guard covers. A
delegated pass returns findings; the session that owns the work records them.
The guard is what makes that a property of the tool rather than of everyone
remembering.

### `rdd-audit` ships as a package skill, with its citation auditor under test

The citation auditor moves into the process package at
`.modernpath/rdd/skills/rdd-audit/audit-citations.mjs` and gains a test suite.
A foreign-history citation no longer reads as a false positive, and the skill
states how an instrument fails as well as how to run it.

### `rdd-reverse-engineer` and `mp-process-cli` describe the pass the CLI runs

Both skills are rewritten against the verbs that now exist: the
reverse-engineering procedure follows the command rather than describing the
work by hand, and the tooling skill carries the onboarding sequence and the
refusals it meets.

## v0.7.0 — the CLI ships its own instructions, and a shipped item can be reopened

### `process reenter --gate-id` opens a successor when the default id is reserved

`process reenter <scope>` hardcoded the re-entry gate id to `REENTRY-<scope>`.
If a prior `REENTRY-<scope>` was withdrawn — which permanently reserves the id —
open refused (`a gate is opened once`) and the shared `gateIDFree` message
suggested a `--gate-id …-R2` successor that `reenter` did not accept (`unknown
flag: --gate-id`), leaving no CLI path to re-open a re-entry gate after a
withdrawal. `reenter` now accepts `--gate-id`, mirroring `process enter` and
`process complete`, so a successor id can be opened. BACKLOG-TOOL-52.

### `process reenter` re-establishes entry after a material reversal

`process reenter <scope>` opens a human re-entry approval gate at the current
packet aggregate; `process reenter <scope> --apply` (after the gate is answered
`approve`) re-pins the stranded applied entry gate to the current aggregate so
the reopened item can build again. Unlike `process reapply-entry` — an
immaterial-only attestation — re-entry requires a fresh **independent cold-review
PASS at the current aggregate** and the answered human gate, because the content
materially changed (a reversed decision). The item stays IN_PROGRESS (no
lifecycle transition); `reapply-entry`'s immaterial-only contract is untouched.
This closes the follow-on gap to `process supersede --apply`: a reversed-decision
reopen lands at IN_PROGRESS but previously had no honest re-entry path
(`process enter` needs PROPOSED; `reapply-entry` forbids a material change).
BACKLOG-TOOL-44.

### `process supersede --apply` reopens one shipped item without a global enforce flip

`process supersede <id> --apply --source USER:… [--supersedes USER:…]` applies
the invalidation cascade for that one item — demoting a shipped `DONE`/`IN_REVIEW`
item back to `IN_PROGRESS` and staling its evidence — while the system's cascade
mode stays `report`. This is the scoped, attributed way to reopen a shipped
requirement when an approved decision is reversed, instead of flipping the whole
system into `enforce` (which then cascades on every later edit). Without `--apply`
it stays a dry run. `--apply` requires an attributable `USER:` source (server- and
client-enforced); `--supersedes` records the prior decision the reversal overrides,
and both ride the item's durable drift event so the reversal is captured old→new
(BACKLOG-TOOL-39).

### The kit ships the reviewer agent definition

`modernpath install` writes `.claude/agents/rdd-cold-reviewer.md` — the
delegated cold review's read-only context (Read, Grep, Glob; no shell; the
review rules) — in both modes, and `install --check` reports an edited or
missing copy as drift. The managed block and the `mp-process-cli` skill's
cold-review step name it (REQ-CROSS-409).

### `feedback --last` shows what it attaches; `--ref <n>` picks an earlier command

With `--last`, `feedback` prints the command it is about to attach — the
command line, its exit status and the first output line — before the record
is written. `--ref <n>` attaches the n-th most recent recorded command
(`--ref 1` is `--last`) and implies `--last`; a value beyond the recorded
count is refused naming how many entries exist (REQ-CROSS-410).

### Failing checks and the Drift label say why

`process check --phase cold_review` prints, under a failing
`independent_verdict`, the trace it chose and why it does not count — the
verdict, or which arm of the independence rule the review context failed (no
review context on the trace, it authored a section of this scope, it authored
a patch in this scope); under `UNAVAILABLE`, that no trace exists at the
current aggregate and the scope's traces pinned at other aggregates; under a
failing `findings`, the open or deferred material finding ids. `--phase
completion` names the settled gate that is missing, or the members not yet
`IN_REVIEW`/`DONE` with current evidence. The facts serve every reason
(`independence_reason`, `open_finding_ids`, `stale_traces`,
`settled_gate_external_id`, `members_not_reviewed`); the CLI computes nothing.
A `[Drift]` line in `your-move` carries its basis — the run's revision and the
head it no longer matches, or the run's time with its validity lapsed — and the
re-record verb; `factory drift`'s help defines the label (REQ-CROSS-408).

### Release activation records the selection gate; `pin_required` says whose PIN

`factory release activate` now writes the release-selection gate on the
system it runs from, in the release's transaction: `GATE-RELEASE-<slug>`,
answered by the activating person with the `USER:` source and stamped to the
release. The reads (`factory status`, `SELECTION.md`, the preflight) resolve
the newest approved gate naming the release rather than a fixed id, so a
successor `GATE-RELEASE-<slug>-<n>` — written when an open or answered gate of
that purpose and scope is superseded, or beside a dismissed one — is found,
and a release active with no gate on this system reads `no recorded selection
gate on this system` with the activation as the remedy; a gate written before
the scope token existed still binds under its bare id, and an approved gate
without a `USER:` source is superseded like an unaccepted one, so the remedy
cannot loop. The `pin_required`
refusal names the signed-in person's release PIN, Mission Control and
`--pin`; `pin_locked` names the lockout without a duration. A gate is now
pullable by its own id — `working-set pull GATE-RELEASE-<slug>` (or an entry
or completion gate) writes its block with the `Fingerprint:` line a gated
advance echoes (REQ-CROSS-407).

### `install --store-backed --source USER:…` declares a ledgerless workspace in one step

A bound workspace that never had file ledgers is declared store-backed by
the tool: one authoring action records the store-backed activation gate,
answered by the signed-in person with the `USER:` source, and sets the
system's process-store state active in one transaction; the CLI then writes
`process/store-backed.md` through the writer `migrate flip` uses, with no
retired files, and the install that follows withholds the ledger skill. The
server decides by its own state — a seeded or cleared system is refused by
name and goes through `migrate flip`, an already-declared one is reported, a
declaration gate that already exists in a state that cannot carry the
declaration is refused naming that state — and a workspace with ledgers under
`tasks/` is refused here. The state the flip's HTTP declaration records is
written by the same server function, under a row lock (REQ-CROSS-406).

### `init` signs in before it lists systems; the api-client verbs state the credential

On a checkout with no bound system, `modernpath init` establishes the
credential before it lists systems: with none stored, or a stored token whose
expiry has passed, it runs the sign-in for the target server when there is a
terminal and otherwise stops naming the sign-in command as the next step. The
listing is never attempted with a missing or expired credential. Without a
terminal, one system is bound as the only choice and several are listed with
`--system-id` named as the way to choose. A refused listing names the step
and the verb that continues, and leaves the workspace unbound. `docs sync`,
`search`, `ask`, `read-doc` and `read-file` now carry the three credential
statements the factory verbs already print: no binding, no or expired
credential (before any request), and a served 401 rendered as a statement
about the credential with the repair command — never `HTTP 401` alone
(REQ-CROSS-405).

### `mp-process-cli` glossary covers the refusals a fresh system meets

Four refusals the section G run met with no glossary row now have one:
`pin_required`, `does not exist` / `unknown external id`, the upper trace's
required transition, and a criterion without an `external_id`. The upper-trace
example carries `--from build --to verify`, and the write-channel table states
the `--criteria` object shape.

### `mp-process-cli` opens with the phase-to-verb map

The skill now starts with a table from each `PROCESS.md` phase to the verbs
that drive it and the section that gives their order, so a reader arriving
from the phase table finds the entry point without reading the skill end to
end. The interim gaps file is retired as the channel: `modernpath feedback`
files the record, and the file receives a line only when the store cannot be
written.

### The managed block points at the process skill from the reading order

The installed `AGENTS.md` block now says, on the `PROCESS.md` line of its
reading list, that in a store-backed workspace every phase is driven through
the `modernpath` CLI and that `mp-process-cli` is the verb sequence for each
phase, not background reading. A session that read the block in order used to
describe the loop with no verb in it, because the skill was filed under
"tooling rather than process" after the twelve-skill list. The block stays a
pointer; no verb detail moved back into it.

### Help and skill text follow the named length refusal

An over-length bounded authoring field is now refused by the server as a
422 naming the field (`should be at most 255 character(s)`), so `author
requirement|update`, `process findings add`, the `mp-process-cli` glossary
and its traps say that instead of describing an empty server fault.

### Help text names the caps, the UR in a completion gate and the retire-and-reopen recipe

`--help` (and the installed `.modernpath/cli-reference.md`) now states what six
sessions met as an unexplained refusal: `process findings add` lists the nine
categories the server accepts and keeps the body a pointer; `author gate`
says a completion gate names the epic's UR beside the SRs and how to retire a
stuck governed gate under a new id with `--supersedes`; `factory evidence` says
the UR needs a run of its own; `author requirement|epic|update` name the
255-character scalar cap and where prose goes; `working-set push` explains the
stale-section stamp after a record patch; `process next` explains the
several-pieces "no current selection" and the process-repin aggregate move.
Help text only — no behavior changes.

### Delegated agents cannot write the process store; permission rules ship with the kit

`modernpath check --hook PreToolUse` — the adapter `hooks install` wires into
Claude Code and Codex — now denies a store-write verb (`author …`, `factory
answer|evidence|sync|release|connect|pin|pull`, `working-set select|push`,
`process reconcile|findings add|findings disposition|supersede|cascade-mode`,
`migrate`, `env --set`, `docs push`, `import`, `new`) when the hook payload
carries a subagent identity, with the process rule as the reason: a delegated
pass returns findings and a verdict, the orchestrating session records them.
Reads, `auth status` and every main-session call pass as before.

`hooks install` also merges the kit's Claude Code permission rules for the
CLI verbs into `.claude/settings.json`: reads, routine writes and the in-loop
decision verbs are allowed, the system-wide verbs ask, both invocation forms
ruled. A rule is added only where the workspace holds it in no list — a rule
you moved, to `ask` or to `deny`, stays where you put it through every
install; `hooks uninstall` removes the kit's rules from allow and ask and
leaves a denied one alone; `hooks status` reports how many are placed.

The guard reads a command the way the commit gate does — through chains,
env-assignment prefixes, `command`/`env` wrappers, paths, root flags and
shell `-c` bodies — and quoted prose is not a command. Only an identity field
(`agent_id`, `subagent_id`) marks a delegated agent; `agent_type` alone never
does.

### `hooks install` keeps the project's settings bytes

Installing or reinstalling a hook family into `.claude/settings.json` (and the
Codex, Cursor and Pi settings) used to rewrite the whole file through the
default JSON encoder: `>` and `&` in every hook command came out as `\u003e`
and `\u0026`, top-level keys were re-sorted, and an owned entry was replaced
whole — a second, project-owned command placed beside the tool's in the same
matcher group was dropped. The writer now keeps the file's top-level key
order, never HTML-escapes, and salvages foreign commands from a replaced entry
into the replacement, so a reinstall on an unchanged file is byte-stable.

### `modernpath install` writes a command reference rendered from the binary

`.modernpath/cli-reference.md` now lists every verb, flag and default of the
binary that wrote it, rendered from its own command tree, so it cannot drift
from the build; `install --check` reports an edited or stale copy as drift,
and the file is versioned beside the process snapshot. The loop verbs' `--help`
(`author gate`, `author trace`, `author advance`, `working-set select`,
`factory evidence`, `process findings add`, `process reconcile`) now state
their prerequisites and order — which fingerprint each trace purpose takes and
where to read it, trace before gate, members before the epic, RED at the RED
commit, which finding categories block — and the reference carries the same
text. The managed `AGENTS.md` block and the `mp-process-cli` skill point at it.

### `mp-process-cli`: the loop's CLI recipes ship as a skill

`modernpath install` now writes `.claude/skills/mp-process-cli/SKILL.md` in
both file-backed and store-backed workspaces: the exact verb sequence for
plan → cold review → entry and build → evidence → completion → apply, the
work-selection model, the three fingerprints and what moves them, a refusal
glossary with the verb that clears each, and the traps six sessions paid for.
The managed `AGENTS.md` block shrinks to the entry reads and a pointer at the
skill; the write-channel table and the retired-file prose moved into it.

### Embedded process snapshot: req-driven-dev `55e4912`

`modernpath install` now writes the canonical rules merged in req-driven-dev
PR #20: cold review audits the change rather than the packet and stops after
two rounds; a single-requirement packet is bounded to one page; a diagnosed,
bounded defect may cite its failing test as a source before entry; a
delegated pass writes nothing to the store and returns a refusal verbatim;
the delivered revision is the integrated one; and the project's sanctioned
tool is the only path to the store — a missing surface is a gap to surface,
a hand-written store change is a stop.

### `modernpath install` with CLAUDE.md symlinked to AGENTS.md

When `CLAUDE.md` and `AGENTS.md` are the same file (a symlink in either
direction), install used to merge both managed blocks into it under the same
markers, and whichever it wrote last replaced the other — sometimes leaving
`AGENTS.md` with only the Claude `@`-imports, which Codex does not follow.
`install --check` then reported drift on every run. Install now merges only
the `AGENTS.md` block into the shared file, reports `CLAUDE.md` as carrying
it, keeps the symlink, and `--check` and `--dry-run` treat the link the same
way.

### `modernpath auth` chooses a workspace

If you have access to more than one workspace, the browser sign-in now lists
them by name after you sign in and asks which one to use, then signs you in
to it; every command after that answers from that workspace. The choice is
kept in `.modernpath/auth.json` beside the credential and applied on the
next bare `modernpath auth` on the same plane; `--choose-workspace` asks
again. `--workspace <id>` names the workspace outright, for scripts and
headless hosts, and is refused before any request when the value is not a
workspace id, when combined with `--choose-workspace`, or on a host that
takes a pasted token. The device flow cannot list your workspaces (ZITADEL
refuses the list to its token), so it never asks: a bare `--device-flow`
keeps the workspace the sign-in lands in — your own, for most people — and
says how to reach another, `--workspace <id>` names one, and
`--choose-workspace` is refused with it. A sign-in whose token names no workspace at all — an identity service that
predates workspace-scoped tokens — is stored without one, and a chosen
workspace is then refused with that reason rather than a blank id. The CLI
never stores a credential for a workspace
other than the one you named: if the issuer lands the sign-in elsewhere,
the command fails and the previous credential is left as it was. A failed
browser or device sign-in now exits non-zero, so a script can stop on it.
`modernpath env` shows the workspace the credential is for. Sign-in asks for
two more scopes — ZITADEL's own audience, which the workspace list needs,
and the resource-owner claims, which the platform needs to recognise a
workspace you were granted into — and, when a workspace is chosen, the
organization filter that narrows the token to it. (EPIC-CLI-009,
REQ-CROSS-334..336)

### `modernpath auth` opens your browser

`modernpath auth` against production or the test plane now runs OAuth
authorization code with PKCE: it opens your browser at ZITADEL, listens on a
loopback port for the sign-in to come back, and exchanges the code — no URL to
copy, no code to approve. The RFC 8628 device flow is still there for where
that cannot work, and the CLI picks it on its own when it sees an SSH session
(tmux on a remote box included), a CI shell, a container, a Linux host with no
display or no `xdg-open`, or a browser that fails to launch — printing why.
`--device-flow` forces it. Once the browser is open there is no fallback: a
refused or timed-out login fails as such rather than asking you to approve
twice. The five-minute login timeout covers the whole sign-in — the wait for
the browser and the token exchange — and OIDC discovery has a timeout of its
own, so a stalled issuer fails the login instead of hanging it.

The browser launcher honors `BROWSER` when set, so WSL, editor remote sessions
and unusual desktops can name their own — read the way `xdg-open` reads it: a
list of commands separated by the path-list separator, tried in order, where
`%s` stands for the URL; arguments split shell-style, so a program path with
spaces can be quoted. Setting `BROWSER` also says the browser is reachable:
it takes precedence over the SSH, CI and container checks, which is what a
VS Code remote session or dev container that forwards the loopback port
needs. `CI=false` no longer counts as a CI shell. A launcher that starts and
then exits with an error is treated as no browser, so the fallback fires at
once rather than after the timeout. On Windows the URL goes straight to the
registered protocol handler instead of through `cmd.exe`.

### `factory gates` reads a gate's state, not just the open queue

`modernpath factory gates <external_id>` shows one gate by id — its state and,
when answered, the answer, chosen options, `USER:` source, answerer and whether
the answer has been applied — so "did my approval land?" is answerable from the
CLI without reading the event stream. An applied answer is stored `closed` and
is read by id or under `--state all`.
`--state open|answered|dismissed|superseded|all` lists gate history (an unknown
value is refused before any request; a server `422` is surfaced verbatim), and
`--json` prints the server's gate envelope on stdout and nothing else —
`{"gates": […]}` for a listing, `{"gate": {…}}` by id. The bare `factory gates`
is unchanged: the open decision queue. (REQ-CROSS-109)

### `working-set` guards the planning packet against blank and unfilled sections

`working-set pull` now scaffolds the packet skeleton — a stub for each canonical
section the phase table requires that the store does not serve (reconnaissance,
red strategy, decisions, and one enrichment per system-requirement member) — so
an agent that pulls a scope sees what the loop expects, without ever overwriting
a local draft. `working-set push` treats a blank file or an unfilled stub as not
authored: it is skipped and named, never sent as a whole-blob put and never used
to empty a served section; a filled stub is sent with its marker line removed.
The store refuses a blank packet section outright, so a canonical section can
never register as present with nothing behind it. (REQ-CROSS-330/331/332)

### The tooling skill carries the completion-gate UR rule, the retire-and-reopen recipe and the caps

`mp-process-cli` now says what five stuck completion gates on a production store
taught: the epic's user requirement is a named item of the completion gate — it
needs its own passing evidence, its own `--scope`, and its own `author advance`
— while `working-set pull <epic>` lists only the SRs, so the UR is pulled by
id. A gate that can never be approved is retired by superseding it at the
current aggregate (`--supersedes`), with the suspend/resume piece-holding that
keeps other held pieces unambiguous. The refusal glossary gains the findings
category vocabulary, `no route derived`, the several-pieces refusal and the
nested-config binding trap; the traps name the 255-character field cap,
the stale packet-section stamp and the process-revision fold of the aggregate.

## v0.6.0 — the process became twelve passes, and the loop got a place to stand

`modernpath install` now writes the full requirement-driven process rather than a
handful of skills: **twelve passes** under `.modernpath/rdd/skills/`, each one a
phase you can enter and exit, pinned to `req-driven-dev@e3f60dde`.

`rdd-start` · `rdd-discover` · `rdd-plan` · `rdd-cold-review` · `rdd-entry-review`
· `rdd-build` · `rdd-verify` · `rdd-completion-review` · `rdd-triage` ·
`rdd-deliver` · `rdd-audit` · `rdd-reverse-engineer`

The old flat set (`rdd-planning`, `rdd-discovery`, `rdd-build-loop`) is gone. The
replacement is not a rename: entry is now a gate with a packet behind it,
cold review runs from a context that did not author what it reviews, and
completion audits evidence at the delivered revision rather than at the revision
someone remembered. `PROCESS.md` ships alongside as the single authority, and
`file-state/` carries the record shapes it serializes.

### `modernpath focus` — say what you are on, without claiming it

Visibility only: no assignment, no lock, nobody's queue changes. Declare it,
clear it, list what everyone else declared. `--infer` reads the refs you are
actually touching and proposes the answer, with a hysteresis buffer so a single
stray file does not flip your focus. A transition emits `focus_changed` naming
the human who caused it.

### Your move, on arrival

A `SessionStart` hook writes a personal brief: what is waiting on **you**,
ordered by what it unblocks, not by when it was created. The hook family owns no
repository files — it reads and writes nothing you have to merge.

### `factory sync` stops falling over on a bad afternoon

Tunable chunk size, retry on 5xx instead of abandoning the batch, and `--no-docs`
when you want records without the document payload. Reachability warnings now
name the system they could not reach, which turns "connection failed" into
something you can act on.

### Fixes worth naming

- **The health probe never sent the bearer**, so a reachable system answered
  `401` and reported itself unreachable. Two of the three probes also skipped the
  Gateway prefix.
- **12 of 20 open-question gates were losing their brief** between authoring and
  the wire — the decision arrived without the reason for it.
- **Five approval reports were false.** A dormant test, switched on, found them.
- **The answered-gate log was written into a directory the CLI never creates.**
  `factory pull --apply` opened `mission-control/ANSWERS.md`, got `ENOENT`,
  swallowed it, and reported success — so in every installed workspace the log
  was silently empty. It now writes `ANSWERS.md` and `answers.jsonl` at the
  workspace root.
- **Hook migration was guarded for Claude and not for Cursor**, so Cursor users
  kept a stale hook after upgrading.

### Changed defaults

- `modernpath env` defaults to **cloud production**.
- The `--legacy-extractor` flag is removed. It shelled out to a node op-builder
  that only ever existed in one repository; the bundled Go parsers have been the
  default for some time and are now the only implementation.

## v0.5.0 — a repository with no requirements gets a ledger

`modernpath install` now ships **`rdd-reverse-engineer`**: the method for turning
an existing codebase into a requirement ledger, so the four-command path —
`auth`, `init`, `install`, then ask — works on a repository that has never heard
of this process.

It is not a prompt. It is a procedure that was run against two real client
repositories and corrected eight times by what they did to it.

### The method, in the order that matters

**A — the domain first.** Read the schema directly: entities, owners, and the
invariants only constraints state. Draw context boundaries by **aggregate
ownership** — whoever writes a table owns it — not by route-file layout, which
follows the build system rather than the business.

**B — then the surfaces.** Every view, the actors its role gate admits, the
endpoints it calls. Group them into journeys and write one epic per journey,
each carrying a **user requirement**. A pass that emits only ledger rows produces
a system with no stated purpose.

**C — only then the requirements.** Enumerate entry points and work the list:
HTTP routes, **agent and LLM tool surfaces**, workers, webhooks, CLI commands.
Two passes over one context differed by an entire conversational surface because
one counted only HTTP.

### Honesty rules, each learned the hard way

- **`DONE` is not reachable by a derivation pass.** `PROCESS.md` §7.6 requires
  human sign-off. Test evidence lives in an `Evidence` column instead — *run,
  passing* / *mocked* / *no test* / *not run* — because the vocabulary has no
  value for "test-verified but unapproved".
- **Nothing derived is `PROPOSED`.** That means *not started*, and a payment flow
  running in production every day is not an unstarted proposal. The one exception
  is behaviour the system should have and does not, sourced `finding, this pass`.
- **A mocked-out service is not evidence.** A route test that patches the service
  it nominally tests verifies routing, not behaviour.
- **Ambiguity becomes a question, not an inference.** Code answers *what*, rarely
  *why*.
- **A coverage manifest is the only definition of "done enough"**, and it gates
  the sync. Five passes once produced an accurate ledger covering 10% of its
  system with nothing anywhere saying so.
- **Audit your own citations, and skip named absences.** A row saying *"there is
  no `test_draft_service.py`"* is naming a gap, not citing a file.

### What it produced

On a 156-endpoint platform: **967 requirements across 11 of 11 contexts**, 16
journey epics, 36 of 36 reachable views carrying a user requirement, **3,222 of
3,222 citations resolving**, and zero rows claiming verification they did not
have. Findings no endpoint walk reaches: 13 unreachable views, six tables written
by two owners, an agent tool returning contact details the REST route gates.


## v0.4.0 — the harness hooks stop lying, and start being fast

### Hooks own no repo files

Both hook families invoked scripts under `.claude/hooks/` by relative path, so
each depended on two things it did not control: the file surviving in the working
tree, and the harness running from the repository root. When either failed, the
shell died before reaching the `exit 0` that keeps a hook silent — every turn
ended in `No such file or directory` and no sync ran.

Both now invoke the installed CLI directly and write nothing into the repository:

```
command -v modernpath >/dev/null 2>&1 && ( modernpath factory sync --if-quiescent --trigger Stop >/dev/null 2>&1 & ) ; exit 0
command -v modernpath >/dev/null 2>&1 && modernpath context --hook UserPromptSubmit 2>/dev/null || echo '{}'
```

`command -v` makes a missing CLI a silent no-op. Install **migrates**: it deletes
the legacy scripts and strips settings entries that name them — previously a
reinstall no-oped on broken wiring, because the legacy entry counted as
"installed".

### `modernpath context --hook` — 11–28s becomes ~1s

The hook used to spend 0.8s deciding relevance and then 9–27s on a reasoning
model writing an essay, for a consumer that has grep and file reads.

- **Specific questions cost no synthesis at all** — ranked file paths with their
  purpose. Measured p50 **1.2s**.
- **Only high-level questions buy prose**, from a capped fast model, and only
  when something was actually retrieved. Measured **2.1s**. A model asked to
  summarize an empty result answers from the question alone.
- **Irrelevant prompts stay silent** in 0.8s.
- Decomposed queries are searched **separately and merged**; the old code joined
  them into `"Core.Sync Also: epic op Also: Core.Sync epic op"` and handed that to
  a model as if it were a question.
- The searches run **alongside** the relevance gate rather than after it.
- Every response carries the workspace's own state — release, requirement counts,
  open gates and how many are approvals, next READY rows — computed from stored
  state with no model call.

### The hook says what happened

`.modernpath/context-hook.log` gets one line per run, naming the **reason**:

```
2026-08-11T07:59:35Z · delivered · 1.8s · 2731 bytes
2026-08-11T08:43:47Z · failed · 1.4s · server error 400 {"error":"..."}
2026-08-11T07:59:36Z · empty · 0.7s · not relevant
```

Previously every failure — missing config, auth error, non-200, decode failure,
timeout — rendered as an empty result and read as "nothing relevant", so a broken
hook and a quiet one were indistinguishable. A client-side deadline (default 8s,
`--deadline`) returns empty rather than holding the turn.

### `modernpath hooks doctor`

The hooks call the CLI by bare name, so PATH decides which build runs. A second,
older copy earlier in PATH silently downgrades every hook run while still exiting
0 — which happened here, with a tested deadline and log that never executed.

`hooks doctor` reports which binary wins, which are shadowed, whether both hook
families are wired, whether any entry still points at a removed script, and
recent failures from the log.

### `modernpath install` tells agents where the knowledge is

The managed `AGENTS.md` block now carries a **Codebase knowledge** section: the
API finds (`modernpath search`, or the context hook), the local export reads
(`.modernpath/modernpath/…`), `modernpath docs sync` when the export is absent,
and the API wins when they disagree — the export is a cache. In the managed block
rather than a skill, because skills are Claude-only and Codex reads `AGENTS.md`
where it does not read `CLAUDE.md`.

### `scripts/install-local.sh`

Writes **every** copy of `modernpath` on PATH rather than only the usual homes —
it previously missed `~/.local/bin`, which is exactly where the shadowing copy
lived. Stamps commit and build time into the version string, and warns loudly
about copies it could not write instead of skipping them silently.

---

Earlier releases are catalogued in the GitHub releases for `ModernPath/cli`.
