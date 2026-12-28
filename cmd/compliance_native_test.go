package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDecodeObjectValidatesShapeAndRetainsNumbers(t *testing.T) {
	for _, input := range []string{`[]`, `[{}]`, `null`, `false`, `42`, `"text"`} {
		t.Run(input, func(t *testing.T) {
			if _, err := decodeObject(strings.NewReader(input)); err == nil || err.Error() != "input must be a JSON object" {
				t.Fatalf("error = %v", err)
			}
		})
	}
	for _, input := range []string{`{"title":`, `{} {}`, `{} trailing`} {
		t.Run(input, func(t *testing.T) {
			if _, err := decodeObject(strings.NewReader(input)); err == nil {
				t.Fatal("accepted malformed or multiple JSON values")
			}
		})
	}
	object, err := decodeObject(strings.NewReader(`{"id":9007199254740993,"steps":[{"number":1}]} `))
	if err != nil {
		t.Fatal(err)
	}
	if object["id"] != json.Number("9007199254740993") || len(object["steps"].([]any)) != 1 {
		t.Fatalf("object = %#v", object)
	}
}

func TestTraceListReadsNativeCriterionTestResultInBoundSystem(t *testing.T) {
	const resultID = "11111111-1111-4111-8111-111111111111"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("entity_type") != "criterion_test_result" || r.URL.Query().Get("entity_id") != resultID || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("unscoped result trace request: %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"data":{"items":[{"id":"33333333-3333-4333-8333-333333333333","source":{"type":"criterion_test_result","id":"11111111-1111-4111-8111-111111111111"},"relation":"relates","target":{"type":"test_case","id":"22222222-2222-4222-8222-222222222222"}}],"next_cursor":null}}`))
	}))
	defer server.Close()
	root := newTraceListCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{"--entity-type", "criterion_test_result", "--entity-id", resultID, "--json"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), resultID) {
		t.Fatalf("missing result trace: %s", out.String())
	}
}

func TestCLIHasAtomicReleaseScopedModernizationCapture(t *testing.T) {
	command, _, err := rootCmd.Find([]string{"modernization", "record"})
	if err != nil || command == rootCmd {
		t.Fatalf("modernization record command missing: command=%v error=%v", command, err)
	}
	if strings.Contains(command.CommandPath(), "run start") || strings.Contains(command.CommandPath(), "finalize") {
		t.Fatalf("capture must be a single atomic operation, got %s", command.CommandPath())
	}
}

func TestModernizationHistoryReadsExplicitLegacySystemAndCommit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/compliance/modernization/history" ||
			r.URL.Query().Get("system_id") != "41" || r.URL.Query().Get("commit") != "failed123" {
			t.Errorf("history request = %s %s", r.Method, r.URL.String())
		}
		_, _ = w.Write([]byte(`{"data":{"commit":"failed123","results":{"recorded":1,"passed":0,"not_passed":[{"id":"tc-1","title":"Legacy check"}]}}}`))
	}))
	defer server.Close()
	command := newModernizationCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"history", "--system-id", "41", "--commit", "failed123", "--json"})
	var output bytes.Buffer
	command.SetOut(&output)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `"recorded": 1`) || !strings.Contains(output.String(), `"Legacy check"`) {
		t.Fatalf("history response = %s", output.String())
	}
}

