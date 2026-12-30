# ModernPath CLI source

This directory contains the Go implementation of the `modernpath` command.

Edit `modernpath-core/docs/cli.md` alongside the relevant Cobra help. Core reads
this file at compile time. The CLI source export publishes it as
[`docs/cli.md`](https://github.com/ModernPath/cli/blob/main/docs/cli.md).

## Contributor entry points

```sh
go build -o modernpath .
go test ./...
```

Install the working tree into every discovered `modernpath` location when
testing hooks or another repository:

```sh
scripts/install-local.sh
```

Build release archives with:

```sh
scripts/build-all.sh [version]
```

Source layout:

| Path | Purpose |
|---|---|
| `cmd/` | Cobra command registration and behavior |
| `internal/api/` | HTTP client and wire types |
| `internal/config/` | Repository-local bindings and credentials |
| `internal/kit/` | Embedded process package installation |
| `scripts/` | Local installation and release packaging |

Run `modernpath --help` to inspect the registered commands. Check their
behavior against `cmd/*.go` and the server controllers.

## Implementation map

Paths in this section are relative to `modernpath-core`.

| Concern | Authoritative source |
|---|---|
| Command registration and global flags | `CODE:tools/modernpath/cmd/root.go:rootCmd` and each command file's `init` function |
| Authentication and credential writes | `CODE:tools/modernpath/cmd/auth.go:runAuth`, `CODE:tools/modernpath/internal/config/config.go:WriteAuth` |
| ZITADEL login and device flow | `CODE:tools/modernpath/internal/zitadel/login.go:Login`, `CODE:tools/modernpath/internal/zitadel/authcode.go:AuthCodeLogin`, `CODE:tools/modernpath/internal/zitadel/deviceflow.go:DeviceLogin` |
| Repository initialization and Knowledge Core export | `CODE:tools/modernpath/cmd/init.go:runInit`, `CODE:tools/modernpath/cmd/init.go:finalizeSystemInit` |
| Binding discovery and persistence | `CODE:tools/modernpath/internal/config/config.go:FindConfigDir`, `CODE:tools/modernpath/internal/config/config.go:WriteConfig` |
| Documentation commands | [Command registration and flags](cmd/docs.go), [cleanup](cmd/docs_cleanup.go) and [upload](cmd/docs_push.go) |
| Knowledge Core synchronization | [Download the export](cmd/docs_sync.go), [validate its paths](cmd/docs_paths.go) and [replace the bound System's documents](cmd/docs_export.go) |
| Analysis | [Scan local files](cmd/docs_scan.go) and [start analysis for the bound System](cmd/docs_generate.go). [Preview and refresh](cmd/docs_incremental.go) use the [repository resolver](cmd/docs_repository.go). |
| Source upload | `CODE:tools/modernpath/cmd/source.go` |
| Requirements and native procedure/evidence commands | `CODE:tools/modernpath/cmd/requirements_list.go`, `CODE:tools/modernpath/cmd/requirements_search.go`, registration in `CODE:tools/modernpath/cmd/compliance_native.go`, commands in `CODE:tools/modernpath/cmd/compliance_native_requirements.go`, `CODE:tools/modernpath/cmd/compliance_native_traces.go`, `CODE:tools/modernpath/cmd/compliance_native_testcases.go`, `CODE:tools/modernpath/cmd/compliance_native_evidence.go` |
| Epic records, specifications and saved plan commands | `CODE:tools/modernpath/cmd/epics.go`, `CODE:tools/modernpath/cmd/epic_records.go`, `CODE:tools/modernpath/cmd/epic_plan.go` |
| Agent hooks | `CODE:tools/modernpath/cmd/hooks.go:runHooksInstall`, `CODE:tools/modernpath/cmd/hooks_doctor.go:runHooksDoctor` |
| Development review | `CODE:tools/modernpath/cmd/review.go` |
| Installers and release archives | `CODE:tools/modernpath/scripts/install.sh`, `CODE:tools/modernpath/scripts/install.ps1`, `CODE:tools/modernpath/scripts/build-all.sh` |

## Process maintenance

Edit the bundled process and skills under `internal/kit/assets/rdd/`. Rebuild
with `scripts/install-local.sh`, then run `modernpath install` from the
workspace root and commit the regenerated copies with the source changes.
Keep contributor paths and build instructions in repository documentation;
bundled guides, managed instructions and command help serve customer workspaces.
