package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/modernpath/cli/internal/config"
	"github.com/modernpath/cli/internal/kit"
)

func TestPrepareReportsReadOnlySessionAndNextSteps(t *testing.T) {
	oldVersion := Version
	Version = "0.20.0"
	defer func() { Version = oldVersion }()
	// Epic 422: TestMain keeps CI and MODERNPATH_NO_UPDATE_CHECK out of the
	// environment. This test's successful lookup writes the release cache, so
	// it gets a cache folder of its own, and a binary path outside every
	// recognized install keeps the advice by operating system.
	ucOwnCacheFolder(t)
	ucSwap(t, &runningBinaryPath, func() (string, error) { return "/opt/elsewhere/bin/modernpath", nil })
	// The release lookup and the System list reach this server at the same
	// time (Epic 422, decision 23), so the request log takes a lock.
	var mu sync.Mutex
	var methods []string
	requests := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), methods...)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods = append(methods, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/releases/latest":
			_, _ = w.Write([]byte(`{"tag_name":"v0.21.0"}`))
		case "/api/systems":
			_, _ = w.Write([]byte(`[{"id":17,"name":"Example"}]`))
		case "/api/systems/17/documents":
			_, _ = w.Write([]byte(`{"data":{"documents":[{"id":2,"updated_at":"2026-10-20T12:00:00.123456"}],"next_cursor":null}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	oldLookupURL := releaseLookupURL
	releaseLookupURL = srv.URL + "/releases/latest"
	defer func() { releaseLookupURL = oldLookupURL }()
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, ".modernpath", "example"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".modernpath", "example", "docs_push_manifest.json"), []byte(`{"generated_at":"2026-10-19T12:00:00Z"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := config.WriteConfig(&config.Config{APIURL: srv.URL, SystemID: 17, SystemName: "Example", SystemSlug: "example"}); err != nil {
		t.Fatal(err)
	}
	if err := config.WriteAuth(&config.Auth{Token: "test-token", Actor: "alice@example.test"}); err != nil {
		t.Fatal(err)
	}
	command, _, err := rootCmd.Find([]string{"prepare"})
	if err != nil || command.Name() != "prepare" {
		t.Fatalf("prepare command missing: %v, %s", err, command.Name())
	}
	var out bytes.Buffer
	command.SetOut(&out)
	defer command.SetOut(nil)
	if err := command.Flags().Set("json", "true"); err != nil {
		t.Fatal(err)
	}
	defer command.Flags().Set("json", "false")
	// The temp workspace has no installed kit, so prepare must return a
	// non-zero decision while still emitting a clean JSON report.
	if err := command.RunE(command, nil); err == nil {
		t.Fatal("missing kit must keep the command non-zero")
	}
	var report map[string]any
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON: %v: %s", err, out.String())
	}
	if report["docs_state"] != "newer_edits" {
		t.Fatalf("docs_state = %v; report=%s; requests=%v", report["docs_state"], out.String(), requests())
	}
	if report["actor"] != "alice@example.test" || report["system_id"] != float64(17) {
		t.Fatalf("identity missing: %v", report)
	}
	if report["latest_cli"] != "0.21.0" {
		t.Fatalf("released build must read latest release: %v", report["latest_cli"])
	}
	release, _ := report["cli_release"].(map[string]any)
	if release == nil || release["state"] != "newer" || release["latest"] != "0.21.0" || release["checked_at"] == nil || release["reason"] != nil {
		t.Fatalf("cli_release must name the newer release and its check time: %v", report["cli_release"])
	}
	if report["session_detail"] != "credential accepted by the server" {
		t.Fatalf("online verification must replace the local-only detail: %v", report["session_detail"])
	}
	if !strings.Contains(out.String(), "modernpath docs sync") {
		t.Fatalf("missing next step: %s", out.String())
	}
	steps := report["next_steps"].([]any)
	if steps[0] != "brew update && brew upgrade modernpath" || steps[2] != "modernpath install" {
		t.Fatalf("released build must upgrade before install: %v", steps)
	}
	made := requests()
	for _, method := range made {
		if !strings.HasPrefix(method, "GET ") {
			t.Fatalf("prepare made a write request: %v", made)
		}
	}
}

func TestPrepareDoesNotTreatAnotherSystemsExportAsUsable(t *testing.T) {
	root := seedStatusWorkspace(t)
	seedExport(t, filepath.Join(root, ".modernpath", "other"))
	report := prepareReport{DocsState: "unknown"}
	localDocsState(root, &config.Config{SystemID: 17, SystemSlug: "bound"}, &report)
	if report.DocsState != "missing" {
		t.Fatalf("wrong-System export must be missing, got %+v", report)
	}
}

func TestPrepareNeverCallsOlderDocumentsCurrentAndHandlesRefusal(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
		body string
	}{
		{"older document", http.StatusOK, `{"data":{"documents":[{"updated_at":"2026-10-18T00:00:00"}],"next_cursor":null}}`},
		{"unauthorized", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"malformed success", http.StatusOK, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			report := prepareReport{DocsState: "unknown", ExportGeneratedAt: "2026-10-19T00:00:00Z"}
			checkLiveDocuments(&authenticatedClient{client: srv.Client(), baseURL: srv.URL, token: "test"}, 17, &report)
			if report.DocsState != "unknown" {
				t.Fatalf("must not assert current: %+v", report)
			}
			if tc.name == "older document" && report.DocsMetadata != "checked" {
				t.Fatalf("real terminal page with null cursor must count as checked: %+v", report)
			}
			if tc.name == "malformed success" && report.DocsMetadata != "unavailable" {
				t.Fatalf("malformed success must be unavailable: %+v", report)
			}
			if report.DocsDetail == "" {
				t.Fatal("missing explanation")
			}
		})
	}
}