func TestModernizationRecordPostsSingleAtomicReleaseCapture(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/compliance/releases/17/modernization/test-runs" || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("request = %s %s", r.Method, r.URL.String())
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"data":{"run":{"id":"run-1","sha":"0123456789abcdef0123456789abcdef01234567","system_id":4},"results":[{"id":"result-1","test_case_id":"22222222-2222-4222-8222-222222222222","result":"fail","criterion_ids":["11111111-1111-4111-8111-111111111111"]}]}}`))
	}))
	defer server.Close()
	dir := t.TempDir()
	file := filepath.Join(dir, "capture.json")
	// A full commit id in lower case that no checkout holds: the command sends
	// the capture without a chain and leaves out the commit_chain key (Epic 390).
	input := `{"sha":"0123456789abcdef0123456789abcdef01234567","tests":[{"test_case_id":"22222222-2222-4222-8222-222222222222","result":"fail","criterion_ids":["11111111-1111-4111-8111-111111111111"]}]}`
	if err := os.WriteFile(file, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	command := newModernizationCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"record", "--release-id", "17", "--file", file, "--json"})
	var output bytes.Buffer
	command.SetOut(&output)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if received["system_id"] != float64(4) || received["sha"] != "0123456789abcdef0123456789abcdef01234567" || len(received) != 3 {
		t.Fatalf("capture payload = %#v", received)
	}
	if !strings.Contains(output.String(), `"run"`) || !strings.Contains(output.String(), `"results"`) {
		t.Fatalf("capture receipt = %s", output.String())
	}
}

func TestRequirementGetUsesNativeKindAndSystemScopedDetail(t *testing.T) {
	const requirementID = "11111111-1111-4111-8111-111111111111"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/compliance/system-requirements/"+requirementID || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("request = %s %s, want scoped native detail", r.Method, r.URL.String())
		}
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"title":"Keep native identity"},"display_id":"SR-1-0","criteria":[],"traces_from":[],"traces_to":[]}}`))
	}))
	defer server.Close()
	root := newRequirementGetCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{requirementID, "--kind", "system_requirement", "--json"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"id"`) || !strings.Contains(out.String(), "SR-1-0") || strings.Contains(out.String(), `"criteria"`) {
		t.Fatalf("default detail is not a concise identity summary: %s", out.String())
	}
}

func TestRequirementGetDisplayRefInfersKindAndKeepsSelectedIdentityFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/compliance/requirements/by-ref/UR-3-2" || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("request = %s %s, want scoped display-ref detail", r.Method, r.URL.String())
		}
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"title":"Sign in","description":"Accounts can sign in","work_status":"PROPOSED"},"display_id":"UR-3-2","criteria":[{"id":"criterion"}],"traces_from":[],"traces_to":[]}}`))
	}))
	defer server.Close()
	root := newRequirementGetCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{"UR-3-2", "--fields", "description", "--json"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("selected output is not JSON: %v %s", err, out.String())
	}
	assertJSONKeys(t, result, []string{"description", "display_ref", "id", "requirement_kind"})
	var kind, ref, id string
	_ = json.Unmarshal(result["requirement_kind"], &kind)
	_ = json.Unmarshal(result["display_ref"], &ref)
	_ = json.Unmarshal(result["id"], &id)
	if kind != "user_requirement" || ref != "UR-3-2" || id != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("selected identity = %s/%s/%s", id, kind, ref)
	}
}

func TestRequirementGetFullDisplayRefIncludesCriteriaAndTraces(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compliance/requirements/by-ref/SR-9-4" {
			t.Errorf("request path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"title":"Keys rotate","work_status":"PROPOSED","boundary":"api"},"display_id":"SR-9-4","criteria":[{"id":"criterion"}],"traces_from":[{"id":"trace-from"}],"traces_to":[{"id":"trace-to"}],"audit_events":{"items":[]}}}`))
	}))
	defer server.Close()
	root := newRequirementGetCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{"SR-9-4", "--full", "--json"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"criteria"`, `"traces_from"`, `"traces_to"`, `"requirement_kind":"system_requirement"`} {
		if !strings.Contains(strings.ReplaceAll(out.String(), " ", ""), want) {
			t.Errorf("full detail omitted %s: %s", want, out.String())
		}
	}
}

func TestRequirementGetShowsLiveAndRetainedReleasesOnRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compliance/requirements/by-ref/SR-9-4" || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("request = %s, want scoped display reference", r.URL.String())
		}
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"release_id":7,"title":"Shared requirement"},"display_id":"SR-9-4","delivery_releases":[{"id":7},{"id":8}],"retained_releases":[{"id":5}]}}`))
	}))
	defer server.Close()

	for _, fields := range [][]string{nil, {"--fields", "delivery_releases,retained_releases"}, {"--full"}} {
		command := newRequirementGetCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		command.SetArgs(append([]string{"SR-9-4", "--json"}, fields...))
		var output bytes.Buffer
		command.SetOut(&output)
		if err := command.Execute(); err != nil {
			t.Fatal(err)
		}

		var result map[string]json.RawMessage
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatalf("result is not JSON: %v", err)
		}
		if len(fields) == 0 {
			assertJSONKeys(t, result, []string{"display_ref", "id", "requirement_kind", "title", "work_status"})
			continue
		}
		var delivery, retained []struct{ ID int }
		deliveryErr := json.Unmarshal(result["delivery_releases"], &delivery)
		retainedErr := json.Unmarshal(result["retained_releases"], &retained)
		if deliveryErr != nil || retainedErr != nil || len(delivery) != 2 || delivery[0].ID != 7 || delivery[1].ID != 8 || len(retained) != 1 || retained[0].ID != 5 {
			t.Fatalf("Release sets in %v = %s", fields, output.String())
		}
	}
}

