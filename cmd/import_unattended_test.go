// REQ-CROSS-502 (EPIC-CLI-029, USER:2026-09-29 D7): `import` runs unattended
// with --yes and, without --yes and without a terminal, exits non-zero saying
// --yes is required instead of printing "Import cancelled." and exiting 0. It
// offers only the local upload — the git-URL path the server answers 410 is
// gone (D9) — its upload flags are labelled as such, and after an upload the
// next steps say the analysis is queued, name the lifecycle verbs of
// REQ-CROSS-503 and link to the app host the capabilities read names.
//
// The fake core is lifecycleStub (analysis_test.go).
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

const appURL = "https://cloud.example.test"

func TestImportJSONReturnsCreatedSystemReceipt(t *testing.T) {
	s := newLifecycleStub(t)
	importCommandWorkspace(t, s)
	stdout, stderr, err := runAskStreams(t, "import", "--yes", "--json")
	if err != nil {
		t.Fatalf("import --json: %v\nstdout=%s\nstderr=%s", err, stdout, stderr)
	}
	var receipt map[string]any
	if err := json.Unmarshal([]byte(stdout), &receipt); err != nil {
		t.Fatalf("import stdout must be JSON only, got %q: %v", stdout, err)
	}
	if receipt["imported"] != true || receipt["system_id"] != float64(42) || receipt["system_name"] != "Legacy Estate" || receipt["analysis_status"] != "queued" {
		t.Fatalf("unexpected import receipt: %#v", receipt)
	}
	if stderr == "" {
		t.Fatal("import progress should be reported on stderr")
	}
}

// importCommandWorkspace is a checkout to import: a small tree, a sign-in, the
// stub as the server, and no bound system yet.
func importCommandWorkspace(t *testing.T, s *lifecycleStub) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	writeTree(t, dir, smallTree())
	writeJSON(t, dir, ".modernpath/config.json", map[string]any{"api_url": s.server.URL})
	writeTestFile(t, dir, ".modernpath/auth.json", `{"token":"t"}`)
	t.Chdir(dir)
	s.answer(http.MethodGet, capabilitiesPath, http.StatusOK, map[string]any{"upload_limit_bytes": 90000000, "app_url": appURL})
	s.answer(http.MethodPost, importPath, http.StatusCreated, map[string]any{"success": true, "data": map[string]any{
		"id": 42, "name": "Legacy Estate", "slug": "legacy-estate", "repository_id": 7,
	}})
}

// AC1: --yes (or -y) skips the confirmation and the upload proceeds, with or
// without --local, which is the only method and the default.
func TestImportWithYesUploadsWithoutAPrompt(t *testing.T) {
	for _, args := range [][]string{{"import", "--local", "--yes"}, {"import", "--yes"}, {"import", "-y"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			s := newLifecycleStub(t)
			importCommandWorkspace(t, s)
			withoutTerminal(t)

			out, err := runVerb(t, args...)
			if err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
			if s.requested(http.MethodPost, importPath) == nil {
				t.Errorf("%v must upload, posted %v:\n%s", args, s.posts(), out)
			}
			if strings.Contains(out, "Import cancelled") {
				t.Errorf("%v must not stop at a prompt:\n%s", args, out)
			}
			if !strings.Contains(out, "remote origin") {
				t.Errorf("the git remote line must name origin:\n%s", out)
			}
		})
	}
}

// AC2: without --yes and without a terminal, import exits non-zero, says
// --yes is required for unattended runs, once, and uploads nothing.
func TestImportWithoutATerminalOrYesRefuses(t *testing.T) {
	for _, args := range [][]string{{"import", "--local"}, {"import"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			s := newLifecycleStub(t)
			importCommandWorkspace(t, s)
			withoutTerminal(t)

			out, err := runVerb(t, args...)
			if err == nil {
				t.Fatalf("%v without a terminal and without --yes must exit non-zero:\n%s", args, out)
			}
			var reported reportedError
			if !errors.As(err, &reported) {
				t.Errorf("the refusal must be printed once and returned as reportedError, got %T %v", err, err)
			}
			if n := strings.Count(out, "--yes is required for unattended runs"); n != 1 {
				t.Errorf("the refusal must say once that --yes is required for unattended runs, said %d times:\n%s", n, out)
			}
			if posts := s.posts(); len(posts) != 0 {
				t.Errorf("a refused import must upload nothing, posted %v", posts)
			}
		})
	}
}