func TestPrepareTreatsUnreadableCredentialAsUnknown(t *testing.T) {
	root := seedStatusWorkspace(t)
	t.Chdir(root)
	if err := config.WriteConfig(&config.Config{APIURL: "http://127.0.0.1:1", SystemID: 17}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".modernpath", "auth.json"), []byte(`{broken`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	prepareCmd.SetOut(&out)
	defer prepareCmd.SetOut(nil)
	if err := prepareCmd.Flags().Set("json", "true"); err != nil {
		t.Fatal(err)
	}
	defer prepareCmd.Flags().Set("json", "false")
	if err := runPrepare(prepareCmd, nil); err == nil {
		t.Fatal("unreadable credential must fail")
	}
	var report prepareReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Session != "unknown" || strings.Contains(strings.Join(report.NextSteps, " "), "modernpath auth --") {
		t.Fatalf("unreadable state is not a missing credential: %+v", report)
	}
}

func TestPrepareDistinguishesRejectedCredentialFromServerFailure(t *testing.T) {
	for _, tc := range []struct {
		name       string
		code       int
		session    string
		authRemedy bool
	}{
		{"rejected", http.StatusUnauthorized, "unavailable", true},
		{"server failure", http.StatusServiceUnavailable, "unknown", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tc.code)
			}))
			defer srv.Close()
			t.Chdir(seedStatusWorkspace(t))
			if err := config.WriteConfig(&config.Config{APIURL: srv.URL, SystemID: 17, SystemSlug: "example"}); err != nil {
				t.Fatal(err)
			}
			if err := config.WriteAuth(&config.Auth{Token: "test-token", Actor: "alice@example.test"}); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			prepareCmd.SetOut(&out)
			defer prepareCmd.SetOut(nil)
			if err := prepareCmd.Flags().Set("json", "true"); err != nil {
				t.Fatal(err)
			}
			defer prepareCmd.Flags().Set("json", "false")
			if err := runPrepare(prepareCmd, nil); err == nil {
				t.Fatal("failed server verification must exit non-zero")
			}
			var report prepareReport
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("JSON was contaminated: %v: %q", err, out.String())
			}
			if report.Session != tc.session || report.Access == "reachable" {
				t.Fatalf("misleading status: %+v", report)
			}
			if got := strings.Contains(strings.Join(report.NextSteps, " "), "modernpath auth --"); got != tc.authRemedy {
				t.Fatalf("auth remedy = %t, want %t: %+v", got, tc.authRemedy, report)
			}
			if calls != 1 {
				t.Fatalf("want one server probe, got %d", calls)
			}
		})
	}
}