func TestRequirementGetRejectsConflictingKindBeforeRequest(t *testing.T) {
	root := newRequirementGetCommand(func() (*cliEnv, error) {
		t.Fatal("conflicting display-ref kind must fail before loading the environment")
		return nil, nil
	})
	root.SetArgs([]string{"UR-3-2", "--kind", "system"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "conflicts") {
		t.Fatalf("conflicting kind error = %v", err)
	}
}

func TestRequirementGetUUIDRequiresKindBeforeRequest(t *testing.T) {
	root := newRequirementGetCommand(func() (*cliEnv, error) {
		t.Fatal("missing UUID kind must fail before loading the environment")
		return nil, nil
	})
	root.SetArgs([]string{"11111111-1111-4111-8111-111111111111"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "require --kind") {
		t.Fatalf("missing UUID kind error = %v", err)
	}
}

func TestRequirementGetRejectsCandidatePacketField(t *testing.T) {
	root := newRequirementGetCommand(func() (*cliEnv, error) {
		t.Fatal("retired candidate_packet field must fail before loading the environment")
		return nil, nil
	})
	root.SetArgs([]string{"UR-3-2", "--fields", "candidate_packet"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("candidate_packet field error = %v", err)
	}
}

func TestRequirementGetRejectsPriorityField(t *testing.T) {
	root := newRequirementGetCommand(func() (*cliEnv, error) {
		t.Fatal("retired priority field must fail before loading the environment")
		return nil, nil
	})
	root.SetArgs([]string{"UR-3-2", "--fields", "priority"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("priority field error = %v", err)
	}
}

func TestRequirementGetRejectsReleaseExemptField(t *testing.T) {
	root := newRequirementGetCommand(func() (*cliEnv, error) {
		t.Fatal("removed release_exempt field must fail before loading the environment")
		return nil, nil
	})
	root.SetArgs([]string{"UR-3-2", "--fields", "release_exempt"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("release_exempt field error = %v", err)
	}
}

func TestTraceListScopesNativeRequirementBeforeReadingTraces(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		if r.URL.Path == "/api/compliance/user-requirements/abc" {
			if r.URL.Query().Get("system_id") != "4" {
				t.Errorf("detail was not scoped: %s", r.URL)
			}
			_, _ = w.Write([]byte(`{"data":{"entity":{"id":"abc","system_id":4}}}`))
			return
		}
		if r.URL.Path != "/api/compliance/traces" || r.URL.Query().Get("entity_type") != "user_requirement" || r.URL.Query().Get("entity_id") != "abc" || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("trace request = %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"data":{"items":[{"id":"t1","source":{"type":"user_requirement","id":"abc"},"relation":"implements","target":{"type":"source_file","id":"file"}}],"next_cursor":"next"}}`))
	}))
	defer server.Close()
	root := newTraceListCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{"--entity-type", "user_requirement", "--entity-id", "abc"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("requests=%v, want scope read then trace read", calls)
	}
}

func TestTraceListWithoutEntityIDReadsEveryEntityOfTheType(t *testing.T) {
	const page = `{"data":{"items":[` +
		`{"id":"t1","source":{"type":"source_file","id":"file"},"relation":"implements","target":{"type":"system_requirement","id":"abc"}},` +
		`{"id":"t2","source":{"type":"system_requirement","id":"def"},"relation":"derives","target":{"type":"user_requirement","id":"ghi"}}` +
		`],"next_cursor":"next"}}`
	run := func(t *testing.T, args ...string) (url.Values, string, string) {
		t.Helper()
		var requests []*url.URL
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests = append(requests, r.URL)
			_, _ = w.Write([]byte(page))
		}))
		defer server.Close()
		list := newTraceListCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		list.SetArgs(append([]string{"--entity-type", "system_requirement"}, args...))
		var out, errOut bytes.Buffer
		list.SetOut(&out)
		list.SetErr(&errOut)
		list.SilenceErrors = true
		list.SilenceUsage = true
		if err := list.Execute(); err != nil {
			t.Fatalf("traces list without --entity-id failed: %v", err)
		}
		if len(requests) != 1 || requests[0].Path != "/api/compliance/traces" {
			t.Fatalf("requests = %v, want one GET /api/compliance/traces and no entity detail read", requests)
		}
		query := requests[0].Query()
		if query.Has("entity_id") {
			t.Errorf("trace request sent entity_id: %s", requests[0])
		}
		if query.Get("entity_type") != "system_requirement" || query.Get("system_id") != "4" || query.Get("page") != "true" {
			t.Errorf("trace request = %s, want the paged read of system_requirement in System 4", requests[0])
		}
		return query, out.String(), errOut.String()
	}

	t.Run("prints each row as id, source, relation and target", func(t *testing.T) {
		query, out, errOut := run(t)
		if query.Get("limit") != "20" || query.Has("cursor") || query.Has("relation") {
			t.Errorf("default request = %v, want limit=20 and no cursor or relation", query)
		}
		want := "id=t1  relation=implements  source=source_file:file  target=system_requirement:abc\n" +
			"id=t2  relation=derives  source=system_requirement:def  target=user_requirement:ghi\n"
		if out != want {
			t.Errorf("rows =\n%s\nwant\n%s", out, want)
		}
		if !strings.Contains(errOut, "next_cursor: next") {
			t.Errorf("next cursor not printed: %q", errOut)
		}
	})

	t.Run("sends limit, cursor and relation and emits JSON", func(t *testing.T) {
		query, out, _ := run(t, "--limit", "200", "--cursor", "previous", "--relation", "derives", "--json")
		if query.Get("limit") != "200" || query.Get("cursor") != "previous" || query.Get("relation") != "derives" {
			t.Errorf("request = %v, want limit=200, cursor=previous and relation=derives", query)
		}
		var got struct {
			Items      []map[string]any `json:"items"`
			NextCursor string           `json:"next_cursor"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("output is not JSON: %v\n%s", err, out)
		}
		wantFirst := map[string]any{
			"id":       "t1",
			"source":   map[string]any{"type": "source_file", "id": "file"},
			"relation": "implements",
			"target":   map[string]any{"type": "system_requirement", "id": "abc"},
		}
		if len(got.Items) != 2 || !reflect.DeepEqual(got.Items[0], wantFirst) || got.NextCursor != "next" {
			t.Errorf("JSON page = %s", out)
		}
	})
}

// SR-1609: both directions use the file label in text and retain the ID in JSON.
func TestTraceListSourceFileLabels(t *testing.T) {
	const page = `{"data":{"items":[
		{"id":"t1","source":{"type":"system_requirement","id":"r"},"relation":"implements","target":{"type":"source_file","id":"code","repository_key":"app","path":"lib/x.ex","label":"app/lib/x.ex"}},
		{"id":"t2","source":{"type":"source_file","id":"test","repository_key":"app","path":"test/x_test.exs","label":"app/test/x_test.exs"},"relation":"verifies","target":{"type":"system_requirement","id":"r"}},
		{"id":"t3","source":{"type":"system_requirement","id":"r"},"relation":"implements","target":{"type":"source_file","id":"missing"}}
	],"next_cursor":null}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(page))
	}))
	defer server.Close()
	run := func(args ...string) string {
		t.Helper()
		list := newTraceListCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		list.SetArgs(append([]string{"--entity-type", "system_requirement"}, args...))
		var out bytes.Buffer
		list.SetOut(&out)
		if err := list.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}

	want := "id=t1  relation=implements  source=system_requirement:r  target=source_file:app/lib/x.ex\n" +
		"id=t2  relation=verifies  source=source_file:app/test/x_test.exs  target=system_requirement:r\n" +
		"id=t3  relation=implements  source=system_requirement:r  target=source_file:missing\n"
	if got := run(); got != want {
		t.Errorf("rows =\n%s\nwant\n%s", got, want)
	}
	var response, got map[string]any
	if err := json.Unmarshal([]byte(page), &response); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(run("--json")), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, response["data"]) {
		t.Errorf("JSON page changed: %v", got)
	}
}