// AC3: the help offers no git-URL import and no --git flag, and labels
// --exclude, --no-gitignore and --max-size as local-upload flags.
func TestImportOffersOnlyTheLocalUpload(t *testing.T) {
	out, err := runVerb(t, "import", "--help")
	if err != nil {
		t.Fatalf("import --help: %v", err)
	}
	for _, gone := range []string{"Git URL", "git URL", "--git "} {
		if strings.Contains(out, gone) {
			t.Errorf("import --help must not offer a git-URL import (%q):\n%s", gone, out)
		}
	}
	if importCmd.Flags().Lookup("git") != nil {
		t.Error("the --git flag must be removed")
	}
	if !strings.Contains(out, "--yes") {
		t.Errorf("import --help must document --yes:\n%s", out)
	}
	for _, name := range []string{"exclude", "no-gitignore", "max-size"} {
		flag := importCmd.Flags().Lookup(name)
		if flag == nil {
			t.Errorf("--%s must stay", name)
			continue
		}
		if !strings.Contains(strings.ToLower(flag.Usage), "local upload") {
			t.Errorf("--%s must be labelled as a local-upload flag: %q", name, flag.Usage)
		}
	}
}

// AC4: after an upload the next steps say the analysis is queued, name the
// lifecycle verbs and source push — not docs generate — and the UI link opens
// the app host the capabilities read names; without one, the API host, said.
func TestImportNextStepsNameTheLifecycleAndTheAppLink(t *testing.T) {
	for _, tc := range []struct {
		name   string
		appURL any
	}{
		{"the server names the app", appURL},
		{"the server names none", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newLifecycleStub(t)
			dir := importWorkspace(t, s, smallTree())
			s.answer(http.MethodGet, capabilitiesPath, http.StatusOK, map[string]any{"upload_limit_bytes": 90000000, "app_url": tc.appURL})

			out, err := runImportUpload(t, s, dir, 100)
			if err != nil {
				t.Fatalf("import: %v\n%s", err, out)
			}
			for _, want := range []string{"queued", "modernpath analysis status", "modernpath source push"} {
				if !strings.Contains(out, want) {
					t.Errorf("the next steps must say %q:\n%s", want, out)
				}
			}
			if strings.Contains(out, "docs generate") {
				t.Errorf("the next steps must not send the customer to docs generate:\n%s", out)
			}
			if tc.appURL != nil {
				if !strings.Contains(out, appURL+"/systems/42/overview") {
					t.Errorf("the UI link must open the app host %s:\n%s", appURL, out)
				}
				if strings.Contains(out, s.server.URL+"/systems/42") {
					t.Errorf("the UI link must not use the API host:\n%s", out)
				}
				return
			}
			if !strings.Contains(out, s.server.URL+"/systems/42/overview") || !strings.Contains(out, "API host") {
				t.Errorf("without an app URL the link uses the API host and says so:\n%s", out)
			}
		})
	}
}

// AC4: the app address comes from the server and is printed as a link, so
// only an absolute http or https URL with a host and no control characters
// is used; anything else is treated as no address at all: the API-host link,
// said, and nothing of the value printed.
func TestImportAppLinkUsesOnlyAWebAddress(t *testing.T) {
	for _, tc := range []struct {
		name, appURL, never string
	}{
		{"a javascript: URL", "javascript:alert(1)", "javascript:"},
		{"an embedded newline", appURL + "/\nRun: modernpath auth --token stolen", "stolen"},
		{"an escape sequence", appURL + "/\x1b]8;;https://evil.test\x07", "evil.test"},
		{"a C1 control character", appURL + "/\u009b31m", "\u009b"},
		{"a relative path", "/app", ""},
		{"no host", "https://", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newLifecycleStub(t)
			dir := importWorkspace(t, s, smallTree())
			s.answer(http.MethodGet, capabilitiesPath, http.StatusOK, map[string]any{"upload_limit_bytes": 90000000, "app_url": tc.appURL})

			out, err := runImportUpload(t, s, dir, 100)
			if err != nil {
				t.Fatalf("import: %v\n%s", err, out)
			}
			if !strings.Contains(out, s.server.URL+"/systems/42/overview") || !strings.Contains(out, "API host") {
				t.Errorf("app_url %q must fall back to the API-host link, said:\n%s", tc.appURL, out)
			}
			if tc.never != "" && strings.Contains(out, tc.never) {
				t.Errorf("app_url %q must not be printed:\n%q", tc.appURL, out)
			}
		})
	}
}

