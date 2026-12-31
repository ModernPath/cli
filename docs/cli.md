# ModernPath CLI

This guide covers installation, connection and use of the `modernpath`
command-line interface. Run `modernpath <command> --help` for the options
supported by your installed version. `modernpath install` refreshes the local
command reference at `.modernpath/cli-reference.md`.

## Chat transcripts

These commands read an existing Chat as context for local work:

```sh
modernpath chats list --json
modernpath chats get 96024 --json
```

`get` returns the saved transcript, context, author, model, tool and attachment
metadata. Without `--json`, it prints a readable transcript. JSON retains all
returned fields without truncation. To keep a local copy, redirect the output:

```sh
modernpath chats get 96024 --json > /tmp/chat-96024.json
```

`list` returns the server's recent set, not every Chat. Transcript reads use the
existing unpaged API. Attachment metadata does not contain image bytes.

Access follows the server's Workspace authorization, including shared Chats.
The bound System does not replace the Chat's context. These commands send no
messages and change no Chat state.

Use the transcript as reference for local planning. Read the current Epic plan
and approvals with `modernpath epics plan show <id> --full` before acting on
historical decisions. Chat text does not replace current RDD authority.

## Open delivery releases

Run `modernpath releases list --json` in the bound System. Each open Release
has `status: "open"` and a stored `roadmap_horizon` of `now`, `next` or `later`.
Several Releases can share a horizon. New Releases default to Next.
`delivery_state` is `in_progress` when a live Epic is In progress, In review or Done.
The other open Releases are `planned`. Base has no delivery state.
Epic approvals keep the existing placement, including an Epic without a Release.

Use `modernpath releases pin status` to check your compliance PIN.
`modernpath releases pin set` asks twice for 4 to 6 digits without echo.
Use `--pin-stdin` to supply a PIN from a secret store.

## Read requirement membership

A requirement belongs to each delivery Release that contains one of its Epics.
A requirement outside Epics has no delivery Release. Move the Epic to change
delivery placement. A closed Release keeps its delivery history.
The legacy `releases move-requirements` command reports the server's refusal
for preview and apply. It exits with an error and returns no receipt.

`initiative get` and `initiative list` show the default Release and the
Releases of the Initiative's Epics. A default with no Epics is labelled
`(default, no Epics)`. An Initiative can have no Release.

`releases members` reads up to 100 requirements; `--all` reads every page. Output
includes typed UUIDs, `total_count`, `complete` and `next_offset`. Pages are
separate snapshots: quiesce concurrent changes for an exact inventory, compare
complete typed-ID sets rather than totals alone, and retry if totals change or
a page is incomplete. This reads requirement membership, not Epic membership
or deployment status.

## Getting Started

### Install the CLI

#### macOS and Linux

Homebrew (recommended):

```sh
brew install modernpath/tap/modernpath
```

##### Install script alternative

```sh
curl -fsSL https://raw.githubusercontent.com/ModernPath/cli/main/scripts/install.sh | bash
```

#### Windows

Scoop (recommended):

```powershell
scoop bucket add modernpath https://github.com/ModernPath/scoop-bucket
scoop install modernpath
```

##### PowerShell alternative

```powershell
irm https://raw.githubusercontent.com/ModernPath/cli/main/scripts/install.ps1 | iex
```

#### Verify the installation

Confirm that the command is available:

```sh
modernpath --version
```

### Connect a repository

Run setup from the root of the repository you want to connect:

```sh
cd /path/to/repository
modernpath auth
modernpath init
modernpath status
```

A fresh repository connects to production (`https://api.modernpath.ai`) by
default; no environment selection is needed.
`modernpath auth` opens your browser to sign in; no API token needs to be copied.
For a machine without a browser, run `modernpath auth --device-flow`.
`modernpath init` lets you choose the system represented by this repository,
and `modernpath status` confirms the connection.

If `modernpath auth` shows `http://localhost:4000` and asks for a token, check
`modernpath env`: this repository may have a saved local binding. To connect to
production instead, cancel the token prompt and run:

```sh
modernpath env --set=production
modernpath auth
```

For the cloud test environment, use `modernpath auth --test`. Local development
is explicit: `modernpath env --set=local` or `modernpath auth --local`. Local and
custom servers require an access token issued by their configured identity
provider. Pass it with `--token=<token>` or paste it at the prompt; an empty
answer stores no credential and the command exits non-zero.
If the command or flags differ from this guide, check `modernpath --version`
and update using the installation method above.

### Install the process and agent hooks

From the connected repository root:

```sh
modernpath install
modernpath hooks install
```

`modernpath install` installs the CLI's pinned process snapshot and agent
instructions. `modernpath hooks install` configures the ModernPath integration
for supported coding agents. Use `modernpath install --check` to inspect drift
and `modernpath hooks status` to inspect hook configuration.

Select the harness explicitly on a new checkout. The CLI detects project
configuration folders, including the `.claude/` directory that the kit creates.
For Pi, run `modernpath hooks install --pi` only after `modernpath install` and
`modernpath install --check` succeed. The command refreshes the Pi extension and
migrates the project skill path. Current hooks prefer the workspace CLI link
and use `PATH` when the link is unavailable.

Upgrade the CLI for all teammates and CI before committing the new reference
manifest. Use the upgraded CLI for `modernpath hooks uninstall`. This removes
ModernPath hooks from all four harnesses and removes the managed Pi pointers.
The instruction files and installed skills remain discoverable.

Installation uses regular files by default. Existing links can connect
`.agents/skills/` and `.claude/skills/` or matching skill directories in
either direction. The manifest tracks references and both copies of
`mp-knowledge-search/SKILL.md`. Use a regular `.gitignore` so Git reads it.
A connected subfolder can link its `AGENTS.md` to the Git root's `AGENTS.md`.

On first install or upgrade, the CLI creates a regular `CLAUDE.md` if missing.
Its managed block imports `@.modernpath/rdd/AGENTS.md` and `@AGENTS.md`.
No symlink is required. If either file already links to the other, the CLI
preserves the link and writes only the `AGENTS.md` block in the shared file.
Run `modernpath install --dry-run --json` to see which instruction files the
CLI will create (`created`), merge (`merged`) or leave to a shared owner
(`aliased`). Repair any broken links the preview reports before installing.

`modernpath install` compares each file it writes, and each instruction file
whose managed block it merges or creates, with the bytes already on disk. Its
first line stays `Installed N process and adapter files`, where N counts all of
these files. The next line is `Added A, changed C, unchanged U, removed R.`.
One line follows for each group with an added, changed or removed file, with
its counts only: `skill <name>` (any copy of a kit skill), `adapter` (the
managed blocks in `AGENTS.md`, `CLAUDE.md` and
`.github/copilot-instructions.md`) or `guide` (the rest of the kit and the
generated CLI reference), for example `skill rdd-start: changed 3`. A first
install into a Git checkout still ends with its `Next:` line. `--json` keeps
`written` and adds `added`, `changed` and `unchanged`, which together hold the
written files and the merged or created adapter files. `--dry-run` uses the
same classification: each kit-owned file `would be added`, `would be changed`
or `would be unchanged`, and each instruction file its present wording followed
by the class in parentheses.