// TestCase d8346f4e-a9b9-45b1-bfc8-aadc64f65a7e
func TestTraceListShowsTheIDOfEachTrace(t *testing.T) {
	const first, second = "55555555-5555-4555-8555-555555555555", "66666666-6666-4666-8666-666666666666"
	const page = `{"data":{"items":[` +
		`{"id":"` + first + `","status":"active","source":{"type":"source_file","id":"file"},"relation":"implements","target":{"type":"system_requirement","id":"abc"}},` +
		`{"id":"` + second + `","status":"stale","source":{"type":"system_requirement","id":"def"},"relation":"derives","target":{"type":"user_requirement","id":"ghi"}}` +
		`],"next_cursor":null}}`
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(page))
		}))
		defer server.Close()
		list := newTraceListCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		list.SetArgs(append([]string{"--entity-type", "system_requirement"}, args...))
		var out bytes.Buffer
		list.SetOut(&out)
		list.SetErr(&bytes.Buffer{})
		list.SilenceErrors = true
		list.SilenceUsage = true
		if err := list.Execute(); err != nil {
			t.Fatalf("traces list %v failed: %v", args, err)
		}
		return out.String()
	}

	for _, status := range []string{"active", "all"} {
		t.Run("each JSON row has the id the server returned, --status "+status, func(t *testing.T) {
			out := run(t, "--status", status, "--json")
			var got struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("output is not JSON: %v\n%s", err, out)
			}
			if len(got.Items) != 2 {
				t.Fatalf("JSON page = %s, want two rows", out)
			}
			for i, want := range []string{first, second} {
				row := got.Items[i]
				if row["id"] != want {
					t.Errorf("row %d id = %v, want %s", i, row["id"], want)
				}
				for _, key := range []string{"source", "relation", "target"} {
					if row[key] == nil {
						t.Errorf("row %d has no %s: %v", i, key, row)
					}
				}
			}
		})

		t.Run("each text line starts with id= and the id, --status "+status, func(t *testing.T) {
			out := run(t, "--status", status)
			lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
			if len(lines) != 2 {
				t.Fatalf("rows =\n%s\nwant two lines", out)
			}
			for i, want := range []string{first, second} {
				if !strings.HasPrefix(lines[i], "id="+want+"  ") {
					t.Errorf("line %d = %q, want it to start with id=%s", i, lines[i], want)
				}
			}
		})
	}

	t.Run("the help text says each row is id, source, relation and target", func(t *testing.T) {
		list := newTraceListCommand(func() (*cliEnv, error) { return nil, nil })
		if help := strings.Join(strings.Fields(list.Long), " "); !strings.Contains(help, "Each row is id, source, relation and target;") {
			t.Errorf("traces list help does not say each row is id, source, relation and target:\n%s", list.Long)
		}
	})
}

