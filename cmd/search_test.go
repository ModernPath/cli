package cmd

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// SR-5325-0: an invalid result limit is refused before refresh or search.
func TestSearchRejectsOutOfRangeLimitBeforeCredentialRefresh(t *testing.T) {
	for _, value := range []string{"0", "-1", "101"} {
		t.Run(value, func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				_, _ = w.Write([]byte(`{"data":{"status":"success"}}`))
			}))
			t.Cleanup(srv.Close)
			expiryWorkspace(t, srv.URL, time.Now().Add(5*time.Minute), "rt-1")
			refreshes := stubRefresh(t, 0, time.Now().Add(time.Hour))
			t.Cleanup(func() { resetTreeFlags(rootCmd) })

			_, err := runRoot(t, "search", "needle", "--limit", value)
			if err == nil || !strings.Contains(err.Error(), "--limit must be between 1 and 100") {
				t.Errorf("search --limit %s error = %v, want range refusal", value, err)
			}
			if refreshes.Load() != 0 || requests.Load() != 0 {
				t.Errorf("search --limit %s made %d credential refreshes and %d API requests, want zero", value, refreshes.Load(), requests.Load())
			}
		})
	}
}

// SR-5325-0: the default and range endpoints are sent without adjustment.
func TestSearchForwardsValidLimitAndAdvisesOnTruncation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		limit  string
		advice string
	}{
		{"minimum", []string{"--limit", "1"}, "1", "Results truncated. Refine the query or raise --limit."},
		{"maximum", []string{"--limit", "100"}, "100", "Results truncated. Refine the query."},
		{"default", nil, "10", "Results truncated. Refine the query or raise --limit."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if got := r.URL.Query().Get("limit"); r.URL.Path != "/api/search" || got != tc.limit {
					t.Errorf("request = %s, want /api/search with limit=%s", r.URL, tc.limit)
				}
				_, _ = w.Write([]byte(`{"data":{"status":"success","truncated":true}}`))
			}))
			t.Cleanup(srv.Close)
			cobraWorkspace(t, srv)
			t.Cleanup(func() { resetTreeFlags(rootCmd) })

			out, err := runRoot(t, append([]string{"search", "needle"}, tc.args...)...)
			if err != nil {
				t.Fatal(err)
			}
			if requests.Load() != 1 || !strings.Contains(out, tc.advice+"\n") {
				t.Errorf("search made %d requests and printed %q, want one request and %q", requests.Load(), out, tc.advice)
			}
		})
	}
}

func TestSearchLimitWording(t *testing.T) {
	const rangeText = "1 through 100"
	t.Cleanup(func() { resetTreeFlags(rootCmd) })
	help, err := runRoot(t, "search", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(help, rangeText) {
		t.Errorf("search help must document the limit range %q", rangeText)
	}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		body, err := os.ReadFile(path)
		// The module-only CI checkout contains the embedded guide.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), rangeText) {
			t.Errorf("%s must document the limit range %q", path, rangeText)
		}
	}
}

func TestSearchUsesCompactDefaultAndExplicitDetails(t *testing.T) {
	var got url.Values
	mux := http.NewServeMux()
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"docs":  []map[string]any{{"id": "doc-1", "title": "Token guard", "tier": "module", "angle": "security", "summary": "Checks bearer tokens"}},
			"files": []map[string]any{{"id": 9, "relative_path": "auth/guard.go", "language": "go", "purpose": "Validates a bearer token"}},
		}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	cobraWorkspace(t, srv)

	stdout, err := runRoot(t, "search", "token", "guard", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("q") != "token guard" || got.Get("limit") != "10" || got.Get("type") != "all" {
		t.Fatalf("search params: %v", got)
	}
	var response struct {
		Docs, Files, Results, Errors []map[string]any
		Status                       string
	}
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatalf("JSON output: %v\n%s", err, stdout)
	}
	if response.Status != "partial" || len(response.Errors) != 1 || len(response.Results) != 2 {
		t.Fatalf("unknown coverage: %s", stdout)
	}
	if len(response.Docs) != 1 || response.Docs[0]["id"] != "doc-1" || response.Docs[0]["title"] != "Token guard" {
		t.Fatalf("doc identity missing: %v", response)
	}
	if _, exists := response.Docs[0]["summary"]; exists {
		t.Fatalf("default JSON includes detail: %v", response)
	}
	if _, exists := response.Files[0]["purpose"]; exists {
		t.Fatalf("default JSON includes purpose: %v", response)
	}

	stdout, err = runRoot(t, "search", "token", "guard", "--json", "--fields", "summary,purpose")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatalf("projected JSON: %v\n%s", err, stdout)
	}
	if response.Docs[0]["summary"] != "Checks bearer tokens" || response.Files[0]["purpose"] != "Validates a bearer token" {
		t.Fatalf("explicit detail missing: %v", response)
	}
}

