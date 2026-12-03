package cmd

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/modernpath/cli/internal/api"
	"github.com/modernpath/cli/internal/config"
	"github.com/modernpath/cli/internal/platform"
	"github.com/modernpath/cli/internal/zitadel"
)

// REQ-CROSS-405: the interactive picker labelled each system
// "<name> - <description>" and nothing else, so two systems that share a name
// — the common shape when a workspace is re-created — were two identical rows
// and the choice was a coin flip. The non-tty path has always printed the id
// (chooseSystemWithoutTerminal); the picker must carry it too.
func TestSystemPickerLabelsCarryTheSystemId(t *testing.T) {
	items := systemPickerItems([]api.System{
		{ID: 41, Name: "ModernPath", Description: "the platform"},
		{ID: 77, Name: "ModernPath", SystemType: "service"},
	})
	if len(items) != 3 || items[0] != "+ New project" {
		t.Fatalf("the picker still offers a new project first, got %v", items)
	}
	if !strings.Contains(items[1], "41") || !strings.Contains(items[2], "77") {
		t.Fatalf("every label must carry its system id, got %v", items[1:])
	}
	if items[1] == items[2] {
		t.Fatalf("two identically named systems must not render the same label: %q", items[1])
	}
	for _, want := range []string{"ModernPath", "the platform"} {
		if !strings.Contains(items[1], want) {
			t.Errorf("the label must keep %q, got %q", want, items[1])
		}
	}
	// A system with no description still falls back to its type, as before.
	if !strings.Contains(items[2], "service") {
		t.Errorf("a description-less system keeps its type, got %q", items[2])
	}
}

// REQ-CROSS-405 — `init` reaches a signed-in, bound workspace or names the
// step; the API client carries explicit credential statements. A fresh checkout used to reach the listing with no
// credential and print the server's 401.

const initGoodToken = "good-token"

// initFakeServer answers the health check, lists systems for the good bearer
// and serves an export job whose download is a one-file zip. It records every
// request path so a test can assert what was — and was not — sent.
type initFakeServer struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
	systems  []map[string]any
	// listStatus, when non-zero, is answered on the listing regardless of
	// the bearer (S4: a refused listing).
	listStatus int
}

func newInitFakeServer(t *testing.T, systems ...map[string]any) *initFakeServer {
	t.Helper()
	if len(systems) == 0 {
		systems = []map[string]any{{"id": 1, "name": "Demo System", "slug": "demo-system", "description": "one"}}
	}
	f := &initFakeServer{systems: systems}
	f.Server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.Close)
	return f
}

// newInitPlatformFakeServer is newInitFakeServer registered as a shared
// platform API host, so platform.Prepare rewrites core's `/api/...` paths onto
// the `/api/ex` prefix the Gateway routes and the fail-closed `/api/ex/_health`
// case applies. It reproduces the production topology (api.modernpath.ai) that
// an httptest server otherwise never matches, since platformOrigins is a fixed
// baked-in set. ProjectID is left empty so an opaque bearer is attached
// unchanged (no JWT audience pre-check); the edge authorizes any bearer it is
// sent.
func newInitPlatformFakeServer(t *testing.T, systems ...map[string]any) *initFakeServer {
	t.Helper()
	f := newInitFakeServer(t, systems...)
	u, err := url.Parse(f.URL)
	if err != nil {
		t.Fatalf("parse fake server URL: %v", err)
	}
	restore := platform.SetPlatformOriginsForTest(map[string]zitadel.Profile{
		u.Scheme + "://" + u.Host: {APIURL: f.URL},
	})
	t.Cleanup(restore)
	return f
}

// initCorePath is core's own path for a request the platform edge received
// under `/api/ex`.
func initCorePath(p string) string {
	if strings.HasPrefix(p, "/api/ex/") {
		return "/api" + strings.TrimPrefix(p, "/api/ex")
	}
	return p
}

