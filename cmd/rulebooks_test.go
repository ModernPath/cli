package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Epic 556 (SR-5171 criterion 523d9e86): the `rulebooks` group against a
// routed httptest store. A Rulebook is a customer-named, ordered list of
// constraints of the System or of the Workspace; the commands resolve a name
// through the list read of the commanded route and send the id.

const (
	rulebooksBasePath          = "/api/v1/systems/4/engineering-rulebooks"
	workspaceRulebooksBasePath = "/api/v1/workspace/engineering-rulebooks"

	gdprSystemID    = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	loggingSystemID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	gdprWorkspaceID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	privacyWsID     = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

// systemRulebooksJSON is the System route's list: the System's own Rulebooks
// in position order, then the Workspace's. "GDPR" exists in both scopes.
const systemRulebooksJSON = `{"data":{"rulebooks":[
  {"id":"` + gdprSystemID + `","name":"GDPR","scope":"system","system_id":4,"position":1024,"count":2},
  {"id":"` + loggingSystemID + `","name":"Logging","scope":"system","system_id":4,"position":2048,"count":0},
  {"id":"` + gdprWorkspaceID + `","name":"gdpr","scope":"workspace","system_id":null,"position":1024,"count":3},
  {"id":"` + privacyWsID + `","name":"Privacy","scope":"workspace","system_id":null,"position":2048,"count":1}
]}}`

const workspaceRulebooksJSON = `{"data":{"rulebooks":[
  {"id":"` + gdprWorkspaceID + `","name":"gdpr","scope":"workspace","system_id":null,"position":1024,"count":3},
  {"id":"` + privacyWsID + `","name":"Privacy","scope":"workspace","system_id":null,"position":2048,"count":1}
]}}`

type fakeRoute struct {
	status int
	body   string
}

// routedServer answers each "METHOD path" from routes and records every call;
// a request outside the table answers 404 with a not_found body, so a test
// sees an unexpected route as a refusal rather than a hang.
func routedServer(t *testing.T, routes map[string]fakeRoute, calls *[]constraintCall) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := constraintCall{method: r.Method, path: r.URL.RequestURI()}
		raw := new(bytes.Buffer)
		_, _ = raw.ReadFrom(r.Body)
		if raw.Len() > 0 {
			call.hasBody = true
			if err := json.Unmarshal(raw.Bytes(), &call.body); err != nil {
				t.Errorf("request body is not a JSON object: %v", err)
			}
		}
		*calls = append(*calls, call)
		w.Header().Set("Content-Type", "application/json")
		route, ok := routes[r.Method+" "+r.URL.RequestURI()]
		if !ok {
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"no fake route for ` + r.Method + ` ` + r.URL.RequestURI() + `"}}`))
			return
		}
		w.WriteHeader(route.status)
		_, _ = w.Write([]byte(route.body))
	}))
}

func rulebookRecordJSON(id, name, scope string, systemID any, count int) string {
	blob, _ := json.Marshal(map[string]any{"data": map[string]any{"rulebook": map[string]any{
		"id": id, "name": name, "scope": scope, "system_id": systemID, "position": 1024, "count": count,
	}}})
	return string(blob)
}

func runRulebooks(t *testing.T, load func() (*cliEnv, error), args ...string) (string, error) {
	t.Helper()
	cmd := newRulebooksCommand(load)
	cmd.SetArgs(args)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

// TestCase 62c7c78c-ee61-469e-b25f-9419940276c4
func TestRulebooksListPrintsNameScopeAndRulesInTheServersOrder(t *testing.T) {
	var calls []constraintCall
	server := routedServer(t, map[string]fakeRoute{
		"GET " + rulebooksBasePath:          {200, systemRulebooksJSON},
		"GET " + workspaceRulebooksBasePath: {200, workspaceRulebooksJSON},
	}, &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	out, err := runRulebooks(t, load, "list")
	if err != nil {
		t.Fatal(err)
	}
	want := "GDPR  system  2\nLogging  system  0\ngdpr  workspace  3\nPrivacy  workspace  1\n"
	if out != want {
		t.Fatalf("list text = %q\nwant %q", out, want)
	}
	if len(calls) != 1 || calls[0].method != "GET" || calls[0].path != rulebooksBasePath {
		t.Fatalf("calls = %#v", calls)
	}

	calls = nil
	out, err = runRulebooks(t, load, "list", "--workspace")
	if err != nil {
		t.Fatal(err)
	}
	if calls[0].path != workspaceRulebooksBasePath {
		t.Fatalf("list --workspace read %s", calls[0].path)
	}
	if out != "gdpr  workspace  3\nPrivacy  workspace  1\n" {
		t.Fatalf("list --workspace text = %q", out)
	}

	calls = nil
	out, err = runRulebooks(t, load, "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 4 || rows[0]["name"] != "GDPR" || rows[2]["scope"] != "workspace" || rows[2]["count"] != float64(3) {
		t.Fatalf("--json list = %s (%v)", out, err)
	}

	// The commands still need a bound System for the auth and the API base.
	noSystem := func() (*cliEnv, error) { return &cliEnv{}, nil }
	if _, err := runRulebooks(t, noSystem, "list", "--workspace"); err == nil || !strings.Contains(err.Error(), "bound System") {
		t.Errorf("list --workspace without a bound System: error = %v", err)
	}
}

// TestCase 62c7c78c-ee61-469e-b25f-9419940276c4
func TestRulebooksCreatePostsTheNameToTheCommandedRoute(t *testing.T) {
	var calls []constraintCall
	server := routedServer(t, map[string]fakeRoute{
		"POST " + rulebooksBasePath:          {201, rulebookRecordJSON("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", "Security", "system", 4, 0)},
		"POST " + workspaceRulebooksBasePath: {201, rulebookRecordJSON("ffffffff-ffff-4fff-8fff-ffffffffffff", "Security", "workspace", nil, 0)},
	}, &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	out, err := runRulebooks(t, load, "create", "Security")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Security  system  0\n" {
		t.Fatalf("create receipt = %q", out)
	}
	if len(calls) != 1 || calls[0].method != "POST" || calls[0].path != rulebooksBasePath {
		t.Fatalf("calls = %#v", calls)
	}
	if calls[0].body["name"] != "Security" || calls[0].body["system_id"] != float64(4) || len(calls[0].body) != 2 {
		t.Fatalf("create body = %#v", calls[0].body)
	}

	// --workspace: the Workspace route, no system_id; --agent adds the actor; --json prints the record.
	calls = nil
	out, err = runRulebooks(t, load, "create", "Security", "--workspace", "--agent", "session", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if calls[0].path != workspaceRulebooksBasePath {
		t.Fatalf("create --workspace posted to %s", calls[0].path)
	}
	if _, has := calls[0].body["system_id"]; has {
		t.Fatalf("the Workspace create carried system_id: %#v", calls[0].body)
	}
	actor, _ := calls[0].body["actor"].(map[string]any)
	if actor["kind"] != "agent" || actor["agent_slug"] != "session" {
		t.Fatalf("actor = %#v", calls[0].body["actor"])
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(out), &record); err != nil || record["name"] != "Security" || record["scope"] != "workspace" {
		t.Fatalf("--json receipt = %s (%v)", out, err)
	}
}

// TestCase 62c7c78c-ee61-469e-b25f-9419940276c4
func TestRulebooksRenameReorderAndDeleteResolveNamesThroughTheListRead(t *testing.T) {
	var calls []constraintCall
	server := routedServer(t, map[string]fakeRoute{
		"GET " + rulebooksBasePath:                                    {200, systemRulebooksJSON},
		"GET " + workspaceRulebooksBasePath:                           {200, workspaceRulebooksJSON},
		"PATCH " + rulebooksBasePath + "/" + loggingSystemID:          {200, rulebookRecordJSON(loggingSystemID, "Observability", "system", 4, 0)},
		"PATCH " + workspaceRulebooksBasePath + "/" + gdprWorkspaceID: {200, rulebookRecordJSON(gdprWorkspaceID, "Data protection", "workspace", nil, 3)},
		"POST " + rulebooksBasePath + "/reorder": {200, `{"data":{"rulebooks":[
		  {"id":"` + loggingSystemID + `","name":"Logging","scope":"system","system_id":4,"position":1024,"count":0},
		  {"id":"` + gdprSystemID + `","name":"GDPR","scope":"system","system_id":4,"position":2048,"count":2},
		  {"id":"` + gdprWorkspaceID + `","name":"gdpr","scope":"workspace","system_id":null,"position":1024,"count":3},
		  {"id":"` + privacyWsID + `","name":"Privacy","scope":"workspace","system_id":null,"position":2048,"count":1}]}}`},
		"DELETE " + rulebooksBasePath + "/" + gdprSystemID: {200, `{"data":{"rulebook":{"id":"` + gdprSystemID + `","name":"GDPR","scope":"system","system_id":4,"position":1024,"count":2},"unfiled":2}}`},
	}, &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	// rename: the name is matched case-insensitively against the System's own
	// Rulebooks first; the id goes into the path, the new name into the body.
	out, err := runRulebooks(t, load, "rename", "logging", "Observability")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Observability  system  0\n" {
		t.Fatalf("rename receipt = %q", out)
	}
	if len(calls) != 2 || calls[0].method != "GET" || calls[0].path != rulebooksBasePath || calls[1].method != "PATCH" || calls[1].path != rulebooksBasePath+"/"+loggingSystemID {
		t.Fatalf("rename calls = %#v", calls)
	}
	if calls[1].body["name"] != "Observability" || calls[1].body["system_id"] != float64(4) {
		t.Fatalf("rename body = %#v", calls[1].body)
	}

	// "gdpr" on a System command is the System's "GDPR", not the Workspace's
	// "gdpr"; with --workspace it is the Workspace's alone.
	calls = nil
	if _, err := runRulebooks(t, load, "rename", "gdpr", "Data protection", "--workspace", "--agent", "session"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0].path != workspaceRulebooksBasePath || calls[1].method != "PATCH" || calls[1].path != workspaceRulebooksBasePath+"/"+gdprWorkspaceID {
		t.Fatalf("rename --workspace calls = %#v", calls)
	}
	if _, has := calls[1].body["system_id"]; has {
		t.Fatalf("the Workspace rename carried system_id: %#v", calls[1].body)
	}
	if actor, _ := calls[1].body["actor"].(map[string]any); actor["agent_slug"] != "session" {
		t.Fatalf("rename --agent body = %#v", calls[1].body)
	}

	// reorder: every named Rulebook's id in the new order; prints the list served back.
	calls = nil
	out, err = runRulebooks(t, load, "reorder", "Logging", "gdpr")
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[1].method != "POST" || calls[1].path != rulebooksBasePath+"/reorder" {
		t.Fatalf("reorder calls = %#v", calls)
	}
	ids, _ := calls[1].body["ids"].([]any)
	if len(ids) != 2 || ids[0] != loggingSystemID || ids[1] != gdprSystemID || calls[1].body["system_id"] != float64(4) {
		t.Fatalf("reorder body = %#v", calls[1].body)
	}
	if out != "Logging  system  0\nGDPR  system  2\ngdpr  workspace  3\nPrivacy  workspace  1\n" {
		t.Fatalf("reorder text = %q", out)
	}

	// delete: the id in the path, no body without --agent; prints the unfiled count.
	calls = nil
	out, err = runRulebooks(t, load, "delete", "GDPR")
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[1].method != "DELETE" || calls[1].path != rulebooksBasePath+"/"+gdprSystemID || calls[1].hasBody {
		t.Fatalf("delete calls = %#v", calls)
	}
	if out != "GDPR  system  unfiled 2\n" {
		t.Fatalf("delete receipt = %q", out)
	}
	calls = nil
	out, err = runRulebooks(t, load, "delete", "GDPR", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var receipt map[string]any
	if err := json.Unmarshal([]byte(out), &receipt); err != nil || receipt["unfiled"] != float64(2) {
		t.Fatalf("delete --json = %s (%v)", out, err)
	}
	if rulebook, _ := receipt["rulebook"].(map[string]any); rulebook["name"] != "GDPR" {
		t.Fatalf("delete --json rulebook = %#v", receipt["rulebook"])
	}
}

// TestCase 62c7c78c-ee61-469e-b25f-9419940276c4
func TestRulebooksRefuseAnUnknownNameLocally(t *testing.T) {
	var calls []constraintCall
	server := routedServer(t, map[string]fakeRoute{
		"GET " + rulebooksBasePath:          {200, systemRulebooksJSON},
		"GET " + workspaceRulebooksBasePath: {200, workspaceRulebooksJSON},
	}, &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	for _, args := range [][]string{
		{"rename", "Nope", "Still nope"},
		{"delete", "Nope"},
		{"reorder", "GDPR", "Nope"},
		// A System-only Rulebook is unknown to a Workspace command: --workspace resolves the Workspace's alone.
		{"rename", "Logging", "Observability", "--workspace"},
		{"delete", "logging", "--workspace"},
	} {
		calls = nil
		_, err := runRulebooks(t, load, args...)
		want := `unknown rulebook "Nope"`
		if args[len(args)-1] == "--workspace" {
			want = `unknown rulebook "` + args[1] + `"`
		}
		if err == nil || err.Error() != want {
			t.Errorf("%v: error = %v; want %q", args, err, want)
		}
		if len(calls) != 1 || calls[0].method != "GET" {
			t.Errorf("%v: calls = %#v; want the one list read and nothing sent", args, calls)
		}
	}
}

// TestCase 62c7c78c-ee61-469e-b25f-9419940276c4
func TestRulebooksSystemWriteOnAWorkspaceRulebookIsSentAndRefusalsPrintAsOneLine(t *testing.T) {
	var calls []constraintCall
	server := routedServer(t, map[string]fakeRoute{
		"GET " + rulebooksBasePath:                       {200, systemRulebooksJSON},
		"PATCH " + rulebooksBasePath + "/" + privacyWsID: {422, `{"error":{"code":"scope_mismatch","message":"'Privacy' is a Workspace Rulebook; use the Workspace routes."}}`},
		"POST " + rulebooksBasePath:                      {422, `{"error":{"code":"rulebook_name_taken","message":"A Rulebook named 'GDPR' already exists here."}}`},
		"POST " + rulebooksBasePath + "/reorder":         {422, `{"error":{"code":"rulebook_ids_mismatch","message":"The order must name every Rulebook of this scope once."}}`},
	}, &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	for _, tc := range []struct {
		args []string
		want string
		sent string
	}{
		{[]string{"rename", "privacy", "Data protection"}, "rulebooks rename (server 422): 'Privacy' is a Workspace Rulebook; use the Workspace routes.", "PATCH"},
		{[]string{"create", "GDPR"}, "rulebooks create (server 422): A Rulebook named 'GDPR' already exists here.", "POST"},
		{[]string{"reorder", "GDPR"}, "rulebooks reorder (server 422): The order must name every Rulebook of this scope once.", "POST"},
	} {
		calls = nil
		_, err := runRulebooks(t, load, tc.args...)
		if err == nil {
			t.Fatalf("%v: no error", tc.args)
		}
		if first := strings.SplitN(err.Error(), "\n", 2)[0]; first != tc.want {
			t.Errorf("%v: first error line = %q; want %q", tc.args, first, tc.want)
		}
		last := calls[len(calls)-1]
		if last.method != tc.sent {
			t.Errorf("%v: the write was not sent: %#v", tc.args, calls)
		}
	}
}

// TestCase 62c7c78c-ee61-469e-b25f-9419940276c4
func TestRulebooksHelpAndReferenceDocumentTheGroup(t *testing.T) {
	for _, verb := range []string{"create", "rename", "reorder", "delete"} {
		out, err := runRulebooks(t, nil, verb, "--help")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"--workspace", "--agent", "--json"} {
			if !strings.Contains(out, want) {
				t.Errorf("rulebooks %s --help lacks %q:\n%s", verb, want, out)
			}
		}
	}
	out, err := runRulebooks(t, nil, "list", "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--workspace", "--json", "name  scope  rules"} {
		if !strings.Contains(out, want) {
			t.Errorf("rulebooks list --help lacks %q:\n%s", want, out)
		}
	}
	if out, _ := runRulebooks(t, nil, "delete", "--help"); !strings.Contains(out, "unfiled") {
		t.Errorf("rulebooks delete --help does not say it prints the unfiled count:\n%s", out)
	}

	ref := renderCLIReference(rootCmd)
	for _, leaf := range []string{"list", "create", "rename", "reorder", "delete"} {
		if !strings.Contains(ref, "## `modernpath rulebooks "+leaf+"`") {
			t.Errorf("reference has no section for rulebooks %s", leaf)
		}
	}
	group := referenceSection(t, ref, "modernpath rulebooks")
	for _, want := range []string{"Rulebook", "ordered", "case-insensitively", `unknown rulebook "<name>"`, "scope_mismatch", "--workspace"} {
		if !strings.Contains(group, want) {
			t.Errorf("the rulebooks group's reference section lacks %q:\n%s", want, group)
		}
	}
}