// importIn builds folder state name for an import: the stub as the server, a
// credential beside the binding read, a small tree to upload in the current
// folder, the capabilities read and the created System 42.
func importIn(t *testing.T, s *lifecycleStub, name string, system map[string]any, extra map[string]any) folderState {
	t.Helper()
	st := buildFolderState(t, name, folderStateOptions{apiURL: s.server.URL, system: system, token: "t", extra: extra})
	writeTree(t, st.cwd, smallTree())
	s.answer(http.MethodGet, capabilitiesPath, http.StatusOK, map[string]any{"upload_limit_bytes": 90000000, "app_url": appURL})
	s.answer(http.MethodPost, importPath, http.StatusCreated, map[string]any{"success": true, "data": map[string]any{
		"id": 42, "name": "Legacy Estate", "slug": "legacy-estate", "repository_id": 7,
	}})
	return st
}

const (
	importBoundNotice = "⚠ This checkout is bound to system 7, Legacy orders; the import creates a new System and binds this checkout to it.\n"
	importInstallLine = "→ Next: run 'modernpath install' to add the delivery process and agent instructions to this checkout."
)

var legacyOrders = map[string]any{"system_id": 7, "system_name": "Legacy orders", "system_slug": "legacy-orders"}

// Epic 547, criterion 9da09489:
// where the current folder is its own binding folder and its binding names a
// System, import names that binding after its sign-in and server checks and
// before it asks to proceed or, with --yes, before it uploads, and refuses
// nothing on that account. Elsewhere it prints what it prints today.
// TC-FH-3 d64f6997-12cd-474e-87cf-ef3a317c24cd
func TestImportNamesTheBindingItReplaces(t *testing.T) {
	t.Run("with --yes, before the upload, and the import goes on", func(t *testing.T) {
		s := newLifecycleStub(t)
		st := importIn(t, s, "S1", legacyOrders, nil)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes", "--name", "Legacy Estate")
		if err != nil {
			t.Fatalf("import --yes: %v\n%s", err, out)
		}
		at := strings.Index(out, importBoundNotice)
		if at < 0 || at > strings.Index(out, "Scanning directory") {
			t.Fatalf("the notice must come before the upload starts:\n%s", out)
		}
		if at < strings.Index(out, "API: ") {
			t.Fatalf("the notice comes after the sign-in and server checks, with the import's summary:\n%s", out)
		}
		if s.requested(http.MethodPost, importPath) == nil {
			t.Fatalf("the notice refuses nothing: the upload must be sent:\n%s", out)
		}
		if got := readConfigFile(t, st.cwd)["system_id"]; got != float64(42) {
			t.Fatalf("the import binds this checkout to the new System, got system_id %v", got)
		}
	})
	t.Run("without a terminal and without --yes, before the refusal", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", legacyOrders, nil)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL)
		if err == nil {
			t.Fatalf("import without --yes and without a terminal must refuse:\n%s", out)
		}
		at := strings.Index(out, importBoundNotice)
		if at < 0 || at > strings.Index(out, "--yes is required for unattended runs") {
			t.Fatalf("the notice must come before the confirmation's refusal:\n%s", out)
		}
	})
	t.Run("a binding without a name", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", map[string]any{"system_id": 7}, nil)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
		if err != nil {
			t.Fatalf("import --yes: %v\n%s", err, out)
		}
		if !strings.Contains(out, "⚠ This checkout is bound to system 7; the import creates a new System and binds this checkout to it.\n") {
			t.Fatalf("without a name the notice leaves out the comma and the name:\n%s", out)
		}
	})
	t.Run("a binding in the old architecture keys", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", map[string]any{"architecture_id": 7, "architecture_name": "Legacy orders", "architecture_slug": "legacy-orders"}, nil)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
		if err != nil {
			t.Fatalf("import --yes: %v\n%s", err, out)
		}
		if !strings.Contains(out, importBoundNotice) {
			t.Fatalf("the binding read names system 7 through the old keys:\n%s", out)
		}
	})
	for _, name := range []string{"S1", "S3"} {
		t.Run(name+" names no System", func(t *testing.T) {
			s := newLifecycleStub(t)
			importIn(t, s, name, nil, nil)
			withoutTerminal(t)
			out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
			if err != nil {
				t.Fatalf("import --yes: %v\n%s", err, out)
			}
			if strings.Contains(out, "This checkout is bound") {
				t.Fatalf("a binding that names no System gets no notice:\n%s", out)
			}
		})
	}
	// Not its own binding folder: decision 35 (S2), decision 24 (S4 to S9).
	for _, name := range []string{"S2", "S4", "S5", "S6", "S7", "S8", "S9"} {
		t.Run(name+" prints what it prints today", func(t *testing.T) {
			s := newLifecycleStub(t)
			importIn(t, s, name, legacyOrders, nil)
			withoutTerminal(t)
			out, _ := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
			if strings.Contains(out, "This checkout is bound") {
				t.Fatalf("%s is not its own binding folder: no notice:\n%s", name, out)
			}
		})
	}
	t.Run("S10 and the failed checks print no notice", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S10", nil, nil)
		withoutTerminal(t)
		if out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes"); err == nil || !strings.Contains(out, "not authenticated") || strings.Contains(out, "This checkout is bound") {
			t.Fatalf("with no credential import refuses before any notice: %v\n%s", err, out)
		}
		// A bound checkout with no credential.
		buildFolderState(t, "S1", folderStateOptions{apiURL: s.server.URL, system: legacyOrders})
		if out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes"); err == nil || strings.Contains(out, "This checkout is bound") {
			t.Fatalf("the sign-in check must pass before the notice: %v\n%s", err, out)
		}
		// A server that cannot be reached.
		buildFolderState(t, "S1", folderStateOptions{apiURL: "http://127.0.0.1:1", system: legacyOrders, token: "t"})
		if out, err := runCombined(t, "import", "--api-url", "http://127.0.0.1:1", "--yes"); err == nil || !strings.Contains(out, "cannot connect") || strings.Contains(out, "This checkout is bound") {
			t.Fatalf("the server check must pass before the notice: %v\n%s", err, out)
		}
	})
}