func (f *initFakeServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	f.mu.Unlock()

	authorized := func() bool {
		if r.Header.Get("Authorization") == "Bearer "+initGoodToken {
			return true
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
		return false
	}
	reply := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}

	p := r.URL.Path
	switch {
	case p == "/_health":
		// A non-platform host (a dev server, an operator --api-url) answers
		// health unauthenticated; platform.Prepare leaves this path alone.
		reply(http.StatusOK, map[string]string{"status": "ok"})
	case p == "/api/ex/_health":
		// The platform edge fails closed: it authenticates every route it
		// fronts, core's health check included, so an unauthenticated probe is
		// answered 401 no matter how healthy the server is (REQ-CROSS-290/405).
		// A reachability preflight that omits the stored bearer dies here.
		if authorized() {
			reply(http.StatusOK, map[string]string{"status": "ok"})
		}
	case (p == "/api/systems" || p == "/api/ex/systems") && r.Method == http.MethodGet:
		if f.listStatus != 0 {
			reply(f.listStatus, map[string]string{"error": http.StatusText(f.listStatus)})
			return
		}
		if authorized() {
			reply(http.StatusOK, f.systems)
		}
	case strings.HasSuffix(p, "/export/jobs") && r.Method == http.MethodPost:
		if authorized() {
			// Core answers its own `/api/...` paths, whatever prefix the edge
			// added; the client resolves them against its API base (REQ-OBAN-018).
			base := initCorePath(p) + "/job1"
			reply(http.StatusAccepted, map[string]string{"export_id": "job1", "status": "queued", "poll_path": base, "link_path": base + "/link"})
		}
	case strings.HasSuffix(p, "/export/jobs/job1"):
		if authorized() {
			reply(http.StatusOK, map[string]any{"export_id": "job1", "status": "ready", "error": nil})
		}
	case strings.HasSuffix(p, "/export/jobs/job1/link"):
		if authorized() {
			// The filesystem store's link is the API's own file route.
			reply(http.StatusOK, map[string]string{
				"url":        strings.TrimSuffix(initCorePath(p), "/link") + "/file",
				"filename":   "demo-system.modernpath.zip",
				"expires_at": "2026-09-28T12:15:00Z",
			})
		}
	case strings.HasSuffix(p, "/export/jobs/job1/file"):
		if authorized() {
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			var systemID int
			if _, err := fmt.Sscanf(initCorePath(p), "/api/systems/%d/export/jobs/job1/file", &systemID); err != nil {
				reply(http.StatusBadRequest, map[string]string{"error": "missing export System"})
				return
			}
			slug := ""
			for _, system := range f.systems {
				if fmt.Sprint(system["id"]) == fmt.Sprint(systemID) {
					slug, _ = system["slug"].(string)
					break
				}
			}
			if slug == "" {
				reply(http.StatusNotFound, map[string]string{"error": "unknown export System"})
				return
			}
			entry, _ := zw.Create(".modernpath/" + slug + "/README.md")
			_, _ = entry.Write([]byte("# demo\n"))
			manifest, _ := zw.Create(".modernpath/" + slug + "/docs_push_manifest.json")
			_, _ = manifest.Write([]byte(`{"version":1,"system_doc_files":{},"generated_at":"2026-09-20T12:00:00.123456Z"}`))
			_ = zw.Close()
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(buf.Bytes())
		}
	case p == "/api/v1/sync/prepare-inputs":
		if authorized() {
			reply(http.StatusOK, map[string]any{"data": map[string]any{
				"system":           map[string]any{"id": 1, "name": "Demo System", "slug": f.systems[0]["slug"]},
				"contract_version": 1, "held_piece_count": 0,
				"documents_updated_at": "2026-09-21T09:00:00Z",
				"active_releases":      []any{map[string]any{"slug": "release-1", "status": "active", "source_tag": "USER:2026-09-20"}},
				"pending_decisions":    []any{},
			}})
		}
	case p == "/api/search" || p == "/api/docs/read" || p == "/api/files/read":
		if authorized() {
			reply(http.StatusOK, map[string]any{"data": map[string]any{}})
		}
	default:
		reply(http.StatusNotFound, map[string]string{"error": "not found"})
	}
}

func (f *initFakeServer) saw(prefix string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.requests {
		if strings.HasPrefix(r, prefix) {
			return true
		}
	}
	return false
}

func (f *initFakeServer) requestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *initFakeServer) matchingRequests(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	count := 0
	for _, request := range f.requests {
		if strings.HasPrefix(request, prefix) {
			count++
		}
	}
	return count
}

// initTestSetup enters a fresh temp workspace, points the global --api-url at
// the fake server, forces non-interactive stdin and resets init's flags.
func initTestSetup(t *testing.T, srv *initFakeServer) string {
	t.Helper()
	root := chdirTemp(t)
	savedURL, savedID, savedName, savedForce, savedTTY := apiURL, systemIDFlag, systemNameFlag, force, stdinIsTerminal
	apiURL, systemIDFlag, systemNameFlag, force = srv.URL, 0, "", false
	stdinIsTerminal = func() bool { return false }
	t.Cleanup(func() {
		apiURL, systemIDFlag, systemNameFlag, force, stdinIsTerminal = savedURL, savedID, savedName, savedForce, savedTTY
	})
	return root
}

func writeInitAuth(t *testing.T, root, token string, expiry time.Time) {
	t.Helper()
	auth := map[string]string{"token": token}
	if !expiry.IsZero() {
		auth["expires_at"] = expiry.UTC().Format(time.RFC3339)
	}
	data, _ := json.Marshal(auth)
	writeTestFile(t, root, ".modernpath/.gitignore", "auth.json\nconfig.json\n")
	writeTestFile(t, root, ".modernpath/auth.json", string(data))
}

// runCapturing runs fn with stdout and stderr (and the color writers the
// print helpers use) captured into one string.
func runCapturing(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, _ := os.Pipe()
	savedOut, savedErr, savedCOut, savedCErr := os.Stdout, os.Stderr, color.Output, color.Error
	os.Stdout, os.Stderr, color.Output, color.Error = w, w, w, w
	err := fn()
	_ = w.Close()
	os.Stdout, os.Stderr, color.Output, color.Error = savedOut, savedErr, savedCOut, savedCErr
	out, _ := io.ReadAll(r)
	return string(out), err
}