func TestPrepareTraversesDocumentMetadataPastFivePages(t *testing.T) {
	for _, newer := range []bool{false, true} {
		t.Run(fmt.Sprintf("newer=%v", newer), func(t *testing.T) {
			requests := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				page := 1
				if cursor := r.URL.Query().Get("cursor"); cursor != "" {
					page, _ = strconv.Atoi(cursor)
				}
				if r.Method != http.MethodGet || r.URL.Query().Get("limit") != "100" || r.URL.Query().Get("metadata") != "true" {
					t.Errorf("unexpected metadata request: %s %s", r.Method, r.URL)
				}
				var next any
				if page < 7 {
					next = strconv.Itoa(page + 1)
				}
				edited := "2026-10-18T00:00:00Z"
				if newer && page == 6 {
					edited = "2026-10-20T00:00:00Z"
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"documents": []map[string]string{{"updated_at": edited}}, "next_cursor": next}})
			}))
			defer srv.Close()
			report := prepareReport{DocsState: "unknown", ExportGeneratedAt: "2026-10-19T00:00:00Z"}
			checkLiveDocuments(&authenticatedClient{client: srv.Client(), baseURL: srv.URL, token: "test"}, 17, &report)
			wantRequests, wantState := 7, "unknown"
			if newer {
				wantRequests, wantState = 6, "newer_edits"
			}
			if requests != wantRequests || report.DocsMetadata != "checked" || report.DocsState != wantState {
				t.Fatalf("requests=%d, report=%+v; want %d requests, checked and %s", requests, report, wantRequests, wantState)
			}
		})
	}
}