func TestTraceListStatusSelectsActiveStaleOrAllTraces(t *testing.T) {
	const page = `{"data":{"items":[` +
		`{"id":"t1","status":"active","source":{"type":"source_file","id":"file"},"relation":"implements","target":{"type":"system_requirement","id":"abc"}},` +
		`{"id":"t2","status":"stale","source":{"type":"system_requirement","id":"def"},"relation":"derives","target":{"type":"user_requirement","id":"ghi"}}` +
		`],"next_cursor":null}}`
	// SR-5443: the server's answer to status=deleted holds only deleted rows,
	// one of which keeps trace_status active in the store.
	const deletedPage = `{"data":{"items":[` +
		`{"id":"t3","status":"deleted","deleted_at":"2026-12-01T10:00:00Z","source":{"type":"test_case","id":"tc"},"relation":"verifies","target":{"type":"source_file","id":"file"}},` +
		`{"id":"t4","status":"deleted","deleted_at":"2026-12-02T10:00:00Z","source":{"type":"system_requirement","id":"abc"},"relation":"implements","target":{"type":"source_file","id":"gone"}}` +
		`],"next_cursor":null}}`
	run := func(t *testing.T, args ...string) (url.Values, string, error) {
		t.Helper()
		var query url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query = r.URL.Query()
			if query.Get("status") == "deleted" {
				_, _ = w.Write([]byte(deletedPage))
				return
			}
			_, _ = w.Write([]byte(page))
		}))
		defer server.Close()
		list := newTraceListCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		list.SetArgs(append([]string{"--entity-type", "system_requirement"}, args...))
		var out bytes.Buffer
		list.SetOut(&out)
		list.SetErr(&bytes.Buffer{})
		list.SilenceErrors = true
		list.SilenceUsage = true
		err := list.Execute()
		return query, out.String(), err
	}

	t.Run("reads active traces by default and prints no status", func(t *testing.T) {
		query, out, err := run(t)
		if err != nil {
			t.Fatal(err)
		}
		if query.Get("status") != "active" {
			t.Errorf("status = %q, want active", query.Get("status"))
		}
		if strings.Contains(out, "status=") {
			t.Errorf("default rows carry a status:\n%s", out)
		}
	})

	for _, status := range []string{"stale", "all"} {
		t.Run("sends "+status+" and prints the status of each row", func(t *testing.T) {
			query, out, err := run(t, "--status", status)
			if err != nil {
				t.Fatal(err)
			}
			if query.Get("status") != status {
				t.Errorf("status = %q, want %s", query.Get("status"), status)
			}
			want := "id=t1  relation=implements  source=source_file:file  status=active  target=system_requirement:abc\n" +
				"id=t2  relation=derives  source=system_requirement:def  status=stale  target=user_requirement:ghi\n"
			if out != want {
				t.Errorf("rows =\n%s\nwant\n%s", out, want)
			}
		})
	}

	// SR-5443 criterion 08c19f77: deleted is sent and each deleted row is
	// printed with its status.
	// TestCase 6ebe915d-0982-4833-af12-8f0152fd3c4e
	t.Run("sends deleted and prints each deleted row with its status", func(t *testing.T) {
		query, out, err := run(t, "--status", "deleted")
		if err != nil {
			t.Fatal(err)
		}
		if query.Get("status") != "deleted" {
			t.Errorf("status = %q, want deleted", query.Get("status"))
		}
		want := "id=t3  relation=verifies  source=test_case:tc  status=deleted  target=source_file:file\n" +
			"id=t4  relation=implements  source=system_requirement:abc  status=deleted  target=source_file:gone\n"
		if out != want {
			t.Errorf("rows =\n%s\nwant\n%s", out, want)
		}
	})

	// SR-5443: --json keeps each deleted row's deleted_at; the text rows above
	// stay as they are.
	// TestCase 6ebe915d-0982-4833-af12-8f0152fd3c4e
	t.Run("--json keeps the deleted_at of each deleted row", func(t *testing.T) {
		_, out, err := run(t, "--status", "deleted", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var page struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.Unmarshal([]byte(out), &page); err != nil {
			t.Fatalf("output is not JSON: %v\n%s", err, out)
		}
		if len(page.Items) != 2 {
			t.Fatalf("items = %v, want two", page.Items)
		}
		for i, want := range []string{"2026-12-01T10:00:00Z", "2026-12-02T10:00:00Z"} {
			if page.Items[i]["deleted_at"] != want {
				t.Errorf("item %d deleted_at = %v, want %s", i, page.Items[i]["deleted_at"], want)
			}
		}
	})

	// TestCase 6ebe915d-0982-4833-af12-8f0152fd3c4e
	t.Run("refuses an unknown status before any request", func(t *testing.T) {
		query, _, err := run(t, "--status", "removed")
		if err == nil || !strings.Contains(err.Error(), "--status must be active, stale, deleted or all") {
			t.Fatalf("err = %v, want an unknown --status refused", err)
		}
		if query != nil {
			t.Errorf("a request was sent: %v", query)
		}
	})
}