func boundSystemID(t *testing.T, root string) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".modernpath", "config.json"))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		SystemID int `json:"system_id"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg.SystemID
}

// S1 — no credential: init names the auth command for this server, lists
// nothing and writes no binding.
func TestInitWithoutCredentialNamesAuthAndListsNothing(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	systemIDFlag = 1

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err == nil {
		t.Fatalf("init with no credential must exit non-zero\n%s", out)
	}
	repair := authRepairCommand(srv.URL)
	if !strings.Contains(err.Error(), repair) {
		t.Fatalf("init must name %q as the next step, got: %v\n%s", repair, err, out)
	}
	if srv.saw("GET /api/systems") {
		t.Fatalf("init listed systems with no credential: %v", srv.requests)
	}
	if got := boundSystemID(t, root); got != 0 {
		t.Fatalf("init wrote a binding (system %d) with no credential", got)
	}
}

// S1, expired arm — a stored token whose expiry has passed counts as missing
// and the refusal names the expiry.
func TestInitWithExpiredCredentialNamesExpiryAndListsNothing(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	systemIDFlag = 1
	expiry := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	writeInitAuth(t, root, "stale-token", expiry)

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err == nil {
		t.Fatalf("init with an expired credential must exit non-zero\n%s", out)
	}
	for _, want := range []string{expiry.Format(time.RFC3339), authRepairCommand(srv.URL)} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("refusal must carry %q, got: %v", want, err)
		}
	}
	if srv.saw("GET /api/systems") {
		t.Fatalf("init listed systems with an expired credential: %v", srv.requests)
	}
	if got := boundSystemID(t, root); got != 0 {
		t.Fatalf("init wrote a binding (system %d) with an expired credential", got)
	}
}

// S2 — signed in with one system: init binds it and status reads the binding.
func TestInitSignedInWithOneSystemBindsIt(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
	// Epic 547 (32f7bfa3): without a terminal init no longer binds the only
	// System by itself, so the System is named.
	systemIDFlag = 1

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("signed-in init with one system: %v\n%s", err, out)
	}
	if got := boundSystemID(t, root); got != 1 {
		t.Fatalf("bound system = %d, want 1\n%s", got, out)
	}
	status, err := runCapturing(t, func() error { return statusCmd.RunE(statusCmd, nil) })
	if err != nil {
		t.Fatalf("status after init: %v\n%s", err, status)
	}
	if !strings.Contains(status, "System:  Demo System (ID: 1)") {
		t.Fatalf("status must print the bound system, got:\n%s", status)
	}
}

// init ends by naming the next command. Before 'modernpath install' runs there
// is no AGENTS.md telling an agent what to read, so the receipt alone left
// the order to be learned from install --help.
func TestInitNamesInstallAsTheNextStep(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
	// Epic 547 (32f7bfa3): without a terminal init no longer binds the only
	// System by itself, so the System is named.
	systemIDFlag = 1

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("signed-in init with one system: %v\n%s", err, out)
	}
	want := "Next: run 'modernpath install' to add the delivery process and agent instructions to this checkout."
	if !strings.Contains(out, want) {
		t.Fatalf("init output must end with %q, got:\n%s", want, out)
	}
	if idx := strings.Index(out, want); idx < strings.Index(out, "operation: initialized") {
		t.Fatalf("the next step must follow the receipt, got:\n%s", out)
	}
}

func TestInitReservedSlugUsesNestedRootAndPreservesCLIState(t *testing.T) {
	srv := newInitFakeServer(t, map[string]any{"id": 1, "name": "Runtime", "slug": "runtime"})
	root := initTestSetup(t, srv)
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
	// Epic 547 (32f7bfa3): without a terminal init no longer binds the only
	// System by itself, so the System is named.
	systemIDFlag = 1
	if err := os.MkdirAll(filepath.Join(root, ".modernpath", "runtime"), 0o755); err != nil {
		t.Fatal(err)
	}
	const sentinel = "cli-owned state"
	if err := os.WriteFile(filepath.Join(root, ".modernpath", "runtime", "state.json"), []byte(sentinel), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init reserved slug: %v\n%s", err, out)
	}
	if got, err := os.ReadFile(filepath.Join(root, ".modernpath", "runtime", "state.json")); err != nil || string(got) != sentinel {
		t.Fatalf("CLI state = %q, %v; want preserved sentinel", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".modernpath", "docs", "runtime", "README.md")); err != nil {
		t.Fatalf("reserved export was not installed under docs/runtime: %v", err)
	}
}

func TestInitForceRefreshesLegacyRootInPlace(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
	// Epic 547 (32f7bfa3): without a terminal init no longer binds the only
	// System by itself, so the System is named.
	systemIDFlag = 1
	legacy := filepath.Join(root, ".modernpath", "docs", "demo-system")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "blueprint.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "stale.md"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	force = true
	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("forced init: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(legacy, "stale.md")); !os.IsNotExist(err) {
		t.Fatalf("force init left stale legacy file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(legacy, "README.md")); err != nil {
		t.Fatalf("force init did not refresh legacy root in place: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".modernpath", "demo-system")); !os.IsNotExist(err) {
		t.Fatalf("force init created a duplicate flat root: %v", err)
	}
}

// S3 — several systems: --system-id binds that one; with no flag and no
// terminal, init lists them and names --system-id instead of prompting.
func TestInitWithSeveralSystemsBindsTheFlaggedOneOrNamesTheFlag(t *testing.T) {
	two := []map[string]any{
		{"id": 1, "name": "Alpha", "slug": "alpha"},
		{"id": 2, "name": "Beta", "slug": "beta"},
	}
	srv := newInitFakeServer(t, two...)
	root := initTestSetup(t, srv)
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err == nil {
		t.Fatalf("non-interactive init with several systems and no flag must stop\n%s", out)
	}
	if !strings.Contains(err.Error(), "--system-id") {
		t.Fatalf("the refusal must name --system-id, got: %v", err)
	}
	for _, name := range []string{"Alpha", "Beta"} {
		if !strings.Contains(out, name) {
			t.Fatalf("init must list the systems to choose from; %q missing in:\n%s", name, out)
		}
	}
	if got := boundSystemID(t, root); got != 0 {
		t.Fatalf("init bound system %d without a choice", got)
	}

	systemIDFlag = 2
	out, err = runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init --system-id 2: %v\n%s", err, out)
	}
	if got := boundSystemID(t, root); got != 2 {
		t.Fatalf("bound system = %d, want 2", got)
	}
}

// S4 — the listing refused: the step and the next verb are named and no
// partial binding is left behind.
func TestInitListingRefusedNamesStepAndLeavesNoBinding(t *testing.T) {
	t.Run("401 with a stored bearer", func(t *testing.T) {
		srv := newInitFakeServer(t)
		srv.listStatus = http.StatusUnauthorized
		root := initTestSetup(t, srv)
		systemIDFlag = 1
		writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))

		out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
		if err == nil {
			t.Fatalf("a refused listing must fail init\n%s", out)
		}
		var cred credentialError
		if !errors.As(err, &cred) {
			t.Fatalf("a 401 on the listing must read as a credential statement, got: %v", err)
		}
		if !strings.Contains(err.Error(), authRepairCommand(srv.URL)) {
			t.Fatalf("the statement must name the repair command, got: %v", err)
		}
		if got := boundSystemID(t, root); got != 0 {
			t.Fatalf("init left a binding (system %d) after a refused listing", got)
		}
	})
	t.Run("503", func(t *testing.T) {
		srv := newInitFakeServer(t)
		srv.listStatus = http.StatusServiceUnavailable
		root := initTestSetup(t, srv)
		systemIDFlag = 1
		writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))

		out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
		if err == nil {
			t.Fatalf("a refused listing must fail init\n%s", out)
		}
		for _, want := range []string{"list", "modernpath init"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("the refusal must name the step and the verb that continues (%q), got: %v", want, err)
			}
		}
		if got := boundSystemID(t, root); got != 0 {
			t.Fatalf("init left a binding (system %d) after a refused listing", got)
		}
	})
}

// S6 — a bound checkout without --force keeps the early return and sends
// nothing.
func TestInitOnABoundCheckoutReturnsEarly(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	writeTestFile(t, root, ".modernpath/config.json", fmt.Sprintf(`{"api_url":%q,"system_id":1,"system_name":"Demo System"}`, srv.URL))

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init on a bound checkout: %v", err)
	}
	if !strings.Contains(out, "unchanged") || !strings.Contains(out, "system_id: 1") {
		t.Fatalf("the early return must stand, got:\n%s", out)
	}
	if n := srv.requestCount(); n != 0 {
		t.Fatalf("init on a bound checkout sent %d request(s), want none", n)
	}
}

// S5 — the api-client verbs: with no credential they name the auth command
// before any request; with a rejected token they print the credential
// statement and the repair command, never `HTTP 401` alone.
func TestAPIClientVerbsCarryTheCredentialStatements(t *testing.T) {
	verbs := []struct {
		name string
		run  func() error
	}{
		{"docs sync", func() error { return docsSyncCmd.RunE(docsSyncCmd, nil) }},
		{"search", func() error { return searchCmd.RunE(searchCmd, []string{"gateway"}) }},
		{"read-doc", func() error { return readDocCmd.RunE(readDocCmd, nil) }},
	}
	for _, v := range verbs {
		t.Run(v.name+" without a credential", func(t *testing.T) {
			srv := newInitFakeServer(t)
			root := initTestSetup(t, srv)
			writeTestFile(t, root, ".modernpath/config.json", fmt.Sprintf(`{"api_url":%q,"system_id":1,"system_name":"Demo System"}`, srv.URL))

			out, err := runCapturing(t, v.run)
			if err == nil {
				t.Fatalf("%s with no credential must exit non-zero\n%s", v.name, out)
			}
			if !strings.Contains(err.Error(), authRepairCommand(srv.URL)) {
				t.Fatalf("%s must name the auth command, got: %v\n%s", v.name, err, out)
			}
			if n := srv.requestCount(); n != 0 {
				t.Fatalf("%s sent %d request(s) with no credential, want none: %v", v.name, n, srv.requests)
			}
		})
		t.Run(v.name+" with a rejected token", func(t *testing.T) {
			srv := newInitFakeServer(t)
			root := initTestSetup(t, srv)
			writeTestFile(t, root, ".modernpath/config.json", fmt.Sprintf(`{"api_url":%q,"system_id":1,"system_name":"Demo System"}`, srv.URL))
			writeInitAuth(t, root, "revoked-token", time.Now().Add(time.Hour))

			out, err := runCapturing(t, v.run)
			if err == nil {
				t.Fatalf("%s on a rejected token must exit non-zero\n%s", v.name, out)
			}
			combined := out + "\n" + err.Error()
			if !strings.Contains(combined, "rejected the session token") || !strings.Contains(combined, authRepairCommand(srv.URL)) {
				t.Fatalf("%s must render the 401 as a credential statement with the repair command, got:\n%s", v.name, combined)
			}
			if strings.Contains(out, "HTTP 401") {
				t.Fatalf("%s printed the bare status line:\n%s", v.name, out)
			}
		})
	}
}

// Credential loading must refuse before any request.
func TestCLIRefusesBeforeAnyRequestWithoutACredential(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	writeTestFile(t, root, ".modernpath/config.json", fmt.Sprintf(`{"api_url":%q,"system_id":1}`, srv.URL))

	_, err := cliEnvLoad()
	var cred credentialError
	if !errors.As(err, &cred) {
		t.Fatalf("cliEnvLoad without a credential must return a credentialError, got: %v", err)
	}
	if n := srv.requestCount(); n != 0 {
		t.Fatalf("credential pre-check sent %d request(s) with no credential", n)
	}
}

// S1, terminal arm — with a terminal and no credential, init runs the
// sign-in for this server and lists with the credential it stored.
func TestInitWithATerminalRunsTheSignInBeforeListing(t *testing.T) {
	srv := newInitFakeServer(t)
	root := initTestSetup(t, srv)
	systemIDFlag = 1
	stdinIsTerminal = func() bool { return true }

	savedSignIn := signInForServer
	t.Cleanup(func() { signInForServer = savedSignIn })
	var signedInTo string
	signInForServer = func(baseURL string) error {
		signedInTo = baseURL
		if srv.saw("GET /api/systems") {
			t.Fatal("the listing ran before the sign-in")
		}
		writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
		return nil
	}

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init with a terminal and no credential: %v\n%s", err, out)
	}
	if signedInTo != srv.URL {
		t.Fatalf("sign-in ran for %q, want %q", signedInTo, srv.URL)
	}
	if got := boundSystemID(t, root); got != 1 {
		t.Fatalf("bound system = %d, want 1\n%s", got, out)
	}
}

// Review follow-through (PR #487, finding 8): with no binding at all, the
// api-client verbs name `modernpath init` — the on-ramp — not a system id a
// fresh checkout does not have; nothing is sent.
func TestAPIClientVerbsNameInitWhenUnbound(t *testing.T) {
	verbs := []struct {
		name string
		run  func() error
	}{
		{"docs sync", func() error { return docsSyncCmd.RunE(docsSyncCmd, nil) }},
		{"search", func() error { return searchCmd.RunE(searchCmd, []string{"gateway"}) }},
		{"read-doc", func() error { return readDocCmd.RunE(readDocCmd, nil) }},
	}
	for _, v := range verbs {
		t.Run(v.name, func(t *testing.T) {
			srv := newInitFakeServer(t)
			initTestSetup(t, srv) // a fresh temp dir: no .modernpath at all
			out, err := runCapturing(t, v.run)
			if err == nil || !strings.Contains(err.Error(), "modernpath init") {
				t.Fatalf("%s unbound must name modernpath init, got: %v\n%s", v.name, err, out)
			}
			if n := srv.requestCount(); n != 0 {
				t.Fatalf("%s sent %d request(s) unbound", v.name, n)
			}
		})
	}
}

// S7 (REQ-CROSS-405, production report 2026-09-15) — on a fail-closed platform
// host, a signed-in `init` reaches the bound workspace: its reachability
// preflight carries the stored bearer instead of dying with a bare HTTP 401.
// The edge authenticates core's health route, so a tokenless probe is answered
// 401 no matter how healthy the server is. `init`, whose probe sends
// the bearer, bound fine — `init` did not, because Client.HealthCheck omits it.
func TestInitOnFailClosedPlatformHostBindsWithStoredCredential(t *testing.T) {
	srv := newInitPlatformFakeServer(t)
	root := initTestSetup(t, srv)
	systemIDFlag = 1
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("signed-in init on a fail-closed platform host must bind, got: %v\n%s", err, out)
	}
	if strings.Contains(out, "HTTP 401") || strings.Contains(out, "health check failed") {
		t.Fatalf("init surfaced a bare health-check 401 on a platform host:\n%s", out)
	}
	if got := boundSystemID(t, root); got != 1 {
		t.Fatalf("bound system = %d, want 1\n%s", got, out)
	}
	// The preflight must have carried the bearer: the fail-closed edge only
	// answers /api/ex/_health for a probe that sent one.
	if !srv.saw("GET /api/ex/_health") {
		t.Fatalf("init never probed the platform health path: %v", srv.requests)
	}
}

// S8 (REQ-CROSS-405) — on a fail-closed platform host with NO stored credential,
// init signs in BEFORE the reachability probe. The probe would be answered 401
// if it ran first (no bearer yet), so this guards the credential-before-probe
// order that TestInitOnFailClosedPlatformHostBindsWithStoredCredential cannot:
// NewClient back-fills a stored token regardless of order, so only the sign-in
// path exercises the ordering.
func TestInitOnFailClosedPlatformHostSignsInBeforeProbing(t *testing.T) {
	srv := newInitPlatformFakeServer(t)
	root := initTestSetup(t, srv)
	systemIDFlag = 1
	stdinIsTerminal = func() bool { return true }

	savedSignIn := signInForServer
	t.Cleanup(func() { signInForServer = savedSignIn })
	signInForServer = func(baseURL string) error {
		if srv.saw("GET /api/ex/_health") {
			t.Fatal("the reachability probe ran before sign-in")
		}
		writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
		return nil
	}

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init with a terminal and no credential on a platform host: %v\n%s", err, out)
	}
	if strings.Contains(out, "HTTP 401") {
		t.Fatalf("init surfaced a bare 401:\n%s", out)
	}
	if got := boundSystemID(t, root); got != 1 {
		t.Fatalf("bound system = %d, want 1\n%s", got, out)
	}
}

// S9 (REQ-CROSS-405) — a credential the platform edge rejects at the health
// preflight renders as the credential statement with the repair command, never
// a bare HTTP 401 (the acceptance is absolute, and the preflight is now the
// first server contact). The token is locally fresh, so initCredential passes
// it through; only the server rejects it.
func TestInitPlatformHealthRejectedCredentialRendersStatement(t *testing.T) {
	srv := newInitPlatformFakeServer(t)
	root := initTestSetup(t, srv)
	systemIDFlag = 1
	writeInitAuth(t, root, "revoked-token", time.Now().Add(time.Hour))

	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err == nil {
		t.Fatalf("a rejected credential must fail init\n%s", out)
	}
	var cred credentialError
	if !errors.As(err, &cred) {
		t.Fatalf("a 401 at the health preflight must read as a credential statement, got: %v", err)
	}
	if !strings.Contains(err.Error(), authRepairCommand(srv.URL)) {
		t.Fatalf("the statement must name the repair command, got: %v", err)
	}
	if strings.Contains(out, "HTTP 401") {
		t.Fatalf("init printed the bare status line:\n%s", out)
	}
	if got := boundSystemID(t, root); got != 0 {
		t.Fatalf("init left a binding (system %d) after a rejected credential", got)
	}
}

// Epic 288 (B3) — S6 with a second System: `init` told a different System by
// an explicit flag rebinds and says so; the same System, by id or by name
// case-insensitively, is still the early return and sends nothing. The old
// export folder is kept and named; `environments` is carried from the config
// in the current directory; the per-System fields are cleared.
func TestInitWithAnExplicitDifferentSystemRebinds(t *testing.T) {
	two := []map[string]any{
		{"id": 1, "name": "Demo System", "slug": "demo-system"},
		{"id": 2, "name": "Beta", "slug": "beta"},
	}
	srv := newInitFakeServer(t, two...)
	root := initTestSetup(t, srv)
	writeTestFile(t, root, ".modernpath/config.json", fmt.Sprintf(
		`{"api_url":%q,"system_id":1,"system_name":"Demo System","system_slug":"demo-system","repository_id":5,"current_release":"r1","epic_id":3,"epic_name":"old","environments":{"test":{"system_id":77,"system_slug":"seventy-seven"}}}`, srv.URL))
	writeInitAuth(t, root, initGoodToken, time.Now().Add(time.Hour))
	writeTestFile(t, root, ".modernpath/demo-system/docs_push_manifest.json", `{"version":1}`)
	writeTestFile(t, root, ".modernpath/demo-system/README.md", "# old export\n")

	for name, set := range map[string]func(){
		"same id":   func() { systemIDFlag, systemNameFlag = 1, "" },
		"same name": func() { systemIDFlag, systemNameFlag = 0, "demo system" },
	} {
		set()
		out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		if !strings.Contains(out, "unchanged") || !strings.Contains(out, "system_id: 1") {
			t.Fatalf("%s is the early return, got:\n%s", name, out)
		}
		if n := srv.requestCount(); n != 0 {
			t.Fatalf("%s sent %d request(s), want none", name, n)
		}
	}

	systemIDFlag, systemNameFlag = 2, ""
	out, err := runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init --system-id 2 on a checkout bound to 1: %v\n%s", err, out)
	}
	if got := boundSystemID(t, root); got != 2 {
		t.Fatalf("bound system = %d, want 2: an explicit different System rebinds\n%s", got, out)
	}
	for _, want := range []string{"operation: rebound", "previous_system_id: 1", "previous_export: .modernpath/demo-system", "system_id: 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("the receipt must carry %q:\n%s", want, out)
		}
	}
	for path, want := range map[string]string{
		".modernpath/demo-system/README.md": "# old export\n",
		".modernpath/beta/README.md":        "# demo\n",
	} {
		raw, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(raw) != want {
			t.Errorf("export %s = %q, error %v; want %q", path, raw, err, want)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, ".modernpath", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["api_url"] != srv.URL || cfg["system_name"] != "Beta" || cfg["system_slug"] != "beta" {
		t.Errorf("the new binding names the selected System and the connected server, got %v", cfg)
	}
	envs, _ := cfg["environments"].(map[string]any)
	test, _ := envs["test"].(map[string]any)
	if test["system_id"] != float64(77) {
		t.Errorf("environments must be carried from the config in the current directory, got %v", cfg["environments"])
	}
	for _, cleared := range []string{"repository_id", "current_release", "epic_id", "epic_name"} {
		if _, present := cfg[cleared]; present {
			t.Errorf("%s belongs to the previous System and must be cleared, got %v", cleared, cfg[cleared])
		}
	}

	// A selection that resolves to the bound System after the listing is
	// `unchanged` too: no download, no rewrite.
	before := srv.matchingRequests("POST")
	systemIDFlag, systemNameFlag = 0, "bet"
	out, err = runCapturing(t, func() error { return initCmd.RunE(initCmd, nil) })
	if err != nil {
		t.Fatalf("init --system bet on a checkout bound to Beta: %v\n%s", err, out)
	}
	if !strings.Contains(out, "unchanged") || srv.matchingRequests("POST") != before {
		t.Fatalf("a selection equal to the bound System is unchanged with no download:\n%s", out)
	}
}

// Epic 288 (B4): the `--force` help said "Overwrite existing .modernpath
// directory", which is not what it does.
func TestInitForceHelpSaysWhatItReplaces(t *testing.T) {
	usage := initCmd.PersistentFlags().Lookup("force").Usage
	for _, want := range []string{"export folder", "binding", "below an already bound workspace"} {
		if !strings.Contains(usage, want) {
			t.Errorf("--force help must say %q, got %q", want, usage)
		}
	}
}

func TestPreviousExportRelMarkerless(t *testing.T) {
	for _, layout := range []string{"demo-system", "docs/demo-system"} {
		t.Run(layout, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, root, ".modernpath/"+layout+"/README.md", "# old export\n")
			got := previousExportRel(root, &config.Config{SystemSlug: "demo-system"})
			if want := ".modernpath/" + layout; got != want {
				t.Errorf("previous export = %q, want %q", got, want)
			}
		})
	}
	for _, slug := range []string{"rdd", "../outside", "empty", "missing", ""} {
		t.Run("reject "+slug, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, root, ".modernpath/rdd/README.md", "# process\n")
			if err := os.MkdirAll(filepath.Join(root, ".modernpath/empty"), 0755); err != nil {
				t.Fatal(err)
			}
			if got := previousExportRel(root, &config.Config{SystemSlug: slug}); got != "" {
				t.Errorf("previous export = %q for unsupported slug %q", got, slug)
			}
		})
	}
}

// Epic 547, criterion 32f7bfa3:
// without a terminal and without --json, --system-id or --system, init binds
// no System it would have to pick itself. With one System it lists it, as it
// lists several, writes no binding and names --system-id with that System's id
// and name; with none or several it keeps its errors. In each case it names
// import with the server it connected to, before the error, only where the
// current folder is its own binding folder. Run in each of the ten folder
// states, without and with --force.
// TC-FH-1 9ccbb97a-6339-44e6-8d1f-f2b599f3f1a5
func TestInitWithoutATerminalNamesTheSystemToBind(t *testing.T) {
	oneSystem := []map[string]any{{"id": 7, "name": "Legacy orders", "slug": "legacy-orders"}}
	twoSystems := []map[string]any{{"id": 3, "name": "Alpha", "slug": "alpha"}, {"id": 8, "name": "Beta", "slug": "beta"}}
	const (
		oneError     = "one system and no terminal to confirm it — run the command again with --system-id 7 to bind Legacy orders"
		noneError    = "no systems to bind — create one in the platform, then run 'modernpath init' again"
		severalError = "several systems and no terminal to choose in — run 'modernpath init --system-id <id>'"
	)
	importLine := func(server string) string {
		return "→ To upload this directory as a new System instead, run 'modernpath import --yes --api-url " + server +
			"' in it: it creates a new System with this directory as its repository.\n"
	}
	newServer := func(t *testing.T, count int) *initFakeServer {
		switch count {
		case 0:
			srv := newInitFakeServer(t)
			srv.systems = []map[string]any{}
			return srv
		case 1:
			return newInitFakeServer(t, oneSystem...)
		default:
			return newInitFakeServer(t, twoSystems...)
		}
	}
	type initCase struct {
		state   string
		force   bool
		count   int
		bound   bool // the binding read names a System (only with --force can init run there)
		noFlag  bool // no --api-url: the server comes from the binding's api_url
		wantErr string
	}
	var cases []initCase
	for _, state := range folderStateNames {
		for _, force := range []bool{false, true} {
			for count, want := range []string{noneError, oneError, severalError} {
				cases = append(cases, initCase{state: state, force: force, count: count, wantErr: want})
			}
		}
	}
	cases = append(cases,
		initCase{state: "S1", force: true, count: 1, bound: true, wantErr: oneError},
		initCase{state: "S2", force: true, count: 1, bound: true, wantErr: oneError},
		initCase{state: "S1", count: 1, noFlag: true, wantErr: oneError},
		initCase{state: "S1", count: 0, noFlag: true, wantErr: noneError},
		initCase{state: "S1", count: 2, noFlag: true, wantErr: severalError},
	)
	for _, tc := range cases {
		name := fmt.Sprintf("%s force=%v systems=%d bound=%v server-from-binding=%v", tc.state, tc.force, tc.count, tc.bound, tc.noFlag)
		t.Run(name, func(t *testing.T) {
			srv := newServer(t, tc.count)
			var system map[string]any
			if tc.bound {
				system = map[string]any{"system_id": 41, "system_name": "Bound before", "system_slug": "bound-before"}
			}
			s := buildFolderState(t, tc.state, folderStateOptions{apiURL: srv.URL, system: system, token: initGoodToken})
			withoutTerminal(t)
			before, _ := os.ReadFile(filepath.Join(s.cwd, ".modernpath", "config.json"))
			args := []string{"init"}
			if !tc.noFlag {
				args = append(args, "--api-url", srv.URL)
			}
			if tc.force {
				args = append(args, "--force")
			}

			out, err := runCombined(t, args...)
			if err == nil {
				t.Fatalf("init without a terminal and without --system-id must exit non-zero:\n%s", out)
			}
			after, _ := os.ReadFile(filepath.Join(s.cwd, ".modernpath", "config.json"))
			if !bytes.Equal(before, after) || srv.matchingRequests("POST") != 0 {
				t.Fatalf("init must write no binding and download nothing: config before %q, after %q, requests %v\n%s", before, after, srv.requests, out)
			}
			if strings.Contains(out, "One system available") {
				t.Fatalf("init must not bind the only System by itself:\n%s", out)
			}
			switch {
			case !tc.force && !s.initRuns:
				// The nested-workspace check refuses before any request, as today.
				if srv.requestCount() != 0 || strings.Contains(out, "Systems available:") || strings.Contains(out, "To upload this directory") {
					t.Fatalf("%s without --force is refused before any request and prints nothing new, got requests %v:\n%s", tc.state, srv.requests, out)
				}
				return
			case tc.state == "S10":
				// No .modernpath anywhere: no credential, so init stops naming the
				// sign-in before it lists anything, as today.
				if srv.saw("GET /api/systems") || !strings.Contains(err.Error(), "not signed in") || strings.Contains(out, "To upload this directory") {
					t.Fatalf("S10 has no credential: init names the sign-in and lists nothing, got %v:\n%s", err, out)
				}
				return
			}
			if !srv.saw("GET /api/systems") {
				t.Fatalf("init must reach the System list in %s, got %v: %v\n%s", tc.state, srv.requests, err, out)
			}
			if err.Error() != tc.wantErr {
				t.Fatalf("error = %q, want %q\n%s", err.Error(), tc.wantErr, out)
			}
			switch tc.count {
			case 1:
				if !strings.Contains(out, "Systems available:\n  7  Legacy orders\n") {
					t.Fatalf("one System is listed with its id and name, as several are:\n%s", out)
				}
			case 2:
				if !strings.Contains(out, "Systems available:\n  3  Alpha\n  8  Beta\n") {
					t.Fatalf("several Systems are listed as before:\n%s", out)
				}
			default:
				if strings.Contains(out, "Systems available:") {
					t.Fatalf("no System, no list:\n%s", out)
				}
			}
			errAt := strings.LastIndex(out, tc.wantErr)
			if errAt < 0 {
				t.Fatalf("the error must be printed:\n%s", out)
			}
			line := importLine(srv.URL)
			if s.own {
				at := strings.Index(out, line)
				if at < 0 || at > errAt {
					t.Fatalf("in its own binding folder (%s) init names import with the server it connected to, before the error:\n%s", tc.state, out)
				}
			} else if strings.Contains(out, "To upload this directory") {
				t.Fatalf("%s is not its own binding folder: init must not name import there:\n%s", tc.state, out)
			}
		})
	}

	// The server init connected to (--api-url), not the binding's api_url.
	t.Run("the import line names the server init connected to", func(t *testing.T) {
		srv := newServer(t, 1)
		buildFolderState(t, "S1", folderStateOptions{apiURL: "https://binding.example.test", token: initGoodToken})
		withoutTerminal(t)
		out, err := runCombined(t, "init", "--api-url", srv.URL)
		if err == nil || !strings.Contains(out, importLine(srv.URL)) || strings.Contains(out, "binding.example.test' in it") {
			t.Fatalf("the line names %s, the server init connected to: %v\n%s", srv.URL, err, out)
		}
	})

	// init workspace keeps its rule: the only workspace System is bound.
	t.Run("init workspace keeps binding the only System", func(t *testing.T) {
		srv := newInitFakeServer(t, map[string]any{"id": 5, "name": "Platform", "slug": "platform", "analysis_mode": "unified_workspace",
			"workspace_members": []map[string]any{{"slug": "api", "full_name": "org/api"}}})
		s := buildFolderState(t, "S3", folderStateOptions{token: initGoodToken})
		if err := os.MkdirAll(filepath.Join(s.cwd, "api", ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		withoutTerminal(t)
		out, err := runCombined(t, "init", "workspace", "--api-url", srv.URL)
		if err != nil || boundSystemID(t, s.cwd) != 5 || strings.Contains(out, "To upload this directory") {
			t.Fatalf("init workspace binds the only workspace System, as before: %v\n%s", err, out)
		}
	})

	// The advised command works: run again with --system-id it binds that System.
	t.Run("the rerun with --system-id binds the System it named", func(t *testing.T) {
		srv := newServer(t, 1)
		s := buildFolderState(t, "S1", folderStateOptions{apiURL: srv.URL, token: initGoodToken})
		withoutTerminal(t)
		out, err := runCombined(t, "init", "--api-url", srv.URL, "--system-id", "7")
		if err != nil {
			t.Fatalf("init --system-id 7: %v\n%s", err, out)
		}
		if got := boundSystemID(t, s.cwd); got != 7 {
			t.Fatalf("bound system = %d, want 7\n%s", got, out)
		}
	})
}