func TestPrepareStopsOnRepeatedDocumentCursor(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"data":{"documents":[],"next_cursor":"same"}}`))
	}))
	defer srv.Close()
	report := prepareReport{DocsState: "unknown", ExportGeneratedAt: "2026-10-19T00:00:00Z"}
	checkLiveDocuments(&authenticatedClient{client: srv.Client(), baseURL: srv.URL, token: "test"}, 17, &report)
	if requests != 2 || report.DocsMetadata != "unavailable" || report.DocsState != "unknown" {
		t.Fatalf("requests=%d, report=%+v; want repeated cursor to stop without claiming freshness", requests, report)
	}
}

func TestPrepareLaterDocumentPageFailureRemainsUnknown(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 6 {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprintf(w, `{"data":{"documents":[],"next_cursor":"%d"}}`, requests)
	}))
	defer srv.Close()
	report := prepareReport{DocsState: "unknown", ExportGeneratedAt: "2026-10-19T00:00:00Z"}
	checkLiveDocuments(&authenticatedClient{client: srv.Client(), baseURL: srv.URL, token: "test"}, 17, &report)
	if requests != 6 || report.DocsMetadata != "unavailable" || report.DocsState != "unknown" {
		t.Fatalf("requests=%d, report=%+v; want unavailable after late failure", requests, report)
	}
}

// preparedReport runs prepare in the current folder, as text and with --json.
func preparedReport(t *testing.T) (string, map[string]any, error) {
	t.Helper()
	text, _, err := runAskStreams(t, "prepare")
	stdout, _, jsonErr := runAskStreams(t, "prepare", "--json")
	if (err == nil) != (jsonErr == nil) {
		t.Fatalf("prepare and prepare --json disagree on the exit: %v, %v", err, jsonErr)
	}
	var report map[string]any
	if decodeErr := json.Unmarshal([]byte(stdout), &report); decodeErr != nil {
		t.Fatalf("prepare --json: %v: %q", decodeErr, stdout)
	}
	return text, report, err
}

// Epic 547, criterion f490a2de:
// in a checkout root that holds none of the files install --check compares in
// whole, prepare says Kit: not installed, gives kit not_installed and no
// kit_differences with --json, lists the next steps of a drifted kit and exits
// non-zero. Any one such file, an earlier kit's included, makes the kit
// drifted; a managed block in a file of the team's does not count.
// TC-FH-6 deb70a69-c934-4bd6-9918-498fd834d164
func TestPrepareTellsAKitThatIsNotInstalled(t *testing.T) {
	assets, err := kit.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	kitTargets := map[string]bool{}
	for _, asset := range assets {
		for _, target := range kit.TargetsForAsset(asset) {
			kitTargets[target] = true
		}
	}
	retired, err := kit.RetiredTargets()
	if err != nil {
		t.Fatal(err)
	}
	retiredTargets := map[string]bool{}
	for _, target := range retired {
		retiredTargets[target] = true
	}
	workspace := func(t *testing.T) string {
		t.Helper()
		t.Setenv("HOME", t.TempDir())
		root := t.TempDir()
		writeJSON(t, root, ".modernpath/config.json", map[string]any{"api_url": "http://127.0.0.1:1"})
		t.Chdir(root)
		return root
	}
	block := kit.BeginMarker + "\nmanaged\n" + kit.EndMarker + "\n"

	// The drifted kit's next steps, from a checkout with only the CLI reference.
	root := workspace(t)
	writeTestFile(t, root, ".modernpath/cli-reference.md", "an older reference\n")
	_, drifted, _ := preparedReport(t)
	if drifted["kit"] != "drifted" {
		t.Fatalf("a checkout with the CLI reference has a drifted kit: %v", drifted)
	}

	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{"no kit file", nil},
		{"only managed blocks in the team's files", map[string]string{"AGENTS.md": "# Team\n\n" + block, "CLAUDE.md": block, ".github/copilot-instructions.md": block}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := workspace(t)
			for path, body := range tc.files {
				writeTestFile(t, root, path, body)
			}
			text, report, err := preparedReport(t)
			if err == nil {
				t.Fatalf("a kit that is not installed keeps prepare non-zero:\n%s", text)
			}
			if !strings.Contains(text, "\nKit: not installed\n") {
				t.Fatalf("prepare must say Kit: not installed:\n%s", text)
			}
			if report["kit"] != "not_installed" {
				t.Fatalf("--json kit = %v, want not_installed", report["kit"])
			}
			if _, present := report["kit_differences"]; present {
				t.Fatalf("--json gives no kit_differences for a kit that is not installed: %v", report["kit_differences"])
			}
			if fmt.Sprint(report["next_steps"]) != fmt.Sprint(drifted["next_steps"]) {
				t.Fatalf("next steps = %v, want the drifted kit's %v", report["next_steps"], drifted["next_steps"])
			}
		})
	}

	// A folder with no .modernpath folder at or above it: modernpath init
	// first, then the drifted kit's install steps. There is no session to
	// check, so the session's steps that follow them in a checkout are absent.
	t.Run("no .modernpath folder", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		t.Chdir(t.TempDir())
		var want []any
		for _, step := range drifted["next_steps"].([]any) {
			want = append(want, step)
			if step == "modernpath install --check" {
				break
			}
		}
		if len(want) == 0 || want[0] != "modernpath init" || want[len(want)-1] != "modernpath install --check" {
			t.Fatalf("the drifted kit's next steps start with modernpath init and include modernpath install --check: %v", drifted["next_steps"])
		}
		text, report, err := preparedReport(t)
		if err == nil {
			t.Fatalf("a kit that is not installed keeps prepare non-zero:\n%s", text)
		}
		if !strings.Contains(text, "\nKit: not installed\n") {
			t.Fatalf("prepare must say Kit: not installed:\n%s", text)
		}
		if report["kit"] != "not_installed" {
			t.Fatalf("--json kit = %v, want not_installed", report["kit"])
		}
		if _, present := report["kit_differences"]; present {
			t.Fatalf("--json gives no kit_differences for a kit that is not installed: %v", report["kit_differences"])
		}
		if fmt.Sprint(report["next_steps"]) != fmt.Sprint(want) {
			t.Fatalf("next steps = %v, want %v", report["next_steps"], want)
		}
	})

	// Each kind of file install --check compares in whole counts as installed.
	for _, path := range []string{
		".modernpath/cli-reference.md",
		".modernpath/skill-references.json",
		".modernpath/rdd/PROCESS.md",
		".modernpath/rdd/skills/rdd-start/SKILL.md",
		".agents/skills/rdd-start/SKILL.md",
		".agents/skills/mp-knowledge-search/SKILL.md",
		".claude/skills/rdd-start/SKILL.md",
		".claude/skills/mp-knowledge-search/SKILL.md",
		".claude/agents/rdd-cold-reviewer.md",
		".codex/agents/rdd-pr-reviewer.toml",
		".claude/rdd/PROCESS.md",
		".claude/hooks/rdd-gate.sh",
	} {
		t.Run("only "+path, func(t *testing.T) {
			generated := path == ".modernpath/cli-reference.md" || path == ".modernpath/skill-references.json"
			if !generated && !kitTargets[path] && !retiredTargets[path] {
				t.Fatalf("%s is neither a kit file nor a file of an earlier kit", path)
			}
			root := workspace(t)
			body := "edited\n"
			if path == ".modernpath/skill-references.json" {
				body = "[]\n" // a list, as an earlier install wrote it
			}
			writeTestFile(t, root, path, body)
			text, report, err := preparedReport(t)
			if err == nil || report["kit"] != "drifted" || !strings.Contains(text, "\nKit: drifted\n") {
				t.Fatalf("with %s the kit is drifted: %v %v\n%s", path, err, report["kit"], text)
			}
			if differences, _ := report["kit_differences"].([]any); len(differences) == 0 {
				t.Fatalf("a drifted kit keeps its differences: %v", report)
			}
		})
	}

	// A kit this CLI installed matches, as before.
	t.Run("installed", func(t *testing.T) {
		root := workspace(t)
		if _, err := kit.Install(root, kit.Generated{Target: cliReferenceTarget, Body: []byte(renderCLIReference(rootCmd))}); err != nil {
			t.Fatal(err)
		}
		_, report, _ := preparedReport(t)
		if report["kit"] != "matches" {
			t.Fatalf("an installed kit matches: %v", report["kit"])
		}
	})
}

// anotherSystemsExport is a checkout bound to system 9 (legacy-orders) whose
// export of that slug is on disk, served by a server that lists system 9 and
// records whether the live document list was read.
func anotherSystemsExport(t *testing.T, docsExport any, withExport bool) (string, *[]string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/systems":
			_, _ = w.Write([]byte(`[{"id":9,"name":"Legacy orders","slug":"legacy-orders"}]`))
		case "/api/systems/9/documents":
			_, _ = w.Write([]byte(`{"data":{"documents":[],"next_cursor":null}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	root := t.TempDir()
	cfg := map[string]any{"api_url": srv.URL, "system_id": 9, "system_name": "Legacy orders", "system_slug": "legacy-orders"}
	if docsExport != nil {
		cfg["docs_export"] = docsExport
	}
	writeJSON(t, root, ".modernpath/config.json", cfg)
	writeTestFile(t, root, ".modernpath/auth.json", `{"token":"test-token"}`)
	if withExport {
		writeTestFile(t, root, ".modernpath/legacy-orders/docs_push_manifest.json", `{"generated_at":"2026-10-19T12:00:00Z"}`)
	}
	t.Chdir(root)
	return root, &paths
}