`modernpath prepare` reports the signed-in actor, bound System access, CLI
version and release status, process-kit drift, local documentation export, live
document edits and analysis status, then lists useful next commands. `--json`
emits the same bounded report. The command exits non-zero when authentication,
System access, kit compatibility or the document check needs attention, or when
a newer CLI release exists; JSON still contains the report.
It checks the stored credential locally and verifies it with one System read.
When the stored access token has expired, `prepare` first renews it once with
the stored refresh token, as every other command does, saves it and continues.
When the identity provider refuses the refresh, or no refresh token is stored,
the session is `unavailable` and the `Next:` line is the sign-in command. When
the refresh fails for a network or server reason, the session is `unknown` and
the `Next:` line is `modernpath auth status`. On a released build,
it looks up the latest published CLI release on every run through a public
GitHub GET, as [Update check](#update-check) describes, and waits up to 3
seconds for the answer while it runs its other checks. Local builds do not
compare themselves with releases. A live document edit newer than the
export generation time means `modernpath docs sync` is useful. The check follows
all metadata pages until a newer edit or the last page, with a two-second timeout
per request. A failed request or repeated cursor leaves the check unavailable
and export currency unknown. No observed
newer edit cannot prove that the export is current: documents may have been
deleted or other exported data may have changed. `prepare` does not sign in,
change the System binding, sync, install, upgrade or start analysis. It does
not select an Epic or grant delivery approval.

When the bound System is reachable, `prepare` also reads each server feature
the delivery loop relies on, once, with the same two-second timeout: the first
page of the autopilot grant list and the Epic briefing of Epic id 2147483647,
which no Epic has. The `Server features:` line and the `server_features` object
of `--json` (`autopilot_grant_reads`, `epic_briefing`) name each feature
`present` (the route answered, with a record or with its own refusal),
`missing` (the server has no such route) or `unknown` (the read failed, timed
out, was limited or got any other answer, or the System is not reachable). A
missing feature reads `<feature> missing (the server is older than this CLI;
update Core before relying on it)`. It adds no `Next:` line and does not change
the exit status.

`prepare` also reads whether the bound workspace root is inside a Git work
tree (`git -C <root> rev-parse --is-inside-work-tree`, with the same two-second
limit). The `git` field of `--json` is `checkout`, `none` (git runs but the
root is not in a work tree), `unavailable` (git cannot run) or `unknown` (no
bound root was read, as when no connected repository is found). For `none` the
text output has one line after `Kit:`: `Git: no checkout at <root>; branch,
pull request and merge steps are not available. A local test run is not CI, a
merge or a deployment.`; for `unavailable` it starts `Git: not available`
instead. A checkout prints no Git line. The Git state adds no `Next:` line and
does not change the exit status.

When a newer CLI release exists, `prepare` lists the upgrade command first,
before `modernpath install` and `modernpath install --check`, even when the
installed kit matches the running binary. It also lists it first when it stops
early because no connected repository is found or the configuration can't be
read. When the kit has drifted and the latest release is unknown or the update
check is off, it asks you to check your CLI release channel first. A local
build points to the source build script when the checkout is present.
[Update check](#update-check) describes how the CLI picks the upgrade command.

Hook installation and removal clean up obsolete ModernPath entries while
preserving project hooks. `modernpath hooks doctor` reports any remaining
obsolete entries; JSON output includes `retired_hooks` for each agent.

Pi uses a generated `.pi/extensions/modernpath.ts` extension. It forwards each
user prompt to the context hook and adds returned context as a hidden message
only when the hook succeeds. Pi loads project extensions after project trust
approval; use `pi --approve` for one run or accept Pi’s trust prompt. Hook
status and doctor report configuration, which alone does not prove execution.

### Upgrade

#### macOS and Linux

With Homebrew:

```sh
brew update && brew upgrade modernpath
```

#### Windows

With Scoop:

```powershell
scoop update modernpath
```

#### Update check

The CLI checks whether a newer CLI release exists on GitHub (ModernPath/cli)
and tells you how to upgrade. A CLI release is a published version of the
command-line tool, not a Release on the Roadmap.

On every run, `modernpath prepare` waits up to 3 seconds for its lookup of the
latest CLI release. It runs its other checks in the meantime, so it takes
longer only when GitHub takes longer to answer than those checks. Its `CLI:`
line and the `cli_release` object of `prepare --json` name the release state:

| `CLI:` line | `cli_release` |
|---|---|
| `latest release: 0.27.1; upgrade available` | `state` is `newer` |
| `latest release: 0.27.1; up to date` | `state` is `current`, also when the running release is above the latest one |
| `local build; update check not used` | `state` is `local_build`: a local build looks nothing up |
| `latest release unknown: the lookup failed` | `state` is `unknown`, with `reason` `lookup_failed` |
| `latest release: 0.27.1, found 2026-11-11T14:00Z; upgrade available; this lookup failed` | `state` is `newer`, with `reason` `lookup_failed`: the lookup failed, and the release cache, less than 4 hours old, shows a newer release |
| `update check off: CI is set` | `state` is `off`, with `reason` `ci` |
| `update check off: MODERNPATH_NO_UPDATE_CHECK is set` | `state` is `off`, with `reason` `opt_out` |

In the states `newer` and `current`, `cli_release` also has `latest` and
`checked_at`, the time of the lookup the state comes from. `latest_cli` holds
the latest release in those two states and `unknown` in the others. `prepare`
names the state also when no connected repository is found. A failed lookup
prints no error and by itself changes no exit code, and `prepare` never reports
`up to date` without a successful lookup.

The CLI picks the upgrade command from the resolved path of its own binary:

- under a `Cellar/modernpath/` folder (Homebrew), it is
  `brew update && brew upgrade modernpath`;
- under a `scoop/apps/modernpath/` folder (Scoop), in any letter case, it is
  `scoop update modernpath`;
- for `modernpath` in `~/.local/bin`, the install script's default folder, it
  runs the install script again:
  `curl -fsSL https://raw.githubusercontent.com/ModernPath/cli/main/scripts/install.sh | bash`;
- for `modernpath.exe` in `%LOCALAPPDATA%\Programs\modernpath`, the PowerShell
  installer's default folder, it runs that installer again:
  `irm https://raw.githubusercontent.com/ModernPath/cli/main/scripts/install.ps1 | iex`.

A default folder that is a symbolic link still counts as that folder: with
`~/.local/bin` linked to `~/bin`, the advice is still the install script.

For any other path, `prepare` lists the Homebrew command on macOS and Linux, or
the Scoop command on Windows, with the official installer as the alternative.

When stdout and stderr are both terminals, other commands end with one update
notice on stderr when the release cache shows a newer CLI release:

```text
⚠ modernpath 0.27.1 is available (you have 0.26.0). Upgrade: brew update && brew upgrade modernpath
```

When the CLI can't tell how it was installed, the notice ends with `Upgrade it
the way you installed it; modernpath prepare lists the commands.` instead. The
notice appears about once in 24 hours for each user and CLI release. Commands
that end at the same moment can each show it.

The notice reads the release cache, `release-latest.json` in a `modernpath`
folder under the user's cache folder: `~/Library/Caches` on macOS,
`$XDG_CACHE_HOME` or `~/.cache` on Linux and `%LocalAppData%` on Windows. Every
successful lookup writes it, and it stays fresh for 4 hours. When it has
expired, a command starts a background lookup and goes on without waiting for
it. If the command ends first, the CLI cancels the lookup. If the lookup had
already sent its request, the CLI records it as cut off. Then the next command
that starts a background lookup waits for its own lookup after its output, up
to 3 seconds after that lookup started, so that this lookup can refresh the
cache.
After a failed background lookup, no new one starts for an hour.
`release-notice.json` and `release-attempt.json` in the same folder record the
last notice, the last cut-off and the last failed lookup. The CLI writes
nothing about releases into the repository.

In a terminal, `modernpath --version` prints `modernpath version <version>` on
stdout. Then it looks up the latest release, on every run and for at most one
second, and prints one line on stderr: the update notice,
`This is the latest release.`, `No newer release is available.` when the
running release is above the latest one, or
`Couldn't check for a newer release.` When stdout or stderr is not a terminal,
`--version` prints only its first line and looks nothing up.
`modernpath --help --version` prints help and looks nothing up.

The CLI prints no notice or `--version` status line, and starts no background
lookup, when stdout or stderr is not a terminal, with `--json` (also written
`--json=1` or `--json=true`) or `--format json`, and in hook runs. Runs with
`--offline` and runs of `modernpath reverse-engineer check` start no background
lookup, but can show the notice from a fresh cache. Set to any value except
empty, `0`, `false`, `no` or `off`, ignoring letter case and surrounding spaces, `CI` and
`MODERNPATH_NO_UPDATE_CHECK` turn every release lookup and update notice off,
and `prepare` reports the update check as off. An agent tool that runs commands
in a terminal also sees the notice. If your team pins a CLI version, or an
agent should not see the notice, set `MODERNPATH_NO_UPDATE_CHECK=1`.

#### After upgrading

If you used an install script, run it again to get the current release.
Upgrade the CLI before running `modernpath install` in each connected
repository; install writes the running build's embedded kit.
Use `modernpath install --check` to check for drift, or
`modernpath hooks doctor` if a different CLI version appears on your PATH.

Signed archives for manual installation are available from the
[ModernPath CLI releases](https://github.com/ModernPath/cli/releases).

### Authentication and advanced behavior

The release installers choose the correct archive for the operating system and
CPU. Set `MODERNPATH_VERSION` to pin a release and
`MODERNPATH_INSTALL_DIR` to override the Unix installation directory.

`modernpath init` shows the systems available in your workspace. It downloads
the selected system's Knowledge Core export and writes the repository binding
to `.modernpath/config.json`. It ends by naming `modernpath install` as the
next step.

`modernpath auth` opens your browser at ZITADEL and listens on a loopback port
for the sign-in to come back (OAuth authorization code with PKCE). Sign in;
the browser tab reports "Signed in" and the CLI stores the resulting
credential in the repository's gitignored `.modernpath/auth.json`. Where no
browser can reach this machine — an SSH session, a container, a CI shell, a
headless Linux box — the CLI falls back to the RFC 8628 device flow on its own
and prints a URL to open on any device; `modernpath auth --device-flow` forces
that path. `BROWSER` names the program that opens the URL and, when set, also
tells the CLI the browser is reachable.

If you have access to more than one workspace, the sign-in page asks which
one to use, after you have signed in and before the browser returns to the
CLI. It is one sign-in: the CLI reads the workspace from the token and stores
it beside the credential. Every bare `modernpath auth` asks again; the CLI
does not reuse an earlier choice. `modernpath auth --workspace <id>` names
the workspace outright — for scripts and headless hosts — and the sign-in
page does not ask. The sign-in page's workspace step comes with our fork of
ZITADEL's login (`zitadel-login/`); against a server that still runs the
stock login, a bare sign-in lands in the workspace ZITADEL picks, usually
your own. The device flow has no workspace step: its sign-in is completed
outside the login's pages, so the sign-in page cannot ask. A bare
`--device-flow` (or the device flow the CLI falls back to when no browser can
reach this machine) signs you in to the workspace stored by your last sign-in
at the same server, and says so; with none stored it keeps the workspace the
sign-in lands in — your own, for most people — and says how to reach another.
`--workspace <id>` names one. If you no longer have access to the stored
workspace, the sign-in is refused: name another with
`modernpath auth --device-flow --workspace <id>`, or run
`modernpath auth --logout` and sign in again. The browser sign-in never
reuses the stored workspace; its sign-in page asks. The CLI never stores a
credential for a workspace other than the one you named: if the sign-in
lands elsewhere the command fails and the previous credential stays. A
failed sign-in exits non-zero. `modernpath env` shows the workspace the
credential is for.

`modernpath auth status` reports that state without signing in: whether a
credential is stored, who it was issued to (the actor recorded at sign-in),
the workspace, server and bound system it is for, when it expires, and — by
default — whether the server still accepts it (the same `GET /api/systems`
check `auth` runs to validate a sign-in). A refusal names its reason and the
sign-in command that repairs it. It exits non-zero when not authenticated, so a
script can gate on it (`modernpath auth status || modernpath auth`); `--offline`
skips the network and reports only what the stored credential says about itself
— there `authenticated` means present and locally valid, not server-verified
(`checked_online` is false); `--json` prints a single status object on stdout
and nothing else. Read it to
check authentication state rather than parsing `.modernpath/auth.json` or
calling the API by hand.

Every store command checks the credential's expiry before anything leaves the
process. Inside the last ten minutes it renews the token at the identity
provider when a refresh token is stored (the renewed pair replaces the stored
one; concurrent commands renew once, under `.modernpath/auth.lock`); when it
cannot, it warns once per credential with the time left and the sign-in
command; once expired it refuses before any request, naming the expiry time
and the remedy. The once-per-credential notices live in
`.modernpath/cli-notices.json`, local state the CLI keeps for itself.

### Local development and environment switching

For a local development server, use the local option for both steps:

```sh
modernpath auth --local
modernpath init --local
```

`modernpath env --set` switches the whole binding: it keeps the current
system binding under its environment name in `config.json` and restores the
target's, and keeps the current credential under its identity provider in
`auth.json` and restores the one for the target's provider. When nothing is
kept for the target, the checkout is left unbound (run `modernpath init`) or
signed out (run the sign-in command the switch names); the CLI never prompts.
A restored credential the server will not accept is reported at the switch.

`modernpath auth` (add `--test` to target the test profile instead of prod)
authenticates through your organization's ZITADEL identity against a
compiled-in issuer and client ID; `--sso` is accepted for compatibility and
does nothing, since this is now the only login. The prod profile targets the
cloud production API at `https://api.modernpath.ai`; the test profile targets
`https://api.workload.test-plat.modernpath.ai`. Both are the API hosts, not
the `cloud.modernpath.ai` single-page-app host (which answers every path with
`index.html`); a successful login writes the profile's API URL into the
binding.

### Import a codebase

`modernpath import` creates a new system from the codebase in the current
directory, for a repository on a network the platform cannot reach:

```bash
modernpath import                    # summary, confirmation, upload
modernpath import --yes              # unattended, for CI
modernpath import --name "My App" --exclude fixtures --keep packages
```

The CLI packs the directory into a zip with the upload filters (below), shows a
summary and asks for a confirmation, then uploads the zip. The server creates
the system and its repository, stores the source and queues the analysis. The
binding, with the repository id, is saved to `.modernpath/config.json`.
`--yes` (`-y`) skips the confirmation; without a terminal `--yes` is required,
and the command exits non-zero with `--yes is required for unattended runs`
instead of exiting 0 without importing. Declining the confirmation exits 0.

The CLI imports the local directory as an upload.

After the upload the next steps say that the analysis is queued and name the
commands that follow it (`modernpath analysis status`) and keep the system
current (`modernpath source push`). The View in UI link opens the system on
the app host the server names in its capabilities read; a server that names
none gets a link on the API host, marked as such.

### Keep an uploaded system current

A system created with `modernpath import --local` holds a copy of the tree the
CLI packed — the path for a repository on a network the platform cannot reach.
New commits reach the knowledge core with `modernpath source push`, run from
the same checkout by hand or from your own CI:

```bash
modernpath source push
modernpath source push --exclude fixtures --max-size 200
```

The command packs the directory with the import filters (skip lists,
`.gitignore`, `--exclude`, `--keep`, `--max-size`; see below) and always sends
the selected archive. The server ingests it, computes the source revision and
reports whether the source changed. The checkout's git head, branch and dirty
flag travel as metadata and show on the system's Define page beside the
revision and time it was received. The CLI does not compare a local digest
with the server before uploading; it hashes the zip only for a direct upload
(see Upload size).

The command never prompts. A server refusal — the system is being analysed or
its documentation updated, or the repository is linked to a git provider
the platform refreshes itself — exits non-zero with the server's error code
and message, so a CI job fails loudly. A busy refusal names the run and the
time it started. A changed tree keeps the system busy from the push until
the run it started has made the tree current and refreshed it, so a second
push in that window is refused too. Cancelling the analysis or update in the
UI ends the run at once; a pushed tree the run had not made current yet is
dropped, and the previous source stays current.
`import --local` records the repository the push targets in the working
directory's `.modernpath/config.json`; a workspace whose config predates that
resolves the system's single upload repository through the API. A system with
no repository, such as one made in the web app, is refused with the advice to
run `modernpath import`, which creates a new system with the directory as its
repository. With several upload repositories, run the push in the checkout
where `modernpath import` created the one you push to.

#### What the upload leaves out

`import --local` and `source push` pack the tree with the same filters and
print the same scan report: the files kept and their size, then what each
filter left out with its file count and bytes. The filters are:

- the built-in skip lists: directories such as `.git`, `node_modules`,
  `packages`, `vendor`, `bin`, `obj`, `build` and `dist` at any depth, and
  binary, image, media, font, archive and office files by extension (`*.svg`,
  `*.dll`, …), Delphi, .NET and Python build output (`*.dcu`, `*.whl`,
  `*.map`, `*.nupkg`, `*.res`, `*.identcache`, `*.pdb`, `*.dsk`), lock files
  and `.env`. Extensions match in any letter case. The report lists each
  directory name and extension that dropped files;
- the files `.gitignore` excludes (`--no-gitignore` keeps them);
- `--exclude <pattern>` (repeatable). A pattern without `/` matches a file or
  directory name at any depth: `--exclude fixtures` leaves out
  `src/a/fixtures/x.cs` but not `fixtures2/`, and `--exclude '*.min.js'`
  matches by file name. A pattern with `/` matches the path from the top of
  the tree: `*` stays within one directory and `**` spans any depth, so
  `'*/fixtures/*'` matches `a/fixtures/x` but not `a/b/fixtures/x`, and
  `'**/fixtures/**'` matches at every depth. A directory that matches is left
  out with everything under it.

Only regular files are packed. Symbolic links, named pipes, sockets and
devices are left out and counted under `Skipped (links and special files)`:
the file or directory a link points to is packed once at its own path when it
is inside the tree, and never when it is outside.

`--keep <name>` (repeatable) uploads a directory the built-in list skips for
this run, for example `--keep packages` in a JavaScript monorepo whose code
lives under `packages/`; the report names it under `Kept (--keep)`. A name
that is not on the list is refused, and so are `.modernpath` (it holds the
sign-in credential) and the version control directories. Pass the same
`--exclude` and `--keep` to `source push` as to the import, or the pushed tree
differs from the imported one.

A file in the tree that cannot be read (no permission, or removed while the
zip is built) stops the command before anything is sent, naming the file and
the `--exclude` that leaves it out.

#### Upload size

`import --local` and `source push` upload the tree as one zip. `--max-size`
(MiB, default 100) bounds the compressed zip, not the files before
compression. Before sending, both commands read the server's upload limit
(`GET /api/import/capabilities`, 90,000,000 bytes by default) and compare the
whole request body with it. A body that does not fit is not sent: the command
prints the zip size, the limit, the ten largest top-level directories by
compressed size and an `--exclude` example, and exits non-zero. A server that
answers 404 to the read predates it and accepts 50,000,000 bytes; when the
read fails the CLI assumes 90,000,000 bytes. Either way it prints the limit it
used. A `413` from the server prints the same guidance once and exits
non-zero.

When the capabilities read offers `direct_upload` (the server stores sources
in Google Cloud Storage), the zip goes directly to storage instead
(SR-5075-0). The CLI builds the zip in a temporary file, sends its size
and md5 to `POST /api/source-uploads`, uploads it in 16 MiB chunks to
the resumable session the server opens, continues from the range storage
reports after an interrupted chunk, and completes the import or push through
the same endpoint with a JSON body naming the upload. The output is the same.
Without `--max-size` the zip is then bounded by `direct_upload.max_bytes`
instead of the 100 MiB default; a given `--max-size` still applies. When
`storage.googleapis.com` cannot be reached, or something on the way (a proxy
or firewall) answers for it before storage has accepted any of the zip, a zip
that fits the upload limit is posted as before; a larger one is refused. A
connection that breaks while a chunk is sent, the first one included, is
resumed from the range storage reports. Without `direct_upload` the
commands post multipart as described above.
The server deletes the uploaded object when the import or push completes.

| Completion error | Meaning |
|---|---|
| 404 `upload_not_found` | The upload is missing, belongs to another caller or has already completed. |
| 422 `size_mismatch` or `checksum_mismatch` | The stored archive differs from the declared size or checksum. |
| 503 `upload_unavailable` | The source store is unavailable. Try again. |

### Run and follow the analysis

`modernpath analysis` drives the analysis of the bound system through the
same lifecycle the UI uses:

```bash
modernpath analysis start                      # or --mode unified_workspace
modernpath analysis status
modernpath analysis reanalyze 7                # one repository, by id
modernpath analysis reset --yes                # delete the results and start again
```

`start` starts the analysis of the system's repositories. `--mode` is
`independent_repos` (each repository on its own, the default) or
`unified_workspace` (the repositories as one workspace). When an analysis is
already running, its run is printed and no second one starts. `reanalyze`
re-runs one repository; `analysis status` prints its id. `reset` cancels a
running analysis and deletes the system's analysis results (file analyses and
dependencies, subsystems, capabilities, patterns, findings, libraries and
generated documentation), keeps the repositories, their uploaded source and
planning data, and starts a new analysis. It asks first; `--yes` skips the
question, and without a terminal `--yes` is required. Each command prints the run
the server answers with, or the server's refusal once by its error code and
message (`analysis_already_complete`, `sources_required`,
`source_materials_not_ready`, …) and exits non-zero.

If `start` or `reanalyze` finds outdated or missing analysis preparation, it
requests preparation, waits up to ten minutes for that job to finish, then
retries the original request once. `start` honors an explicit `--mode`;
`reanalyze` uses the System’s stored mode. When `start` omits `--mode`, recovery
first checks the System’s mode. If it differs from the default
`independent_repos`, the command preserves the existing preparation and reports
which explicit `--mode` to pass.

The ten-minute limit applies to preparation. The retry uses the command’s
original context and normal HTTP request timeout, so preparation cannot consume
its request budget. Caller cancellation and deadlines still apply. Preparation
failure, timeout, cancellation or another source change returns an error without
further retries. The server still validates the prepared source revision before
starting analysis. `reset` does not perform this recovery.

`source push` queues an asynchronous refresh. Wait for an active refresh to
finish before starting analysis; a busy System still returns its existing
refusal. Source-preparation recovery does not cancel that work.

`analysis status` prints the bound repository's analysis, documentation and
embedding status, its current source revision and how the last refresh of that
source ended, then the current analysis run: its status, mode, phase and
steps counted by stage. Right after an import there is often no recorded run;
status then prints `no analysis run recorded` and exits 0.

`modernpath docs generate` sends the same start request as `analysis start`
(with `--mode`) after showing estimates, and creates no repository.
`docs generate` and `docs refresh` ask for a confirmation; `--yes` skips it,
and without a terminal they exit non-zero with `--yes is required for
unattended runs` instead of printing "cancelled" and exiting 0. `docs refresh`
queues the update and prints its job id; the update runs in the background, so
follow it with `analysis status` and run `docs sync` once documentation reads
completed.

`docs refresh`, `docs preview` and `analysis status` act on the
repository `.modernpath/config.json` records (`repository_id`, written by
`import --local`), else the system's single upload repository, else the
repository whose local path is the current directory. When none resolves they
exit non-zero: a system with no repository names `modernpath import`, and
several upload repositories name the checkout where `modernpath import`
created the repository. A recorded repository the system no longer has names
`modernpath init --force --system-id <id>`, which binds the checkout again
without one.

### Explore the Knowledge Core

When the local document export is missing or stale, refresh it with
`modernpath docs sync`. Then search and read the exported files locally:

```sh
modernpath docs sync
rg -n "authentication" .modernpath/<system-slug>
cat .modernpath/<system-slug>/architecture/overview.md
```

For API-backed discovery or a synthesized answer, use `modernpath search` or
`modernpath ask`. `modernpath read-doc --list` accepts `--tier` and `--angle`
to narrow an API-backed document list. `search`, `read-file`, `read-doc`,
`status`, `source`, `analysis`, and `system-docs` support JSON output with
`--json`. For `ask`, `--json` is an alias for `--format=json`.

`modernpath search "authentication" --limit 10 --json` returns up to ten
matches across documents and files together. Earlier versions applied the
limit to each category. Use `--docs-only` or `--files-only` to select one.
Search accepts limits from 1 through 100 inclusive and defaults to 10.
If you previously used a higher limit, lower it to 100 or less. Refine the
query if results are truncated at 100. Search has no pagination.

For the same search in Chat, select the same System, set `sources` to
`["docs", "files"]` and set `limit` to 10. Chat otherwise searches additional
sources and defaults to 100 matches.

If a script needs a separate limit for each category, run the query twice
with the same `--limit`, once with `--docs-only` and once with `--files-only`.
Read `status` and `errors` for each search.

Read `results` for ranked matches and `docs` and `files` for each category.
`--fields` retains identity. Check `truncated` separately from `status`.

| Status | Exit code | Meaning |
|---|---|---|
| `success` | 0 | All methods that ran succeeded. The search can return zero matches. |
| `partial` | 0 | Some methods failed or an older server did not report coverage. Use the available matches and check `errors`. |
| `error` | 1 | All methods failed. The CLI writes the JSON result before it exits. |

Each error names its source and method. Retry a transient failure when
`retryable` is true. The CLI does not retry the search automatically.
Upgrade the server before the CLI. After the server upgrade, older CLI
versions receive the combined limit and print only `docs` and `files`.
The upgraded server rejects limits above 100 from older CLI versions too.
Update strict JSON decoders to accept `status`, `results`, `errors`, and
`truncated` alongside `docs` and `files`.

`modernpath ask` runs the question in a background job on the server. An
answer ready within 45 seconds comes back at once; otherwise `ask` waits for
it, showing `Still working (m:ss)…` on stderr in pretty format, for up to 10
minutes (`MODERNPATH_ASK_WAIT_LIMIT`, a Go duration such as `20m`, changes the
limit). A failed ask, or one still running at the limit, prints its reason and
its ask id and exits non-zero. The job answers within 5 minutes. It starts
from matching code files as well as documents, and can also search curated
patterns and capabilities. Sources are listed once by title or file path; the
server names each source's kind and id. `--format=json` (or `--json`) emits
the answer and source references for scripts.

### Engineering Constraint review reads

Linking a requirement to a constraint is optional. Ask for a review with
`modernpath constraints review record` or read existing proposals with
`modernpath constraints review show`. A person can approve selected
requirements with `modernpath constraints link approve`. Include every link
to keep for each submitted requirement. Omitting a requirement preserves it.
An empty links list explicitly retires that requirement’s links.
Missing or outdated approvals never hold up planning.

`modernpath constraints review show 614 --filter-requirement SR-5326`
selects one plan member. The review keeps the Epic totals and gaps.
Deploy server support for Epic review filtering before using the flag.
The CLI exits with an error if the response does not match the filter.
`--requirement` selects a separate standalone review. Choose only one flag.
The result includes current Rulebook names.

## CLI output and query contract

CLI commands serve people and coding agents with the same
selected data. Discovery is bounded and terse; complete records are explicit.

The common rule for resource commands is: `list` shows only the resource's
usable ID or display reference and title/name, one item per line, in a bounded
page. Use that identity with `get` for a short summary, `get --fields
title,description` to fetch selected fields, or `get --full` to fetch all public
fields. Large content is returned only when explicitly selected or exported.
`--json` preserves the same selection and includes list pagination metadata.
The command-specific details below define identity fields and any exceptions.

- `epics list` prints the numeric ID and title, one row per Epic. An empty
  page prints `No Epics in this System yet.` and the create command, or
  `No Epics match these filters.`, on standard error.
  `requirements list` prints the display reference and title, one row per
  requirement. Titles are kept on one terminal line.
- `epics list --json` also prints each Epic's `process_status`, `release_id`
  and `initiative` (`{id, title}` of the covering Initiative, or null).
  `--release <id>` and `--initiative <uuid>` keep the Epics of one Release or
  Initiative (Epic 627). When a filter is sent and the server answers an Epic
  without `release_id` and `initiative`, or of another Release or Initiative,
  the server is older than the CLI: the command fails and prints nothing.
- Both lists default to 20 items (maximum 200). Filtering, ordering and
  continuation run on the server before the page is returned. `--order id`
  is the stable default; `--order title` orders by title with identity
  breaking ties. `--cursor` continues the same System, filters and order.
  A mismatched or malformed cursor is an error; pages are live reads, not
  snapshots.
- Epic filters include `--status` and `--query` (literal, case-insensitive
  text in title, description or scope). Requirement filters include
  `--status`, `--kind`, `--context` and `--query`. Requirement statuses are
  `DRAFT`, `PROPOSED`, `IN_PLANNING`, `READY_FOR_IMPLEMENTATION`, `IN_PROGRESS`, `IN_REVIEW`, `DONE`, `BLOCKED`, `DEFERRED` and
  `OBSOLETE`.
- `get` defaults to a short identity/title/status summary. `--fields` selects
  comma-separated public fields, including larger content such as description
  or scope. `--full` requests all public detail. Unknown or empty field names
  and combining `--fields` with `--full` are errors.
- `--json` emits the same selected data as a JSON object. Lists emit
  `{"items":[...],"next_cursor":null}`; a continuation replaces null with an
  opaque cursor. Epic list items contain `id` and `title`. Requirement list
  items contain `id` (UUID), `requirement_kind`, `display_ref` and `title`.
  Requirement detail always retains those identity fields (`id`,
  `requirement_kind`, `display_ref`), including when `--fields` selects content.
- Text lists print a continuation hint to stderr when another page exists.
  Progress and warnings also go to stderr. Errors are reported once and exit
  nonzero. Read commands never prompt. A write whose answer holds the stored
  record counts as its read-back: compare the answer with what was sent and go
  on without a separate read. These writes are `epics gates review` (with its
  `resolutions` and `next_gate`), `epics gates resolve`, `epics gates decision`,
  `epics gates declare-decision`, `epics gates confirm-removal`,
  `epics build record` (with its `next_gate`), `evidence record` and
  `backlog update`. Read the record again after an uncertain outcome (a timeout
  or another non-2xx answer), when the answer differs from what was sent,
  after `epics plan save`, and after the lifecycle transitions
  `approve-implementation`, `submit-review`, `approve-completion`,
  `return-to-implementation` and `return-to-planning`. Explicit content reads
  may return complete content.

#### Requirement references and identity

A requirement display reference is `UR-<display_number>-<revision>` for a
user requirement or `SR-<display_number>-<revision>` for a system requirement.
For example, `UR-6-0` identifies user requirement number 6 at revision 0.
Its UUID is immutable; the display reference changes with the revision.
All lookups are scoped to the authenticated workspace and bound System.

`requirements get UR-6-0` infers the kind from the prefix. A conflicting
`--kind` is an error. A revision-qualified reference must match the current
revision exactly: a stale reference returns an actionable error rather than
silently returning newer content. This command does not retrieve historical
accepted content. UUID lookup remains available and requires `--kind user`
or `--kind system`. The `user_requirement` and `system_requirement`
values printed by JSON lists are also accepted.

`requirements get` also prints `criteria_source` and `planned_in_epic`, as
`requirements list --criteria` describes them (Epic 638). In text, an Epic
that revises the requirement prints as `Epic N is changing this requirement;
its planned criteria: epics plan show N --fields plan --json`, an Epic that
retires it as `Epic N retires this requirement`, and `criteria_source` `none`
as `none: no published version and no active criteria`. `--json` passes both
fields as served. An older server serves neither, and nothing is printed for
them. `--fields` prints exactly the fields named with the identity fields, one
line each in alphabetical order of their keys (so `description` prints before
the identity fields and `work_status` after them); `--json` holds exactly those
keys. An unknown field is refused before any request with the list of available
fields.

```sh
modernpath epics list
modernpath epics list --status IN_PROGRESS --query cart --limit 20
modernpath epics list --order title --json
modernpath epics list --release 7 --status IN_PROGRESS --json
modernpath epics list --initiative <initiative-uuid> --json
modernpath epics get 7 --fields title,scope
modernpath epics get 7 --fields title,scope --json
modernpath epics get 7 --full --json
modernpath requirements list --kind user --query checkout
modernpath requirements get UR-6-0 --fields title,description
modernpath requirements get <uuid> --kind user --fields title,description
```

### Create requirements

Create a requirement for new behavior in the bound System:

```sh
modernpath requirements create --kind user --epic 42 --file user-requirement.json --json
modernpath requirements create --kind user --small-change SR-12-0 --file user-requirement.json --json
modernpath requirements create --kind system --file - --json < system-requirement.json
```

A requirement belongs to an Epic or is a small change. Use `--epic` for
a planning Epic. For a small change, create the system requirement first.
Use its UUID or display reference with `--small-change` to create the
optional user requirement. The server links it with an active derives trace.
A user requirement needs exactly one target. A system requirement takes
an optional `--epic`. Include the requirement in the next saved plan to
keep the membership. Creation leaves the saved plan and its review intact.

`requirement_epic_required` means the user requirement needs a target.
For `small_change_not_available`, check the System, status and Epic
membership of the system requirement. For `system_requirement_required`,
add a system requirement to the plan. Entry approval requires at least one
system requirement and one active criterion on every requirement. A retire-only
plan is exempt from the count.

The JSON object requires `title`. Optional common content fields are
`description`, `context`, `context_name`, `release_note` and
`detail_md`. User requirements also accept `actor` and `intended_use`; system
requirements accept `boundary`, `rationale` and `verification_method`.

For example, `system-requirement.json` can contain:

```json
{"title":"Rotate signing keys","description":"Keys can be rotated without interrupting requests","verification_method":"integration test"}
```

The CLI supplies the bound `system_id`. The server assigns the UUID,
display reference, revision `0`, `DRAFT` status and authenticated author,
and records the creation audit atomically. Client identity, lifecycle,
release assignment and approval fields are rejected.

The receipt includes `id`, `requirement_kind`, `display_ref`, `title`,
`system_id`, `work_status` and `revision`. Use its kind and UUID in
`epics plan save`; propose acceptance criteria and further content there.
Creating a requirement does not approve implementation or completion.

### Update requirement content or grouping

Any workspace member can edit every content field supported by
`requirements create`, including `context` and `context_name`:

```sh
modernpath requirements update SR-12-0 --file correction.json --json
modernpath requirements update <uuid> --kind user --file correction.json --reason "Clarify the agreed behavior"
```

For example, `{"description":"Clarified behavior"}` changes only the
description. Omitted fields are preserved; optional content fields can be cleared
with `null`. A supplied title must not be blank. Optional `criteria` and `traces`
arrays replace their editable sets; omit either to preserve it or send `[]` to
clear it. Common scalar fields are `title`, `description`, `context`,
`context_name`, `release_note` and `detail_md`. User requirements also accept
`actor` and `intended_use`; system requirements accept `boundary`, `rationale`
and `verification_method`.

Criterion entries accept optional UUID `id`, `kind`, `position`, `status`,
`given`, `when`, `then` and `statement`. Keep an existing ID to update that
criterion; supply a new UUID to reference a new criterion in the same request,
or omit it for a server-assigned UUID. Send `null` for `given`, `when`, `then`
or `statement` to clear that criterion text.

Trace entries accept an optional `id`, `source_type`, `source_id` or
`source_integer_id`, `target_type`, `target_id` or `target_integer_id`, and
`link_kind` (`implements`, `verifies`, `derives`, or `relates`). A source-file
endpoint may use an existing scoped `source_file` UUID. Alternatively, omit its
ID and provide `repository_key` and a relative `path`, optionally `revision`,
to resolve or create it. Do not combine the file ID and descriptor. A revision
that conflicts with an existing shared source file is refused; it does not
rewrite that file's provenance. Traces must touch this requirement or one of
its criteria and have scoped endpoints; proof and `modernizes` traces are
protected. For a trace between requirements, both requirement endpoints are
checked: additions, removals and endpoint changes involving an active Epic-owned
or published requirement are refused. An unchanged protected edge can be retained. Ownership and release membership cannot be edited with this command.
The supported lifecycle assignments are the verified DONE update described
below and a standalone start to `IN_PROGRESS`. Start an unowned, never-published
`DRAFT` or `PROPOSED` requirement with a file containing only
`{"work_status":"IN_PROGRESS"}`. It keeps revision 0, publishes no content,
and does not establish Epic ownership. The optional `--reason` flag records
why the start was requested. Starting standalone work leaves the requirement
without a Release. `IN_REVIEW` and combined start/content updates are
not supported. The server resolves an exact display reference under the mutation locks
in one request; UUIDs require `--kind user` or `--kind system`.

For example, with the requirement UUID and a scoped TestCase UUID substituted,
this file updates a criterion and its authoring traces in one request:

```json
{
  "description": "Return the catalog item",
  "criteria": [
    {"id": "11111111-1111-4111-8111-111111111111", "kind": "criterion", "statement": "The item is returned", "given": null, "when": null, "then": null}
  ],
  "traces": [
    {"source_type": "test_case", "source_id": "22222222-2222-4222-8222-222222222222", "target_type": "criterion", "target_id": "11111111-1111-4111-8111-111111111111", "link_kind": "verifies"},
    {"source_type": "system_requirement", "source_id": "33333333-3333-4333-8333-333333333333", "target_type": "source_file", "repository_key": "catalog", "path": "src/catalog.go", "link_kind": "implements"}
  ]
}
```

The criterion UUID can be an existing criterion's ID or a new UUID. Replace the
example IDs with the intended identities, including the UUID of the requirement
being updated. The arrays replace the editable sets, so include links and criteria
to retain.

#### Add criteria and traces with `add_criteria` and `add_traces`

The arrays criteria and traces replace their lists: a criterion or trace left
out is retired or removed. To add without resending the lists, send `add_criteria` and
`add_traces` instead. Their entries have the shape of `criteria` and `traces`
entries; every criterion and trace the file does not name stays as it is.
Add mode never retires or removes and needs no digest:

```sh
modernpath requirements update SR-12-0 --file add.json
```

```json
{
  "add_criteria": [
    {"id": "44444444-4444-4444-8444-444444444444", "statement": "The item is archived", "position": 3}
  ],
  "add_traces": [
    {"source_type": "test_case", "source_id": "22222222-2222-4222-8222-222222222222", "target_type": "criterion", "target_id": "44444444-4444-4444-8444-444444444444", "link_kind": "verifies"}
  ]
}
```

An entry without an ID, or with a new ID, is added. An `add_criteria` entry
may name an existing criterion of the requirement only with its stored kind,
`given`, `when`, `then` and `statement` and status `active`: it keeps the
criterion, moves it to a new `position`, or makes a retired or superseded
criterion active again. An `add_traces` entry may name an existing trace, by its
ID or its endpoints, only with the same endpoints and link kind: it keeps the
trace, or makes a removed trace live again with its own ID. Anything else is
refused, with nothing written, as `criterion_exists` or `trace_exists`, and the
refusal names the ID. A file cannot combine `add_criteria` or `add_traces` with
`criteria` or `traces` (`invalid_requirement_content`). Sending the same entry
again changes nothing only when it names an ID: an entry without an ID gets a
new ID each time, so to retry an edit whose answer was lost, give each new
criterion and trace its own UUID. A server older than this CLI refuses `add_criteria` and
`add_traces` as `invalid_requirement_content` and writes nothing. To bring back
what one edit retired or removed by mistake, use `requirements restore`.

#### Preview an edit with `--dry-run`, then write it with `--digest`

An edit that would retire a criterion (left out of `criteria`, or sent as
`retired` or `superseded`), remove or change a trace, or clear a current test
result needs --dry-run first and then --digest:

```sh
modernpath requirements update SR-12-0 --dry-run --file edit.json
modernpath requirements update SR-12-0 --file edit.json --digest sha256:<the digest the dry run printed>
```

The dry run (`POST /api/v1/systems/:system_id/requirements/:kind/:id/dry-run`)
runs the edit's checks under its locks and writes nothing. It prints the
requirement as it stands (title, work status, revision and `updated_at`), then
`Would retire N criteria, remove M traces and clear K test results.`, one line
per criterion it would retire, trace it would remove or change, and criterion
and test pair whose current results it would delete, and
`Write with --digest <digest>.` `--json` prints the server's answer. A dry run
refuses an edit the write would refuse, with the same error, and refuses a file
that carries `work_status`.

The digest covers the edit and the requirement's current content, `updated_at`,
active criteria, live traces and current results. Without a digest such a write
is refused with `dry_run_required` and the four counts (criteria retired,
traces removed, traces changed, test results cleared), and the CLI prints the
dry-run command to run. When the records or the edit changed since the dry run,
it is refused with `dry_run_outdated`; run the dry run again. Both refusals
write nothing. An edit that retires, removes, changes and clears nothing needs
no digest, and neither does the update that applies an open proposal. A server
older than this CLI answers that it has no dry-run route and nothing is
written.

#### Restore what one edit retired or removed with `requirements restore`

When an edit retired criteria or removed traces by mistake, preview the
restore, then write it with the dry run's digest:

```sh
modernpath requirements restore SR-12-0 --dry-run
modernpath requirements restore SR-12-0 --digest sha256:<the digest the dry run printed> --reason "Undo the edit that dropped criterion 2"
```

The dry run (`POST /api/v1/systems/:system_id/requirements/:kind/:id/restore/dry-run`)
uses the latest edit of the requirement that retired a criterion or removed a
trace, or the edit whose audit event `--event <id>` names, and writes nothing.
It prints `Restore from event <id> (<time>, by user <id>): <reason>`, then one
line per criterion to reactivate, trace to revive, item already present (active
or live again under its own ID), item it cannot restore (its row or an endpoint
no longer exists, or the other end is a requirement a draft edit may not
change), criterion and test case whose test results must run again, and record
the edit added, which stays. It ends with `Restore with --digest <digest>.`
`--json` prints the server's answer.

Only what that edit retired or removed is restored, matched by ID, even when a
later edit retired or removed it again. The restore
(`POST .../restore`) makes each criterion active again with its stored text and
revives each trace with its own ID, as one add-mode edit with one audit event
that records the reason and the event it restored from. `governed_by` and
`modernizes` links, content fields such as the title, and test results the edit
cleared are never restored: run those tests again. Without a digest the restore
is refused with `dry_run_required`, and when the records changed since the dry
run with `dry_run_outdated`; both write nothing. When nothing is left to
restore, the restore answers `unchanged` and records nothing. A requirement
without such an edit, or an `--event` that is not one of its edits that retired
or removed something, is refused with `no_relation_history`. The requirement
must be one `requirements update` may edit; a published requirement uses
`requirements proposal save`. A server older than this CLI has no restore
route: the CLI says the server does not support `requirements restore` and
exits non-zero.

Content edits require unowned `DRAFT`, `PROPOSED`, `IN_PLANNING`, `BLOCKED`, `DEFERRED` or standalone
`IN_PROGRESS` requirements with revision 0 and no accepted version. Drafts in planning Epics can be edited.
An edit to a draft's content, criteria or stored traces puts the Epic's plan
review out of date, and implementation approval then needs a new review. An edit
to grouping only (`context`, `context_name`) leaves the review current. Content edits also make previous acceptance
evidence stale, including edits within the same second.

Approved or Epic-owned requirements refuse direct edits. Returning an Epic to planning
requires an explicit human decision and the locks on every affected in-progress requirement. Published or `DONE` content uses `requirements proposal save` or a
follow-up Epic; `OBSOLETE` content stays closed. The server checks these conditions under the planning,
System and requirement locks.

For grouping-only changes, send `{"context":"BILLING"}` or include
`context_name`. Both use the same rules as `set-context`: context is required,
both values must be nonblank strings of at most 255 bytes, and a requirement
moved without `context_name` takes the name the System's list gives that
context (see `requirements contexts`), or its code for a new context. So
leave the name out for a listed context. These edits preserve content
timestamps and evidence, even on unowned `DONE` or `OBSOLETE` requirements.
Active Epic-owned work remains read-only. A request mixing grouping and content
fields must meet the content-edit rules above and commits atomically. If the
supplied content values are unchanged and only grouping values change, content
timestamps and evidence remain current. Explicitly blank context names are
rejected by both commands.

The Audit Trail records the authenticated actor and changed fields. Optional
`--reason` records why; if supplied it must contain nonblank text of at most
2,000 bytes. Sending unchanged values returns `result: "unchanged"` without
writing an audit entry, updating timestamps or notifying subscribers. Changed
values return `result: "updated"`, with notifications sent after commit.
Use `requirements get` to read back the changed content. This requires a
server serving `PATCH /api/v1/systems/:system_id/requirements/:kind/:id`.

### Complete a verified requirement

Use the same update command to set `work_status` to `DONE` after reviewing the
current requirement, criteria, test results and source traces and obtaining human approval:

```sh
# completion.json: {"work_status":"DONE","no_user_requirement_reason":"Internal maintenance with no applicable UR"}
modernpath requirements update SR-12-0 --file completion.json --reason "USER:<the person's completion words>" --json
```

A blocked update reports requirement and criterion blockers without writes. An ordinary new completion requires a
confirmed, unowned, never-published `DRAFT`, `PROPOSED` or standalone `IN_PROGRESS`
requirement, an implementation
source trace, executable test traces, and current native passing evidence for
every active criterion. Each required active TestCase must have a passing current
result and scoped source/test Traces. Independently recorded pairs combine.
Missing or nonpassing pairs block completion. Revision numbers and historical
outcomes do not determine readiness. Shared requirement readiness is also used
by Epic gates and existing-behavior acceptance.

A new completion takes the person's words once: a `--reason` that starts with `USER:` is also the audit source. A `source` in the file still works and wins; a source that is not `USER:` with text is refused by the CLI before anything is sent. A server older than this change needs both, so for it put the same words in `source` as well. A completion receipt is accepted when its reason equals the reason sent. It atomically sets DONE,
records completion time, increments revision once, and publishes an immutable
version containing content, criteria, structural traces and human approval
attribution. Current proof remains separate from the accepted version. The Audit Trail records
`completion_approved`. The server records `requirement_completion` in the existing NOT NULL
`acceptance_kind` field, with no Epic. Clients do not supply the classification.
Existing publication classifications and defaults remain unchanged.

Completion cannot contain content, grouping, criteria or Trace edits. Save
changes first and verify them before completion. Active Epic ownership or
membership blocks this update. Existing content/grouping update behavior stays
unchanged; other lifecycle assignments and server-owned fields are refused.

A native UUID retry of an unowned DONE requirement returns unchanged with its
existing version reference when available, without a new approval or audit.
Legacy DONE rows without versions stay unchanged. An old exact display
reference remains stale after publication; read the new reference or retry by
UUID with `--kind`.


### Standalone published requirement proposals

A standalone proposal keeps accepted content visible until separate human completion approval.
The requirement must be published, unowned and outside active Epic work.
Legacy DONE requirements need no historical version to use this path.

```sh
modernpath requirements proposal save REQUIREMENT-UUID --kind system --file proposal.json --reason "Explain the proposed revision" --json
modernpath requirements proposal get REQUIREMENT-UUID --kind system --json
modernpath requirements proposal cancel REQUIREMENT-UUID --kind system --file cancellation.json --reason "Explain cancellation" --json
```

`REQUIREMENT-UUID` is the native requirement ID. `--kind` accepts `user` or `system`.
Mutation files accept these fields:

| Field | Type and constraints |
| --- | --- |
| `expected_revision` | Nonnegative current requirement revision, required for save. |
| `expected_generation` | Nonnegative proposal generation, required. Initial save uses 0. Edits and cancellation use the current positive generation. |
| `proposal_id` | Server-issued proposal UUID, required for edits and cancellation. |
| `content` | Save-only object of editable requirement content fields. |
| `criteria` | Save-only array, at most 200. Status is `active` or `retired`. |
| `traces` | Save-only array of typed structural additions. |
| `remove_traces` | Save-only array of named Trace UUIDs. Additions and removals total at most 1000. |
| Outcome fields | Save-only optional declaration using either mode described below. |

`content` takes the editable fields of the requirement's kind except `context` and `context_name`; a published requirement moves to another context with `requirements set-context`.
A criterion has `id`, `kind`, `position`, `status`, `statement`, `given`, `when` and `then`.
A trace has `id`, `source_type`, `source_id`, `source_integer_id`, `target_type`, `target_id`, `target_integer_id` and `link_kind`.
A `criteria`, `traces` or `remove_traces` list the file sends replaces that list of the current generation; a key the file leaves out keeps it.
So a later save that adds a trace sends every trace the earlier save added too, and a criterion that a sent `criteria` list leaves out is retired at completion.
`requirements proposal save --help` gives an example file.

Before it sends anything, the command refuses a top-level field it does not take, naming the field and the fields it takes, and so does cancellation with its two fields.
It also refuses `context` or `context_name` in `content`, and `repository_key`, `path` or `revision` in a trace, whatever their value; a link to a source file by its path is recorded with `reverse-engineer record`.

`--reason` is required for save and cancellation. It contains 1 to 2000 bytes of nonblank text.
Cancellation files contain only `proposal_id` and `expected_generation`.
GET sends no mutation selectors. It discovers the one open proposal and returns its complete canonical generation.
The receipt contains scoped requirement identity, `proposal_id`, `proposal_generation`, `baseline_revision`, `content`, `criteria`, `traces` and `remove_traces`.
The receipts of save and GET also give `saved_by` (`id` and `name`, the name null when the workspace member list does not name the person), `saved_at` and `reason` of the save that made the current generation; the cancellation receipt does not.
No open proposal returns scoped `not_found`, including after cancellation or completion.
After `proposal_stale`, read the current proposal, reconcile the intended edit and retry using its exact canonical selectors.

Supplied criterion IDs must belong to the selected baseline or immediately previous proposal generation.
Changed meaning and reactivated criteria receive fresh server-issued IDs. Omitted IDs always create new criteria.
Equal meaning, reorder and retirement preserve matched IDs. Text comparison preserves whitespace and distinguishes null from empty text.
A repeated identical save returns the same canonical IDs and generation while that save remains current.
Save first to obtain new criterion IDs, then add their typed test links in the next save.
For each proposal generation, record fresh outcomes for every required TestCase on all active criteria, including retained criteria.
Retained criteria keep their test coverage. Each operation requires both proposal selectors.

```json
{"criterion_id":"CRITERION-UUID","proposal_id":"PROPOSAL-UUID","proposal_generation":2,"tests":[{"test_case_id":"TEST-CASE-UUID","result":"pass"}]}
```

Batch evidence places selectors on each item. One invalid or read-only item refuses the whole batch.
`evidence latest --proposal-id PROPOSAL-UUID --proposal-generation 2` selects current proposal proof.
Ordinary reads show accepted proof. In legacy proposals without an Additional work entry, retained criteria have read-only accepted proof (`writable:false`).

New standalone completion declares exactly one mode:

- `user_requirement_id`, `scenario_id` and `supporting_system_requirement_ids` name an applicable same-System UR scenario and actual supporting SR relationships.
- `no_user_requirement_reason` contains a nonblank explanation that no UR applies. This never waives the changed requirement's criterion proof.

The scenario and changed SRs require complete current proof. A directly completed UR selects its own scenario.
The server retains the declaration with the authenticated completion decision.
Missing or invalid declarations return concrete blockers. Already-DONE replay, Epic completion and explicit existing-behavior acceptance retain their existing rules.

A proposal completion file contains `work_status:DONE`, `proposal_id`, `proposal_generation` and the selected outcome fields.
Use `requirements update REQUIREMENT-UUID --kind system --file completion.json --reason "USER:<the person's completion words>" --json` only after explicit human approval.
Completion rechecks the baseline, generation, endpoints and current proof under locks, then publishes one new revision and closes the proposal atomically.
An applied proposal retry returns its own immutable version receipt, including after another revision publishes.
Cancellation removes only draft proof and leaves accepted content, proof and versions unchanged.

### Accepted requirement versions

```sh
modernpath requirements get REQUIREMENT-UUID --kind system --version VERSION-UUID --json
```

`VERSION-UUID` is one stored accepted version UUID. This read requires native requirement identity and returns the raw frozen snapshot.
The CLI checks requirement, kind, System and version identity before returning data. Field selection is unavailable for this raw read.
Content, criteria, structural Traces, revision and approval attribution remain unchanged after later edits, proposals or Trace removal.
Authorized System members can read accepted versions after requirement soft deletion. Missing historical versions remain unavailable.

### Named implementation Trace removal

```sh
modernpath traces remove TRACE-UUID --requirement REQUIREMENT-UUID --kind system --reason "Replacement implementation exists" --json
```

`TRACE-UUID` selects one existing implementation link to code. The reason contains 1 to 2000 bytes of nonblank text.
A valid active replacement link must remain. Active Epic ownership or an open standalone proposal blocks removal.
While an Epic is IN_PROGRESS, the work-lock holder of one of its requirements removes a stale implementation Trace of that requirement to code (`trace_status` stale, or its code file no longer resolves) without a replacement, when the approved plan names it neither in `traces` nor in `remove_traces` (Epic 626).
Any other Trace of such a requirement is refused with `trace_removal_needs_planning`: a Trace the plan removes is removed at completion, and any other removal needs a return to planning.
The operation soft-deletes only the named link and records the authenticated actor and reason atomically.
Other links and accepted snapshots remain unchanged. An identical retry returns `unchanged` without another audit entry.
The CLI checks the selected Trace and requirement identities in the receipt.

### Remove one test-file link of a TestCase

```sh
modernpath traces remove TRACE-UUID --test-case TESTCASE-UUID --reason "The test file was deleted" --json
```

The test-case form (`POST /api/v1/systems/:system_id/test-cases/:id/traces/:trace_id/remove`)
removes one `verifies` link between the TestCase and a source file of the bound
System, for example a test file that was deleted or moved. It keeps the
TestCase, its other links, its criterion links and its test results, and records
an audit event that names the TestCase, the file path, the reason and the actor.
An identical retry returns `unchanged` without another audit entry. Any System
member may remove a link, unless another person holds the work lock of a
requirement whose criterion the TestCase verifies (`requirement_locked`). The
removal is refused unless another active `verifies` link of the TestCase points
to a source file that exists in the System (`test_source_trace_required`): a
stale link or a link to a missing file does not count. Link the new test file
first, or retire the TestCase instead. A trace that is not a `verifies` link between this
TestCase and a source file is refused (`invalid_trace_removal`), and a TestCase
or trace outside the System is `not_found`. `--test-case` cannot be combined
with `--requirement` or `--kind`, and one of the two forms is required; both are
checked before anything is sent. A server older than this CLI has no test-case
route: the CLI says the server does not support removing a test-file link and
exits non-zero.

### Obsolete an unpublished requirement

Use the explicit lifecycle operation when an unowned requirement is no longer
needed. The server accepts `DRAFT`, `PROPOSED`, `IN_PLANNING`, `BLOCKED` and `DEFERRED` requirements,
records the authenticated actor and required reason in the audit trail, and
rejects requirements owned by active Epic work or requirements with a published
accepted version. Obsoletion preserves the requirement content, criteria and
traces.

A published requirement is retired through an Epic plan's `retire` instead,
confirmed by an authorized workspace member. Completion of that Epic publishes it as a new
OBSOLETE version (see Epic gates and human approvals).

```sh
modernpath requirements obsolete <uuid> --kind system --reason "The interface was removed"
```

To retire many requirements at once, for example the PROPOSED records a
reverse-engineering pass replaced, pass a batch file with `--file <path|->`.
The request is all-or-nothing: either every listed requirement is obsoleted
(or reported `already_obsolete`), or nothing changes and the refusal names the
failing item's zero-based index and identity. A batch holds at most 200 items,
each a UUID listed once. An item's own `reason` overrides the batch
`reason`; one of them is required. `--file` cannot be combined with a
positional id, `--kind` or `--reason`. This requires a server serving
`POST /api/v1/systems/:system_id/requirements/obsolete`.

```sh
cat > obsolete.json <<'JSON'
{"reason": "Replaced by the reverse-engineered set",
 "items": [{"kind": "system", "id": "<uuid>"},
           {"kind": "user", "id": "<uuid>", "reason": "Merged into another requirement"}]}
JSON
modernpath requirements obsolete --file obsolete.json
```

The output prints one line per item in input order with its index, kind, id
and result; `--json` prints the same items as a JSON array. A refusal reads
`requirement obsoletion refused (server 409): requirement_owned — item 1 (system <uuid>) — <message>`.

### List the System's contexts

A requirement's context is the group it belongs to: a code, such as
`BILLING`, and a display name, such as `Billing`. The System's list of contexts
is every code its requirements carry, each with one name: the one most of the
code's requirements with a name carry, ties broken alphabetically, and the code
itself only when none of them has a name. A requirement has no name when its
name is null, blank or exactly its code; a name that differs from the code only
in letter case is a name. Its other names are the other names its requirements
carry, in alphabetical order; the code is one of them when some of its
requirements have no name and others have one.

```sh
modernpath requirements contexts
modernpath requirements contexts --json
```

The command prints one line per code with its name, its number of requirements
and the other names its requirements carry, then a line labelled
`Unclassified` with the number of requirements without a context. The numbers
count every requirement that is not deleted, `OBSOLETE` ones included, so they
can differ from a Modernization Release's counts, which leave `OBSOLETE`
requirements out. `--json` prints the data of
`GET /api/v1/systems/:system_id/requirements/contexts`:
`{"contexts": [{"code", "name", "other_names", "requirement_count"}],
"without_context": n}`. The command needs a bound System, and a refusal exits
non-zero with the server's reason.

Read the list before recording requirements, and give every new requirement a
listed code with the name left out, or a new code and name that no listed
context has.

### Set a requirement's grouping context

`set-context` is a compatibility shortcut to the same update service used by
`requirements update`. `context` and `context_name` are current grouping metadata. They can change on
`DONE` requirements without changing status, revision, criteria, traces or
immutable accepted versions. Existing accepted versions retain the context
values they recorded; newly accepted versions omit grouping metadata. The
current requirement row can therefore have a newer grouping value than an
older accepted snapshot. Active implementation work rejects regrouping.

```sh
modernpath requirements set-context <uuid> --kind system --context BILLING
modernpath requirements set-context <uuid> --kind system --context snake-game --context-name "Snake game"
```

Without `--context-name` the command sends only the context, and the
requirement takes the name the System's list gives that context, or its code
for a new context. Leave the name out for a listed context. For the
requirement's own code that is the name the whole list shows: sending only the
code gives a requirement that carries a minority name the list's name, and
leaves one that already carries it unchanged. `--context-name` gives a listed
context another name on this requirement, which renames the context one
requirement at a time while its code stays the same.

`set-context` and `requirements update` apply the System's list of contexts as
`reverse-engineer record` does. They refuse with 422 a code that differs from
a listed code only in letter case (`context_code_conflict`), a name that
another context has or its requirements carry (`context_name_conflict`), and a
value with spaces before or after it, the code `—` or `Unclassified` in any
letter case (`invalid_context`); the refusal names the listed value. Moving a
requirement into the exact code the team keeps succeeds while another code
carries the same name or the code is listed in another letter case, so a
legacy ledger can be cleaned up. The server records the actor and old/new
grouping values in the requirement audit trail.

### Find synced requirements

Use `requirements list --without-epic` to find unfinished requirements in no
live Epic and outside small changes. Reverse-engineered requirements are
excluded. Add each result to a plan, start a small change, or mark it Obsolete.
The filter supports the usual search, status, ordering and cursor flags.

Use `requirements list` to read compact requirement summaries from the
bound system:

```sh
modernpath requirements list
modernpath requirements list --without-epic
modernpath requirements list --status IN_REVIEW --kind user --context AUTH --query "two factor" --limit 25
modernpath requirements list --status IN_REVIEW --kind user --context AUTH --query "two factor" --limit 25 --cursor "<next_cursor>" --json
```

The command returns one page, 20 rows by default and at most 200. Status means
the exact `work_status`; kind is `system` or `user`; context is the exact
context code. These filters combine, while `--query` is a case-insensitive
literal substring search across the UUID, display reference, title and
description.
Null status and context values remain eligible when those filters are absent.

Each result contains the display reference and title; JSON additionally retains
the UUID and requirement kind. Pages are live reads, so concurrent
changes may affect a later page. Continue with the returned cursor
and the same filters; the cursor does not provide a snapshot. `--json` prints
`items` and `next_cursor` for scripts. The command returns compact summaries
only. The CLI does not fall back to downloading the full corpus.

`--criteria --json` adds each requirement's active criteria to its item, as
`{id, position, kind, statement, given, when, then}` ordered by position, in
the same pages of at most 200 (Epic 627). `--criteria` without `--json` is
refused before any request with `--criteria needs --json`. An answer item
without `criteria` comes from an older server, and the command fails naming
it rather than print the requirement as having no criteria.

With `--criteria` each item also carries `criteria_source` and
`planned_in_epic` (Epic 638). `criteria_source` is `published` when the
requirement has a published version, `recorded` when it has none but has
stored active criteria (such as a reverse-engineered requirement), and `none`
otherwise. `planned_in_epic` is `null`, or `{epic_id, role}` when an Epic is
changing the requirement: `role` is `revises` when the Epic's plan changes it
and `retires` when the plan retires it. The criteria listed are the stored
ones, never the plan's: read the planned criteria with `epics plan show <id>
--fields plan --json`. An item that has criteria but no `criteria_source`
comes from a server that does not serve it yet, and the command fails saying
so.

### Find requirements and epics by name or meaning

Use `requirements search` and `epics search` when you know what you are looking
for but not its id (REQ-PLN-192):

```sh
modernpath requirements search "signing keys rotate"
modernpath requirements search UR-5
modernpath requirements search "audit trail" --limit 25 --json
modernpath epics search "two-way chat integration" --json
```

Both run the same server search as MCP's `search_requirements` and
`search_epics`: an exact match on id, title and description, and a match by
meaning on the stored embedding, in one ranked list for the bound system. Hits
found both ways come first, then exact hits by recency, then meaning hits by
similarity. Default hits show their identity and title on one line. Use `--fields` to select
content or `--full` to request the complete hit.

`requirements search` covers user requirements, system requirements and test
cases. It matches display references (`UR-5`, `SR-12-0`, `TC-8`) and stored content;
results retain identities alongside display references.
`OBSOLETE` requirement rows are never returned. Unconfirmed test cases are
found by exact match only and are marked `candidate`. `epics search`
shows the Epic ID as `#<id>` and says `keyword`,
`semantic` or both. The complete Epic hit includes its app link; select `url` or use `--full`
to include it. Links use the server-advertised app address, falling back to the
API host when none is available.

`--limit` is 10 by default and at most 25. These are bounded ranked searches,
not paged inventories; use list commands for continuation. `--json` prints
`query` and the selected `items`. A 404 names its cause: an unknown system (check the binding with
`modernpath status`) or a server without the search routes (update the server).
Use `requirements list` for exact status filters and paging.

### Epic lifecycle

New Epics and requirements start in Draft. Propose with
`modernpath epics propose <id>` to move a Draft Epic and its Draft plan
requirements to Proposed. Planning commands accept Draft, Proposed or In planning.
Saving a Draft keeps it Draft. Saving a Proposed Epic moves it to In planning.
A small change starts from Draft or Proposed.

| Command after `modernpath epics` | Result |
| --- | --- |
| `start-planning <id>` | Pick up a Draft or Proposed Epic. You become the planner and the Epic enters In planning. |
| `plan approve-implementation <id> --reason "USER: …"` | Entry approval makes an In planning Epic Ready for implementation. The Epic owns its approved requirements and has no assignee. |
| `start-building <id>` | Start building the approved Epic. It enters In progress, assigns you the work, locks the requirements to you and adds the Epic to your Watching list. |
| `hand-back <id>` | Hand back the assignment and preserve the plan. Planning returns to Proposed and building returns to Ready for implementation. |
| `block <id>` or `defer <id>` | Suspend work as Blocked or Deferred. The assignee stays visible and the write locks are released. |
| `resume <id>` | Restore the suspended state. Confirmed review takeover assigns you the Epic and its write locks. To take over an unavailable review holder's work, check the conflict response and explicitly pass `--confirm-holder <user-id-or-unassigned> --confirm-revision <revision> --observed-scope '<complete JSON array>'`. |

Read back each change with `modernpath epics get <id>`. The Initiative lists
Ready for implementation work as Ready to build.


### Read and update Epics

Epics use IDs. Read, create and update them under the bound System:

```sh
modernpath epics list
modernpath epics get <epic-id>
modernpath epics create --file epic.json
modernpath epics update <epic-id> --file changes.json
```

`epics create` reads an Epic JSON object from `--file` or `--file -`; it
returns a short identity receipt without selecting the Epic as active work. `epics update`
accepts a partial JSON object using `--file` or `--file -` and forwards its
fields after a JSON type check: the strings `title`, `description`, `scope`,
`non_goals`, `outcome_source`, `start_date`, `target_date`, `severity`,
`category` and `target_profile_id`, the record IDs `assignee_id` and
`release_id`, the objects `metadata`, `shared_context`, `impact_assessment`
and `knowledge_config`, and `evidence`, an array of objects. The server
decides what it writes: the client-writable fields are `title`,
`description`, `scope`, `non_goals`, `outcome_source`, `start_date`,
`target_date`, `severity`, `category`, `target_profile_id`, `assignee_id`,
`release_id`, `impact_assessment` (object or null) and `shared_context`
(object; the server refuses null); only supplied fields change, and every
accepted edit is audited with the previous and new values (`epics plan
history`). Epic content is read-only in `READY_FOR_IMPLEMENTATION`, `IN_PROGRESS` and `IN_REVIEW`; the
server refuses these edits. The three planning fields are accepted only while
the Epic is Draft, Proposed or In planning (409 otherwise). `impact_assessment` is written whole
and stored with finding ids assigned where missing. Findings contain only
target references, description and proposed action. An empty `items` list or
`null` clears it; unsupported fields or invalid findings make the server refuse
the edit, naming the item (`items[i]`), the field and, for a field or
`target_type`, the accepted values; a duplicate finding id names both items.
A refused `shared_context` lists its unexpected, missing and accepted keys or
names the key whose value is wrong. `shared_context` is the whole
version-1 object, the only accepted shape (the stored default `{}` cannot be
written back); its `references` and `accepted_context_revision` must equal
the stored values (a CLI-created Epic stores `[]` and `0`), so `decisions`,
`assumptions` and `open_questions` are what an edit changes. Each decision and
assumption is an object with a non-empty `statement`, and each open question
an object with a non-empty `question`, for example
`{"decisions":[{"statement":"…"}]}`; other keys in an entry are kept as sent,
and a plain string is refused (`each decision needs a non-empty statement`). A
server-assigned field (`tenant_id`, `system_id`, `process_status`, `plan`,
`metadata`, `evidence`, `knowledge_config`, …) is refused with 422
`unsupported Epic fields`, a body whose `epic` is not a JSON object with 422
`Epic must be a JSON object`, and nothing is written.

Change single findings of an Epic's impact assessment with the impact
commands, instead of writing the whole object with `epics update`:

```sh
modernpath epics impact list <epic-id>
modernpath epics impact add <epic-id> --file finding.json
modernpath epics impact update <epic-id> <finding-id> --file changes.json
modernpath epics impact remove <epic-id> <finding-id>
```

The impact assessment says what the planned change does to what already
exists: one finding for each published requirement, test case or code file
that the change alters, replaces or removes. A missing impact assessment
blocks nothing. A finding is written with five fields: `target_type`, one of
`user_requirement`, `system_requirement`, `test_case` and `code`; `target_id`,
the id of the record, when it has one; `display_ref`, how a person names it,
such as `SR-40`, a test title or a file path; `description`, what the change
does to it; and `proposed_action`, what the plan proposes to do with it. One
or both of `target_id` and `display_ref` are required. The server assigns the
`id` of each new finding. An example file for `epics impact add`:

```json
{
  "target_type": "system_requirement",
  "target_id": "8f3e4432-3623-4f4f-aebc-55626db66faa",
  "display_ref": "SR-5070",
  "description": "The export gains a header row, so criterion 2 no longer holds.",
  "proposed_action": "Replace criterion 2 in this Epic's plan."
}
```

`epics impact add` also takes `{"items": [...]}` with one or more findings. It
keeps the stored findings as they are, with their ids and in their order, puts
the new findings after them and prints `{"items": [...]}` with the new
findings as the server stored them. A finding in the file that has an `id`,
or a key other than the five, is refused before anything is sent.
`epics impact update` takes a JSON object with the description, the proposed
action or both, and no other key; to change the target of a finding, remove
the finding and add a new one. `epics impact remove` takes the finding out,
and clears the assessment when it was the only finding. Both print the
resulting assessment in the form `epics impact list` prints,
`{"version": 1, "items": [...]}`, where `items` is empty when the Epic has no
finding, and both refuse a finding id that the stored assessment does not
hold without writing. `--file -` reads standard input. The output is always
JSON; `--json` is accepted and changes nothing.

The Epic must be Draft, Proposed or In planning. The server refuses the write for an Epic in another
state (409) and for a value it does not accept (422); the command prints the
server's status and reason and exits non-zero. The impact commands read and
then write the whole assessment, so of two writers at the same moment one
change can be lost; read the result with `epics impact list`.

`epics create` takes `line_id`, the id of an Initiative on the Roadmap
(`roadmap show --json` lists them), beside `release_id`: the server links the
Epic to that Initiative and places it in the Initiative's Release unless
`release_id` names another open Release, else in the System's current
Release. The receipt names the Release (`release_id`) and returns the
Initiative's context (`initiative` with `line_id`, `text`, `context` and
`context_name`); write that context into the requirements it creates for that
Epic (`requirements create` with `context` and `context_name`). `line_id`
needs a server with this change: when the answer names no Initiative,
`epics create` stops with an error that names the Epic the server created
without the link, which you link with Add on the Initiative's panel.
`epics get <id>` includes `covered_by`, with the containing Initiative’s
`line_id` and `text`, or `null`.

`epics create` and `modernpath new` both call `POST /api/work/epics`, which
checks every request before it writes anything; a refused request writes
nothing. It accepts `system_id` (the CLI supplies the bound System),
`line_id` and the client-writable fields of `epics update`; any field other
than `system_id` and `line_id` outside those, such as `metadata`, `evidence`,
`knowledge_config`, `generated_from` or `tenant_id`, is refused with 422
`unsupported Epic fields`. A missing `system_id`, or one that is not a
positive integer, is refused with 422 `invalid_system_id`, and a System
outside the workspace you selected answers 404. A planning-field value that
`epics update` would refuse on a new Epic, such as `shared_context`
references other than `[]` or an `accepted_context_revision` other than `0`,
is refused with 422 and the field named.

`epics get <id> --fields planning_contexts` (also under `--full`) returns the
planning contexts the Epic is planned within: `release`, the Epic's own
Release, and `initiative`, the one Initiative that covers it, each with its
`planning_context`, every reference with its title, and who last changed it
and when (`changed_by`, `changed_at`); either is `null` when the Epic has none.
### Read the Roadmap and apply a Roadmap plan

```sh
modernpath roadmap show
modernpath roadmap show --json
modernpath roadmap show --readiness
modernpath roadmap selection --context <code or name> --out <file>
modernpath roadmap selection --initiative <initiative-id> --json
modernpath roadmap apply --file plan.json --dry-run
modernpath roadmap apply --file plan.json --agent <agent-name>
```

All Roadmap reads include empty and closed Releases and protected default
Initiatives. Archived Initiatives stay hidden. Visibility does not grant edit
access. Run `modernpath roadmap show` without a detail or readiness flag to
read the board without readiness checks. Use `--detail summary` for compact
membership, progress and stored planning contexts.

`--detail full` and `--detail readiness` return the same board fields plus
Release readiness and eligible close checks. `--readiness` is the compatibility
flag for that read. Add `--json` to return all requested fields as JSON.

`roadmap show` prints the bound System's Releases with the Initiatives under
each, then the Initiatives with no Release by horizon. Each Initiative's line
gives its horizon, context and kind of work, its Epics in number order with
their count (`Epic 2 (1 Epic)`, `Epics 2, 10 (2 Epics)`) and its id. A
Release's and an Initiative's planning context prints under its name, as
stored; `--json` carries `planning_context` on each Release and each
Initiative, with references as stored and no titles.

Counts are in Epics. Planning, Ready to build, Being built, Waiting on someone
and Done make up the total. Deferred is counted separately. Obsolete Epics
are hidden. A finished Initiative shows Done. An open Release's Additional work Initiative with no work reads Done. For an unfinished Initiative,
`roadmap show` prints the groups and, when positive, Backlog items not routed.

```text
3 of 11 Epics done · 3 planning · 1 ready to build · 2 being built · 2 waiting on someone · 1 deferred
2 Backlog items not routed
```

With no counted Epic it reads `No Epics yet`. An Initiative must be Proposed to be done. When all its counted Epics are
done, acceptance, differences and proof can still hold up completion as described
below. The default Initiative remains open. A Draft with all its Epics done still
waits for the team to propose it.

The stage words are Draft, Proposed, In planning, Ready for implementation,
In progress and In review, then the delivery and acceptance stages below.
An older server without Epic groups gives `No work yet` when no linked work
counts,
or `Not done: 1 of 2 Epics complete`. A Draft Initiative shows
`Waits for the team to propose it` (Not proposed yet). A Proposed Initiative
without a counting Epic shows `Waits for the team to add an Epic` (No Epic yet).
The default Initiative has neither wait.
Each unfinished item gives its title, step and turn, with blocked items first
and deferred ones last. An Epic in planning reads
`Plan being prepared`, the team's turn, until its plan can go to the Entry
gate's check: its current planning cycle holds a plan review, an answer to
each decision the plan names and a confirmation of each removal, and no
requirement the plan holds or retires is owned by an Epic or, when it retires
it, in progress or in review. After that
it reads `Plan waiting for approval`, a person's turn. When one person holds
its requirements, the line names that person in place of the turn: that
person approves the plan, or a member who first takes the requirement over.
An Epic in progress reads `Being built`, with the name of the one person who
holds its requirements in progress, else `The team`. `--json` carries `done`, `done_when` (the `work_complete` item
with `met` and the counts by kind) and `waiting_for` (each item's `kind`,
`id`, `title`, `step`, `turn`, the `member_epic` that gives a user requirement
its step and, when one person holds the Epic's requirements, `person`) on
each Initiative.

Before those lines, an Initiative that replaces part of the legacy system and
is not done has a line for the agreement of Now: with a proposed Epic, under
any Release, while the approval gate would refuse that Epic for the agreement;
with no Epic yet, in Now under an open Modernization Release,
while it is not in the latest agreement or, since it, its context, kind of
work or decisions changed or its own or its Release's planning context changed
or was opened. It also has a line for its undecided legacy requirements, with
a context under an open Modernization Release, while it has no
Epic yet or the agreement line shows; that line comes first:

```text
Waits for 6 legacy requirements undecided: Decide them on the Selection tab, The team
Waits for the agreement of Now: Not agreed yet, Bea Owner (business owner)
```

The agreement line reads `Changed since the agreement` once the plan changed
after the agreement, and names `The business owner` when the owner has no name
and `A member of the team` while none is named: until a business owner is
named, any member of the team agrees the Now plan. `--json` carries them as
`planning_waits` on each Initiative: each item's `kind` (`selection` or
`agreement`), `id`, `step` (`selection_undecided`, `agreement_not_agreed` or
`agreement_changed`), `turn`, and `count`, or `person` and `all_decided`
(true while every legacy requirement of its context under that Release is
decided, those captured or moved into the context since the agreement
included).

An Initiative that replaces part of the legacy system is done only when its
linked work is complete, its acceptance is recorded and no difference is open.
Its `done_when` holds `work_complete`; `acceptance`, met once a report was
signed off for the Release the Initiative is shown under that has a
result at each spec's current revision for every requirement that modernizes
one of its kept or changed legacy user requirements, with its `step`,
`release`, `report_id` and the `counts` of those requirements passed,
excluded, failed and not tested; and `differences_resolved`, met while no
difference that names one of its kept or changed legacy requirements is open,
with `open`. Under such an Initiative that is not done, `waiting_for` adds,
after its unfinished work, the acceptance while it is not met and each open
difference; its acceptance line appears only once a linked item's own status
is in progress, in review or done. They print as:

```text
Waits for Acceptance for Billing modernization: Acceptance test in progress, A person on the team
Waits for Gap 7 Retries stop after three: Open difference: fix it or accept it by name, The team
Waits for Gap 9 Archive writes a column: Defect: waits for a fix, The team
```

The acceptance's step is Acceptance test not started, Acceptance test in
progress or New acceptance test needed: a spec changed after the sign-off, a
person's turn, or Waits for the requirements that modernize its kept and
changed requirements, the team's turn, also while an approved Epic is still
building one of them. A difference recorded as a defect reads `Defect: waits
for a fix`, the team's turn. Under an open Release the acceptance
line of a person's turn ends with `<name> (acceptance tester)` in place of `A
person on the team` while the Initiative names its acceptance tester, as in
`Waits for Acceptance for Billing modernization: Acceptance test not started,
Tess Tester (acceptance tester)`; `--json` carries `acceptance_tester` (`{id,
name}` or null) on each Initiative. `roadmap proof` prints the same lines in
the same way. An Initiative shown under a Release
whose last close came before the platform recorded the acceptance at a close
keeps `work_complete` alone and reads as before.

Under an open Release or under none, such an Initiative is done only when its
proof is also as agreed: its `done_when` adds `proof_as_agreed`, met when every
kept or changed requirement on its Proof tab is proved as agreed or proved
below the agreed level with the lower level accepted by name, and when it keeps
or changes none. The item carries `waits_for_reference_revision` and `counts`
(`kept_or_changed`, `as_agreed`, `below`, `below_accepted`, `not_yet`), or,
when the proof cannot be read, `reason` with its `code` and `message`. It also
carries `legacy_results_recorded`, whether a legacy test result is recorded
while the proof waits for the reference revision (null otherwise), and
`below_waits_for_run`, true while every row below the agreed level only waits
for the merge commit to be recorded or for a run at it. Under a closed Release
the item is not there.

With older servers, an Initiative that is built, accepted or done prints its
stage in the web app's words in place of the earlier completion line:

- `Built · waits for acceptance`: its work is complete and its acceptance is
  not recorded yet.
- `Accepted`, then what remains, each only when present: `2 proved below the
  agreed level`, `1 not proved yet`, `proof waits for the reference revision`
  or `proof cannot be read` in place of both counts, and `1 open difference`,
  such as `Accepted · 2 proved below the agreed level · 1 open difference`.
- `Done`, or `Done · accepted` for an Initiative of new work whose Release has
  a signed-off acceptance report.

Other Initiatives on these older servers print `Not done` or `No work yet`.
For every unfinished Initiative, `waiting_for` adds the proof items. Each
line shows its step and whose turn it is.

```text
Waits for 2 proved below the agreed level: Prove it at the agreed level or accept the lower level by name, A person on the team
Waits for 1 not proved yet: Waits for a run that proves it, The team
Waits for Reference revision: Set the Release's reference revision, A person on the team
Waits for Proof cannot be read: The initiative's release does not replace a legacy system, A person on the team
```

While no legacy test result is recorded, `Waits for Reference revision: Record
the legacy test results, The team` comes before the reference revision's line.
While every row below the agreed level only waits for the merge commit to be
recorded or for a run at it, `Waits for 2 proved below the agreed level: Waits
for the run at the merge commit, The team` takes the place of the first line.

Under an Initiative that is not done, its Reference revision lines (Record the
legacy test results, then Set the Release's reference revision) come after the
lines of its planning steps and before every other line of what it waits for,
the lines of its linked work and its acceptance and open-difference lines
included; its other proof lines come after its acceptance and open-difference
lines.

`--json` carries `progress` (`built`, `accepted` and `done` among its codes)
and `accepted` on each Initiative, with `done_when` and `waiting_for`.

Under a Modernization Release come the legacy system it replaces, or `in
place`; its reference revision, or `not set`; and one line per context of its
scope with how many of its legacy requirements are undecided and how many are
decided, such as `Billing (BILL): 1 of 4 undecided, 3 decided`. A legacy
requirement is decided when an Initiative of the System has a keep, change or
drop row for it. When the scope holds legacy requirements that the latest
agreement did not record and no Initiative has decided, a line
says `New since the agreement: 4 legacy requirements`; `--json` carries that
number as the Release's `new_since_agreement_count`, and each context of
`modernization.contexts` with its `in_scope`, `undecided` and `decided`. Under
an Initiative that replaces part of the legacy system a line gives its
decisions, such as `Decisions: 2 keep, 1 change, 1 drop`; `--json` carries them
as the Initiative's `selection`: `keep`, `change`, `drop` and `agreed`, whether
the latest agreement holds them unchanged. An Initiative of new work has
`selection` null.

The context counts and the decisions both end with how many kept or changed
legacy requirements are drafted and built: `Billing (BILL): 1 of 4 undecided, 3 decided, 2 drafted, 1 built`
and `Decisions: 2 keep, 1 change, 1 drop, 2 drafted, 1 built`. Onto a new
system, a legacy requirement is drafted while an Epic's saved plan, or a
written trace, links a new requirement of the System to it with a `modernizes`
trace, and built once a written one has a DONE source. In place, it is drafted
while an Epic's saved plan takes it or links a test to it, and built once that
Epic is DONE. Drafted includes built, and a dropped legacy requirement is
neither. `--json` carries `drafted` and `built` in each context of
`modernization.contexts` and in each Initiative's `selection`.

`roadmap show --readiness` asks for each Modernization Release's readiness
(`readiness=true`) and prints it after the Release's context lines, counted
the way the Heartbeat counts it:

```text
  Readiness:
    Proved as agreed: 1 of 4 kept or changed, proved by runs captured after the change · 25%
    Proved below the agreed level: 1 (1 accepted by name)
    Drafted, not proved yet: 1 in a saved Epic plan
    Not drafted yet: 1 kept or changed, in no Epic yet
    Undecided: 3 in no Initiative yet, with 1 dropped
    Built, their Epic complete: 1 · accepted: 1 of 2 kept or changed user requirements · what the ledger misses: 3 legacy files with behaviour and no requirement, in Invoicing; 1 of them not placed in a context
    Invoicing (INV): 2 files
      legacy/invoices/InvoiceView.tsx (view)
      legacy/invoices/invoice_controller.rb (controller)
    Not placed in a context: 1 file
      legacy/jobs/nightly_worker.rb (worker)
    Latest replays, newest capture 2026-11-10: 2 of 3 replays captured, 1 matches · 1 changed since the capture before
      Invoice totals replay: passed at 1a2b3c4 on 2026-11-01, then failed at 5d6e7f8 on 2026-11-10
      Credit note replay: captured once, passed at 5d6e7f8 on 2026-11-10
      Dunning replay: not captured yet
```

- **Proved as agreed** counts the kept or changed requirements that runs of
  the modernized system, captured after the change, prove at least at their
  agreed level. Before the Release's reference revision is set, the block says
  `Proof is read once the reference revision is set.` in place of Proved as
  agreed and Proved below the agreed level. While nothing is kept or changed,
  `No legacy requirement is kept or changed yet, so there is no percent.`
  stands in place of the percent.
- **Proved below the agreed level** counts the ones proved, but below their
  agreed level, with how many a person accepted at that lower level by name.
- **Drafted, not proved yet** counts the drafted ones with no proof at all
  (`drafted_not_proved_yet`), so a requirement proved below the agreed level is
  not counted here.
- **accepted** gives how many kept or changed user requirements are accepted,
  every requirement that modernizes them passed in a signed-off acceptance
  report for the Release, out of all of them. It names no one: any member of
  the workspace can sign a report off.
- **What the ledger misses** is the legacy files with behaviour (a screen, an
  interface or stored data) that no requirement traces. A file is listed
  under each context whose requirements trace another file in the same
  folder, and as not placed in a context when no such folder places it. The
  command lists every such file by path and role, or `no role` when its
  analysis gave none. Until the legacy system is analysed, the line gives
  the read's `message`, which says why what the ledger misses cannot be read
  (`ledger_misses.reason`): no repository is linked to the legacy system, its
  analysis is running or failed, it found no file, or it was never started.
- **Latest replays** compares each replay's newest captured result with the
  one captured before it, in the counts of the Release page's Progress box:
  `<c> of <n> replays captured, <m> match`, where n counts the Release's
  replays, c those with a captured result and m those whose newest captured
  result passed (`replay` when n is 1, `matches` when m is 1). While each
  replay with a captured result was captured at one commit only, the line
  ends `; no earlier capture to compare with yet`; otherwise it ends with how
  many changed since the capture before. When no replay of the Release has a
  captured result, the line says `No replay has been captured in this Release
  yet.`
- For a closed Release whose legacy system was deleted, the block is one
  sentence: `The legacy system was deleted, so its readiness can no longer be
  read.`
- While the Release has no reference revision, the block ends with the step
  it waits for, from `modernization.progress.reference_revision.state`: while
  no test result of the legacy System is recorded, `Next: record the legacy
  System's test results under this Release with modernpath modernization
  record (onto a new system with --legacy-checkout), then a person chooses the
  reference revision on the Release page's Modernization tab, or an agent
  records their choice with modernpath releases set-reference-revision.`; for
  a Release in place (`in_place` in the Roadmap read), whose legacy System is
  the System itself, `Next: record this System's test results under this
  Release with modernpath modernization record, run in a checkout of this
  System, then a person chooses the reference revision on the Release page's
  Modernization tab, or an agent records their choice with modernpath releases
  set-reference-revision.`; once results are recorded, `Next: a person chooses
  the reference revision on the Release page's Modernization tab, or an agent
  records their choice with modernpath releases set-reference-revision.` The
  agent records only the choice of the person signed in, on their explicit
  word (see Set the reference revision on a person's word). A chosen revision,
  or a server that gives no `progress`, prints no such line.

For each eligible open Modernization Release, the command prints whether the
Release can close from `close_readiness` in the Roadmap response. With older
servers it uses the read behind Ready to close? on the Release page (`GET
/api/compliance/releases/<id>/close-readiness?system_id=<id>`).

```text
  Can close: no · 2 blockers stop the close.
    Epic 7 "Order export" is in progress and no other open Release can take it. Create the next Modernization Release, or return it to planning, before this Release can close.
    Replace orders has decisions that are neither proved as agreed nor accepted at a lower level (2), and no open Release can take them. Create the next Modernization Release for New orders that replaces Legacy orders and covers Orders, or settle each decision first on the Proof tab or the Selection tab: prove it, accept its lower level, or change a decision that is not held.
```

For a Release that holds no Epic and for which the close page would list
nothing to do (the read's `can_close` and `nothing_to_close` are true), the
command prints one line, `Nothing to close yet · This Release holds no Epic.`,
and nothing after it. Otherwise the first line is `Can close: yes`, `Can
close: yes, with <n> carries` (`1 carry`) or `Can close: no`, then ` · ` and
`No blocker.`, `1 blocker stops the close.` or `<n> blockers stop the
close.`; a server that gives no `nothing_to_close` gets this line too. One
line per blocker follows, in the read's order, with its message and, when it
has one, its remedy after a space. The next Modernization Release a blocker
asks for belongs to the System of the Release being closed (New orders in
the example), and onto a new System it replaces the legacy System. Epics
refused with the same message share one line, so the count is the number of
lines. When that read is refused, fails or gives no `can_close`, the command
prints `Whether <Release> can close could not be read: <the reason>.` in place
of those lines. A closed or Delivery Release, and a Release whose legacy
system was deleted, print none of these lines and get no such request.
A failed readiness lookup keeps the board and prints its error under the
affected Release. `--json` prints the Roadmap response with `readiness_error`
or `close_readiness_error` on the affected Release, each with a `code`.

The block's Built counts the kept or changed requirements of the Initiatives
shown under the Release, as Proved does, while the context lines' built counts
over every decided row of the context. So the context lines can add up to more
than the block's Built. With `--readiness`, `--json` carries the block's
numbers in each Modernization Release's `modernization`:
`proof_waits_for_reference_revision`, `standing`, `readiness`, `built`,
`accepted`, `ledger_misses` and `replays`. `standing` holds `proved`,
`proved_below`, `proved_below_accepted`, `drafted_not_proved_yet` and
`drafted_not_proved`, which also counts the ones proved below the agreed level,
as the Heartbeat reads it; with no reference revision it has no `proved`,
`proved_below` or `proved_below_accepted`. Without `--readiness` the command
sends no parameter and prints none of this.

`roadmap apply` applies a plan file `{"request_id": "...", "operations": [...]}`.
`roadmap apply --help` lists every field of each operation.

A `move_epic` is checked against the work locks of the moving Epic's
requirements. A lock the moving Epic holds for you does not refuse it, nor
does standalone work you hold, nor an unheld requirement of the same approved
Epic from before work locks. Another person's lock, your lock through another
Epic, a lock whose stored holder left the workspace, or any other lock with no
current holder refuses it with `requirement_locked`, in the dry run and in the
apply alike. Each such
refusal prints as one entry, for example `operation 2 (move_epic):
requirement_locked — UR-5-1 is held by Lea Holder in Epic 73.`; the entry
says `in standalone work.` when no Epic holds the lock, and gives the
server's sentence when the lock has no current holder. Other refusals of the
same plan keep their own entries and order.

`create_release` creates an open Release through the create of the web
app's New release. `release_type` is `delivery` (the default) or
`modernization`; a Modernization Release names in `legacy_system_id` the
System it replaces, or the bound System's own id to modernize it in place.
`scope` lists context codes of the legacy System, or `null` for every
context; without it the Release takes the scope New release gives it. The
receipt's result adds the Release's type, legacy System, whether it is in
place, its scope, the Release it continues, its Additional work
(`{line_id, display_number}`) and a summary, which the command prints on a
line of its own under the result, such as `Created a Modernization Release
that replaces Legacy orders, with the protected Initiative Additional work
(INIT-41).` followed by the scope sentence.

`update_release` changes an open Release other than Base, named by
`release_id`, through the write of Edit release, the Release page's fields
and the Board: `name`, `target_period`, `deadline` (`null` clears the target
date, as `null` for `target_period` clears the target period),
`roadmap_horizon` (the Release's Initiatives move with it
to the end of that column, as on the Board, and nothing is written to the
agreement of the Now plan), `release_type`, `legacy_system_id` and `scope`.
One that carries `release_type`, `legacy_system_id` or `scope` comes first in
its plan, after `create_release` operations only (`release_change_not_first`),
and a Release operation that concerns a legacy System an earlier one already
concerns is refused (`same_legacy_system_twice`). A `set_selection` of an
Initiative under a Release the plan creates waits for a later plan
(`release_created_in_plan`). The dry run's summary says what each change
does, including what a horizon move or a new target date does to the agreed
Now plan, for example `Update release Spring orders: to Now (its 2
Initiatives move from Next to Now); this reopens the agreed Now plan`.

A refusal of `create_release` or `update_release` has the reason and words
the Release routes give, in the dry run and at the write. The command prints
the message after the reason; after `scope_overlap` and
`replacing_initiatives` it prints the confirmation to add, `"confirm_overlap"`
with the Releases' ids or `"confirm_new_work"` with the Initiatives' ids. Add
a confirmation only on the person's word. An `unknown_field` refusal prints
the allowed fields.

`propose_line` takes the existing Initiative UUID in `line_id`.
Use `{"op":"propose_line","line_id":"<initiative id>"}` after linking at least
one counting Epic. The proposal locks the Initiative's planning context.

`link_epic` `{"op": "link_epic", "line_id": "<initiative id>", "epic_id": <epic id>}`
puts an Epic under an Initiative, and moves it from another Initiative that
covers it through a link (not as its own Epic) in the same write, recorded as a
change of Initiative. A refusal prints the server's code and the reason and
message of each error; only a reused request id prints the request id.
`create_line` and `update_line` take `planning_context`, the Initiative's whole
planning context. A write sends four lists, and a list left out is stored
empty, so `{}` is the empty planning context and on `update_line` clears it:

- a decision `{"statement": "...", "rationale": "..."}`, the rationale optional;
- an assumption `{"statement": "..."}`;
- an open question `{"question": "...", "status": "open" | "resolved", "resolution": "..."}`,
  the resolution optional;
- a reference `{"kind": "document" | "file", "target_ref": "document:doc:<id>" | "document:sd:<uuid>" | "file:v2:..."}`.

A statement or question is refused when empty, each text holds at most 20,000
characters, a `version` key on an entry is dropped and any other key is
refused. Beside the four lists, `version` 1 and `accepted_context_revision` 0
are accepted, so a value read with `roadmap show --json` can be sent back. At
most 100 decisions, assumptions and open questions together, and at most 100
references. A reference must name a document or a file of the workspace; the
older `file:<system>:<digest>` form is refused. A refusal names the operation,
the list and the entry to fix, and nothing is written. Each change is recorded
with the signed-in person and, with `--agent`, the agent.

A Release's planning context is written on the Release page.

### Check Epic assignments

```sh
modernpath roadmap verify
modernpath roadmap verify --json
```

The command lists Epics in the bound System with missing Initiatives,
multiple Initiatives, or Release mismatches. It exits with status 1 if it
finds a problem. Use `--json` to get one object with a `violations` array.
Each row includes `epic_id`, `problems`, and `initiative_ids`. A clean
check returns an empty array and exits with status 0.

### Read Roadmap status draft diagnostics

```sh
modernpath roadmap status-diagnostics
modernpath roadmap status-diagnostics <draft-uuid> --json
```

The command reads the latest draft in the bound System. Give a UUID to select
an earlier draft. The output shows the effective status, recorded status, and
timestamps. A failed draft has a safe failure category and summary. An old
drafting row can show an effective status of failed.

When the drafting job is available, the output shows its state and attempt
counts. In JSON, unavailable failure or job details are `null`.

### Read and set an Initiative's selection

An Initiative that replaces part of the legacy system has a selection: a keep,
change or drop row for each legacy requirement of its Release's legacy system
that it decides, with a reason on each drop. A legacy requirement has at most
one row in a System. The business owner, or a member of the team while none is
named, agrees the selection with the Now plan on the Roadmap, or tells an
agent, which records their agreement on their explicit word with
`modernpath roadmap agree` (see Record the agreement of the Now plan on a
person's word).

```sh
modernpath roadmap selection --context Integrations --out integrations.json
modernpath roadmap selection --context INTG --release 21 --json
modernpath roadmap selection --initiative <initiative-id> --json
```

`roadmap selection` reads the legacy requirements of one context, or the rows
of one Initiative, and writes them as one JSON document holding every page of
the read: `release`, `legacy_system`, `context` (null for an Initiative),
`initiative` (null for a context), `counts` (`in_scope`, `undecided`,
`decided`, `keep`, `change`, `drop`, `drafted`, `built`) and `requirements`. `--context` takes a
context of the legacy system by code or name. Without `--release` the command
reads the Roadmap and takes the one open Modernization Release whose scope
holds the context; it refuses when none or several do, naming them, and
`--release <id>` picks one. `--initiative` reads the Initiative's rows in every
context. `--out` writes the file and prints
`Wrote 300 legacy requirements to integrations.json`; `--json` prints the
document. Nothing is written when the command refuses.

Each requirement carries its `requirement_kind`, `requirement_id`,
`display_ref`, `title`, `description`, `context` and `work_status`;
`legacy_proof`, the legacy system's latest test results (`state` `passing`,
`failing` or `missing`, and its criteria counts); `group`, the user
requirement a system requirement belongs to; `dependents`, the other legacy
requirements linked to it; `flags`; and `decision`, null while it is
undecided, else its `outcome`, `reason`, `expected_level`,
`expected_level_reason`, `initiative`, `set_by`, `set_at` and `agent`. The
flags are `agreed` (the latest agreement holds this decision),
`revised_since_selected` (the requirement changed, or was made obsolete or
deleted, after it was decided), `context_changed_since_decided`, `not_counted`
(decided, but not among the legacy requirements the agreement counted) and
`new_since_agreement` (undecided, in the scope now and not recorded by the
latest agreement). The flag `new_since_agreement`
marks one legacy requirement; the Release's `new_since_agreement_count` in
`roadmap show --json` counts the undecided ones of a Release.

Each requirement also carries `expected_level`, its agreed level of proof
(`compared`, `screens_compared` or `tests_only`), and
`expected_level_basis`, the code that says where that level comes from. The
Selection tab gives each code in words:

- `raised`, "raised by {person}", with the reason: a person raised the level
  of a row decided change to `compared`, and the reason is the decision's
  `expected_level_reason`. It comes before `changed`. The server stores a
  raise while at least one accepted difference names the requirement and none
  naming it is open, and refuses it otherwise with
  `raise_needs_accepted_differences` and a sentence saying why.
- `changed`, "changed requirement": a row decided change expects
  `tests_only`.
- `person`, "set by {person}", with the reason: a person set the level on a
  row decided keep, and the reason is the decision's `expected_level_reason`.
- `estimated`, "estimated from its files": the level comes from the roles of
  the source files the requirement's traces reach, as the legacy System's
  analysis gives them or, for a file it did not analyze, as the file's path
  gives them. A controller, API, worker, model or migration gives `compared`;
  otherwise a view or component gives `screens_compared`; otherwise, and with
  no traced file, the level is `tests_only`. An undecided or dropped row gets
  the agreed level it would have if kept.

- `recorded`, "recorded by reverse engineering": reverse engineering recorded
  what the requirement has (`what_it_has`: `interface`, `stored_data`,
  `screen`, or an empty list for none of these), and the level follows it:
  `compared` for an interface or stored data, `screens_compared` for a screen
  without either, `tests_only` for none of these, whatever its traced files
  give. It comes before `estimated`. Each requirement carries `what_it_has`,
  null when nothing is recorded.

Read the codes as an open list. With the
basis `estimated`, `expected_level_files` gives the roles the estimate found
and how many files it read, such as
`{"roles": ["component", "view"], "count": 2}`; with any other basis it is
null.

When the Release modernizes its own System in place, `at_risk` lists the
change rows behind At risk, the Selection tab's filter of kept requirements
at risk: for a row decided keep, each change row of the same Initiative whose
requirement shares a traced source file with it, with its `requirement_kind`,
`requirement_id` and `display_ref`, in order of `display_ref`. `at_risk` is
empty for any other row and for every row onto a new system. The command
writes the four fields as the server serves them and prints no words for
them.

Each requirement also carries `counterpart`, the new requirements and Epics
that draft or build it, and `holder`. `counterpart` is a list of
`{"requirement", "epic", "state"}`, `state` `drafted` or `built`, empty when
nothing drafts it. Onto a new system an entry names the new requirement of a
`modernizes` trace and the Epic whose saved plan holds the trace, or no Epic
once only the written trace remains; in place it names the Epic and no
requirement. `holder` is null, or what holds the row's decision:
`{"kind", "id", "title", "approver"}`, an approved Epic (`epic`) that relies
on the decision, or the new requirement (`requirement`) of a written
`modernizes` trace to it, with the person who approved that Epic or the
completion that wrote the trace.

`roadmap apply` sets the rows with `set_selection`. It names the Initiative by
`line_id`, or by `line_ref`, the `ref` a `create_line` earlier in the plan
gives the Initiative it creates:

```json
{"request_id": "intg-selection", "operations": [
  {"op": "create_line", "ref": "provider", "release_id": 21, "horizon": "next",
   "text": "Provider connections", "context": "INTG", "work_kind": "replaces_legacy"},
  {"op": "set_selection", "line_ref": "provider", "rows": [
    {"requirement_kind": "user_requirement", "requirement_id": "<uuid>", "outcome": "keep",
     "expected_level": "compared", "expected_level_reason": "The bank reads the file."},
    {"requirement_kind": "user_requirement", "requirement_id": "<uuid>", "outcome": "drop",
     "reason": "The bank takes the API now."}],
   "clear": [{"requirement_kind": "system_requirement", "requirement_id": "<uuid>"}]}]}
```

A row takes `requirement_kind`, `requirement_id`, `outcome` (`keep`, `change`
or `drop`), `reason`, `expected_level` (`compared`, `screens_compared` or
`tests_only`), `expected_level_reason` and `move`. A drop needs a reason. An
agreed level, with its reason, goes only on a keep row; on a row already
decided change only `compared` with its reason, a raise, which the server
refuses with `raise_needs_accepted_differences` and a sentence while no
accepted difference names the requirement or one naming it is open, and
stores once at least one accepted difference names it and none naming it is
open. A row that names `change` with `compared` keeps a stored raise, except
on a row marked revised since selected, where it is refused the same way. A
row without `outcome` changes only the agreed level of the Initiative's
keep row, or raises or clears the raise of its change row. A refused raise's row carries the sentence in `message`, and
`roadmap apply` prints it.
`"move": true` takes a legacy requirement another Initiative of the System
holds; without it that row is refused. A `clear` entry deletes the
Initiative's row, so the legacy requirement is undecided again. One
`set_selection` takes at most 1,000 rows and a plan at most 5,000 rows in all;
`set_selection` operations do not count toward the 50 operations of a plan.
The Initiative must replace part of the legacy system, have a context and be
shown under an open Modernization Release.

A refused `set_selection` writes nothing of the plan. `roadmap apply`, with or
without `--dry-run`, prints under the operation's error one line per refused
row, rows first and then `clear` entries:
`row 1: Export invoices: A drop in an initiative's selection needs a reason.`
A row that names no legacy requirement of the Release shows its requirement
id instead of a title, and a legacy requirement another Initiative holds ends
with `(held by <initiative>)`. The receipt gives each `set_selection`'s
`written`, `unchanged`, `cleared` and `moved` counts.

A held row cannot change, be cleared or move to another Initiative: an Epic
approved with a plan that relies on its decision holds it until its approver
returns the Epic to planning (in place, until the Epic completes), and a
written `modernizes` trace holds it until a later Epic that holds the trace's
new requirement retires the trace. Nor can its Initiative be archived, deleted
or sent back to the Roadmap at a close. The refused row has the reason
`selection_row_held` and its `holder`, and `roadmap apply` prints a sentence
that says what holds it and who can act:
`row 1: Export invoices cannot change: the Epic Billing export, approved by Ada Lovelace, relies on its decision. Ada Lovelace can return that Epic to planning.`
For a move it also names the Initiative that holds the decision:
`row 3: Archive statements cannot move to this initiative: the initiative Provider connections holds its decision, and the Epic Billing export, approved by Ada Lovelace, relies on it. Ada Lovelace can return that Epic to planning.`
A row that says `move` for a decision of an Initiative under a closed
Modernization Release is refused with `selection_row_closed`, also when the
row is held; the decision stays with the closed Release.
An `archive_line` of an Initiative with a held row is refused with a sentence
that names the Initiative, the legacy requirement, the holder and who can act.
A held row's agreed level stays writable.

An agent decides a selection at volume: it reads a context with
`roadmap selection`, suggests each row's outcome with its reason, sums the file
up in plain words for the person, checks it with `roadmap apply --dry-run`, and
applies it only on the person's word, naming itself with `--agent`.

### Link replay tests to their captures

```sh
modernpath roadmap recording --file recordings.json --dry-run
modernpath roadmap recording --file recordings.json --agent <agent-name>
modernpath roadmap recording --file recordings.json --release <release-id> --json
```

Under a Modernization Release, an agent records how the legacy system behaves
for each kept or changed legacy requirement whose proof needs it. Such a
recording is a capture. From a folder bound to the legacy system, the agent
creates a capture test case with `test-cases create` and traces it with
`reverse-engineer record` to its capture script, to the legacy files it
exercises and, with `relates`, to the requirement. From the folder bound to
the new system (in place, the same folder) it records the capture's run with
`modernization record`, as an entry whose `criterion_ids` is an empty list
(see Modernization test history). In the new system's repository it creates a
replay test, which runs the capture again against the new system, and a break
test, which shows that the replay fails on an altered capture, and traces each
to its files with `relates`.

Run `roadmap recording` from a folder bound to the new system. It links each
replay test to its capture test case and to the capture's passing result, and
the break test to the replay, before either has run. The file holds one
recording per replay:

```json
{"recordings": [
  {"replay_test_case_id": "<uuid>", "break_test_case_id": "<uuid>",
   "capture_test_case_id": "<uuid>", "capture_result_id": "<uuid>"}]}
```

Any other key, an empty or missing `recordings`, and an `--agent` name outside
lowercase letters, digits, `.`, `_` and `-` are refused before anything is
sent. `--release <id>` names the open Modernization Release when several
replace the legacy system, such as a follow-on beside its predecessor; without
it the server takes the one whose legacy system holds the capture test case.
`--agent` names the agent on each link's audit event, beside the signed-in
person.

The command prints each recording's replay and its three links:

```text
recording 0: replay Invoice total replay (<uuid>)
  capture test case Invoice total capture (<uuid>): written
  capture result <uuid> at a1b2c3d4e5f60718293a4b5c6d7e8f9012345678: written
  break test Invoice total break test (<uuid>): written
```

A link is `written`, `kept` or `moved from <result id>`. The same file again
writes nothing. A recording that names a newer passing result of the same
capture test case moves the replay's link to it, and the replay's current
results go stale. `--dry-run` answers each recording's result and writes
nothing. It prints `Dry run: nothing was written.` and one line per recording
that ends in `would link`, `would move`, `unchanged` or
`refused: <code> — <reason>`. `--json` prints the server's answer. When any
recording would be refused, the dry run prints
`<n> of <m> recordings would be refused; nothing was written.` last and exits
with status 1, also with `--json`, so a script can tell a refusal from success.

The server links a capture only when its result passed at the Release's
reference revision or, onto a new system, at a later commit of the legacy
system, and only while neither the replay nor its break test has a recorded
result. The whole file is refused at the first recording that breaks a rule,
and nothing is written. The refusal reads
`<code> — item <index> (replay <uuid>) — <reason>`, the index counted from 0;
the CLI reference lists each code and what clears it. Only `roadmap recording`
writes these links: `reverse-engineer record` refuses them with
`capture_link_not_recordable`.

### Read the proof of an Initiative

```sh
modernpath roadmap proof --initiative <initiative-id>
modernpath roadmap proof --initiative <initiative-id> --json
```

`roadmap proof` prints the Proof tab of one Initiative of the bound System that
replaces part of the legacy system: for each legacy requirement it keeps or
changes, its agreed level of proof, with where that level came from, and the
level it reached, read from captured runs of the modernized system and from
the replays of the legacy recordings, never typed. `--initiative` names
the Initiative; `--json` writes the route's answer (`GET
/api/v1/systems/:system_id/roadmap/proof?line_id=`).

The five levels, strongest first:

- Compared: in the run that decides, the replay of a current capture that holds
  an interface or stored data passes, and so does its break test.
- Screens compared: the same, for a capture that holds screens alone.
- Tests only: every test of the criterion passes in that run, and no such
  replay.
- Reviewed only: no run decides, or the run lacks a passing result for some
  test, and an implementation review of the current planning cycle names the
  criterion.
- Not yet: nothing above holds. A row at this level reads `Not proved yet`.

A requirement takes the weakest level over its new requirements and their
criteria. It is proved as agreed when it reached at least its agreed level,
and proved below the agreed level when it reached Screens compared, Tests only
or Reviewed only under it.
Only a run of the modernized system at the commit that merged the change, or
at a commit that contains it, counts, and only when it holds a passing result
for every test of the requirement's criteria: once the done Epic's merge
commit is recorded (`epics record-merge`), a run captured with `modernization
record` from a full-depth checkout counts when its commit is that merge commit
or its chain of commits reaches it. Until then each row says what it waits
for: a run captured after the Epic, the merge commit to be recorded, a run at
the merge commit or later, or why the latest run does not count. The proof is
read once the Release's reference revision is set; before that the route
refuses with `reference_revision_required`, and the command prints the
sentence.

The command prints the Initiative and its Release with the legacy system, the
counts in the Proof tab's words and one line per row: its short reference and
title, its outcome, its agreed level with its basis (estimated from its files,
recorded by reverse engineering, set by {person} with the reason, raised by
{person} with the reason, or changed requirement), the level reached with its
reason, and its marks. A row below its agreed level says `proved below the
agreed level` and, while a person's acceptance of that lower level applies,
`accepted by <name>` with their words:

```text
5 kept or changed · 2 proved as agreed · 2 proved below the agreed level (1 accepted by name) · 1 not proved yet · 0 revised since selected · 0 capture not reproducible
  SR-12-0 Export invoices: keep · agreed level Compared, recorded by reverse engineering · reached Compared
  SR-13-0 Retry the partner feed: keep · agreed level Compared, estimated from its files · reached Tests only, proved below the agreed level
  SR-14-0 Show the partner feed: keep · agreed level Compared, estimated from its files · reached Screens compared, proved below the agreed level, accepted by Pia Planner: Screens are enough here
  SR-15-0 Bill monthly: change · agreed level Tests only, changed requirement · Not proved yet, its test fails
```

`(1 accepted by name)` shows only when a person accepted a lower level.
`--json` carries each row's `proof_state` (`as_agreed`, `below`,
`below_accepted` or `not_yet`) and `lower_level_acceptance`, and the counts
`proved`, `proved_below`, `proved_below_accepted` and `not_yet`.

For an Initiative that replaces part of the legacy system it then prints its
Done when items with where each stands, as the Initiative's Overview tab lists
them, and what it waits for, printed as `roadmap show` prints it: a line for
each of its planning steps, then one for each item it waits for, each step in
the Initiative page's words, `Plan being prepared` and `Defect: waits for a
fix` included, and, under an open Release, `<name> (acceptance
tester)` in place of `A person on the team` on the acceptance line while the
Initiative names its acceptance tester. It builds those lines from the Done
when items (its acceptance, its open differences and its proof) only from an
answer with no `waiting_for`, as an older server gives. Then come the
acceptance for the Release it is shown under, with
its step, the report's state, its counts and one line per requirement with its
revision, its state (passed, excluded, failed or not tested yet; in progress
while an approved Epic is still building it, or spec pending while it has no
spec at its current revision, both counted as not tested yet), the notes of
what failed or could not be tried and the legacy requirements it modernizes;
and the Initiative's differences, each with its reference, title and state,
who accepted it and the legacy requirement it names. Each row also names its
differences by reference and state:

```text
Done when: Not done yet
  All linked work is complete: met, 2 of 2 Epics
  Acceptance recorded: not met, Acceptance test in progress
  No open difference: not met, 1 open
  Proved as agreed: not met, 2 of 5 · 2 proved below the agreed level (1 accepted by name) · 1 not proved yet
  Waits for Acceptance for Billing modernization: Acceptance test in progress, A person on the team
  Waits for Gap 7 Retries stop after three: Open difference: fix it or accept it by name, The team
  Waits for 1 proved below the agreed level: Prove it at the agreed level or accept the lower level by name, A person on the team
  Waits for 1 not proved yet: Waits for a run that proves it, The team
Acceptance for Billing modernization: Acceptance test in progress · report draft · 1 passed, 1 excluded, 1 failed, 1 not tested yet of 4
  UR-41-0 Retry webhooks, revision 1: failed · The retries stop after three attempts · modernizes UR-13-0
Differences: 1 open of 2
  Gap 7 Retries stop after three: open · names UR-13-0 Retry the partner feed
  Gap 9 Totals rounded to cents: accepted by Dana Domain · names UR-12-0 Export invoices
```

The Initiative waits for a difference only while No open difference is not met.
The list of differences shows them as they stand today, so a difference raised
after the Initiative's Release closed is listed and the Initiative does not wait
for it. A mask added to a replay after its first failing run cites an accepted
difference by the reference printed here. `--json` carries `done`,
`done_when`, `acceptance` (with `requirements` and `waits_for_requirements`),
`differences`, `open_differences` and each row's `differences`, and the
Initiative's `planning_waits`, `waiting_for` and `acceptance_tester` as the
Initiative read gives them, with its release's `status`. A read from a
server before the acceptance and the differences prints none of these lines.

Under an open Release or under none, Proved as agreed stands as `n of m`, then
how many are proved below the agreed level, how many of them were accepted by
name and how many are not proved yet, each only when above zero; `nothing kept
or changed to prove` when the Initiative keeps or changes none; `read once the
Release's reference revision is set`; or `proof cannot be read:` and the
server's sentence. A row below its agreed level holds the Initiative's Done
until it is proved at the agreed level or a person accepts the lower level by
name. A row not proved yet waits for a run that proves it.

### Accept a lower level of proof by name

```sh
modernpath roadmap accept-lower-level --file accept.json --agent <agent-name>
modernpath roadmap accept-lower-level --file accept.json --agent <agent-name> --json
```

A person on the team can accept that a kept or changed requirement stays
proved below its agreed level, in their own words, when proving it at the
agreed level is not worth its cost. They do it with Accept the lower level on
the Initiative's Proof tab, or they tell an agent, which records it with
`roadmap accept-lower-level`. An agent records an acceptance only on the
person's explicit word, with the person's own words as the USER: source and as
the words, never from a template. Otherwise it asks the person to accept the
lower level on the Initiative's Proof tab.

The file names the row the person saw and holds their words:

```json
{"line_id": "<initiative-id>", "requirement_kind": "system_requirement",
 "requirement_id": "<uuid>", "reached_level": "tests_only", "expected_level": "compared",
 "words": "Tests are enough: the export is checked by hand",
 "source": "USER:2026-11-22:Tests are enough: the export is checked by hand"}
```

`reached_level` and `expected_level` are the level reached and the agreed
level as `roadmap proof --json` gives them on the row. Any other key is
refused before anything is sent. `--agent` is required and follows the rule of
`roadmap recording`: lowercase letters, digits, `.`, `_` and `-`. Without it,
or with a name outside that rule, nothing is sent. The acceptance names the
signed-in person, and its audit event names the agent beside them.

The server accepts the lower level only on a row below its agreed level of an
Initiative shown under an open Release or under none, while the row is at the
levels the person saw. A row proved as agreed, a row not proved yet and a
closed Release are refused. The Proof tab offers no Accept the lower level on
a row that only waits for a run (`waits_for_run` true in `roadmap proof
--json`). The acceptance counts while the row's Initiative,
outcome and agreed level stay the same and the row is at exactly the level
accepted, and it counts again when they match again. The same person's same
acceptance again writes nothing; a new acceptance of the row replaces the
earlier one, which stays in the audit trail.

The command prints the Initiative and its Release, the counts and the row's
new state:

```text
Provider connections · Billing modernization · replaces Legacy billing
5 kept or changed · 2 proved as agreed · 2 proved below the agreed level (1 accepted by name) · 1 not proved yet · 0 revised since selected · 0 capture not reproducible
  SR-13-0 Retry the partner feed: keep · agreed level Compared, estimated from its files · reached Tests only, proved below the agreed level, accepted by Pia Planner: Tests are enough: the export is checked by hand
```

A refusal prints the server's code and sentence, and the command exits
non-zero: `invalid_agent`, `words_required`, `words_too_long` (over 2,000
characters), `human_source_required`, `release_closed`,
`release_not_modernization`, `proof_changed` (the row's levels differ from the
file's: read the proof again), `proof_not_below`, `not_found`, and
`subscription_read_only` in a read-only workspace. `--json` writes the
server's answer, the Initiative's proof entry after the write.

### Record the agreement of the Now plan on a person's word

```sh
modernpath roadmap agree --dry-run --agent <agent-name>
modernpath roadmap agree --words "<their words>" --reason "USER:<date>: <their words>" --agent <agent-name> --digest <the digest the dry run printed>
```

The business owner agrees the Now plan with Agree to Now on the Status page,
or, while no business owner is named, any member of the team does. A person
who works from a terminal can instead tell their coding agent, which records
the agreement with `roadmap agree`. It records only the agreement of the
person signed in to modernpath: while a business owner is named, only the
business owner's own, from their own sign-in, and while none is named, that of
the member of the team who is signed in. The agreement names that person, as
one made on the Status page does.

An agent runs it only on that person's explicit word, after showing them the
dry run's output. `roadmap agree --dry-run` writes nothing. It prints whose
agreement a write records, the Status page's "You agree to" sentence, each
Initiative in Now with its keep, change and drop rows and their agreed levels
of proof, what changed since the latest agreement (the work added and removed,
the decisions now undecided, the earlier wording, the planning contexts opened
or changed), the planning context the agreement locks, and the digest of the
plan. Each line is one line: a line break or another control character in a
stored text reads as a space. For example:

```text
Dry run: nothing was written.
This records the agreement of Sara Lindholm, the business owner, who is signed in here.
You agree to 1 Initiative and its 3 legacy requirement decisions.
Initiative: Order intake (INIT-12). Release: Orders modernization. Changed since the agreement.
  Change: UR-2-0 Order lines · Reason: Orders arrive by region and by shop · Agreed level: Tests only, changed requirement · Changed since the agreement, which held Change: Orders arrive by region
  Drop: UR-3-0 Fax orders · Reason: Nobody sends fax orders
  Keep: UR-1-0 Order history · Agreed level: Tests only, estimated from its files
  Work added since the agreement: Epic 42 Order checks
Digest: sha256:<64 hexadecimal digits>
Show this to the person. Record their agreement only on their explicit yes: run modernpath roadmap agree again without --dry-run, with --digest sha256:<…>, their own words as --words and a USER: source with them as --reason.
```

The agent shows this to the person. Only on their explicit yes it runs the
command again without `--dry-run`, with that `--digest`. It records a yes only:
a "not yet" or a yes with conditions is never recorded as an agreement, and the
agent tells the team what the person said instead. The person's own words go
into --words and the USER: source, never from a template. `--agent` follows
the rule of `roadmap recording` (lowercase letters, digits, `.`, `_` and `-`;
not `chat`); the agreement's audit event keeps it beside the person's words
and the source. Without `--dry-run`, a missing or blank `--words`, `--reason`,
`--agent` or `--digest`, a `--reason` that is not `USER:` followed by text and
an agent name outside the rule are refused before anything is sent.

A write records the agreement as Agree to Now does, with the person's words as
its comment, and prints `The Now plan is agreed by <name> on <YYYY-MM-DD>.` A
refusal prints the server's code and sentence, and the command exits non-zero:
`nothing_to_agree` (Now holds no Initiative, or Now is agreed as it stands),
`business_owner_session_required` (a business owner is named and someone else
is signed in: ask the business owner to sign in and run the command, or to
agree on the Status page), `forbidden`, `plan_changed` (Now changed since the
dry run: run the dry run again and show the person what changed),
`digest_required`, `invalid_agent`, `words_required`, `words_too_long` and
`source_too_long` (over 2,000 characters), `human_source_required` and
`invalid_dry_run`. `--json` writes the server's answer.

### Open a locked planning context for change

```sh
modernpath roadmap open-for-change --initiative <initiative-id> --reason "<why>"
modernpath roadmap open-for-change --release <release-id> --reason "<why>" --json
```

Proposing an Initiative locks its planning context.
An Epic's approval or an agreement of the Now plan locks the planning context
of an Initiative and of its Release. While it is locked, a
changed value is refused with `planning_context_locked`, by the pages and by
`roadmap apply`, its dry run included; the stored value sent again passes.
`roadmap open-for-change` opens it, as Open for change on the Initiative's page
or the Release page does. Any member of the workspace may open it; an agent
runs the command only on a person's word, with the person's reason. A Proposed
Initiative returns to Draft, including when its context is already open. The
opening is recorded with the reason and the signed-in person, and the next
agreement of a Now plan that holds the planning context locks it again.

Give exactly one of `--initiative` and `--release`, and a reason that is not
blank; otherwise nothing is sent. The command prints that the planning context
is open, who opened it and why, the Initiatives whose agreement reopens and the
approved Epics that read it:

```text
The planning context of Initiative <initiative-id> is open for change.
Opened by Pia Planner at 2026-11-27T10:00:00Z: The provider changed its API
Initiatives whose agreement reopens: Card wallet (<initiative-id>)
Approved Epics that read it: #42 Pay with a wallet
```

A refusal prints the server's code and the command exits non-zero:
`planning_context_not_locked` (open already with no proposal to withdraw), `release_closed` (the
Release is released or archived), `reason_required`, and `not_found` when the
bound System, the Initiative or the Release is not found. `--json` writes the
server's answer, the lock state after the opening.

### Epic gates and human approvals

Plans and their decisions live in the server process store. The four Epic gate
checks are:

```sh
modernpath epics gates check <epic-id> --phase plan-ready --json
modernpath epics gates check <epic-id> --phase implementation --json
modernpath epics gates check <epic-id> --phase completion-review --json
modernpath epics gates check <epic-id> --phase completion --json
```

Run `plan-ready` after recording the independent plan review, `implementation`
before asking for implementation approval, `completion-review` before submitting
implemented work, and `completion` while IN_REVIEW before asking for completion
approval. Each explicit check records its result and blockers in the Audit Trail,
including actor, server time, Git SHA source and known dirty status. The CLI uses
checkout HEAD by default; `--git-sha <full-sha>` supplies an explicit 40- or
64-character SHA with unknown dirty status. Outside Git, SHA is unavailable.
The SHA is caller-supplied trace information; the server does not verify it
against a repository. Both passing and blocked checks are recorded; blocked
checks exit nonzero, and audit failure returns an error. Reading a preview or
review bundle records no check. A passing check grants no human approval.

A plan review goes out of date only for a change to the plan's content, to
something the plan relies on, or to a stored trace, or when another Epic records
a build on a file the plan names. It stays current for changes
around the plan other than a change to a stored trace: a trace added to, changed
in or left out of the plan's `traces` that is neither a test's verifies link nor
a modernizes trace, a renamed test, a requirement's grouping, the same answer
recorded again and a selection change. When the review is out of date, the
`plan_review_required` blocker has `causes`, and the text output prints them on
the line after the blocker:

```text
- plan_review_required: <message>
  causes: stored_trace, verification
```

| Cause | What counts |
|---|---|
| `plan_content` | A plan save that changed the body, a requirement, a criterion or the retire list. |
| `requirement_edit` | A requirement's content or stored criteria edited outside a plan save, or another Epic's completion that publishes or retires a requirement the plan changes or retires. A standalone requirement completion names no Epic and does not count. |
| `verification` | A plan save that changes which test proves a criterion or the test boundaries; the delete of a test the plan names, needs or has a trace row to; a move to another System of a test whose System before or after the change is the Epic's System. |
| `decision` | A new or different answer; a decision added to or removed from the plan. |
| `planning_context` | A change to the planning context of the Release or Initiative the Epic reads. |
| `release` | The Epic moved to another Release, or the Initiative the Epic reads moved to another Release. A move of the Epic to another Release names `initiative` as well, because the Epic then belongs to that Release's Initiative. |
| `initiative` | The Initiative that covers the Epic changed. |
| `stored_trace` | A change to a stored trace of the plan's requirements or criteria, of a requirement it retires, or between a test of the plan and code. A trace that a round partner's build, restoration or completion wrote does not count while its `updated_at` still equals the one that event recorded, unless it ends at a requirement both plans change or one of its criteria. A trace written by an older build, restoration or completion, recorded before they stored `updated_at`, still counts. |
| `trace_removal` | A plan save that changes the plan's `remove_traces` list. |
| `modernizes_trace` | A plan save that changes the plan's modernizes traces. |
| `other_epic_build` | Another Epic recorded a build, at or after the review, that wrote or restored a trace on a source file the plan's review bundle lists (a build recorded before builds named those files counts every file it lists). A round partner of the review (an Epic its round names, with no plan save since the review) does not count. |

When `stored_trace` is a cause, the blocker also has `trace_ids`, the ids of the
changed stored traces. `trace_ids` appears only in the `--json` output; the text
output prints the causes line. When `other_epic_build` is a cause, the blocker
also has `epic_ids`, and the text output prints them on the next line:

```text
- plan_review_required: <message>
  causes: other_epic_build
  epics: 412
```

A blocker without `causes` prints as before.

`modernpath epics plan history <epic-id> --json` shows `changed` on each
`plan_saved` item: the parts of the plan the save changed (`parts`) and the ids
of the changed requirements and criteria (`requirement_ids`, `criterion_ids`).
`changed` is null for a save recorded before the server wrote it.

Before planning an Epic, read the Epic briefing:

```sh
modernpath epics briefing <epic-id>
modernpath epics briefing <epic-id> --path lib/orders.ex --path test/orders_test.exs
```

It prints one JSON object with what the store already knows about the Epic
and its files. The stored records are `epic`, `files` (source file records
with `origin` `epic`, `requested` or both), `unknown_paths` (the `--path`
values that match no record), `traces` (the active traces with a listed file
at one end), `epics` (other open Epics on the same files, with `via` and
`file_ids`), `impact_assessment`, `planning_contexts` and
`engineering_constraints`. `leads` is a separate key: code files and analysis
documents similar to the Epic, found from stored embeddings without an AI
call. A lead is a place to read. It is not scope, not a trace and not a fact.
An Epic with no stored embedding gets
`{"available": false, "reason": "no_embedding"}`; open a document lead with
`modernpath read-doc --id <id>`.

`--path` matches a source file record whose path equals the value exactly.
Give it at most 50 times in one read. The command refuses more than 50 paths,
and a request longer than 8,000 bytes once encoded, before it sends anything;
pass fewer paths and read the rest in another call. One answer holds at most
500 files and 2,000 traces; `files_truncated` and `traces_truncated` are true
when more exist. The output is always JSON; `--json` is accepted and changes
nothing. A refusal prints `Epic briefing (server <status>): <reason>` and the
command exits non-zero. A server without this read answers 404, and the
command says that the server is older than this CLI (see
[Older servers](#older-servers)). When that 404 names the missing route, the
command then prints, once, the reads the older server has for the same records,
with the Epic id filled in:

```sh
modernpath epics get <epic-id> --fields shared_context,planning_contexts,impact_assessment,engineering_constraints --json
modernpath epics gates review-bundle <epic-id> --phase plan-ready --json
```

With `--path`, the command adds one sentence, once however many paths are
given: `This server has no read of traces by file path; read them with epics
briefing --path on a newer Core.` It prints no command with a placeholder.
Any other failure prints no replacing reads.

Read current server facts for a separate review with
`modernpath epics gates review-bundle <epic-id> --phase <phase> --json`.
The response contains Epic context, current `review`, review findings and
resolutions, `readiness`, and source-file identities. Within `review`,
`test_cases` is keyed by TestCase UUID and `evidence` by criterion UUID.
Each criterion shows its current outcome and result identities.
`test_cases` holds the TestCase of each criterion obligation and project
check, and each TestCase of the System that a `verifies` trace of
`plan.traces` names, in either direction (Epic 648). Each entry carries `code_traces` (Epic 638): every active trace between
the TestCase and a source file, any link kind and either direction, as
`{trace_id, link_kind, direction, repository_key, path, source_file_id}`, with
`direction` `from_test_case` when the TestCase is the trace's source and
`to_test_case` otherwise, ordered by repository key and path, the path read
live; `[]` when there is none; `missing_test_cases` lists each one the bundle could not include, in
plan order (criterion obligations, then checks, then plan traces with
`obligation` `trace`, `id` the trace id and `name` null), including a criterion
whose id is missing or not a UUID, as `{obligation, index, id, name,
test_case_id, reason}` with the reason `no_test_case`, `not_found` or
`other_system`; `index` is the obligation's place in its plan list
(`plan.traces` for a trace), counted from 1. Gate reports do not read these
trace entries. The Epic context holds `shared_context`: it equals the
`shared_context` of `epics get` when the Epic has one, and is `null` when it
has none (`epics get` then shows `{}`). `epic.shared_context`,
`review.planning_contexts` and `review.impact_assessment` are always present:
`null` when the Epic has none, and for `planning_contexts` a `null` `release`
and `initiative`. A plan review reads `--phase plan-ready`. The phase
`implementation` is the entry readiness before implementation approval; an
implementation review and a pull request review read
`--phase completion-review`, and the review is still recorded with phase
`implementation`.

```sh
modernpath epics plan show <epic-id> --full --json
modernpath epics plan save <epic-id> --file plan.json --reason "<reason>"
modernpath epics gates review-bundle <epic-id> --json
modernpath epics plan approve-implementation <epic-id> --reason "USER:<source>: approve"
modernpath evidence record --file result.json
modernpath epics plan submit-review <epic-id> --reason "<reason>"
modernpath epics gates presentation <epic-id> --json
modernpath epics plan approve-completion <epic-id> --reason "USER:<source>: accept"
modernpath epics plan return-to-implementation <epic-id> --reason "USER:<source>: continue work"
modernpath epics plan return-to-planning <epic-id> --reason "USER:<source>: replan" --carry-decision <decision-id>
modernpath epics plan history <epic-id> --full --json
modernpath epics gates confirm-removal <epic-id> --file confirm.json
```

`epics plan save <epic-id> --dry-run --file plan.json` previews the save
(`POST /api/work/epics/:id/plan/dry-run`) and saves nothing. It takes the
planning lock, so it waits behind other planning writes. It runs the save's
shape checks first. Shared requirements and retirements can be planned
while another Epic is active. Implementation approval checks the locks.
A preview lists each conflicting criterion and its owner. Other validation
errors match the save. A successful preview prints `Would save.` and rolls
back all changes. Use `--json` to read the server's answer,
`{"would_save": true|false, "conflicts": [...]}`.

A plan save, its dry run and `epics plan approve-implementation` name each
criterion held elsewhere (`criterion_has_other_owner`, Epic 639): `criterion
<id> at requirements[i].criteria[j].id is held by <owner>.`, or `of
requirements[i] (not in the file)` when the plan leaves that requirement's
criteria out and Core checks the stored ones. The owner is the requirement's
reference and the Epic changing it (`SR-12-2 in Epic 31`), the reference alone
when no Epic changes it, `Epic <n>` for a criterion an Epic holds directly or a
claim on a requirement with no stored row, and `a requirement in another
System` when any requirement or Epic it names is in another System. The
refusal is the same as before in where and when it comes: on the first
conflict, before later checks. The server's error is `{reason, message,
criterion_id, path, in_file, owner}` with `owner` `{kind, id, ref, epic_id}`
or `{other_system: true}`; with `--json` save and approval write it to standard
output and exit non-zero. Chat, Initiative rounds and `requirements update`
keep the bare refusal. An older server's refusal prints as before.

The saved plan has `body`, `requirements`, `traces`, optional `remove_traces`
and `verification`. Requirement proposals retain `kind`, `id`, exact proposed
`content` and ordered `criteria`. Traces retain typed endpoints and
relationship. A trace left out of `traces` is kept; it does not by itself
satisfy the planning gate's implements-or-planned trace rule, which reads only
`traces`. A trace is removed only when the plan lists its ID in `remove_traces`:
each ID must be an undeleted active or stale trace of this System on a plan
requirement or criterion. Save refuses deleted, unknown, foreign-System and
out-of-plan IDs as `trace_removal_not_found`. Listing a stale trace does not
implicitly revive it. Approval records the list and completion removes exactly
those traces.
A removal Epic ends published behavior with the optional `retire` list:
1 to 200 distinct entries `{kind, id, reason}`, each a published
`user_requirement` or `system_requirement` and a reason of 1 to 2000
characters. A plan may hold only `retire` entries, with `requirements: []`.
Save refuses an OBSOLETE or unpublished requirement, and one the plan also
lists in `requirements`. The plan removes every active implements trace of a
retired requirement and its criteria through `remove_traces`; the gates block
with `retire_trace_not_removed` until it does. Each entry needs an authorized
workspace member's confirmation, Confirm removal on Your move or
`epics gates confirm-removal` with `{requirement_kind, requirement_id, source, reason?}`,
where `source` is the `USER:` source and `reason` the confirmer's comment. It
records a `removal_confirmation` and prints the record. A confirmation counts
while the saved plan holds the entry with the same reason in the current
planning cycle; until then the gates block with `removal_confirmation_required`.
Completion publishes each retired requirement as a new OBSOLETE version,
accepted as a retirement with the entry's reason.
`verification` declares the plan `author_context`, decision UUIDs, criterion
obligations `{id, changed, test_case_id, boundary}`, project checks
`{name, test_case_id, boundary}`, and boundaries `{name, applicable, reason}`.
A project check needs no id. A nonapplicable boundary needs a reason.
Save accepts a plan that breaks the following three rules, and the gates report
each break (`epics gates check <id> --phase plan-ready` names it). One
obligation per active criterion, naming the one test that proves it; the gates
report a repeated id as a duplicate obligation ID. A `verifies` trace in
`traces` from each declared test to its criterion; a trace from another test
does not satisfy the obligation. Another test may verify the same criterion
through its own `verifies` trace, and completion needs a passing result of every
test that verifies it. At least one criterion obligation for each applicable
boundary; a check that names the boundary does not count.
Source files that do not exist yet use the existing plan-only `planned` trace;
completion requires real scoped code endpoints.

A plan trace's `link_kind` is `implements`, `verifies`, `derives`, `relates`
or `modernizes`. A modernizes trace links a new requirement to the legacy
requirement it modernizes in another System. The platform admits it only for
a legacy requirement that a keep or change decision of the Epic's own
Initiative names; reverse engineering never records it. Its source is a user or
system requirement of the plan, its target a user or system requirement of the
legacy system of the Epic's Release:
`{"source_type": "user_requirement", "source_id": "<new requirement>", "target_type": "user_requirement", "target_id": "<legacy requirement>", "link_kind": "modernizes"}`.
Save refuses any other target with 422 `modernizes_not_selected`, whose
message names the legacy requirement and why (no keep or change decision, no
Initiative linked to the Epic, or a deleted legacy requirement) and whose
`legacy_requirement` gives its `kind`, `id`, `display_ref` and `title`, and a
target in the Epic's own System with `modernizes_inside_system`; nothing is
saved. Completion writes the trace in the Epic's System. A later Epic that
holds the source carries a written trace unchanged, or retires it by listing
it in `remove_traces`; a changed kind is refused. In place, where the Epic's Release
modernizes its own System, the plan takes the requirements it changes with
their revised statements, and a `verifies` trace from a test case to a kept
requirement outside the plan is admitted under that requirement's keep
decision.

`epics plan show <epic-id> --fields modernization` (also under `--full`) reads
the plan's `modernization` block: `initiative`, `legacy_system`, `release`,
`in_place`, `traces` (each `modernizes` trace with its `source`, `target`, the
`decision` that admits it and `carried`), and in place `taken` (the
requirements the plan takes), `kept_reached` (the tests linked to kept
requirements) and, before approval, `kept_at_risk` (each kept requirement at
risk with the files it `shares` with the plan). The block is null for an Epic
that no Initiative replacing part of the legacy system covers.

For an Epic of an Initiative that replaces part of the legacy system, the
`implementation` check reports `initiative_not_agreed` until the latest
agreement holds the Initiative among its Now Initiatives, and
`initiative_changed_since_agreement` when the Initiative's context, kind of
work or planning context, its Release's planning context, or a selection row
the plan relies on changed since that agreement. Each message names the
Initiative, what changed and who agrees the Now plan; `approve-implementation`
is refused with 409 `epic_gate_blocked` until the Now plan is agreed again.
Report the blocker and ask the business owner, or a member of the team while
none is named, to agree on the Status page, or record their agreement on their
explicit word with `modernpath roadmap agree`, from their own sign-in.

Run focused assertions before implementation and confirm their expected
failures. After implementation, run the focused checks and the Epic's minimal tests and
record actual outcomes for each criterion and TestCase with `evidence record`. The
latest committed outcome for each pair is current, including failures.

A separate review records `phase`, `reviewer_context`, all criterion and obligation
IDs, `reason`, `findings` and `scope_implemented`. Implementation review confirms
scope with `scope_implemented: true`. Findings have `severity` (`material` or
`note`) and a `description` that is not empty; the server assigns IDs and stores
no other field of a finding. Resolutions reference `review_id` and `finding_id` with a
reason.

`epics gates review` also records resolutions in the same write. Its file may
hold `resolutions`, a list of up to 200 `{"review_id","finding_id","reason"}`
items naming findings of earlier reviews of the same phase in the current
planning cycle, and a note finding may hold `resolution`, a non-blank reason
that disposes of that new note. The server stores a note's resolution as a
resolution record of the new review's finding and the finding without the key;
a material finding cannot carry one. Each is stored as the record
`epics gates resolve` writes, with the signed-in person as its actor, after the
review in input order. One stale or invalid item refuses the whole write and
names the item's index (counted from 0) and its `review_id` and `finding_id`:
`invalid_resolution` (a blank or non-string reason, or another key),
`finding_not_found` (an unknown review, a review of the other phase or of an
earlier planning cycle, or a finding the review does not hold),
`finding_already_resolved` and `duplicate_items`; more than 200 items is
`too_many_items`. A material finding with `resolution`, or a note whose
`resolution` is blank or not a string, is refused with `invalid_review_finding`
and the finding's index. The answer is the stored review with `resolutions`,
the stored resolution records, and `next_gate`: the readiness report of the
gate that follows for the Epic's status (IN_PLANNING gives `implementation`,
IN_PROGRESS `completion-review`, IN_REVIEW `completion`), read after the write.
`next_gate` records no gate check; read it instead of running a gate check or
fetching a review bundle only to learn what is still missing. An Initiative
round review takes no resolutions: record each disposition after it with
`epics gates resolve`. When the answer does not list every resolution sent, a
server without review resolutions handled it: record each missing one with
`epics gates resolve`.

The server publishes the review file's schema (Epic 624).
`modernpath epics gates schema review --phase plan|implementation <epic-id>`
prints `{"schema", "example"}` as JSON from
`GET /api/work/epics/:id/review-schema?phase=`. The schema requires `phase`,
`reviewer_context`, `criteria`, `obligations`, `reason`, `findings` and
`scope_implemented`, lists `resolutions` as optional, and allows no other
top-level field. The example holds every current criterion and obligation ID of
the saved plan, `findings: []` and `scope_implemented: false`. Its
`reviewer_context` (`<the context the review ran in>`) and `reason`
(`<the review's conclusion>`) are placeholders: the server refuses either one
with `incomplete_review` naming the field, so fill both before sending.
`epics gates review` reads that schema for the file's phase and checks the file
before it sends it. A missing or unknown `phase` is refused first. Each fault
prints as `<field path>: <rule>`, such as `scope_implemented: required` or
`findings[0].severity: must be one of material, note`, and nothing is sent. A
file that passes is sent unchanged; the server still checks coverage, reviewer
independence and the Epic's state. On a server without the schema route the
command prints `The server has no review schema route; it is older than this
CLI. The file is sent unchecked.` once and sends the file; any other failure
of the schema read sends nothing and exits non-zero.

A decision definition stores its question once; answers reference its
existing decision ID and retain answer/source. No review uploads a presentation.
A single `epics gates declare-decision` prints the stored record: the decision ID
is its `content.id`, not its top-level `id`. Add it to
`plan.verification.decisions` and save the plan before you record the answer.
Give each declared question a one-line title that names the choice (`title`, 1 to
120 characters, no control character), and its alternatives in `options`, with
the recommended one marked: 2 to 6 `{"key","text","recommended"}` objects, each
key a string of 1 to 8 ASCII letters or digits, unique and case-sensitive, each
text a string of 1 to 1000 characters that is not blank, `recommended` optional
and true on at most one. The background stays in the
question text. Any other shape is refused with `invalid_human_decision` and
nothing is written; the refusal names the field and what to fix in it, and
`epics gates declare-decision --help` shows each field's rule with an example
refusal. The answer stays free text.
`epics gates declare-decision` and `epics gates decision` also take a batch,
`{"items":[...]}` of the single objects: 1 to 200 distinct items, written in
input order in one call, all or nothing. A batch declare returns
`{"items":[{"index","id","question","title","options","addressee"}]}`, where each
item's `id` is a decision ID, with `title` null
and `options` empty for a question declared without them, and `addressee {id, name}`
only for an item that names one. A refused batch writes nothing and names the
item: `<code> — item <index> (<identity>) — <field>: <message>`, the `<field>:`
part only when the refusal names one. `<index>` counts from 0, so item 1 is the
second question. A refused single declare-decision reads
`<code> — <field>: <message>`.
An answer for a decision declared in this planning cycle that the saved plan
does not list is refused with `decision_not_in_plan`: add its ID to
`plan.verification.decisions`, save the plan with `epics plan save`, then
answer it. A refused single answer reads `<code> — <message>` (Epic 626). A
decision of an earlier planning cycle is refused with
`decision_from_previous_cycle`. After a return to planning the review bundle
lists, under `review.previous_decision_definitions`, the earlier definition
(`id`, `title`, `question`, `options`, `declared_at`, `planning_cycle:
"previous"`) of each listed decision that was not carried; it does not count
for any gate, so declare its question again and save the new ID in the plan.

For Epics with saved baselines, return to planning discards pending results for the withdrawn approval. The server keeps accepted results even when the approved meaning differs from its published meaning. Unchanged criterion proof remains current for the published revision. After a new plan review and implementation approval, retest every required TestCase for each active criterion.

Approval and return requests contain reason and optional actor attribution.
The server checks eligible current database state under its existing locks.
They upload no plan, presentation, hash or token. A preview does not certify that
a previously rendered screen stayed unchanged. Independent review applicability
comes from changes, existing revisions and server ordering; formatting
alone is not a semantic change. Unknown applicability blocks.

Implementation approval reserves the selected requirements for the Epic and freezes the active
plan. Start building to acquire personal write locks. Submission requires current completion-review readiness. Completion
publishes accepted requirement content, criteria and trace meaning atomically,
releases ownership and records approval attribution. Repeating terminal completion
publishes once. Return to implementation uses current authorization/lifecycle and
works when completion readiness fails. Return to planning withdraws approval and
starts a new planning cycle. Decisions listed with `--carry-decision` retain
their answers. The next approval requires fresh results for every required
criterion and TestCase pair. Human implementation and
completion decisions remain separate.
No command merges or deploys. Read state and audit after an uncertain response.

`epics gates presentation` also lists `changes_since_approval` and
`assumed_defaults`. The first holds each change since the approval to the
planning contexts of the Epic's Release and Initiative: an opening for change
with who opened it and the reason, an edit, a lock, or a move of the Epic that
changes which planning context it reads. The second holds the assumed defaults
still routed to the Epic, which no person has accepted or rejected yet. Neither
blocks completion. The agent reads both before building and presents both at
completion review.

History exposes surviving decisions and accepted facts. Copied plans, raw output,
executed procedure snapshots and nested historical presentations are removed.
There is no archive or reconstruction from current TestCase content.

### Record a done Epic's merge commit

```sh
modernpath epics record-merge <epic-id> --commit <sha>
modernpath epics record-merge <epic-id> --commit <sha> --agent <agent-name> --json
```

Under a Modernization Release, the Proof tab reads a kept or changed legacy
requirement's proof from runs of the modernized system captured after the
change (Epic 336). For that the merge commit of the last pull request that
carried the change is recorded once that pull request is merged, on the done
Epic, before the run that proves the kept or changed requirements is captured
with `modernization record`: until it is recorded, no captured run counts for
the requirements the Epic takes or reaches, and after that a run counts when
its commit is that merge commit or the chain of commits its capture carries
reaches it. Recording it again replaces it. Any authorized workspace member
records it, and only on a DONE Epic.

`--commit` is the full 40- or 64-character commit id, which the server stores
in lower case; `--agent` names the coding agent, as the `epics plan` writes do.
The command prints the recorded commit and the commit it replaced, or the
server's sentence when the Epic is not DONE (`invalid_lifecycle_state`) or the
commit is not a full id (`invalid_merge_commit`). `epics plan show` gives the
Epic's `merge_commit_sha` and `merge_commit_recorded_at`, null until a
recording, and `epics plan history` lists each recording with the commit it
replaced. The Release read's `chain_stops` lists the recorded merge commits,
so `modernization record` walks a run's commits back to them.

### Read requirements, test cases, traces and evidence

Read a requirement by display reference, or by UUID and kind. Use
`--fields` or `--full` to include stored criteria, trace detail, or its current
delivery Releases and retained completion history:

```sh
modernpath requirements get UR-6-0 --fields title,description
modernpath requirements get <uuid> --kind user --full
modernpath requirements get <uuid> --kind system --fields title,criteria
modernpath requirements get SR-6-0 --fields delivery_releases,retained_releases
modernpath traces list --entity-type user_requirement --entity-id <uuid>
modernpath test-cases list
modernpath test-cases get <uuid>
```

Trace entity types use the stored names: `user_requirement`,
`system_requirement`, `test_case`, `system_document`, `source_file`,
`file_analysis`, `subsystem`, `epic`, `criterion`, `criterion_test_result`, or
`modernization_test_result`. Without `--entity-id`, `traces list` reads the
traces of every entity of the type, one page per request. It lists active
traces; `--status stale` lists the stale traces and `--status all` lists active
and stale traces, never a deleted one. `--status deleted` lists the deleted
traces only, also one whose other end is gone, such as a trace that holds the
endpoints of a build record; an older server refuses it. Each row
is `id`, `source`, `relation` and `target`, in the text output and with
`--json`; `id` is the id of the trace as the server returned it, and each text
line starts with `id=`. For a source file, the text shows the stored repository
and path, for example `target=source_file:app/lib/x.ex`. Use `--json` to keep
the file ID alongside `repository_key`, `path` and `label`. Older servers and
files that cannot be resolved in the bound System return only the type and ID.
Trace reads are filtered to the System bound to the checkout. Requirement and test-case detail reads
also verify the entity belongs to that System. `traces list
--relation` takes `implements`, `verifies`, `derives`, `relates` or
`modernizes`; a `modernizes` trace's target is a legacy requirement in another
System, and a requirement's detail gives each trace's other requirement end
its System id and name.

For a Trace audit, read each in-scope requirement with criteria, then enumerate
its Traces and those touching its criteria. Use `--json` and follow every
returned cursor with `--cursor`; an initial page is not the complete set.
Inspect each source/relation/target tuple and read its connected records with
the supported requirement, document, test-case and evidence commands. Open the
referenced code and assertions. Check endpoint kind and System, relationship
meaning, criterion coverage and the actual test observation. A valid Trace is
not proof that a document supports intent, code implements it or a test passed.
Handle unsupported endpoint reads under the System-name rule in the delivery
loop reference: tooling backlog items only when the bound System name contains
`modernpath` (case-insensitive). Create these reports with
`modernpath backlog create --file <report.json> --focus` so the reporter starts
watching the record in the same operation. If watching fails, creation rolls back. Create no missing-capability reports or backlog items
for other Systems. Never query private transport. During planning assess intended targets; during verification and
completion assess current criterion outcomes and scoped Traces.

TestCases retain UUID, tenant/System, title, existing revision, approval
attribution, deletion and server timestamps. Create with `{"title":"Access check"}`;
update with the same title-only shape. The CLI supplies the bound System. Reads
use UUIDs and title; lists search UUID/title and order by UUID or title.
Procedure, preconditions, runner/selector, authority, embeddings, descriptive body,
status and TC-number references are removed. A title change advances the existing
revision; that change does not invalidate proof.

```sh
modernpath test-cases create --file test-case.json
modernpath test-cases update <uuid> --file test-case-update.json
modernpath test-cases get <uuid> --full --json
modernpath evidence latest --target-type criterion --target-id <criterion-uuid> --json
```

To link an existing TestCase to the source file implementing its test, including
for a new small-change test, write `test-source.json` with a trace-only request:

```json
{"requirements":[],"traces":[{"source_type":"test_case","source_id":"<test-case-uuid>","target_type":"source_file","repository_key":"<repository-key>","path":"test/example_test.exs","link_kind":"verifies"}]}
```

Run `modernpath reverse-engineer record --file test-source.json`, then read it
back with `modernpath traces list --entity-type test_case --entity-id <test-case-uuid>`.
Recording the trace does not accept or publish a requirement. Use an actual
scoped TestCase and source path.

Current results and typed relationships remain inspectable
through these existing identities. Historical definitions and raw output are not
retained or reconstructed. See [Verification evidence](#verification-evidence).

### Other lists, content reads and operational output

The same terse output contract applies across the command surface:

| Commands | Discovery and detail |
|---|---|
| `test-cases list`, `get` | UUID, title and revision. `get` and `update` use UUIDs. Lists search UUID/title with `--query` and sort with `--order id|title`. |
| `traces list` | Requires an entity type; the entity ID is optional. Supports relation and status filtering and server continuation. Each row gives the trace id, the relation and both endpoints. |
| `evidence latest` | Bounded server queries support criterion, requirement, TestCase, outcome and time filters. Each row is current proof for one criterion and TestCase. |
| `read-doc` without `--id` | Paged metadata discovery with query, tier, angle and ordering. Select content through a direct ID read. |
| `system-docs list`, `get` | Metadata lists support query, type, order and continuation. `get` summarizes by default; select content with `--fields` or `--full`. |
| `search`, `requirements search`, `epics search` | Bounded ranked hits, compact by default, with `--fields`, `--full` and `--json`. |

Paged inventories default to 20 items, maximum 200, with `--limit` and
`--cursor`. JSON uses `{"items":[...],"next_cursor":null}`. Cursors are opaque
and bound to the query scope; continue with the same filters and order.
`--help` lists each command's supported filters and selectable fields.

`status`, `auth status`, `env` and `env test` return concise summaries and
support `--fields`, `--full` and `--json`. `auth status` inspects local session
state without starting login. `env test` uses an explicit `--api-url` when
provided. A missing workspace or failed connection returns nonzero.

Docs operations, import, scan, hook setup, install, focus, initialization and
project creation return structured results. Their size varies: for example, `scan
--json` includes findings, `docs preview --json` returns the preview data, and
`hooks doctor --json` includes diagnostic detail. Progress and warnings remain
on stderr; stdout contains the result. Receipt `url` fields contain only URLs; notes about
a missing advertised app address go to stderr. JSON commands do not enter interactive
prompts: provide required selectors and explicit `--yes` for operations that
require confirmation. `init --json` needs an explicit System selector unless
already bound; `new --json` needs explicit creation inputs and `--yes`.

Full file and document reads, `ask` answers and explicit exports such as
`system-docs pull` intentionally return content.
`dev setup codex` currently requires manual MCP configuration and returns an
actionable error; it does not claim to have written a config.
`dev run` forwards child-process output and rejects `--json`; its child owns
the output format. Read commands never ask interactive questions.

`system-docs pull` preserves the server's document folder paths, so source
documents with the same basename remain separate. Receipts name the actual
written file, including `.content.txt` when only extracted content is available.
Encrypted-original failures remain errors.

A completed data-model scan can legitimately report zero domains when the
repository has no schema entities. That empty model is persisted and exportable.
If no scan artifact exists yet, use `analysis start --wait`, or
`analysis reanalyze <repository-id> --wait` for an already analyzed repository.
`analysis status` identifies the bound repository.

### Diagnose a connection

Start with the active environment, binding and authentication status:

```sh
modernpath env
modernpath status
modernpath auth status
modernpath hooks doctor
```

Common repairs:

| Symptom | Repair |
|---|---|
| Authentication is absent or the server rejects the session | Run `modernpath auth` against the intended server. |
| Knowledge Core content is old | Run `modernpath docs sync`. |
| The repository is not bound to the intended system | Run `modernpath init` and select the system. |
| Hooks use an unexpected or stale binary | Run `modernpath hooks doctor`, update the binary it identifies, and reinstall hooks if directed. |

Use `modernpath <command> --help` for current flags and subcommands.

## Technical Description

### Connection model

The CLI and browser UI are separate clients of the same server. A repository
binding records the API URL and system ID; authentication supplies the
workspace identity. The server verifies that the selected system belongs to
the authenticated workspace.

### Authentication and credentials

`modernpath auth` resolves the server in this order: global `--api-url`,
`auth --local`, `auth --test`, the current repository binding, then production
(`https://api.modernpath.ai`). Browser sign-in uses OAuth authorization code
with PKCE. When a browser cannot reach the machine, the CLI uses the device
flow; `modernpath auth --device-flow` forces it.

`modernpath auth status` reports the stored credential, workspace, server and
bound system, expiry, and (unless `--offline` is used) whether the server still
accepts it. `auth.json` is stored under `.modernpath/` with mode `0600`; the CLI
protects it through the repository's `.modernpath/.gitignore`. Use this command
to check authentication rather than reading the credential file directly.

### Repository-local state

The nearest `.modernpath/` directory at or above the working directory is the
active binding. It contains the server and system binding, workspace
credential, and downloaded Knowledge Core export. The export is a cache that
can be refreshed with `modernpath docs sync`. The generated
`.modernpath/cli-reference.md` is the command reference for the installed
binary and can be refreshed with `modernpath install`.

### Environment behavior

The named environments are URL aliases:

| Name | URL |
|---|---|
| `production` | `https://api.modernpath.ai` (cloud, default) |
| `test` | `https://api.workload.test-plat.modernpath.ai` (cloud test-plat) |
| `local` | `http://localhost:4000` |
| `custom` | User-supplied URL |

`modernpath env --set` switches the API binding and restores a credential
associated with the target identity provider when one is available. A custom
URL without a known provider keeps the active credential and reports that fact.

### Initialization and binding

`modernpath init` checks server health, lists systems visible to the signed-in
workspace, resolves a selected system, downloads its Knowledge Core export and
writes the local binding and ignore rules. Re-running `init` in a bound
workspace reports the binding `unchanged` and sends nothing, unless
`--system-id` or `--system` names a different system: then it rebinds the
current directory, keeps the previous export folder and reports `rebound` with
`previous_system_id` (and `previous_export` when that folder exists). The
same system named by id, or by name case-insensitively, is `unchanged`.
`--force` replaces the selected system's export folder and the binding in the
current directory.

`init`, `init workspace` and `install` refuse to run in a directory below an
already bound workspace (one under a root that holds `.modernpath/config.json`)
and name that root, so a nested workspace is never created by accident.
`init --force` is the deliberate nested binding. `install` is exempt in a
directory that holds a `.git` file (a linked worktree or submodule root),
whose process files are its own while a linked worktree's binding and
credential are the main checkout's; `init` there is refused without `--force`
as well, and a subdirectory of a linked worktree is refused for both.
`install --check` and `install --dry-run` write nothing and are never
refused.

### Knowledge Core synchronization

`modernpath docs sync` downloads and validates the latest export for the bound
system, replaces the local export and updates its server-generated sync time.
`modernpath docs push` uploads edited documentation. Both commands operate on
document exports.

The export normally lives under `.modernpath/<system-slug>/`; reserved names
use `.modernpath/docs/<system-slug>/`. After syncing, use `rg` and `cat` to
read exported documents locally. `modernpath search` and `modernpath ask` remain
available for API-backed discovery.

### Coding-agent and MCP setup

`modernpath dev setup <tool>` writes the connected server's MCP address for
OpenCode, Cursor or Claude Code: `https://<api-host>/api/ex/mcp` on a platform
API host, the local gateway's `http://127.0.0.1:4123/api/ex/mcp` for a local
core on `:4000`, `<api_url>/api/mcp` elsewhere. The address is the same for
every workspace and setup works whether or not the CLI is signed in: the
coding agent signs in at ZITADEL itself, and its sign-in names the workspace.
Codex needs the address configured by hand. For Claude Code, setup also
writes the client id of the MCP assistant app (`oauth.clientId`) on the test
platform and on the local stack, where it adds the mock's fixed
`oauth.callbackPort`. Production has no assistant app yet. See
`../../docs/guides/connect-claude-code.md`.
Verify the connection in your coding agent before using its tools.

### Command surface

Run each command's `--help` for the current flags and registered children.
`modernpath install` renders the same help, every input file's shape, the
phase-to-command map of the delivery loop and the refusal glossary into
`.modernpath/cli-reference.md`, the reference the installed rdd skills name.

| Area | Commands |
|---|---|
| Connection | `auth`, `init`, `env`, `status` |
| Watching work | `focus` |
| Knowledge | `search`, `ask`, `context`, `read-doc`, `read-file`, `docs`, `system-docs`, `datamodel` |
| Source and analysis | `import`, `source`, `analysis`, `scan`, `github` |
| requirements | `requirements create`, `requirements update`, `requirements list`, `requirements search`, `requirements get`, `requirements obsolete`, `requirements set-context`, `requirements contexts` |
| Epic records | `epics list`, `epics get`, `epics create`, `epics update`, `epics search` |
| Roadmap | `roadmap show`, `roadmap verify`, `roadmap status-diagnostics`, `roadmap selection`, `roadmap apply`, `roadmap recording`, `roadmap proof`, `roadmap accept-lower-level`, `roadmap open-for-change` |
| Epic plans and their history | `epics plan show/save/approve-implementation/submit-review/approve-completion/return-to-implementation/history`, `epics record-merge` |
| Requirement traces and test records | `traces list`, `test-cases list/get/create/update` |
| Evidence observations | `evidence record/latest/runs` |
| Reverse engineering | `reverse-engineer schema/check/record/review/accept` |
| Release acceptance (not RDD evidence) | `acceptance specs list/create/update/retire/refresh`, `acceptance report open/get/record/sign-off/reject`, `acceptance release` |
| Agent integration | `install`, `hooks` |
| Development | `dev run`, `dev setup`, `dev list`, `dev review` |

`dev review` inspects the current Git diff.

`modernpath reverse-engineer record --file <JSON|->` sends requirements,
and their traces to the bound system in one request.
Before constructing input, query the server's current JSON Schema:

```sh
modernpath reverse-engineer schema > recording-schema.json
```

Use that schema for requirement content, criteria and trace endpoints. The
command reads the authenticated bound System and prints the schema directly;
failed reads report an error rather than falling back to a copied model. This
requires a server version that exposes recording schema discovery.
New requirements are recorded as `PROPOSED` in the bound System's Base release.
The server creates Base if needed within the recording transaction.

Give every new requirement a context from the System's list of contexts
(`modernpath requirements contexts`), also one given by a client UUID. Give a
listed code and leave `context_name` out, and the requirement takes the name
the list gives it; give a new code only when no listed context fits, with a
name that no listed context has (the code is its name when `context_name` is
left out). A requirement sent with no context, or a blank one, and no name is
recorded without a context and counted as Unclassified. The server checks the
requirements of one request in order, so a later one in a code an earlier one
introduced takes its name. It refuses with 422 and writes nothing for a listed
code with another name (`context_name_mismatch`), a code that differs from a
listed code only in letter case (`context_code_conflict`), a name another
context has or its requirements carry (`context_name_conflict`), and a
`context_name` without a context, a value with spaces before or after it, a
blank name with a context, the code `—` or `Unclassified` (`invalid_context`).
The refusal names the requirement's position in the file, counted from 0, its
title and the listed value when it has one. A requirement reused by id keeps
its stored context; there a blank context counts as null, and so does a blank
`context_name` beside no context, and a null `context_name` matches the stored
name. Reused requirements retain their existing release assignments. The command reads the
supplied JSON and posts it directly; it does not inspect a repository checkout
or require a run, content digest or proof report.

Each requirement entry may carry `what_it_has`: what the requirement has, as
the code shows it, a list of `interface` (its behaviour is seen in requests
and responses, messages or jobs at the system's boundary), `stored_data` (it
creates, changes or deletes data the system keeps) and `screen` (a person
sees or uses it on a screen); an empty list means none of these. Leave the key
out to record nothing; null and any other value are refused
(`invalid_what_it_has`). It is current metadata, not content: on a requirement
the System holds, a reference entry `{kind, id, what_it_has}` with a different
value replaces the stored one without a new revision, with one `updated`
audit event, DONE requirements included; the same value again writes nothing.
The server refuses with 409 a different value for a requirement in progress
or in review (`requirement_in_progress`) or held by active Epic work
(`requirement_owned`), and with 422 one for a deleted requirement
(`requirement_deleted`), naming the entry's position, kind and id; the request
writes nothing. The receipt lists `what_it_has` as the server returns it,
null when nothing is recorded, and `requirements get --full` shows it.

A sweep stages one JSON file per group of requirements. Check the staged files
offline, then record the folder in one call. To add what requirements already
recorded have, stage the reference entries in a new staged file of such
entries under their stored ids, never by editing a recorded file and never
with new UUIDs:

```sh
modernpath reverse-engineer check --dir groups --repo app=services/app
modernpath reverse-engineer record --dir groups
```

`check` needs no sign-in. It fails on missing or conflicting UUIDs, repeated
statements, shared criterion templates, missing or catch-all actors and fields
the server refuses, and warns on user requirements no system requirement
serves; `check` also fails on a `what_it_has` value the server refuses
(`what-it-has`). With `--repo key=dir` it counts the tracked files below `dir` as
linked, excluded (`--exclude`) or unresolved; coverage never changes the exit
code. `--self-test` proves every check on an embedded known-bad set. The store
does not enforce the check.

`record --dir` sends one request per file in lexical order. After a success it
keeps the file's copy and receipt in `groups/recorded/`; a content refusal
(422, 409 or a local input error) is noted in `recorded/<name>.refused` and the
next file is sent. Any other failure stops the run before the next file with a
`stopped_reason`: `sign-in`, `permission`, `server-request` (another 4xx),
`server` (5xx), `unknown-outcome` (a reply with no data), `rate-limit` (exit
75), `connection`, `binding`, `local-write` or `local-read`; rerun to resume. A
rerun skips recorded and unchanged refused files (`--retry-refused` resends
those) and counts the refusals that still stand, and reports a recorded file
that changed. The folder is not
atomic, only each file's request, and the store stays the authority.

Check current verification before running tests:

```sh
modernpath reverse-engineer review --file selection.json --json
```

The selection is `{"requirements":[{"kind":"system_requirement","id":"<UUID>"}]}`;
`user_requirement` is also supported. The read returns `system_id`, `eligible`,
`problems`, `requirements`, `test_cases` and current `evidence`. Criterion checks
name required TestCases and result IDs. Every required test needs a passing result
linked to that criterion and a scoped source Trace. Independently recorded results
combine; a shared test has a separate current result for each criterion.

Reuse current passing proof when complete. Otherwise execute the required test and
record its actual outcome for the criterion. Test and requirement revisions do
not determine applicability. Missing, failing or incomplete proof blocks acceptance.

After explicit human acceptance, send the selection and decision:

```json
{
  "requirements": [{"kind": "system_requirement", "id": "<UUID>"}],
  "source": "USER:2026-10-24",
  "reason": "Observed behavior and passing results are accepted"
}
```

```sh
modernpath reverse-engineer accept --file acceptance.json --json
```

The server validates current database state under locks, marks requirements DONE
and increments their versions atomically. Accepted versions retain content,
criteria, structural traces and selected result IDs without copied executions or
unrelated old result traces. The receipt includes resulting revisions, version
IDs and approval attribution. Repeating acceptance returns the existing version.
Already DONE requirements completed through an Epic or legacy path return
`result: "skipped"` with their unchanged revision and no version body.
Human acceptance remains separate from verification; no review body is uploaded.

### Backlog discoveries

`modernpath backlog create --file discovery.json --json` adds an attributed
`OPEN` record to the bound System. Use `--file -` for stdin. Input requires
`title`; optional `kind` is `backlog` (default), `gap`, `tooling` or `assumption`.
Gaps require `gap_kind` of `capability`, `specification` or `difference`. A record of kind
`assumption` holds an assumed default: an answer the agent chose during a build
for a question nobody had answered. Its `title` is the default and its
`observation` is the question the default answers. The command refuses an
assumption without a question before it sends anything, and the server gives it
the reference `Assumed default <n>`. Use
`modernpath backlog create --help` for content fields and examples.
Add `--focus` to start watching the record when you create it.
If watching fails, creation rolls back. Automatic
issue reports in ModernPath Systems must use `--focus`.
Read back with `modernpath backlog list --json` and
`modernpath backlog get <uuid> --full --json`. `backlog get` also takes the
record's display number (`backlog get 1936`) or display reference
(`backlog get "Tooling 1936"`) and checks that the answer has that
`display_number` (Epic 627); a server that reads Backlog records by UUID only
says so. Any other value goes to the server, and its refusal prints as served. List output supports `--limit`
and `--offset`; detail output supports `--fields` or `--full`. With neither,
`backlog get` prints the record's `id`, `display_ref`, `system_id`, `kind`,
`title` and `disposition`, and for a difference (a gap of `gap_kind`
`difference`) also its `gap_kind` and `difference`, the object of its fields
as the server serves it, so one recorded as a defect shows
`changes_stored_values` true. Each served
`links` entry names its target: `title`, `display_ref` (requirements and test
cases) and `available` (false for a deleted target). Text output prints a
routing or closure target's title after the disposition, as
`ROUTED to 288 — <Epic title>`; `--json` serves the disposition as stored.

Route or close a discovery with
`modernpath backlog update <uuid> --file resolution.json --json`.
The JSON object accepts only `notes_md`, `disposition`, `disposition_ref`,
`initiative_id` and `candidate_route`;
omitted fields are preserved. Notes replace existing notes, and an empty reference
clears the reference, except on an assumed default after its first routing. For
example:

```json
{"disposition":"CLOSED by PR:972","disposition_ref":"PR:972","notes_md":"Verified the merged fix."}
```

`ROUTED to <id>` must name an Epic of the bound System by integer id (an
`EPIC-`, `EPIC:` or `Epic ` prefix is tolerated, in any letter case) or a user
or system requirement by UUID; the server writes the `routed_to` link with the
record and refuses any other target with 422. `CLOSED by <id>` writes a `closed_by` link when the id names an Epic,
requirement or test case of the System and keeps any other reference, such as a
pull-request number, as text. A record routed to an Epic is listed by
`modernpath epics get <id> --fields backlog --json` (also under `--full`).
The server preserves the original raiser and records the authenticated update
actor and time in metadata. The answer holds the stored record and counts as
its read-back.
This changes the backlog disposition, not an Epic approval or completion.
Requires a server with the Backlog PATCH endpoint; older servers refuse the write.

An assumed default is routed once to the Epic being built: its first routing,
from `OPEN` to `ROUTED to <epic id>` while it has no `disposition_ref`, needs no
source. Every change of an assumed default's disposition but its first routing
needs a `USER:` source: after `with` for `ACCEPTED with` and `REJECTED with`, as
in `ACCEPTED with USER:<the person's words>`, and in the same file's
`disposition_ref` for `CLOSED by`, `DEFERRED`, `OPEN` and `ROUTED to`. A source
stored by an earlier change does not count. After its first routing an assumed
default's `disposition_ref` changes only to a `USER:` source, so an empty value no
longer clears it. Without a source the server refuses the whole update, notes
included, and `backlog update` prints the refusal as it is. The server can only
check that a `USER:` source is there, so an agent writes one only from the
person's own words, never from a template. After completion approval the agent
closes each backlog, gap or tooling record routed to the Epic with
`CLOSED by <epic id>`; an assumed default is never closed by the Epic.

A difference is a gap of `gap_kind` `difference`: a place where the new system
behaves differently from the legacy system it replaces, on a kept or changed
legacy requirement of an Initiative. `backlog create` sends its fields under
`metadata.difference`, as the server stores them:

```json
{"kind": "gap", "gap_kind": "difference", "title": "Retries stop after three",
 "metadata": {"difference": {
   "legacy_requirement": {"kind": "user_requirement", "id": "<uuid>"},
   "what_changed": "Retries stop after three attempts instead of five",
   "evidence": "The replay of the capture fails on the fourth retry",
   "requirement": {"kind": "user_requirement", "id": "<uuid>"},
   "accepting_accepts": "Partners see a failed delivery after three attempts",
   "risk": "A partner that relied on five attempts loses messages"}}}
```

`legacy_requirement`, `what_changed` and `evidence` are required;
`requirement` (the new requirement, `user_requirement` or
`system_requirement` like the legacy one), `accepting_accepts` (what accepting
it accepts) and `risk` are given when known. `legacy_answer` and `new_answer`
are optional: both Systems' answers, each `{"commit", "text"}` with a commit of
7 to 64 hexadecimal characters and a text of 1 to 2,000 characters, which the
Proof tab shows side by side; an agent adds them when a replay or test shows
both Systems' outputs, and evidence alone stays the normal case. Before it
sends anything the command refuses an answer of another shape, a difference
without one of the three, and one that sets `classification`,
`changes_stored_values` or `accepted_words`: a person sets the classification
(`introduced`, `legacy`, `not_defect` or `unclassified`; a new difference is
`unclassified`) and whether it changes stored values with Decide on the
Initiative's Proof tab. A top-level `difference` key is an
unsupported field. The server refuses a difference whose legacy requirement no
keep or change decision of an Initiative of the System names. The record is
served with a `difference` key that carries its fields, its legacy requirement
and new requirement with their short references and titles, its Initiative,
its state (`open`, `deferred`, `routed`, `accepted` or `closed`) and, once
accepted, who accepted it and their words.

A difference is resolved only by a fix or by a person's acceptance by name. A
person accepts a difference by name on the Initiative's Proof tab, and the
agent never does: `backlog update` reads the record first only when the
disposition it would send starts with `ACCEPTED with`, and for a difference it
refuses to send it; every other disposition is sent without that read. It
never sends a `difference` object, because only the Proof tab's decision panel, a
person's act, sets a difference's classification and `changes_stored_values`;
a difference that changes stored values or fails a write is fixed as a defect,
never accepted. Close a difference by the done Epic that fixed it,
`CLOSED by <epic id>`, or by the merged pull request that fixed it,
`CLOSED by PR #<number>` or `CLOSED by <the pull request's address>`. The
server refuses `CLOSED by` an Epic that is not done or belongs to another
System, a requirement, a test case or any other text, `PR:976` included, and
every `REJECTED with`; `OPEN`, `DEFERRED` and `ROUTED to` an Epic or
requirement of the System work as for any record. The example
`CLOSED by PR:972` above is for other records. `modernpath roadmap proof`
lists an Initiative's differences with their references, which a mask added
to a replay after its first failing run cites.

### Initiatives

An Initiative is a roadmap line of the bound System; API fields keep the name
`line`. Every command works on the bound System and sends it as `system_id`
(a query on reads, a body field on writes); an Initiative of another System or
an archived one answers `not_found`. A non-UUID Initiative ID fails before any
request.

### Planning images

Use `modernpath epics images` with an Epic ID or `modernpath initiative images`
with an Initiative UUID in the bound System.

| Command suffix | Result |
| --- | --- |
| `list <owner-id>` | Prints the image IDs, names, types, sizes and upload times as JSON. |
| `download <owner-id> <image-uuid> --output <path>` | Saves the image to a new local file. |
| `upload <owner-id> <file> --request-id <uuid>` | Uploads a PNG or JPEG of up to 20 MB and returns its metadata as JSON. Generate a new UUID for a new upload, and reuse it when retrying the same upload. |
| `remove <owner-id> <image-uuid>` | Removes the image from that owner. |

The same permissions and lifecycle rules apply as in the web app. Epic image
edits require a Proposed Epic. An actual image change can make a plan review
outdated.

### Initiative records

- `modernpath initiative list [--json]` lists the bound System's Initiatives in
  one read. The stages match `roadmap show`, from Draft, Proposed, In planning,
  Ready for implementation, In progress and In review to Built, Accepted with
  what remains, and Done. After ID, text, release, horizon and stage comes a short count,
  for example `3 of 11 Epics done  2 Backlog items not routed`. It reads
  `No Epics yet` at zero and omits the Backlog count when zero. Older servers
  show only the stage after the horizon. `--json` prints the served list.
- `modernpath initiative get <initiative-uuid> [--json]` prints one Initiative
  with its work and sources, read from the same list, its stage on its own line
  as `initiative list` shows it and each work item with its progress code. An
  ID not in the list fails with `Initiative <id> not found in System <n>`.
- `modernpath initiative create --file initiative.json [--json]` creates an
  Initiative. The object takes `text` (required), `horizon`, `release_id`,
  `goal_label`, `line_type`, `source` and `notes`; any other field is refused
  before the workspace loads (`--file field <name> is not allowed`).
- `modernpath initiative propose <initiative-uuid> [--json]` proposes a Draft
  Initiative once it has a counting Epic. It prints
  `Pay in one step is Proposed. Its planning context is locked.` for an
  Initiative called Pay in one step. JSON carries the returned Initiative
  including `proposed_at`. A refusal prints the server code and exits nonzero,
  for example `initiative_has_no_epic`, `initiative_not_draft` or
  `default_initiative_protected`. Use `roadmap open-for-change` to replan.
- `modernpath initiative link <initiative-uuid> --epic <id>` links an Epic.
  An Epic belongs to one live Initiative. A second placement returns
  `already_on_roadmap` with the Epic ID. Different Epics can share requirements.
- `modernpath initiative unlink <initiative-uuid> --epic <id>` removes an extra
  Epic link. The primary Epic stays in place (`own_link`).

The legacy `--requirement` flags remain available for older servers. Current
servers reject direct placement with `initiative_requirement_link`. Select the
requirement in an Epic plan or follow a standalone change in Additional work.

#### Initiative rounds

A round is the explicit list of the Initiative's Epics that one command names
with `--epics <id,id>`: at most 10 distinct Epic IDs (else `--epics must list 1 to 10 distinct
Epic IDs`), each linked to the Initiative and in its System. Nothing stores a round. A round command writes
each Epic's own records, all or nothing: the same records as the single-Epic
commands, in one transaction, so every record is written or none is. A plan
review whose file names `epic_ids` records reviews only for the Epics it names
and keeps the other Epics' reviews. A refusal of one Epic names it by index and
ID (`epic_gate_blocked — item 1 (Epic 7)`); a refusal of the whole file, such
as `round_review_invalid_selection`, names no Epic. The member who submits a round must hold every affected active requirement. Any one person may
approve a round's completion after taking over any locks held by another member.
Each Epic keeps its own approvals, reviews, gate checks and
completion, and can still be returned to planning or to implementation alone
with the single-Epic commands.

- `modernpath initiative review-bundle <initiative-uuid> --epics <ids> --phase <phase>`
  reads `{initiative: {line_id, title, system_id}, epic_ids, members}`: each
  Epic's review bundle, ordered by Epic ID.
- `modernpath initiative review <initiative-uuid> --file review.json` records
  one review of the round, sent unchanged: `phase` (`plan` or
  `implementation`), `reviewer_context`, `reason` and `members`, listing
  exactly the round: each Epic's `epic_id` and that Epic's `criteria`,
  `obligations`, `findings` and `scope_implemented`. Each review records
  `round: {line_id, epic_ids}`. For a plan review, the file's optional
  `epic_ids` names the Epics reviewed: at least every Epic with
  `review_needed` true in the round review bundle (`plan-ready` or
  `implementation` phase) and every Epic whose full review before approval is
  due. The write records a review for exactly those Epics and keeps the other
  Epics' latest reviews; without `epic_ids` it records for every Epic. It
  refuses `round_review_invalid_selection` (422: `epic_ids` empty, repeated,
  outside the round, or sent with an implementation review),
  `round_review_findings_not_recorded` (422: a finding on an Epic not named)
  and `round_review_selection_stale` (409: an Epic not named needs a review at
  the write, at its index). It answers
  `{items: [{index, epic_id, review_id}], recorded, kept}`: `items` lists only
  the Epics a review was recorded for, each with its index in the file's
  `members`; `recorded` and `kept` are Epic IDs, ascending, and a kept Epic
  has no item.
- `modernpath initiative check <initiative-uuid> --epics <ids> --phase <phase> [--git-sha <sha>]`
  records each Epic's own gate check and exits nonzero when any Epic is not
  ready. For a PROPOSED Epic at `plan-ready` or `implementation` it prints
  `plan reviews: <count> of 3 (<remaining> left)` (the report's
  `plan_reviews`), as `epics gates check` does. At `implementation`, an Epic
  whose latest plan review is not a current passed round review of this
  Initiative has the blocker `round_review_required`.
- `modernpath initiative approve-implementation <initiative-uuid> --epics <ids> --reason "USER:..." [--agent <slug>]`
  applies the human's one implementation approval to the round. It accepts
  each Epic's current passed round review of the same Initiative, from this
  round or an earlier one, and refuses any other Epic with
  `round_review_required` at its index. The three
  approval commands take `--agent` as the single commands do and answer
  `{line_id, items: [{index, epic_id, process_status}]}`; a blocked gate prints
  that Epic's gate report first.
- `modernpath initiative submit-review <initiative-uuid> --epics <ids> --reason <text>`
  submits every Epic for completion review.
- `modernpath initiative presentation <initiative-uuid> --epics <ids>` reads
  `{initiative, epic_ids, members: [{epic_id, presentation}], ready, review}`; `review.current` is true only when every
  Epic's latest implementation review was recorded on this Initiative for the
  same Epic list and is current by recorded changes.
- `modernpath initiative approve-completion <initiative-uuid> --epics <ids> --reason "USER:..."`
  applies the human's one completion approval to the round.

A round runs in one transaction bounded at two minutes. After an uncertain
answer, read the round review bundle before retrying; split a large round if
it times out. Membership refusals: `epic_not_in_initiative` (422) and
`member_outside_system` (409) at the Epic's index, `initiative_not_found` (404),
`round_too_large` and `duplicate_items` (422). Requires a server with the
Initiative round routes.

### Release acceptance

Release acceptance records what a human tester checked in a release. **It is
not RDD evidence**: it records no criterion result, and it
does not accept a requirement. Specs are test steps for a tester, not
acceptance criteria. The commands are not part of the delivery loop.

An initiative (roadmap line) has acceptance specs. A tester opens one
acceptance report for the initiative and a release, records one result per
live spec, and the report is signed off or rejected. Every command works on the
bound System and sends it as `system_id`; another System's initiative, spec,
report or release answers `not_found`.

For an initiative that replaces part of the legacy system the platform writes
the specs: one for each requirement that modernizes a kept or changed legacy
user requirement, which follows that requirement's revision. A signed-off
report that covers every such spec at its current revision is part of what
makes the initiative done, and a fail on such a spec raises a difference at
the sign-off, unless a difference that an earlier test of the same initiative
and release raised for it is still open, deferred or routed. The initiative is
accepted only when every such spec passed: a sign-off with a fail, blocked or
not_run on one leaves it not accepted until a new test, opened with
`--retest`, is signed off with every spec passed. An agent records results and
the sign-off only on the domain expert's word, with a `USER:` reference to
their decision.

- `modernpath acceptance specs list --line <uuid> --json` lists the live specs
  in order: `<uuid>  r<revision>  <requirement>  <title>`, where
  `<requirement>` is the short reference and revision of the requirement a
  spec the platform wrote follows (`UR-12-0 revision 2`, with
  `, now revision 3` when the requirement moved on), or a dash for a person's
  spec. `--json` carries `requirement_id`, `requirement_revision` and
  `requirement`, with its current `revision`, on each spec.
- `modernpath acceptance specs refresh --line <uuid> --json` writes the specs of
  an initiative that replaces part of the legacy system from the requirements
  that modernize its kept and changed legacy user requirements (in place, from
  those requirements themselves), raises a spec's revision when its
  requirement gets a new one, also with the same text, retires the spec of a
  requirement that no longer counts, and lists the live specs as `specs list`
  does. With nothing changed it writes nothing; under a closed Release it
  changes nothing.
- `modernpath acceptance specs create --line <uuid> --file spec.json --json`
  adds a spec at revision 1. The object takes `title` (required), `steps_md`
  and `expected_md`.
- `modernpath acceptance specs update <spec-uuid> --file spec.json --json`
  changes those fields; a change bumps the spec's revision. A spec the platform
  wrote is refused with `requirement_spec_read_only`, also by `retire`.
- `modernpath acceptance specs retire <spec-uuid> --json` retires a spec. It is
  kept with its results and is no longer required.
- `modernpath acceptance report open --line <uuid> [--file report.json] --json`
  opens the report. The object may name `release_id`, `environment` and
  `build_ref`; without `release_id` the initiative's effective release is used.
  When a live (draft or signed-off) report exists for the initiative and
  release, that report is returned. `--retest` asks for a new acceptance test
  when a spec moved since the sign-off or the signed-off report holds a
  `fail`, `blocked` or `not_run` result: the signed-off report becomes
  `superseded`, closed and never the live one, and a new draft opens whose
  `replaces_report_id` names it. While the signed-off report still covers
  every live spec at its current revision and holds none of these results the
  server refuses with `retest_not_needed`. For an initiative that replaces
  part of the legacy system the replaced report no longer meets its
  acceptance, so a done initiative is not done until the new report is signed
  off and covers it. A report read carries `covers_live_specs` and
  `replaces_report_id`.
- `modernpath acceptance report get <report-uuid> --json` reads a report with
  its results, `tester_name` and `signed_off_by_name`.
- `modernpath acceptance report record <report-uuid> --spec <spec-uuid> --file result.json --json`
  records `outcome` (`pass`, `fail`, `blocked` or `not_run`) and `notes_md`.
  The result stores the spec's current revision. On a spec the platform wrote,
  `fail`, `blocked` and `not_run` need `notes_md` (`notes_required`).
- `modernpath acceptance report sign-off <report-uuid> --source USER:<ref> [--note <text>] --json`
  signs the report off as the signed-in person. Every live spec needs a result
  for its current revision, and a `fail` or `blocked` result needs `--note`.
- `modernpath acceptance report reject <report-uuid> --note <text> --source USER:<ref> --json`
  rejects the report. Opening the report again creates a new draft.
- `modernpath acceptance release <release-id> --json` lists every initiative
  in the release with its report id and status (`none`, `draft`, `signed_off`
  or `rejected`). A superseded report is closed and never the live one.

Only a person signs off or rejects. `sign-off` and `reject` exit non-zero
before any request unless `--source USER:...` names the human decision; the
source is stored on the audit event. An agent may write specs, open reports and
record results. Fields the server sets (tester, status, sign-off, revision,
scope) are refused in `--file` before the workspace loads. A signed-off or
rejected report is closed: further results, sign-off or reject answer
`report_closed` (409). Rule refusals name their code: `results_missing`,
`sign_off_note_required`, `no_specs`, `invalid_order`, `release_required`,
`release_not_open`, `requirement_spec_read_only`, `notes_required` and
`retest_not_needed` (422), and the command prints the server's sentence beside
the code. Requires a server with the acceptance routes.

## Verification evidence

Record actual outcomes for one requirement criterion:

```json
{
  "criterion_id": "<criterion UUID>",
  "tests": [{"test_case_id": "<TestCase UUID>", "result": "pass"}]
}
```

Use `modernpath evidence record --file result.json`. A batch uses
`{"items":[<criterion update>, ...]}` with at most 50 criteria and 500 distinct
TestCases per criterion. The request is atomic. Each TestCase needs a verifies
Trace to the criterion and a scoped source Trace. Outcomes are `pass`, `fail`,
`error`, `skip` or `inconclusive`; distinguish failed assertions from setup errors.

Pending Epic and proposal writes return results and `traces: []`. Pending result
IDs can differ from published IDs. Publication preserves existing result IDs
and Traces. For each new pair, publication creates a result and links it to the
criterion and TestCase. Direct writes return both stored Traces for each result.
A later outcome replaces the earlier
outcome for that pair in the same scope, including a failure.
Identical retries preserve stored identities. Updates to one criterion
do not change another criterion, even when they share a TestCase. Read current
facts with `modernpath evidence latest`. No proof history, executed-version
comparison, raw output or separate project-check proof is stored. Verification
changes no requirement lifecycle; human acceptance and completion remain separate.

### Record a built Epic

One command records an Epic's implements traces
from the plan's requirements to the changed files, verifies traces from
TestCases to their test files, the plan's criterion outcomes read from the
test result files, and the build's assumed defaults, in one write:

```sh
modernpath epics build record <epic-id> --file build.json --dry-run
modernpath epics build record <epic-id> --file build.json
```

The build handoff names the commit and the files; paths are relative to the
repository root, and an unknown field is refused:

```json
{
  "epic_id": 427,
  "head": "<full checkout HEAD SHA>",
  "base": "<commit the build started from>",
  "repository_key": "<optional default key>",
  "results": [{"format": "go-test-json", "path": "results/go.json"},
              {"format": "trx", "path": "results/unit.trx"},
              {"format": "junit", "path": "results/vitest.xml", "root": "web"}],
  "requirements": [{"requirement_id": "<plan requirement UUID>", "paths": ["cart/cart.go"],
                    "unchanged_paths": ["lib/money.go"]}],
  "tests": [{"test_case_id": "<TestCase UUID>", "file": "tests/CartTests.cs",
             "names": ["Shop.Tests.CartTests.Totals"]}],
  "assumed_defaults": [{"title": "The cart holds at most 100 items", "observation": "How many items may the cart hold?"}],
  "excluded": [{"criterion_id": "<plan criterion UUID>", "reason": "The refund path is not built."}],
  "regression": [{"criterion_id": "<criterion UUID outside the plan>", "test_case_id": "<TestCase UUID>"}]
}
```

`unchanged_paths`, `excluded` and `regression` are optional:

- `unchanged_paths` lists files a requirement uses that the build did not
  change. Each gets an implements trace and no warning. A path the build
  changed belongs in `paths`.
- `excluded` lists plan criteria the build left partly built, each with a
  reason. Their outcomes are not sent. The server writes a gap record routed to
  the Epic and replaces the outcomes already stored for that criterion with
  `inconclusive`, also a stored `fail` or `error`. An earlier pass then no
  longer counts, and the Epic cannot complete until the criterion is proven
  again. This is the one outcome the command stores that no test run reported;
  the gap record and the audit event tell it from an observed outcome.
- `regression` lists TestCases the build reran for criteria of published
  requirements that no Epic owns. Their outcomes are matched like the plan's
  and stored as those criteria's current outcomes. No trace is sent for them,
  and a regression test file with uncommitted changes is refused. The server
  refuses a criterion that is in this plan, owned by active work, not published
  or OBSOLETE; one refused entry refuses the whole build record, so drop the
  entry and run again.

A test result takes its TestCase from a `test_case_id` trait or property, a
full TestCase UUID in the test name, or a full TestCase UUID on the line above
the test's declaration at HEAD (`// TestCase <uuid>` above `func TestX(`, a C#
`[Fact]` method, an ExUnit `test "name"` or a JavaScript `it("name"`); the
`tests` list covers other forms, and gives a pass only to the TestCase whose
file it comes from (for Go, whose package), when every test of that name in the
file has a result. When the result file does not say where a test is, the name
decides if no other test can claim it, and the output says "Matched by name
only". A TestCase with a listed result that does not count is not recorded as a
pass, and the output gives the reason; a failure that may be its own counts. A
listed pass that carries another TestCase's UUID is skipped. A
result that two tests of one file could have given, one of them with a UUID
comment, is refused: put the TestCase UUID in the test name. A TRX result names a C# test by the
`TestMethod` name of its test definition when it carries one, so an xUnit
`DisplayName` does not matter. Each criterion of the plan's verification takes
the outcome of its declared test and of every other test a `verifies` trace of
the plan links to it; one without a result is listed as not recorded. A server
without this change refuses the whole request with `trace_not_in_plan` or
`test_case_not_obligation` when the plan has such other tests. The completion gate also counts a `verifies` trace
that the store holds and the plan leaves out: record that outcome with
`evidence record`. A go package
that fails before its tests run is listed and records nothing; build failures
are attributed from Go 1.24 output. Capture `go test -json` from standard
output only (`go test -json ./... > results/go.json`): a line that is not JSON,
such as stderr mixed in with `2>&1`, makes the file unreadable. The command refuses, sending nothing, a
handoff for another Epic, a `head` that is not the checkout HEAD, a traced file
with uncommitted changes, a missing or unreadable result file and results for
more than 50 criteria. `--dry-run` prints the server's answer without writing;
`--json` prints it with the local lists; `--agent <slug>` names the agent. A
re-run of the same handoff keeps what is already written.

A recorded build answers `next_gate`, the `completion-review` readiness
`{epic_id, phase, ready, skills, blockers}` read after the build's writes. The
text output ends with `Next gate: <phase> · ready: <true|false>` and one
`- <code>: <message>` line per blocker; `--json` prints it as the server
answered. A dry run answers no `next_gate`, and neither does an older server.
The answer of `epics build record` holds the stored traces and results and
counts as their read-back; `next_gate` records no gate check.

An active `implements` trace of a requirement to the file, in either
direction, and an active trace of any link kind of a TestCase to its file are
kept. When a stale or deleted trace of the same System and link kind already
joins them in the same direction, and the approved plan's `remove_traces` does
not list it, the build record makes it active again, audits it and lists it as
`restored`; a dry run answers the same. An inactive trace in the other
direction does not block. Any other trace holding those endpoints in the same
direction refuses the build record with `trace_endpoints_held`; the printed
message names its id, link kind and status only when that trace belongs to the
same System, and a trace of another System is refused without being named.
Read a deleted holder with
`traces list --entity-type <type> [--entity-id <id>] --status deleted`, or an
active or stale one with `--status all`.

In a linked git worktree without its own `.modernpath` folder, store commands
use the main checkout's binding and credential, and `epics build record`
compares `head` with the worktree's HEAD. `docs sync`, `search`, `ask`,
`read-doc`, `read-file`, `status` and `prepare` still need a `.modernpath`
folder at or above the current directory.

### Modernization test history

Modernization test history is separate from current criterion proof. After a
test execution, capture its commit and actual outcomes in one request, scoped to
an open Modernization Release of the bound System:

```json
{
  "sha": "<full commit id>",
  "tests": [{
    "test_case_id": "<TestCase UUID>",
    "result": "pass",
    "criterion_ids": ["<criterion UUID>"]
  }]
}
```

```sh
modernpath modernization record --release-id <release-id> --file modernization-results.json
modernpath modernization record --release-id <release-id> --file legacy-results.json --legacy-checkout <legacy checkout>
modernpath modernization history --system-id <legacy-system-id>
```

The request records the run, its results, their criterion and TestCase Traces
and the run's commit chain atomically. Failed outcomes remain recorded. A
refused request stores none of the capture. A file holds the tests of one
System: the Release's legacy System's tests in the Release's scope or, onto a
new system, the tests of the Release's own System, each entry naming the
criteria its test case verifies (up to 500 test cases and 50 distinct criteria
per capture). A capture test case's entry names no criterion: its
`criterion_ids` is an empty list, its result relates to the test case and
verifies nothing, so it changes no proof and never takes a commit off the
Release's passing revisions. An entry without `criterion_ids`, or with a
criterion that is not a UUID, is refused before anything is sent. The server
refuses the whole file with `not_a_capture_test_case` when such an entry's
test case has a `verifies` trace or no `relates` trace to a legacy requirement
in the Release's scope, and with `invalid_verification_endpoint` when the file
mixes the two Systems' test cases or names a criterion of another System. The
command does not register an empty run or offer progress or finalization
steps. Reading or capturing this history does not change current
`CriterionTestResult` proof or ordinary readiness. The Release's reference
revision selects historical outcomes, and several runs can contribute results
at that commit.

**The commit chain.** Run the command in the git checkout that holds the
run's commit, and the capture carries the commit chain: the commit objects of
that commit and of its ancestors, exactly as git stores them, sent as
`commit_chain`, a list of `{"sha", "object"}` entries with the object in
base64, starting with the run's commit. The server checks every id by hashing
and keeps the chain beside the run, so the platform can later prove, without
the repository, that the run's commit contains a recorded merge commit. The
walk lists commits with `git rev-list --topo-order` from the run's commit, so
every parent is followed and no commit comes before its children, and reads
each object with `git cat-file --batch`. It stops once it has listed every
stop commit of the Release, which the Release read gives as `chain_stops` (in
place its reference revision, and the merge commits the Proof tab records), or
at 2,000 commits, or before the objects would pass 8,000,000 bytes, whichever
comes first; while a stop commit is still unlisted, the walk goes on past the
stop commits already listed. With no stop commit it goes on to the start of
the history or a limit. The command prints to standard error how many commits
it sent and how the walk ended: once every stop commit was listed, at the
start of the history, at a limit, or at the edge of a shallow checkout. Only
the last two leave the chain cut, which the capture records, and a cut chain
cannot prove a merge commit beyond its edge: record from a full-depth checkout
soon after the merge, not from a CI checkout of one commit, and set the
Release's reference revision as the full commit id in lower case so the walk
recognizes it.

In a checkout that holds the commit, the command refuses before it sends
anything a commit that is not given as its full 40- or 64-character
hexadecimal id, saying to give the full id (`git rev-parse HEAD`); it sends
the id in lower case. When that commit is the checkout's HEAD, it also refuses
uncommitted changes to tracked files: commit or stash them and run the tests
again, so the recorded outcomes are those of the commit's tree. From a folder
that is not a git checkout, or a checkout that does not hold the commit, as
when the legacy system's captures are recorded from the new system's folder,
the run carries no commit chain: the command says so, sends the file without
the `commit_chain` key, and the commit may be any text without spaces. A chain
that breaks a rule is refused by the server with `invalid_commit_chain` and
nothing is stored; the command builds the chain itself, so that refusal points
at an edited file or at damaged objects.

**The commit's details.** The capture also carries `commit_details`
`{"subject", "author", "committed_at"}`: the first line of the commit's
message, cut to 200 characters (code points), its author's name, cut to 255,
and its author date in strict ISO 8601 (`git log --format=%aI`). The command
reads them with git from the folder it runs in when that folder holds the
commit, else from the folder `--legacy-checkout` names. Onto a new system the
legacy System's results are recorded from a folder bound to the new system,
which does not hold the legacy commit, so give `--legacy-checkout` a checkout
of the legacy repository; the run then carries no commit chain, only the
details. With neither folder holding the commit, the run carries no commit
details and the command says so. A `--legacy-checkout` that is not a git
checkout is refused before anything is sent. A server that keeps no commit
details yet refuses the key with `invalid_modernization_results`; the command
then sends the capture once more without it and says the run was recorded
without them. Details that break the server's limits are refused with
`invalid_commit_details` and not sent again.

**The Proof Set of a modernization in place.** A Proof Set names the steps, such
as a test suite, that must stay green while a System is modernized in place. Each
Modernization Release in place has its own.

```sh
modernpath modernization proof-set set --release-id 12 --file proof-set.json --dry-run
modernpath modernization proof-set set --release-id 12 --file proof-set.json --agent claude-code
modernpath modernization proof-set show --release-id 12
modernpath modernization proof-set copy --release-id 13 --from-release 12
modernpath modernization proof-set delete --release-id 13
```

```json
{"steps": [
  {"key": "unit", "kind": "tests", "required": true,
   "description": "Unit tests of the invoice module",
   "how_to_run": {"script": "build/test.ps1",
                  "command": "pwsh build/test.ps1 -Configuration Release",
                  "needs": "Docker, and DB_PASSWORD in the environment"}}]}
```

The file holds the whole Proof Set, 1 to 20 steps in order. `kind` is `tests`,
or `comparison` with the `surface` `output`, `data` or `screen`: what the step
compares with the legacy system. A changed file is stored as the next version, the
same file changes nothing. `copy` takes the steps of
another Release of the System, not its baseline or its runs. `delete` removes a
Proof Set nobody confirmed. A step that a person confirmed in a baseline is taken
out, or gets another kind, only on a person's word
(`baseline_step_needs_person`): `--dry-run` names these steps, the exceptions that
end with them and a digest, and the write takes `--words`, `--reason`, `--agent`
and `--digest`. A confirmed step that the file makes optional still holds the close
until a person confirms a new baseline of it. Everyone in the
workspace can read a Proof Set: when a text looks like it holds a secret, `set`
prints `Warning: step <key>: <field> looks like it holds a secret` and still
sends it, so name an environment variable instead.

A step can also name its golden files, the saved expected outputs it compares with,
and its compare scripts:

```json
{"key": "invoices", "kind": "comparison", "surface": "output", "required": true,
 "golden_files": ["tests/invoices/expected", "tests/**/*.snap"],
 "compare_scripts": ["tools/compare.py"]}
```

Each list holds at most 20 paths from the top of the repository: a file, a folder with
everything below it, or a pattern with `*` inside a folder and `**` across folders.
The project decides where these files are. A name with a leading `/` or `:`, a `..`
folder or a backslash is refused (`invalid_proof_set`).

**What a step covers.** A step can state which requirements it checks:

```json
{"key": "unit", "kind": "tests", "required": true,
 "covers": [{"requirements": ["SR-12", "SR-13"], "tests": "Invoices.Totals."},
            {"contexts": ["billing"]}]}
```

An entry names `requirements`, `contexts` or both. A context stands for the kept
requirements that have it at the time of the read. With `tests` the entry covers with a
group of tests: those where the text starts the unit and name joined by a space or a dot,
or the name alone. Letter case counts. End the text with a separator, because
`Invoices.Total` also takes the tests of `Invoices.Totals`. Without `tests` the entry covers
with the whole step. A step has at most 50 entries, an entry 500 requirements and 50
contexts, and a text 1,000 characters.

`set` and `copy` name each step that covered something and covers nothing now, as a file
written before `covers` existed does, and what a step names that is not kept in this
Release. `record` names a text that no test starts with. A changed statement needs a new
confirmation of the baseline; the runs already recorded can give it.

**Tests of a dropped requirement.** Name them too, with their own text:

```json
"covers": [{"requirements": ["SR-40"], "tests": "Fax "}]
```

While the feature exists they have to pass. When a done Epic retired `SR-40`, a missing
test of them is no red and nobody is asked, because the drop is decided already. `proof`,
`record` and the baseline's dry run then print `2 missing tests accepted by the drop
decision: SR-40, Epic 640`. This is about missing tests only: one that fails is red. A test
that another entry with a text also names for something that stays is red too; an entry
without `tests` neither names nor prevents it. When the decision or the Epic changes back,
the tests are red again. The baseline's dry run says for how many tests nobody will be asked:

```text
Tests that start with "Fax " and are named for SR-40, which is decided as drop: 3. When an
Epic that retires SR-40 is done and they are missing, nobody is asked for 2 of them. A person
is still asked for 1, because it is also named for something that stays.
```

A run recorded before the server knew this rule stays red until the same record is sent
again or a baseline is confirmed.

A kept requirement reads red when a test of its own group is red, not up to date when the
step is not, else green. A group without a test that ran covers nothing. `modernization
baseline --dry-run` names the first 20 kept requirements that no step covers and refuses
nothing for them. The digest holds the kept requirements, so a decision made in between
makes it outdated.

```sh
modernpath modernization proof --release-id 12 --coverage
modernpath modernization proof --release-id 12 --coverage --step unit
modernpath modernization proof --release-id 12 --coverage --uncovered
```

Coverage is what the team states about its steps. It changes no level of proof. It can settle a kept requirement at the close of the Release: one required step that
covers it is green, and no required step is red or not up to date for it. An optional step
never counts. The line beside the level then goes on with "Enough proof for this
requirement, unless an unfinished Epic still needs it." A changed requirement is settled
only by its own proof.

**Recording the steps.** A `modernization record` file can hold steps, with or
without `tests`:

```json
{
  "sha": "<full commit id>",
  "steps": [
    {"step": "unit",
     "tool": {"name": "dotnet test", "version": "8.0.404"},
     "script": "build/test.ps1",
     "command": "pwsh build/test.ps1 -Configuration Release",
     "environment": "Windows 11",
     "note": "Clean clone. No test was retried.",
     "results": [{"format": "trx", "path": "out/unit/results.trx"}]},
    {"step": "partner-api", "could_not_run": "No VPN on this machine."}
  ]
}
```

```sh
modernpath modernization record --release-id 12 --file out/run.json --dry-run
modernpath modernization record --release-id 12 --file out/run.json --agent claude-code
```

A record is one full run of the step's command. `format` is `trx`, `junit` or
`go` (`go test -json`), and a path is relative to the folder of the file. The
command reads one line for each test:

| Format | Unit | Name | Cases |
|---|---|---|---|
| `trx` | class name | method name, before the first parenthesis | rows without nested rows |
| `junit` of pytest | `classname` | before the first `[` | rows |
| other `junit` | `classname`, or the suite's name without one | as written | rows |
| `go` | package | before the first `/` | subtests without children, or 1 |

An error, a failure or an inconclusive result of any row decides the test's
outcome, in that order. A Go package that failed or never ended while none of its
tests shows it becomes a line `(package)` with the outcome error; a TRX run that
did not end as Completed or Passed, or a JUnit file that counts failures no test
shows, becomes a line `(run)`. When a test of the same package or file failed too,
only that test is recorded: the step is red, but the other groups of its `covers`
do not show that the run also failed outside its tests. A step whose files hold no test is recorded as
could not run. A TRX result of another kind than `UnitTestResult`, such as an
ordered test, is refused by name. Steps need the commit chain, so record them from
the git checkout that holds the commit.

Before the baseline a newer record of a step replaces the earlier one. After it
every record is kept and compared with the baseline, and the answer names each
red test. A test is red when it failed, is missing, is skipped now, lost a case,
or is new and does not pass. Recording a red is allowed and is no error of the
command: the usual way is to fix it, run the step again and record the green.
`--dry-run` gives the same answer and stores nothing. The same record sent again,
for example after a lost answer, is stored once. A server older than steps
refuses the file, and the command says so.

For a step that names golden files, `record` sends Git's id of each committed file the
names match at the commit. The working folder and its line endings make no difference.
A symbolic link counts by the link, not by its target, and the command names it. The
answer names the files that changed since the baseline. An older CLI is refused for such
a step (`golden_files_missing`).

**The files of a step.** `record` stores what is behind each step, green, red or not
run: its result files, the log, each file it names, and `modernpath-run.json`, a short
description of how it ran that the command writes. Name the files beside `results`:

```json
{"step": "invoice-output",
 "results": [{"format": "junit", "path": "out/invoices/junit.xml"}],
 "log": "out/invoices/run.log",
 "files": [
   {"path": "out/invoices/actual/", "role": "actual"},
   {"path": "saved/invoice-17.png", "role": "expected", "test": "Invoices 17"},
   {"path": "out/invoices/report/", "role": "report", "opens": "index.html"}
 ]}
```

A path is relative to the folder of the run file and must lie inside it. One that ends
in `/` sends every file in that folder, hidden ones too, and `opens` names the file in it
to open first. A file with an entry of its own keeps its own role; else the innermost
folder gives it. `role` is `result`, `log`, `run`, `report`, `trace`, `expected`,
`actual`, `difference`, `screen` or `other` (the default). Send a golden file that is kept
outside Git as `expected`. `test` names the test a file belongs to. A missing file, a
link, a file in `.git` and one given twice are refused by name before anything is sent.
In a folder, links, `.git` and what is no plain file are left out and named. A result file
outside the folder is recorded and not stored, and named.

A file may have 50,000,000 bytes. A step may send 10,000 files, 500,000,000 bytes
together and 90,000,000 bytes in one zipped upload. The command checks this before it
sends, also with `--dry-run`, and the server checks it again. The command asks for a dry
run first, so a refused record and one that is stored already send no file; then it sends
the files of each step, and the record last. When it stops in between, nothing is
recorded: run it again. The same outcomes with a changed file are another run. A server
older than this takes the record without files, and the command says so.

Everyone in the workspace can read the files. The command names each line of the result
files and the log that looks like a secret, and says how many lines hold the path of your
home folder. It never prints the text and does not stop. Other files are not searched.

Before the baseline a newer run replaces the earlier one with its files. The files of a
baseline, and of every run after it, stay.

**The baseline.** `modernization baseline` confirms the newest run of each step at
one commit: `--commit`, else the Release's reference revision, else the commit
checked out here. A person makes this call, in their own words:

```sh
modernpath modernization baseline --release-id 12 --dry-run
modernpath modernization baseline --release-id 12 \
  --words "Yes, this is our baseline." \
  --reason "USER:2026-12-22: Yes, this is our baseline." \
  --agent claude-code --digest sha256:<the digest the dry run printed>
```

The dry run prints each step with its counts, who recorded it, the agent's note,
the skipped tests that would be accepted, the reference revision it would set, and
a digest. A red test that no person accepted, or a required step without a run at the
commit, refuses the baseline (`baseline_not_green`). The run that the newest baseline
of a step already confirmed is confirmed again as it is. When anything the digest covers has changed, the
write is refused with `dry_run_outdated`.

The dry run also gives each step's number of golden files and compare scripts, and warns
about a comparison step that names no golden files. A name without a committed file
refuses the first baseline of a step (`golden_files_not_found`). A later baseline only
names it, so golden files can move to a new folder. A golden file that changed since the
earlier baseline and that no person confirmed refuses the baseline too.

**The status.** `modernization proof --release-id 12` reads each step as green,
red or not up to date. A step is up to date when its newest run holds the
baseline's commit and the merge commit of every done Epic of the Release;
whatever is missing or unclear is never green. `--step <key>` lists the tests
that differ from the baseline, the red ones first, 200 on a page (`--page`).
`--json` prints the server's answer. A required step that is not green holds every
close of the Release (`proof_set_not_green`). `proof` names these steps.
The last line, `Next:`, says what
to do next in the server's words, from "Ask your agent" without a Proof Set to the
first thing that holds the close; it is left out when nothing is left to do or the
server is older. The skill `rdd-proof-set` leads an agent through these commands.

**Reading and saving the files.** `proof` gives each run's number of files, how many are
output files (all but the results, the log and the run description) and their size, and
the total of the Release. A step without output files is named here, in the dry run of
the baseline and in `roadmap`'s readiness; it stays green and holds nothing.

```sh
modernpath modernization proof --release-id 12 --step invoice-output --files
modernpath modernization proof --release-id 12 --step invoice-output --files --run baseline --role actual
modernpath modernization proof --release-id 12 --step invoice-output --run baseline --save-to out/old
modernpath modernization proof --release-id 12 --step invoice-output --run closing --save-to out/new
modernpath modernization proof --release-id 12 --all --save-to proof.zip
modernpath modernization proof --release-id 12 --all --files
```

`--files` lists 200 files on a page and the kept runs. `--run` takes `baseline`, `newest`,
`closing` (the run that counted at the last close) or a run's id; without it the run that
the status shows is read. The files of a step that was taken out of the Proof Set are
read by a run's id. `--test` and `--role` narrow the list and what is saved.

`--save-to` writes each file at its recorded path below a folder, or into one new zip when
the name ends in `.zip`, and checks its SHA-256. It never writes outside the folder or
through a link, and never overwrites: a file that is there already with the same content
counts as saved, another one is named. What cannot be saved is named, the others are
saved, and the command ends in an error. A zip is written whole or removed. `--all` saves
every run of the Release, each in a folder named by step, time, commit and the start of the
run's id; started again after it broke off, it takes what is missing. `--all --files`
downloads nothing: it lists every run that has files, the newest first, 200 on a page, with
one line for each step of a run, also of a step that was taken out, and the full run id.

**Removing files that were sent by mistake.** A person removes the files of one step in 1 to
50 runs for good, for any reason and in their own words. The agent shows them the dry run first:

```sh
modernpath modernization remove-files --release-id 12 --step unit --run <run id> --dry-run
modernpath modernization remove-files --release-id 12 --step unit --run <run id> \
  --words "Those files were not meant for the platform." \
  --reason "USER:2026-12-31: Those files were not meant for the platform." \
  --agent claude-code --digest sha256:<the digest the dry run printed>
```

A removal takes all files of the step in each named run, or none of any run. It works for
every run of the Release, also a baseline's and after the close; the dry run marks
`baseline` and `closing`. The write is refused with `dry_run_outdated` when a run changed
since. The results, the baseline and the status stay, and every read says `Files removed by
<person> on <date>: <words>`. Files that someone downloaded before and backups of the storage
are not touched. The same record sent again brings no file back while no other run of the
System, no version and no baseline was stored since; after that it is a new run and stores
its files.

**Accepting a red test.** Usually a red is fixed. When it is meant, such as a test
removed with its feature, a person accepts it in their own words. The removed tests of a
dropped requirement need no word when a step names them (see above):

```sh
modernpath modernization except --release-id 12 --step unit \
  --test "Billing.OldReport totals" --epic 77 --dry-run
modernpath modernization except --release-id 12 --step unit \
  --test "Billing.OldReport totals" --epic 77 \
  --words "We removed the report." --reason "USER:2026-12-29: We removed the report." \
  --agent claude-code --digest sha256:<the digest the dry run printed>
```

`--test` is the test's name, or its unit and its name joined by one space, and can be
repeated. `--file` takes 1 to 200 tests instead: `{"tests": ["prints", {"unit":
"Billing.OldReport", "name": "totals"}]}`. Every named test is accepted or none. A
test is taken from the run that counts, else from the newest run of the step. `--epic`
names the Epic that changed it on purpose.

An exception holds while the test stays as it was accepted: missing, skipped, with
the same number of cases, or failing in any way until it passes again. The first
later run in which it is not ends the exception for good, whatever its commit or
branch. `record` prints which exceptions a run ends. The step then reads `green with
1 exception`. `--withdraw` takes back an exception given by mistake; the test is red again,
unless a drop decision accepts it.

**Confirming a changed golden file.** When a golden file is saved again with a wrong
output, every test still passes. So a golden file or compare script that is not the one of
the baseline keeps its step from green and holds the close, until a person confirms it:

```sh
modernpath modernization golden --release-id 12 --step invoices
modernpath modernization golden --release-id 12 --step invoices --group 1 --dry-run
modernpath modernization golden --release-id 12 --step invoices --group 1 \
  --words "The new version number is right." \
  --reason "USER:2026-12-30: The new version number is right." \
  --agent claude-code --digest sha256:<the digest the dry run printed>
```

Without another flag the command lists the open changes in numbered groups, the largest
first. Changed text files are in one group when exactly the same lines were removed and
added, so a file that differs otherwise stands apart. Files that moved are one group, and
each changed script or file that is not text is its own. The command reads the
differences with Git, so run it in a checkout that holds the commits of the baseline and
of the run. Without one of them it says which to fetch. `--json` gives every path.

`--group` and `--path` choose what to confirm and can be repeated. A confirmation holds
for exactly these versions: a later edit asks again, and a file that is again as at the
baseline needs none. It accepts no red test. `modernization proof` lists the
confirmations with their ids, and `--withdraw <id>` takes one back.

`modernization history --system-id <id>` lists the commits at which every
recorded result passed. Each line gives how many of the results recorded at
the commit passed, the commit's message, author and date, or `message and
author not recorded` and the day its results were recorded; `--json` carries
`recorded`, `passed`, `subject`, `author` and `committed_at` (null when not
known) on each of `passing_revisions`. With `--commit` it gives the results
recorded at that commit, and the commit's `subject`, `author` and
`committed_at` by the same rule as a passing revision's: from the newest run
at that commit that holds them, else from the legacy System's analysed git
history, else null.

### Set the reference revision on a person's word

A person on the team chooses a Modernization Release's reference revision on
the Release page's Modernization tab, with Choose. An agent can record that
choice from the terminal with `modernpath releases set-reference-revision`,
from a folder bound to the Release's System. It records only the choice of the
person signed in to modernpath: each event that records it names that person
beside the words, the USER: source and the agent, and the Release page then
reads `Chosen by <their name> on <day>`, as for a choice made there.

```sh
modernpath releases set-reference-revision --release-id <release-id> --commit <commit> --dry-run
modernpath releases set-reference-revision --release-id <release-id> --commit <commit> \
  --words "<the person's words>" --reason "USER:<date>: <the person's words>" \
  --agent <agent> --digest <the digest the dry run printed>
```

An agent runs it only on that person's explicit word, with the person's own
words as `--words` and in the USER: source, never from a template. It runs it
first with `--dry-run`, whose output it shows the person: the Release, the
commit, who chose it, what a change of a set revision does (in place the open
Releases that move with it, by name, the replay tests linked to captures at
the old commit that stop counting and what they need before they count again,
the lower levels accepted by name that may stop applying and the Epics with a
recorded merge commit; onto a new system the replay tests that stop and start
counting and what those that stop need, whether the new commit is in the
legacy System's analysed history and the lower levels accepted by name), on a
first setting in place the other open in-place Releases it sets too, the
commit's legacy test results (how many of those recorded there passed and the
first five that did not, or that none is recorded there), that the revision
can be changed later, and a digest. Then, only when the person confirms what
it showed, it runs it without `--dry-run` with the `--digest` the dry run
printed, which every write needs. When the server answers `dry_run_outdated`,
what the dry run showed has changed since: the agent runs the dry run again
and shows the person what it says now. Otherwise it asks the person to choose
the commit on the Release page's Modernization tab.

The commit is given in full: a 40- or 64-character commit id, in upper or
lower case, is sent in lower case as it is. Any other commit, such as a short
id, a branch or a tag, is resolved with git to the full id of the one commit
it names, in lower case: for a Release in place in the folder the command runs
in, for a Release onto a new system in the checkout of the legacy repository
that `--legacy-checkout` names, as the Release read's `in_place` says. A commit
it cannot resolve there is refused before anything is written. A capture
matches the reference revision only as the same text, so the full lower-case
id is the one `modernization record` sends from a checkout. When the dry run
says that no legacy test result is recorded at the commit, the agent does not
confirm: it tells the person, and a capture recorded at a short or upper-case
commit id is recorded again at the full lower-case id with `modernization
record` before the choice is made.

The command refuses before it sends anything a missing or blank
`--release-id` or `--commit`, and, without `--dry-run`, a missing or blank
`--words`, `--reason`, `--agent` or `--digest`, a `--reason` that is not
`USER:` followed by text and an agent name outside lowercase letters, digits,
`.`, `_` and `-` (at most 63 characters) or the name `chat`, and a
`--legacy-checkout` that is not a git checkout. With `--dry-run` none of
`--words`, `--reason`, `--agent` and `--digest` is needed; it sends `--agent`
when it is given and refuses one outside that rule in the same way. The server
(`PUT /api/compliance/releases/<id>/reference-revision/decision`) refuses,
writing nothing, `invalid_dry_run`, `invalid_agent`, `words_required`,
`words_too_long` (over 2,000 characters), `human_source_required`,
`source_too_long` (a USER: source over 2,000 characters), `digest_required` (a
write without the dry run's digest), Change reference revision's refusals
(`release_not_modernization`, `release_closed`, `legacy_system_deleted`,
`invalid_revision`), `results_not_recorded` while no legacy test result of the
legacy System is recorded, and `dry_run_outdated` when the digest is not the
digest of the state the write would write; the command prints the code and
the server's sentence and exits non-zero. A change in place also moves every
other open in-place Release of the System that shares the revision. The
revision already set writes nothing.

A dry run prints `Dry run: nothing was written.`, the server's message,
`Digest: <digest>` and the next step: show this to the person and, only on
their explicit word, run it again without `--dry-run`, with `--digest
<digest>`, their own words as `--words` and a USER: source with them as
`--reason`. A write prints `Reference revision of <Release>: <revision>` and
`Chosen by <name> on <YYYY-MM-DD>`. `--json` writes the server's answer.

## Watching Backlog records

Use a Backlog UUID with an explicit discriminator:

```sh
modernpath focus <uuid> --ref-kind backlog_record
modernpath focus
modernpath focus --drop <uuid> --ref-kind backlog_record
```

Watch and stop watching use the bound System. The list shows the
record ID and title. `--requirement-kind` remains for requirement UUIDs and cannot
be combined with `--ref-kind`. You watch a Backlog record only when you choose to.
You keep watching it through disposition changes until you stop watching. These operations do
not assign ownership or change the record's disposition.

### Backlog Initiative grouping

`backlog update` accepts `initiative_id`: an active Initiative UUID assigns or moves the record, and null removes its association.
Omission preserves the association. The Initiative must belong to the record's System.
This field does not change disposition or Epic routing.
`backlog get --full --json` serves the association and Initiative name.
`backlog list --initiative INITIATIVE-UUID --json` lists the Initiative's records.
`INITIATIVE-UUID` is the Initiative's native UUID.

### Backlog candidate route

`backlog update` accepts `candidate_route`: a string of at most 255 characters
stores the record's candidate route, and null clears it. Omission preserves it.
The command refuses a longer value or one that is neither a string nor null
before it sends the update. A server before this change refuses the field as
an unsupported Backlog update field.

## Older servers

Core answers a request that matches no route with 404 and `error.code`
`route_not_found`; any other 404 it raises, such as a missing record, carries
`not_found`. Servers before this change send `errors.detail` `Not Found` and no
`error.code` for an unmatched route, and the CLI reads that shape the same
way. For such a 404, a refusal ends with `The server has no <METHOD> <path>
route; it is older than this CLI. Update Core or use an older CLI.` (the path
without its query string) instead of the hint to run `modernpath status`. Any
other 404 still ends with that hint.

## Create an autopilot grant

Record only the human's explicit terms:

```sh
modernpath autopilot create --file grant.json --json
```

Input: `{"epic_ids":[123],"expires_at":"2026-12-01T17:00:00Z","exclusions":[],"source":"USER: <the human's grant words>"}`.
The server returns the saved grant's identity, signed-in grantor and recording
time. Implementation/completion approval, merging, deployment and release stay
separate. Deploy the matching Core grant routes and both grant migrations before
distributing the CLI. No grant is inferred from existing session text.

Before it sends the grant, `autopilot create` reads the first page of the grant
list, as `autopilot list` does. When that read fails, it sends nothing, exits
non-zero and prints `This server cannot read autopilot grants back, so the grant
could not be checked. Nothing was recorded. Update Core first.`, followed by
the reason when the server has the route. A grant the server cannot read back
can never be checked before a unit of work.

### Read a grant and check an Epic

```sh
modernpath autopilot list --json
modernpath autopilot get <grant-uuid> --json
modernpath autopilot check <grant-uuid> --epic <epic-id> --json
```

The list returns grant IDs, Epic scope, the grantor's member ID and display
name, timestamps and expiry. The name is null if unavailable. Follow
`next_offset` until it is null. Get also returns the saved source and exclusions.
Use the grant named by the person in this session. If searching for a grant,
show the terms and ask the person to confirm it, even if only one matches.

List, get and check print JSON on stdout on success, with or without `--json`.
A refusal exits nonzero and writes the reason to stderr. Check the exit status
before parsing stdout. A missing or expired grant stops the sprint. Skip a missing
or out-of-scope Epic and any excluded work. Check before each unit of work and
before pushing. Verify the Epic's current implementation approval before continuing.

## Shared requirements and takeover

Requirements can be shared across Epics, but only one active change holds the execution lock. Read `requirements get <uuid> --fields work_lock` before takeover. For Epic work check `epic_id` and `affected_count`, then pass the complete `work_lock.scope` JSON array to `requirements take-over --observed-scope` along with the observed holder and revision. One confirmation transfers the whole Epic. If the scope changes, read it and confirm again. Standalone activity appears automatically in Additional work. Legacy direct requirement placements disappear from named Initiatives. Requirements remain in the catalogue. Use an Epic for planned changes or Additional work to follow standalone activity.