// SR-5443 criterion 08c19f77: the help names every status and says all
// excludes deleted traces.
// TestCase 6ebe915d-0982-4833-af12-8f0152fd3c4e
func TestTraceListHelpNamesTheDeletedStatus(t *testing.T) {
	list := newTraceListCommand(func() (*cliEnv, error) { return nil, nil })
	usage := list.Flags().Lookup("status").Usage
	if usage != "trace status to list (active, stale, deleted or all; all excludes deleted traces)" {
		t.Errorf("--status usage = %q", usage)
	}
	for _, want := range []string{"--status deleted lists the deleted traces", "--status all lists active and stale traces, never a deleted one"} {
		if !strings.Contains(strings.Join(strings.Fields(list.Long), " "), want) {
			t.Errorf("help does not say %q:\n%s", want, list.Long)
		}
	}
}

// SR-5443 criterion 08c19f77: the CLI reference that modernpath install
// renders names the four statuses and says all excludes deleted traces.
// TestCase 6ebe915d-0982-4833-af12-8f0152fd3c4e
func TestRenderedReferenceNamesTheTraceStatuses(t *testing.T) {
	ref := strings.Join(strings.Fields(renderCLIReference(rootCmd)), " ")
	for _, want := range []string{
		"trace status to list (active, stale, deleted or all; all excludes deleted traces)",
		"--status all lists active and stale traces, never a deleted one",
		"--status deleted lists the deleted traces only",
	} {
		if !strings.Contains(ref, want) {
			t.Errorf("the rendered CLI reference does not say %q", want)
		}
	}
}