// docsLines is prepare's Docs: line and the line after it.
func docsLines(text string) (string, string) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "Docs: ") && i+1 < len(lines) {
			return line, lines[i+1]
		}
	}
	return "", ""
}

// Epic 547, criterion 901a4d81:
// where the binding's docs_export holds the binding's system_slug with another
// System's id and that slug's export is on disk, prepare says Docs: missing,
// names both Systems on the next line, reads no live document list and gives
// the next steps of a missing export.
// TC-FH-8 346ccd9c-9308-4f8b-ac33-9ce709e747d1
func TestPrepareNamesAnotherSystemsLocalExport(t *testing.T) {
	const detail = "the local export of legacy-orders was synced for system 4, not for the bound system 9"
	readDocuments := func(paths *[]string) bool {
		for _, p := range *paths {
			if p == "/api/systems/9/documents" {
				return true
			}
		}
		return false
	}

	_, paths := anotherSystemsExport(t, map[string]any{"system_id": 4, "system_slug": "legacy-orders"}, true)
	text, report, err := preparedReport(t)
	if err == nil {
		t.Fatalf("a missing export keeps prepare non-zero:\n%s", text)
	}
	docs, next := docsLines(text)
	if !strings.HasPrefix(docs, "Docs: missing (") || next != detail {
		t.Fatalf("prepare must say Docs: missing and then %q, got %q / %q:\n%s", detail, docs, next, text)
	}
	if docs != "Docs: missing (local sync: —; export: —)" || report["docs_metadata"] != "not_checked" {
		t.Fatalf("no export time is read and docs_metadata stays not_checked: %q, %v", docs, report["docs_metadata"])
	}
	if report["docs_state"] != "missing" || report["docs_detail"] != detail {
		t.Fatalf("--json: docs_state %v, docs_detail %v", report["docs_state"], report["docs_detail"])
	}
	if readDocuments(paths) {
		t.Fatalf("prepare must read no live document list: %v", *paths)
	}

	// The next steps of a missing export: the same checkout without the export.
	_, _ = anotherSystemsExport(t, map[string]any{"system_id": 4, "system_slug": "legacy-orders"}, false)
	_, missing, _ := preparedReport(t)
	if missing["docs_state"] != "missing" || missing["docs_detail"] != nil {
		t.Fatalf("without the export the docs are missing with no detail: %v", missing)
	}
	if fmt.Sprint(report["next_steps"]) != fmt.Sprint(missing["next_steps"]) || !strings.Contains(fmt.Sprint(report["next_steps"]), "modernpath docs sync") {
		t.Fatalf("next steps = %v, want a missing export's %v", report["next_steps"], missing["next_steps"])
	}

	// An unreadable credential: missing with the line, and the next steps of a
	// missing export in that session.
	root, _ := anotherSystemsExport(t, map[string]any{"system_id": 4, "system_slug": "legacy-orders"}, true)
	writeTestFile(t, root, ".modernpath/auth.json", "{broken")
	text, report, _ = preparedReport(t)
	if _, next := docsLines(text); next != detail || report["docs_state"] != "missing" {
		t.Fatalf("with an unreadable credential the line still shows:\n%s", text)
	}
	unreadable := report["next_steps"]
	root, _ = anotherSystemsExport(t, map[string]any{"system_id": 4, "system_slug": "legacy-orders"}, false)
	writeTestFile(t, root, ".modernpath/auth.json", "{broken")
	_, report, _ = preparedReport(t)
	if fmt.Sprint(unreadable) != fmt.Sprint(report["next_steps"]) {
		t.Fatalf("next steps = %v, want a missing export's %v", unreadable, report["next_steps"])
	}

	// The record names the bound System, another slug, or nothing: as before.
	for _, tc := range []struct {
		name   string
		record any
	}{
		{"the bound System's own export", map[string]any{"system_id": 9, "system_slug": "legacy-orders"}},
		{"another System's export of another slug", map[string]any{"system_id": 4, "system_slug": "orders-old"}},
		{"no record, written by an earlier CLI", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, paths := anotherSystemsExport(t, tc.record, true)
			text, report, _ := preparedReport(t)
			if report["docs_state"] == "missing" || strings.Contains(text, "was synced for system") {
				t.Fatalf("the export is the bound System's as far as the record says: %v\n%s", report["docs_state"], text)
			}
			if !readDocuments(paths) {
				t.Fatalf("the live document check still runs: %v", *paths)
			}
		})
	}
}

func TestPrepareExplainsKitFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := chdirTemp(t)
	writeJSON(t, root, ".modernpath/config.json", map[string]any{"api_url": "http://127.0.0.1:1"})
	writeTestFile(t, root, ".modernpath/skill-references.json", "{")
	text, report, err := preparedReport(t)
	if err == nil || !strings.Contains(text, "parse .modernpath/skill-references.json") || !strings.Contains(fmt.Sprint(report["kit_error"]), "parse .modernpath/skill-references.json") {
		t.Fatalf("no check diagnostic: %s %v", text, report)
	}
}

// gitPrepareWorkspace is a bound workspace root outside every .modernpath
// ancestor whose credential cannot be read, so prepare needs no server.
// With checkout, the root is a new Git work tree.
func gitPrepareWorkspace(t *testing.T, checkout bool) string {
	t.Helper()
	root := seedStatusWorkspace(t)
	t.Chdir(root)
	if err := config.WriteConfig(&config.Config{APIURL: "http://127.0.0.1:1", SystemID: 17}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".modernpath", "auth.json"), []byte(`{broken`), 0o600); err != nil {
		t.Fatal(err)
	}
	if checkout {
		if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
	}
	return root
}

// successfulPrepareWorkspace is a bound workspace root whose every other
// prepare check passes: an accepted credential, a reachable System, the
// installed kit, a current docs export and the update check off. With
// checkout, the root is a new Git work tree.
func successfulPrepareWorkspace(t *testing.T, checkout bool) string {
	t.Helper()
	t.Setenv("MODERNPATH_NO_UPDATE_CHECK", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/systems":
			_, _ = w.Write([]byte(`[{"id":17,"name":"Example"}]`))
		case "/api/systems/17/documents":
			_, _ = w.Write([]byte(`{"data":{"documents":[{"id":2,"updated_at":"2026-10-18T12:00:00"}],"next_cursor":null}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	root := seedStatusWorkspace(t)
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, ".modernpath", "example"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".modernpath", "example", "docs_push_manifest.json"), []byte(`{"generated_at":"2026-10-19T12:00:00Z"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := config.WriteConfig(&config.Config{APIURL: srv.URL, SystemID: 17, SystemName: "Example", SystemSlug: "example"}); err != nil {
		t.Fatal(err)
	}
	if err := config.WriteAuth(&config.Auth{Token: "test-token", Actor: "alice@example.test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := kit.Install(root, kit.Generated{Target: cliReferenceTarget, Body: []byte(renderCLIReference(rootCmd))}); err != nil {
		t.Fatal(err)
	}
	if checkout {
		if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
	}
	return root
}

func gitLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Git:") {
			lines = append(lines, line)
		}
	}
	return lines
}

const prepareGitAdvice = "; branch, pull request and merge steps are not available. A local test run is not CI, a merge or a deployment."

// SR-5406
// TestCase 9f9a851f-ccb9-4219-81e6-91e71c60a1a4
func TestPrepareNamesAMissingGitCheckoutOnceAndKeepsItsExitStatus(t *testing.T) {
	gitPath := os.Getenv("PATH")
	gitPrepareWorkspace(t, true)
	_, withCheckout, checkoutErr := preparedReport(t)

	root := gitPrepareWorkspace(t, false)
	text, report, err := preparedReport(t)
	if report["git"] != "none" {
		t.Fatalf("git = %v, want none", report["git"])
	}
	resolved, _ := filepath.EvalSymlinks(root)
	lines := gitLines(text)
	if len(lines) != 1 || (lines[0] != "Git: no checkout at "+root+prepareGitAdvice && lines[0] != "Git: no checkout at "+resolved+prepareGitAdvice) {
		t.Fatalf("want exactly one Git line naming %s, got %q in:\n%s", root, lines, text)
	}
	if (err == nil) != (checkoutErr == nil) || !reflect.DeepEqual(report["next_steps"], withCheckout["next_steps"]) {
		t.Fatalf("the Git state changed the exit or the Next lines: %v vs %v; %v vs %v", err, checkoutErr, report["next_steps"], withCheckout["next_steps"])
	}

	t.Setenv("PATH", "")
	text, report, err = preparedReport(t)
	lines = gitLines(text)
	if report["git"] != "unavailable" || len(lines) != 1 || lines[0] != "Git: not available"+prepareGitAdvice {
		t.Fatalf("git cannot run: git=%v lines=%q\n%s", report["git"], lines, text)
	}
	if (err == nil) != (checkoutErr == nil) || !reflect.DeepEqual(report["next_steps"], withCheckout["next_steps"]) {
		t.Fatalf("git unavailable changed the exit or the Next lines: %v; %v", err, report["next_steps"])
	}

	// An otherwise successful prepare stays successful in a checkout,
	// without one and without Git.
	t.Setenv("PATH", gitPath)
	for _, state := range []struct {
		name     string
		checkout bool
		noGit    bool
		git      string
	}{{"checkout", true, false, "checkout"}, {"no checkout", false, false, "none"}, {"git unavailable", false, true, "unavailable"}} {
		successfulPrepareWorkspace(t, state.checkout)
		if state.noGit {
			t.Setenv("PATH", "")
		}
		text, report, err := preparedReport(t)
		if err != nil || report["git"] != state.git {
			t.Fatalf("%s: an otherwise successful prepare must exit 0: err=%v git=%v\n%s", state.name, err, report["git"], text)
		}
		t.Setenv("PATH", gitPath)
	}

	// The unbound path has no bound root: git is unknown and no line prints.
	t.Chdir(t.TempDir())
	text, report, _ = preparedReport(t)
	if report["git"] != "unknown" || len(gitLines(text)) != 0 {
		t.Fatalf("an unbound folder: git=%v lines=%q", report["git"], gitLines(text))
	}
}

// SR-5406
// TestCase 6044ffcb-9902-43a9-b482-1824f1474807
func TestPrepareInAGitCheckoutPrintsNoGitLineAndTheKitNamesTheGitLine(t *testing.T) {
	gitPrepareWorkspace(t, true)
	text, report, _ := preparedReport(t)
	if report["git"] != "checkout" || len(gitLines(text)) != 0 {
		t.Fatalf("a checkout: git=%v lines=%q", report["git"], gitLines(text))
	}

	read := func(asset string) string {
		body, err := fs.ReadFile(kit.Assets(), asset)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(string(body)), " ")
	}
	start := read("assets/rdd/skills/rdd-start/SKILL.md")
	for _, phrase := range []string{"`Git:` line", "repeat that line once in the session report", "never describe a local check as CI, a merge or a deployment"} {
		if !strings.Contains(start, phrase) {
			t.Errorf("rdd-start lacks %q", phrase)
		}
	}
	for _, skill := range []string{"rdd-epic-plan", "rdd-epic-complete"} {
		if !strings.Contains(read("assets/rdd/skills/"+skill+"/SKILL.md"), "`modernpath epics gates schema review --phase <phase> <id>`") {
			t.Errorf("%s does not name epics gates schema review", skill)
		}
	}
}
