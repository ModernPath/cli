package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/modernpath/cli/internal/zitadel"
)

// Epic 547, criterion 1b82cf45:
// init and docs sync write docs_export, the id and system_slug of the System
// whose export they extracted, into .modernpath/config.json. import keeps the
// record of a file that names a System, or takes that System's when the file
// holds none, and leaves it as the file holds it when the file names no
// System. env --set, the sign-in and new --in-place, the other commands that
// rewrite the file, keep it. Observed in the raw JSON of config.json.
// TC-FH-7 6a26df0f-db90-4ca6-b2fa-ba7a0d2a91a7
func TestBindingRecordsTheSystemOfTheLocalExport(t *testing.T) {
	record := func(t *testing.T, dir string) any {
		t.Helper()
		cfg := readRawConfig(t, dir)
		if cfg == nil {
			t.Fatalf("no config.json in %s", dir)
		}
		return cfg["docs_export"]
	}
	want := func(id int, slug string) string {
		return fmt.Sprint(map[string]any{"system_id": float64(id), "system_slug": slug})
	}

	t.Run("init", func(t *testing.T) {
		for _, state := range []string{"S1", "S3"} {
			t.Run(state, func(t *testing.T) {
				srv := newInitFakeServer(t, map[string]any{"id": 7, "name": "Legacy orders", "slug": "legacy-orders"})
				s := buildFolderState(t, state, folderStateOptions{apiURL: srv.URL, token: initGoodToken})
				withoutTerminal(t)
				if out, err := runCombined(t, "init", "--api-url", srv.URL, "--system-id", "7"); err != nil {
					t.Fatalf("init --system-id 7: %v\n%s", err, out)
				}
				if got := fmt.Sprint(record(t, s.cwd)); got != want(7, "legacy-orders") {
					t.Fatalf("docs_export = %s, want %s", got, want(7, "legacy-orders"))
				}
			})
		}
		t.Run("init workspace", func(t *testing.T) {
			srv := newInitFakeServer(t, map[string]any{"id": 5, "name": "Platform", "slug": "platform", "analysis_mode": "unified_workspace",
				"workspace_members": []map[string]any{{"slug": "api", "full_name": "org/api"}}})
			s := buildFolderState(t, "S3", folderStateOptions{token: initGoodToken})
			if err := os.MkdirAll(filepath.Join(s.cwd, "api", ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			withoutTerminal(t)
			if out, err := runCombined(t, "init", "workspace", "--api-url", srv.URL, "--system-id", "5"); err != nil {
				t.Fatalf("init workspace --system-id 5: %v\n%s", err, out)
			}
			if got := fmt.Sprint(record(t, s.cwd)); got != want(5, "platform") {
				t.Fatalf("docs_export = %s, want %s", got, want(5, "platform"))
			}
		})
		t.Run("a rebind replaces the record", func(t *testing.T) {
			srv := newInitFakeServer(t, map[string]any{"id": 7, "name": "Legacy orders", "slug": "legacy-orders"},
				map[string]any{"id": 8, "name": "New orders", "slug": "new-orders"})
			s := buildFolderState(t, "S1", folderStateOptions{apiURL: srv.URL, token: initGoodToken, system: legacyOrders,
				extra: map[string]any{"docs_export": map[string]any{"system_id": 7, "system_slug": "legacy-orders"}}})
			withoutTerminal(t)
			if out, err := runCombined(t, "init", "--api-url", srv.URL, "--system-id", "8"); err != nil {
				t.Fatalf("init --system-id 8: %v\n%s", err, out)
			}
			if got := fmt.Sprint(record(t, s.cwd)); got != want(8, "new-orders") {
				t.Fatalf("docs_export = %s, want %s", got, want(8, "new-orders"))
			}
		})
	})

	t.Run("docs sync", func(t *testing.T) {
		srv := newDocsExportTestServer(t, zipWithFiles(t, map[string]string{".modernpath/demo/a.md": "doc"}))
		s := buildFolderState(t, "S1", folderStateOptions{apiURL: srv.URL, token: "t",
			system: map[string]any{"system_id": 7, "system_name": "Demo", "system_slug": "demo"},
			extra:  map[string]any{"docs_export": map[string]any{"system_id": 4, "system_slug": "demo"}}})
		if out, err := runCombined(t, "docs", "sync"); err != nil {
			t.Fatalf("docs sync: %v\n%s", err, out)
		}
		if got := fmt.Sprint(record(t, s.cwd)); got != want(7, "demo") {
			t.Fatalf("docs_export = %s, want %s", got, want(7, "demo"))
		}
	})

	t.Run("import", func(t *testing.T) {
		older := map[string]any{"system_id": 3, "system_slug": "older"}
		for _, tc := range []struct {
			name   string
			state  string
			system map[string]any
			record any
			want   any
		}{
			{"names a System and holds a record: kept", "S1", legacyOrders, older, older},
			{"names a System and holds none: takes it", "S1", legacyOrders, nil, map[string]any{"system_id": 7, "system_slug": "legacy-orders"}},
			{"names a System in the old keys: takes it", "S1", map[string]any{"architecture_id": 7, "architecture_name": "Legacy orders", "architecture_slug": "legacy-orders"}, nil,
				map[string]any{"system_id": 7, "system_slug": "legacy-orders"}},
			{"names no System and holds none: none", "S1", nil, nil, nil},
			{"names no System and holds a record: kept", "S1", nil, older, older},
			{"S2, names a System and holds none: takes it", "S2", legacyOrders, nil, map[string]any{"system_id": 7, "system_slug": "legacy-orders"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := newLifecycleStub(t)
				var extra map[string]any
				if tc.record != nil {
					extra = map[string]any{"docs_export": tc.record}
				}
				st := importIn(t, s, tc.state, tc.system, extra)
				withoutTerminal(t)
				if out, err := runCombined(t, "import", "--api-url", s.server.URL, "--yes"); err != nil {
					t.Fatalf("import --yes: %v\n%s", err, out)
				}
				cfg := readRawConfig(t, st.cwd)
				if cfg["system_id"] != float64(42) {
					t.Fatalf("the import binds the new System, got %v", cfg)
				}
				wantRecord := tc.want
				if tc.want != nil {
					raw := tc.want.(map[string]any)
					wantRecord = map[string]any{"system_id": float64(raw["system_id"].(int)), "system_slug": raw["system_slug"]}
				}
				if fmt.Sprint(cfg["docs_export"]) != fmt.Sprint(wantRecord) {
					t.Fatalf("docs_export = %v, want %v", cfg["docs_export"], wantRecord)
				}
			})
		}
	})

	kept := map[string]any{"docs_export": map[string]any{"system_id": 7, "system_slug": "legacy-orders"}}
	t.Run("env --set keeps it", func(t *testing.T) {
		s := buildFolderState(t, "S1", folderStateOptions{apiURL: "http://127.0.0.1:1", system: legacyOrders, extra: kept})
		if out, err := runCombined(t, "env", "--set", "production"); err != nil {
			t.Fatalf("env --set: %v\n%s", err, out)
		}
		cfg := readRawConfig(t, s.cwd)
		if cfg["api_url"] != "https://api.modernpath.ai" || fmt.Sprint(cfg["docs_export"]) != want(7, "legacy-orders") {
			t.Fatalf("env --set must keep docs_export: %v", cfg)
		}
	})
	t.Run("the sign-in keeps it", func(t *testing.T) {
		s := buildFolderState(t, "S1", folderStateOptions{apiURL: zitadel.TestProfile.APIURL, system: legacyOrders, extra: kept})
		tok := &zitadel.Token{
			AccessToken: platformJWT(t, testIssuer, "org-home", "org-home"), RefreshToken: "rt",
			IDToken: jwtWithClaims(t, map[string]any{"sub": "u1", "email": "jane@example.com"}),
			Expiry:  time.Now().Add(time.Hour), Flow: zitadel.FlowLoopback,
		}
		if err := saveLogin(zitadel.TestProfile.APIURL, tok, workspaceChoice{Issuer: testIssuer}); err != nil {
			t.Fatalf("saveLogin: %v", err)
		}
		if got := fmt.Sprint(readRawConfig(t, s.cwd)["docs_export"]); got != want(7, "legacy-orders") {
			t.Fatalf("the sign-in must keep docs_export, got %s", got)
		}
	})

	// new --in-place writes the current folder's own .modernpath/config.json
	// afresh for the System it creates (decision 69): the docs_export of the
	// file it replaces stays as it was, and nothing else of that file carries
	// over (plan review 4, B1: a merge would aim source push at the replaced
	// System's repository). A replaced file without a record, or no file to
	// replace, gives none; a parent's or the main checkout's file is neither
	// read nor written. new without --in-place replaces nothing.
	t.Run("new --in-place", func(t *testing.T) {
		jsonOf := func(t *testing.T, v any) string {
			t.Helper()
			blob, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			return string(blob)
		}
		runNewHere := func(t *testing.T, srvURL string, flags ...string) {
			t.Helper()
			withoutTerminal(t)
			args := append([]string{"new", "Ledger", "--desc", "A double-entry ledger service for small finance teams.",
				"--profile", "Elixir", "--type", "api", "--yes", "--api-url", srvURL}, flags...)
			if out, err := runCombined(t, args...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		}
		// The file new writes for the System newTestServer creates (4242,
		// Ledger), with docs_export when record is not nil.
		written := func(t *testing.T, srvURL string, record any) string {
			cfg := map[string]any{"api_url": srvURL, "system_id": 4242, "system_name": "Ledger", "system_slug": "ledger"}
			if record != nil {
				cfg["docs_export"] = record
			}
			return jsonOf(t, cfg)
		}
		// Fields of the replaced System's binding other than docs_export.
		replacedFields := map[string]any{
			"repository_id": 31, "epic_id": 12, "epic_name": "Orders intake", "epic_specs_dir": "specs/epic-12",
			"last_sync_at": "2026-11-29T10:00:00Z", "auto_sync": true, "current_release": "orders-r1",
			"init_mode":         "unified_workspace",
			"workspace_members": []map[string]any{{"slug": "api", "full_name": "org/api"}},
			"environments":      map[string]any{"https://api.modernpath.ai": map[string]any{"system_id": 3, "system_slug": "older", "repository_id": 5}},
		}
		with := func(fields map[string]any, record any) map[string]any {
			out := map[string]any{"docs_export": record}
			for k, v := range fields {
				out[k] = v
			}
			return out
		}

		for _, tc := range []struct {
			name   string
			system map[string]any
			record map[string]any
		}{
			// The finding's state: the record's slug is the new System's.
			{"a record of the replaced System with the new System's slug: kept", legacyOrders, map[string]any{"system_id": 7, "system_slug": "ledger"}},
			{"a record of another slug: kept", legacyOrders, map[string]any{"system_id": 7, "system_slug": "legacy-orders"}},
			{"a file that names no System and holds a record: kept", nil, map[string]any{"system_id": 3, "system_slug": "older"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				srv, _ := newTestServer(t, http.StatusCreated, `{"data":{"id":7}}`)
				s := buildFolderState(t, "S1", folderStateOptions{apiURL: srv.URL, system: tc.system, extra: with(replacedFields, tc.record)})
				runNewHere(t, srv.URL, "--in-place")
				got := readRawConfig(t, s.cwd)
				if jsonOf(t, got["docs_export"]) != jsonOf(t, tc.record) {
					t.Errorf("new --in-place must keep the docs_export of the file it replaces, as it was: got %s, want %s",
						jsonOf(t, got["docs_export"]), jsonOf(t, tc.record))
				}
				for field := range replacedFields {
					if v, ok := got[field]; ok {
						t.Errorf("new --in-place carried %s of the replaced binding into the new one: %s", field, jsonOf(t, v))
					}
				}
				if jsonOf(t, got) != written(t, srv.URL, tc.record) {
					t.Errorf("config.json = %s, want %s", jsonOf(t, got), written(t, srv.URL, tc.record))
				}
			})
		}

		// Nothing to keep: the file holds no record (import would take the
		// named System's here; new does not), is not JSON, or does not exist.
		for _, tc := range []struct {
			name  string
			state string
			file  string // the replaced config.json; "" leaves the state's own
		}{
			{"a file that names a System and holds none: none", "S1", ""},
			{"a file that is not valid JSON: none", "S1", "{\"docs_export\": {\"system_id\": 7, \"system_slug\": \"ledger\"},"},
			{"S3, no config.json in the folder's own .modernpath: none", "S3", ""},
			{"S10, no .modernpath: none", "S10", ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				srv, _ := newTestServer(t, http.StatusCreated, `{"data":{"id":7}}`)
				s := buildFolderState(t, tc.state, folderStateOptions{apiURL: srv.URL, system: legacyOrders, extra: replacedFields})
				if tc.file != "" {
					writeTestFile(t, s.cwd, ".modernpath/config.json", tc.file)
				}
				runNewHere(t, srv.URL, "--in-place")
				if got := jsonOf(t, readRawConfig(t, s.cwd)); got != written(t, srv.URL, nil) {
					t.Errorf("config.json = %s, want %s", got, written(t, srv.URL, nil))
				}
			})
		}

		// Only the folder's own file is read: a record in the binding another
		// folder holds is not taken, and that file is not written.
		record := map[string]any{"docs_export": map[string]any{"system_id": 7, "system_slug": "ledger"}}
		for _, state := range []string{"S2", "S4", "S5", "S6", "S7", "S9"} {
			t.Run(state+", a record in another folder's binding: none", func(t *testing.T) {
				srv, _ := newTestServer(t, http.StatusCreated, `{"data":{"id":7}}`)
				s := buildFolderState(t, state, folderStateOptions{apiURL: srv.URL, system: legacyOrders, extra: record})
				other := s.from
				switch state {
				case "S2": // the folder's own file holds none; the folder above holds one
					other = filepath.Dir(s.cwd)
					writeJSON(t, other, ".modernpath/config.json", with(legacyOrders, record["docs_export"]))
					writeJSON(t, s.cwd, ".modernpath/config.json", map[string]any{"api_url": srv.URL, "system_id": 8, "system_name": "Member", "system_slug": "member"})
				case "S4":
					other = s.inside
				}
				otherFile := filepath.Join(other, ".modernpath", "config.json")
				before, err := os.ReadFile(otherFile)
				if err != nil {
					t.Fatal(err)
				}
				runNewHere(t, srv.URL, "--in-place")
				if got := jsonOf(t, readRawConfig(t, s.cwd)); got != written(t, srv.URL, nil) {
					t.Errorf("config.json = %s, want %s", got, written(t, srv.URL, nil))
				}
				if after, _ := os.ReadFile(otherFile); string(after) != string(before) {
					t.Errorf("new --in-place changed %s:\nbefore %s\nafter  %s", otherFile, before, after)
				}
			})
		}

		t.Run("new without --in-place: a new folder, and the current folder's file as it was", func(t *testing.T) {
			srv, _ := newTestServer(t, http.StatusCreated, `{"data":{"id":7}}`)
			s := buildFolderState(t, "S1", folderStateOptions{apiURL: srv.URL, system: legacyOrders, extra: with(replacedFields, record["docs_export"])})
			ownFile := filepath.Join(s.cwd, ".modernpath", "config.json")
			before, err := os.ReadFile(ownFile)
			if err != nil {
				t.Fatal(err)
			}
			runNewHere(t, srv.URL)
			if got := jsonOf(t, readRawConfig(t, filepath.Join(s.cwd, "ledger"))); got != written(t, srv.URL, nil) {
				t.Errorf("ledger/.modernpath/config.json = %s, want %s", got, written(t, srv.URL, nil))
			}
			if after, _ := os.ReadFile(ownFile); string(after) != string(before) {
				t.Errorf("new without --in-place changed the current folder's config.json:\nbefore %s\nafter  %s", before, after)
			}
		})
	})
}