func TestTraceListRefusesAnEmptyEntityID(t *testing.T) {
	list := newTraceListCommand(func() (*cliEnv, error) {
		t.Fatal("an empty --entity-id must be refused before any request")
		return nil, nil
	})
	list.SetArgs([]string{"--entity-type", "user_requirement", "--entity-id", ""})
	list.SetOut(&bytes.Buffer{})
	list.SetErr(&bytes.Buffer{})
	list.SilenceErrors = true
	list.SilenceUsage = true
	if err := list.Execute(); err == nil || !strings.Contains(err.Error(), "--entity-id is empty") {
		t.Fatalf("err = %v, want an empty --entity-id refused", err)
	}
}

func TestTestCaseWritesAllowTitleAndRejectProtectedFields(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "update.json")
	if err := os.WriteFile(file, []byte(`{"title":"Sign in"}`), 0600); err != nil {
		t.Fatal(err)
	}
	payload, err := readObject(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateTestCaseWrite(payload, true); err != nil {
		t.Fatalf("native TestCase title should be writable: %v", err)
	}
	if err := validateTestCaseWrite(map[string]any{"system_id": 9}, true); err == nil || !strings.Contains(err.Error(), `unsupported test-case field "system_id"`) {
		t.Fatalf("expected bound System protection, got %v", err)
	}
	root := newTestCasesCommand(func() (*cliEnv, error) {
		t.Fatal("test-case write surface unexpectedly includes creation")
		return nil, nil
	})
	foundCreate := false
	for _, sub := range root.Commands() {
		if sub.Name() == "create" {
			foundCreate = true
		}
	}
	if !foundCreate {
		t.Fatal("missing dedicated TestCase creation command")
	}
	if _, _, err := root.Find([]string{"create"}); err != nil {
		t.Fatalf("create command not findable: %v", err)
	}
	if strings.Contains(root.Long, "manual") {
		t.Fatal("manual executions are not part of the TestCase writing surface")
	}
}

func TestTestCaseCreatePostsBoundSystemAndTitle(t *testing.T) {
	input := `{"title":"Sign in"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/compliance/test-cases" {
			t.Errorf("request=%s %s", r.Method, r.URL)
		}
		var body map[string]any
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		if err := dec.Decode(&body); err != nil {
			t.Error(err)
		}
		if body["system_id"] != json.Number("4") {
			t.Errorf("bound system missing: %v", body)
		}
		if body["title"] != "Sign in" || len(body) != 2 {
			t.Errorf("expected title and bound system only: %v", body)
		}
		_, _ = w.Write([]byte(`{"data":{"id":"abc","system_id":4,"title":"Sign in"}}`))
	}))
	defer server.Close()
	root := newTestCasesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetIn(strings.NewReader(input))
	root.SetArgs([]string{"create", "--file", "-"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestEvidenceRecordInjectsBoundSystemAndPreservesNativePayload(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "evidence.json")
	if err := os.WriteFile(file, []byte(`{"sha":"code-revision","status":"running","results":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/sync/evidence" {
			t.Errorf("request=%s %s", r.Method, r.URL)
		}
		var payload map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&payload); err != nil {
			t.Error(err)
		}
		if payload["system_id"] != json.Number("4") {
			t.Errorf("system_id=%v", payload["system_id"])
		}
		if _, ok := payload["results"].([]any); !ok {
			t.Errorf("results lost: %v", payload)
		}
		_, _ = w.Write([]byte(`{"data":{"run":{"id":"run"},"results":[]}}`))
	}))
	defer server.Close()
	root := newEvidenceCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{"record", "--file", file})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestTestCaseUpdateAcceptsListedNativeIdentity(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	patched := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/compliance/test-cases/"+id+"":
			if r.URL.Query().Get("system_id") != "4" {
				t.Error("display-reference resolution must be scoped to the bound System")
			}
			_, _ = w.Write([]byte(`{"data":{"entity":{"id":"` + id + `","system_id":4,"title":"Before"},"display_id":"TC-5-0"}}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/api/compliance/test-cases/"+id:
			patched = true
			_, _ = w.Write([]byte(`{"data":{"id":"` + id + `","system_id":4,"title":"After","display_ref":"TC-5-0"}}`))
		default:
			http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
		}
	}))
	defer server.Close()
	root := newTestCasesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs([]string{"update", id, "--file", "-", "--json"})
	root.SetIn(strings.NewReader(`{"title":"After"}`))
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !patched || !strings.Contains(out.String(), id) || !strings.Contains(out.String(), "After") {
		t.Fatalf("missing update receipt: %s", out.String())
	}
}

func TestEvidenceRecordReturnsNativeReceipt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"results":[{"id":"22222222-2222-4222-8222-222222222222"}],"test_cases":[{"id":"33333333-3333-4333-8333-333333333333"}],"traces":[{"id":"44444444-4444-4444-8444-444444444444"}]}}`))
	}))
	defer server.Close()
	root := newEvidenceCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetIn(strings.NewReader(`{"criterion_id":"criterion","tests":[{"test_case_id":"test","result":"pass"}]}`))
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetArgs([]string{"record", "--file", "-", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333", "44444444-4444-4444-8444-444444444444"} {
		if !strings.Contains(output.String(), id) {
			t.Errorf("native identity %s missing from receipt: %s", id, output.String())
		}
	}
}