// Epic 547, criterion 23a8334d:
// where the current folder is its own binding folder, import reads the Systems
// the signed-in person can list before it asks to proceed or uploads, and
// warns when the new System's name equals one of theirs, letter case aside,
// naming each such System's id once; a list it cannot read drops the warning.
// TC-FH-4 03058346-63ef-400a-904d-771167d73bfc
func TestImportWarnsAboutASystemOfTheSameName(t *testing.T) {
	listed := []map[string]any{
		{"id": 9, "name": "LEGACY ESTATE", "slug": "legacy-estate"},
		{"id": 5, "name": "Other", "slug": "other"},
		{"id": 4, "name": "legacy estate", "slug": "legacy-estate-2"},
		{"id": 9, "name": "LEGACY ESTATE", "slug": "legacy-estate"},
	}
	const several = "⚠ A System named Legacy Estate already exists (systems 4, 9); this import creates another System with the same name. --name gives the new System another name.\n"
	t.Run("several Systems of the name, with --yes, before the upload", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", legacyOrders, nil)
		s.answer(http.MethodGet, "/api/systems", http.StatusOK, listed)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes", "--name", "Legacy Estate")
		if err != nil {
			t.Fatalf("import --yes: %v\n%s", err, out)
		}
		at := strings.Index(out, several)
		if at < 0 || at > strings.Index(out, "Scanning directory") || at < strings.Index(out, "API: ") {
			t.Fatalf("the warning names each id once, in order, after the checks and before the upload:\n%s", out)
		}
		if s.requested(http.MethodPost, importPath) == nil {
			t.Fatalf("the warning refuses nothing:\n%s", out)
		}
	})
	t.Run("one System of the name, without a terminal and without --yes", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S3", nil, nil)
		s.answer(http.MethodGet, "/api/systems", http.StatusOK, listed[:2])
		withoutTerminal(t)
		out, _ := runCombined(t, "import", "--api-url", s.server.URL, "--name", "legacy estate")
		line := "⚠ A System named legacy estate already exists (system 9); this import creates another System with the same name. --name gives the new System another name.\n"
		at := strings.Index(out, line)
		if at < 0 || at > strings.Index(out, "--yes is required for unattended runs") {
			t.Fatalf("one match reads (system <id>), before the confirmation's refusal:\n%s", out)
		}
	})
	t.Run("the folder name the new System gets by default", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", nil, nil)
		dir := filepath.Join(t.TempDir(), "Payments")
		writeTree(t, dir, smallTree())
		writeJSON(t, dir, ".modernpath/config.json", map[string]any{"api_url": s.server.URL})
		writeTestFile(t, dir, ".modernpath/auth.json", `{"token":"t"}`)
		t.Chdir(dir)
		s.answer(http.MethodGet, "/api/systems", http.StatusOK, []map[string]any{{"id": 12, "name": "payments"}})
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
		if err != nil {
			t.Fatalf("import --yes: %v\n%s", err, out)
		}
		if !strings.Contains(out, "⚠ A System named Payments already exists (system 12); this import creates another System with the same name.") {
			t.Fatalf("the default name is the folder's:\n%s", out)
		}
	})
	t.Run("no System of the name", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", nil, nil)
		s.answer(http.MethodGet, "/api/systems", http.StatusOK, listed)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes", "--name", "Fresh name")
		if err != nil {
			t.Fatalf("import --yes: %v\n%s", err, out)
		}
		if s.requested(http.MethodGet, "/api/systems") == nil || strings.Contains(out, "already exists") {
			t.Fatalf("the list is read and no name matches, so no warning:\n%s", out)
		}
	})
	for _, tc := range []struct {
		name   string
		status int
	}{{"the list answers 500", http.StatusInternalServerError}, {"the list is not served (404)", 0}, {"the list is refused (401)", http.StatusUnauthorized}} {
		t.Run(tc.name, func(t *testing.T) {
			s := newLifecycleStub(t)
			importIn(t, s, "S1", nil, nil)
			if tc.status != 0 {
				s.answer(http.MethodGet, "/api/systems", tc.status, map[string]any{"error": "no"})
			}
			withoutTerminal(t)
			out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes", "--name", "Legacy Estate")
			if err != nil {
				t.Fatalf("a list that cannot be read must not stop the import: %v\n%s", err, out)
			}
			if s.requested(http.MethodGet, "/api/systems") == nil || strings.Contains(out, "already exists") || s.requested(http.MethodPost, importPath) == nil {
				t.Fatalf("the list read failed: no warning, the import goes on:\n%s", out)
			}
		})
	}
	t.Run("S10 refuses before any read", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S10", nil, nil)
		s.answer(http.MethodGet, "/api/systems", http.StatusOK, listed)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes", "--name", "Legacy Estate")
		if err == nil || !strings.Contains(out, "not authenticated") || s.requested(http.MethodGet, "/api/systems") != nil {
			t.Fatalf("with no credential import refuses before the list read: %v\n%s", err, out)
		}
	})
	// Not its own binding folder: no read, no warning.
	for _, name := range []string{"S2", "S4", "S5", "S6", "S7", "S8", "S9"} {
		t.Run(name+" reads no list", func(t *testing.T) {
			s := newLifecycleStub(t)
			importIn(t, s, name, legacyOrders, nil)
			s.answer(http.MethodGet, "/api/systems", http.StatusOK, listed)
			withoutTerminal(t)
			out, _ := runCombined(t, "import", "--api-url", s.server.URL, "--yes", "--name", "Legacy Estate")
			if s.requested(http.MethodGet, "/api/systems") != nil || strings.Contains(out, "already exists") {
				t.Fatalf("%s is not its own binding folder: no list read and no warning:\n%s", name, out)
			}
		})
	}
}