func TestSearchRejectsInvalidSelectionBeforeRequest(t *testing.T) {
	requests := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/api/search", func(http.ResponseWriter, *http.Request) { requests++ })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	cobraWorkspace(t, srv)
	_, err := runRoot(t, "search", "query", "--fields", "unknown")
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("invalid fields error = %v", err)
	}
	if requests != 0 {
		t.Fatalf("search calls = %d, want 0", requests)
	}
}

func TestSearchKeepsAliasFieldProjection(t *testing.T) {
	doc := map[string]any{"kind": "doc", "system_id": 1, "id": "d", "title": "Title", "summary": "Summary", "angle": "internal"}
	file := map[string]any{"kind": "code", "system_id": 1, "repository_id": 17, "id": 9, "relative_path": "main.go", "purpose": "Entry point", "language": "go"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"status": "success", "results": []any{file, doc}, "docs": []any{doc}, "files": []any{file},
		}})
	}))
	t.Cleanup(srv.Close)
	cobraWorkspace(t, srv)

	stdout, err := runRoot(t, "search", "needle", "--json", "--fields", "summary,purpose")
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Results, Docs, Files []map[string]any
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("JSON output: %v\n%s", err, stdout)
	}

	// SR-5325-0: aliases retain their projected fields and legacy identity.
	wantDoc := map[string]any{"id": "d", "title": "Title", "summary": "Summary"}
	if len(payload.Docs) != 1 || !maps.Equal(payload.Docs[0], wantDoc) {
		t.Errorf("docs = %v, want [%v]", payload.Docs, wantDoc)
	}
	wantFile := map[string]any{"id": float64(9), "relative_path": "main.go", "purpose": "Entry point"}
	if len(payload.Files) != 1 || !maps.Equal(payload.Files[0], wantFile) {
		t.Errorf("files = %v, want [%v]", payload.Files, wantFile)
	}
	wantCodeResult := map[string]any{"kind": "code", "system_id": float64(1), "repository_id": float64(17), "id": float64(9), "relative_path": "main.go", "purpose": "Entry point"}
	wantDocResult := map[string]any{"kind": "doc", "system_id": float64(1), "id": "d", "title": "Title", "summary": "Summary"}
	if len(payload.Results) != 2 || !maps.Equal(payload.Results[0], wantCodeResult) || !maps.Equal(payload.Results[1], wantDocResult) {
		t.Errorf("results = %v, want [%v %v]", payload.Results, wantCodeResult, wantDocResult)
	}
}

func TestSearchProcessCoverage(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "modernpath")
	if out, err := exec.Command("go", "build", "-o", binary, "..").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	for _, status := range []string{"success", "partial", "error"} {
		t.Run(status, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				failures := []map[string]any{}
				docs := []map[string]any{}
				if status != "success" {
					failures = append(failures, map[string]any{"system_id": 1, "source": "files", "method": "vector", "code": "embedding_failed", "retryable": true, "message": "Embedding unavailable."})
				}
				if status != "error" {
					docs = append(docs, map[string]any{"kind": "doc", "id": "d", "title": "Title", "summary": "Summary", "angle": "internal"})
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"status": status, "errors": failures, "results": docs, "docs": docs, "files": []any{}, "truncated": false}})
			}))
			defer srv.Close()
			cobraWorkspace(t, srv)
			for _, machine := range []bool{true, false} {
				args := []string{"search", "needle", "--fields", "summary"}
				if machine {
					args = append(args, "--json")
				}
				cmd := exec.Command(binary, args...)
				var stdout, stderr bytes.Buffer
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr
				err := cmd.Run()
				want := 0
				if status == "error" {
					want = 1
				}
				if cmd.ProcessState.ExitCode() != want {
					t.Fatalf("exit: %v %s %s", err, stdout.String(), stderr.String())
				}
				if machine {
					var payload struct {
						Status                       string
						Results, Docs, Files, Errors []map[string]any
					}
					if json.Unmarshal(stdout.Bytes(), &payload) != nil || payload.Status != status || payload.Files == nil || payload.Docs == nil || payload.Errors == nil || payload.Results == nil || stderr.Len() != 0 {
						t.Fatalf("bad envelope %s stderr %s", stdout.String(), stderr.String())
					}
					if status != "error" && (len(payload.Results) != 1 || payload.Results[0]["id"] != "d" || payload.Results[0]["summary"] != "Summary" || payload.Results[0]["angle"] != nil) {
						t.Fatalf("projection %s", stdout.String())
					}
				} else if status != "success" && (!strings.Contains(stderr.String(), "files/vector") || !strings.Contains(stderr.String(), "Retry") || strings.Contains(stdout.String(), "No results found")) {
					t.Fatalf("failure report %s %s", stdout.String(), stderr.String())
				}
			}
		})
	}
}