// Epic 341 (G3), test case 83da8432 (TC-G3-12), criterion 2dad892c:
// requirements get --full prints what_it_has with its values when the server
// returns it, and --fields what_it_has is accepted and selects it. On the
// first slice --full leaves the field out and --fields refuses it as unknown.

// g3DetailServer serves one system requirement whose detail carries
// what_it_has.
func g3DetailServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/compliance/requirements/by-ref/SR-9-4" || r.URL.Query().Get("system_id") != "4" {
			t.Errorf("request = %s %s, want the scoped display-ref detail", r.Method, r.URL.String())
		}
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"title":"Keys rotate","work_status":"DONE","context":"KEYS","context_name":"Keys","boundary":"api","what_it_has":["interface","stored_data"]},"display_id":"SR-9-4","criteria":[{"id":"criterion"}],"traces_from":[],"traces_to":[],"audit_events":{"items":[]}}}`))
	}))
	t.Cleanup(server.Close)
	return server
}

func g3RunRequirementGet(t *testing.T, server *httptest.Server, args ...string) (string, error) {
	t.Helper()
	root := newRequirementGetCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs(args)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	err := root.Execute()
	return out.String(), err
}

func TestG3_83da8432_RequirementGetFullPrintsWhatItHas(t *testing.T) {
	server := g3DetailServer(t)
	out, err := g3RunRequirementGet(t, server, "SR-9-4", "--full", "--json")
	if err != nil {
		t.Fatalf("requirements get --full --json failed: %v\n%s", err, out)
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(out), &record); err != nil {
		t.Fatalf("requirements get --full --json is not one JSON object: %v\n%s", err, out)
	}
	// Guard: --full prints the context, as it does for every listed field.
	if record["context"] != "KEYS" {
		t.Errorf("requirements get --full context = %v; want KEYS:\n%s", record["context"], out)
	}
	if value, present := record["what_it_has"]; !present || !reflect.DeepEqual(value, []any{"interface", "stored_data"}) {
		t.Errorf("requirements get --full what_it_has = %v (present %v); want [interface stored_data] as the server returned it:\n%s", value, present, out)
	}

	text, err := g3RunRequirementGet(t, server, "SR-9-4", "--full")
	if err != nil {
		t.Fatalf("requirements get --full failed: %v\n%s", err, text)
	}
	if want := `what_it_has: ["interface","stored_data"]`; !strings.Contains(text, want) {
		t.Errorf("requirements get --full does not print %q:\n%s", want, text)
	}
}

func TestG3_83da8432_RequirementGetFieldsSelectsWhatItHas(t *testing.T) {
	server := g3DetailServer(t)
	out, err := g3RunRequirementGet(t, server, "SR-9-4", "--fields", "what_it_has", "--json")
	if err != nil {
		t.Errorf("requirements get --fields what_it_has was refused: %v\n%s", err, out)
		return
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("selected output is not JSON: %v\n%s", err, out)
	}
	assertJSONKeys(t, result, []string{"display_ref", "id", "requirement_kind", "what_it_has"})
	var values []string
	if err := json.Unmarshal(result["what_it_has"], &values); err != nil || !reflect.DeepEqual(values, []string{"interface", "stored_data"}) {
		t.Errorf("requirements get --fields what_it_has = %s; want [\"interface\",\"stored_data\"]", result["what_it_has"])
	}
}

func TestTestCaseHelpExplainsSourceTraceForSmallChanges(t *testing.T) {
	root := newTestCasesCommand(func() (*cliEnv, error) {
		t.Fatal("help must not access the server")
		return nil, nil
	})
	for _, text := range []string{"reverse-engineer record --file trace.json", `"requirements":[]`, `"source_type":"test_case"`, `"target_type":"source_file"`, "does not accept or publish"} {
		if !strings.Contains(root.Long, text) {
			t.Errorf("test-cases help does not explain %q", text)
		}
	}
}