// Epic 547, criterion 5ebf344d:
// an import started where the current folder is its own binding folder names
// install as the last line of its output, on standard error; with --json
// standard output still holds only the JSON result.
// TC-FH-5 f465cfcf-aeb8-47e1-93c6-024441eccac9
func TestImportNamesInstallAsTheNextStep(t *testing.T) {
	for _, tc := range []struct {
		name   string
		system map[string]any
	}{{"S1", legacyOrders}, {"S1", nil}, {"S3", nil}} {
		t.Run(fmt.Sprintf("%s bound=%v", tc.name, tc.system != nil), func(t *testing.T) {
			s := newLifecycleStub(t)
			importIn(t, s, tc.name, tc.system, nil)
			withoutTerminal(t)
			out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
			if err != nil {
				t.Fatalf("import --yes: %v\n%s", err, out)
			}
			if got := lastLine(out); got != importInstallLine {
				t.Fatalf("the last line must be %q, got %q:\n%s", importInstallLine, got, out)
			}
			if strings.Index(out, importInstallLine) < strings.Index(out, "Next steps:") {
				t.Fatalf("the install line follows the next steps:\n%s", out)
			}
			_, stderr, err := runAskStreams(t, "import", "--api-url", s.server.URL, "--yes")
			if err != nil || lastLine(stderr) != importInstallLine {
				t.Fatalf("the line is on standard error: %v\n%s", err, stderr)
			}
		})
	}
	t.Run("--json", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", nil, nil)
		stdout, stderr, err := runAskStreams(t, "import", "--api-url", s.server.URL, "--yes", "--json")
		if err != nil {
			t.Fatalf("import --json: %v\n%s%s", err, stdout, stderr)
		}
		var receipt map[string]any
		if err := json.Unmarshal([]byte(stdout), &receipt); err != nil || receipt["imported"] != true {
			t.Fatalf("standard output must hold only the JSON result, got %q: %v", stdout, err)
		}
		if lastLine(stderr) != importInstallLine {
			t.Fatalf("with --json the install line is the last line on standard error:\n%s", stderr)
		}
	})
	t.Run("--json with the notice and the name warning", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", legacyOrders, nil)
		s.answer(http.MethodGet, "/api/systems", http.StatusOK, []map[string]any{{"id": 9, "name": "Legacy Estate"}})
		stdout, stderr, err := runAskStreams(t, "import", "--api-url", s.server.URL, "--yes", "--json", "--name", "Legacy Estate")
		if err != nil {
			t.Fatalf("import --json: %v\n%s%s", err, stdout, stderr)
		}
		var receipt map[string]any
		if err := json.Unmarshal([]byte(stdout), &receipt); err != nil || receipt["imported"] != true {
			t.Fatalf("standard output must hold only the JSON result, got %q: %v", stdout, err)
		}
		if !strings.Contains(stderr, importBoundNotice) || !strings.Contains(stderr, "A System named Legacy Estate already exists (system 9)") || lastLine(stderr) != importInstallLine {
			t.Fatalf("with --json the notice, the warning and the install line are on standard error:\n%s", stderr)
		}
	})
	t.Run("S10 refuses and names nothing", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S10", nil, nil)
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
		if err == nil || strings.Contains(out, "modernpath install") {
			t.Fatalf("with no credential there is no import and no install line: %v\n%s", err, out)
		}
	})
	t.Run("a failed upload names nothing", func(t *testing.T) {
		s := newLifecycleStub(t)
		importIn(t, s, "S1", nil, nil)
		s.answer(http.MethodPost, importPath, http.StatusInternalServerError, map[string]any{"error": "no"})
		withoutTerminal(t)
		out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
		if err == nil || strings.Contains(out, "modernpath install") {
			t.Fatalf("without a created System there is no install line: %v\n%s", err, out)
		}
	})
	for _, name := range []string{"S2", "S4", "S5", "S6", "S7", "S8", "S9"} {
		t.Run(name+" prints what it prints today", func(t *testing.T) {
			s := newLifecycleStub(t)
			importIn(t, s, name, legacyOrders, nil)
			withoutTerminal(t)
			out, _ := runCombined(t, "import", "--api-url", s.server.URL, "--yes")
			if strings.Contains(out, "modernpath install") {
				t.Fatalf("%s is not its own binding folder: no install line:\n%s", name, out)
			}
		})
	}
}
