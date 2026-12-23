package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Epic 476: `modernpath epics briefing <id>` reads the Epic briefing. Every
// test drives the root command against a test server.

const epicBriefingAnswer = `{"data":{` +
	`"epic":{"id":476,"title":"Epic briefing","process_status":"PROPOSED","system_id":105},` +
	`"files":[{"id":"f1","repository_key":"core","path":"cmd/epics.go","origin":["epic","requested"]}],` +
	`"files_truncated":false,"unknown_paths":["no/such.go"],` +
	`"traces":[{"id":"t1","link_kind":"implements","file_id":"f1","other":{"type":"system_requirement","id":"r1"}}],` +
	`"traces_truncated":false,` +
	`"epics":[{"id":467,"title":"Other","process_status":"IN_PROGRESS","via":["build"],"file_ids":["f1"]}],` +
	`"impact_assessment":null,"planning_contexts":[],"engineering_constraints":[],` +
	`"leads":{"available":true,"embedding_created_at":"2026-11-23T10:00:00Z",` +
	`"code_files":[{"relative_path":"cmd/epic_gates.go","repository_id":1,"subsystem_id":2,"purpose":"gates","similarity":0.61}],` +
	`"documents":[]}}}`

func epicBriefingServer(t *testing.T, status int, body string, seen *[]*http.Request) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	cobraWorkspace(t, server, 105)
	return server
}

// SR-5049 criterion 4e5d1123.
// TestCase 5b24f967-e2e8-4f5b-bf4c-bebb848c777d
func TestEpicBriefingSendsTheSystemAndThePathsAndPrintsTheData(t *testing.T) {
	var seen []*http.Request
	epicBriefingServer(t, 200, epicBriefingAnswer, &seen)

	out, err := runRoot(t, "epics", "briefing", "476", "--path", "z/last.go", "--path", "a/first, one.go")
	if err != nil {
		t.Fatalf("epics briefing failed: %v\n%s", err, out)
	}
	if len(seen) != 1 {
		t.Fatalf("epics briefing sent %d requests, want 1", len(seen))
	}
	r := seen[0]
	if r.Method != "GET" || r.URL.Path != "/api/work/epics/476/briefing" {
		t.Errorf("request = %s %s, want GET /api/work/epics/476/briefing", r.Method, r.URL.Path)
	}
	query := r.URL.Query()
	if got := query["system_id"]; !reflect.DeepEqual(got, []string{"105"}) {
		t.Errorf("system_id = %v, want the bound System 105", got)
	}
	if got, want := query["path[]"], []string{"z/last.go", "a/first, one.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("path[] = %q, want %q in the order given", got, want)
	}
	if len(query) != 2 {
		t.Errorf("query carries other parameters: %s", r.URL.RawQuery)
	}

	var want, printed map[string]any
	if err := json.Unmarshal([]byte(epicBriefingAnswer), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("output is not one JSON object: %v\n%s", err, out)
	}
	if !reflect.DeepEqual(printed, want["data"]) {
		t.Errorf("output is not the answer's data:\n%s", out)
	}

	// --json is accepted and changes nothing.
	withJSON, err := runRoot(t, "epics", "briefing", "476", "--path", "z/last.go", "--path", "a/first, one.go", "--json")
	if err != nil {
		t.Fatalf("epics briefing --json failed: %v", err)
	}
	if withJSON != out {
		t.Errorf("--json changed the output:\n%s\nwithout it:\n%s", withJSON, out)
	}
	if len(seen) != 2 || seen[1].URL.RawQuery != seen[0].URL.RawQuery {
		t.Errorf("--json changed the request")
	}

	// No --path: only system_id.
	if _, err := runRoot(t, "epics", "briefing", "476"); err != nil {
		t.Fatalf("epics briefing without --path failed: %v", err)
	}
	if len(seen) != 3 || seen[2].URL.RawQuery != "system_id=105" {
		t.Errorf("without --path the query is not system_id alone")
	}
}

// SR-5049 criterion 4e5d1123: a refusal.
// TestCase 5b24f967-e2e8-4f5b-bf4c-bebb848c777d
func TestEpicBriefingPrintsAServerRefusal(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		want   string
	}{
		{422, `{"error":{"code":"invalid_paths","message":"A path is blank."}}`, "Epic briefing (server 422): A path is blank."},
		{403, `{"error":"Workspace access required"}`, "Epic briefing (server 403): Workspace access required"},
	} {
		var seen []*http.Request
		epicBriefingServer(t, tc.status, tc.body, &seen)
		out, err := runRoot(t, "epics", "briefing", "476", "--path", " ")
		if err == nil {
			t.Fatalf("server %d: the command did not fail; output:\n%s", tc.status, out)
		}
		if !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("server %d: refusal = %q, want it to start %q", tc.status, err.Error(), tc.want)
		}
		if strings.Contains(out, `"files"`) {
			t.Errorf("server %d: a refusal printed data:\n%s", tc.status, out)
		}
	}
}

// SR-5049 criterion 4e5d1123: too many paths and too long a request are
// refused before any request.
// TestCase 5b24f967-e2e8-4f5b-bf4c-bebb848c777d
func TestEpicBriefingRefusesTooManyOrTooLongPathsBeforeAnyRequest(t *testing.T) {
	var seen []*http.Request
	epicBriefingServer(t, 200, epicBriefingAnswer, &seen)

	paths := func(count int, each string) []string {
		args := []string{"epics", "briefing", "476"}
		for i := 0; i < count; i++ {
			args = append(args, "--path", each)
		}
		return args
	}

	if _, err := runRoot(t, paths(50, "a.go")...); err != nil || len(seen) != 1 {
		t.Fatalf("50 paths: err=%v requests=%d, want one request", err, len(seen))
	}
	seen = nil

	_, err := runRoot(t, paths(51, "a.go")...)
	if err == nil || !strings.Contains(err.Error(), "fewer paths") || !strings.Contains(err.Error(), "50") {
		t.Errorf("51 paths: err=%v, want a refusal that names the limit of 50 and says to pass fewer paths", err)
	}
	if len(seen) != 0 {
		t.Errorf("51 paths sent %d requests, want none", len(seen))
	}

	// 20 paths of 400 bytes: under 50 paths, over 8,000 bytes once encoded.
	_, err = runRoot(t, paths(20, strings.Repeat("d", 400))...)
	if err == nil || !strings.Contains(err.Error(), "fewer paths") || !strings.Contains(err.Error(), "8,000 bytes") {
		t.Errorf("long request: err=%v, want a refusal that names 8,000 bytes and says to pass fewer paths", err)
	}
	if len(seen) != 0 {
		t.Errorf("a request over 8,000 bytes was sent %d times, want none", len(seen))
	}

	// The limit counts the encoded request: 50 paths of 60 bytes that must be
	// escaped are 3,000 bytes raw and over 9,000 bytes encoded.
	_, err = runRoot(t, paths(50, strings.Repeat("ä", 30))...)
	if err == nil || !strings.Contains(err.Error(), "fewer paths") {
		t.Errorf("escaped request: err=%v, want a refusal that says to pass fewer paths", err)
	}
	if len(seen) != 0 {
		t.Errorf("an escaped request over 8,000 bytes was sent %d times, want none", len(seen))
	}
}

// SR-5049 criterion fb19f5a6.
// TestCase d1c0839d-edb1-4c98-b582-7e705bb7822d
func TestEpicBriefingTellsAServerWithoutTheReadFromAnEpicNotFound(t *testing.T) {
	// SR-5334 (Epic 618): the old route-not-found shape now gets the older-server sentence.
	var seenOld []*http.Request
	epicBriefingServer(t, 404, `{"errors":{"detail":"Not Found"}}`, &seenOld)
	if _, err := runRoot(t, "epics", "briefing", "476"); err == nil {
		t.Fatal("old route-not-found 404: the command did not fail")
	} else if !strings.Contains(err.Error(), "The server has no GET /api/work/epics/476/briefing route; it is older than this CLI") {
		t.Errorf("old route-not-found 404: message %q does not name the missing route", err.Error())
	}

	for _, body := range []string{`<html>Not Found</html>`, ``} {
		var seen []*http.Request
		epicBriefingServer(t, 404, body, &seen)
		out, err := runRoot(t, "epics", "briefing", "476")
		if err == nil {
			t.Fatalf("404 %q: the command did not fail; output:\n%s", body, out)
		}
		for _, want := range []string{"this server has no Epic briefing read", "newer Core"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("404 %q: message %q does not say %q", body, err.Error(), want)
			}
		}
	}

	var seen []*http.Request
	epicBriefingServer(t, 404, `{"error":"Epic not found"}`, &seen)
	_, err := runRoot(t, "epics", "briefing", "476")
	if err == nil {
		t.Fatal("404 Epic not found: the command did not fail")
	}
	if !strings.HasPrefix(err.Error(), "Epic briefing (server 404): Epic not found") {
		t.Errorf("404 Epic not found: message = %q, want the server's refusal", err.Error())
	}
	if strings.Contains(err.Error(), "newer Core") {
		t.Errorf("404 Epic not found is reported as a server without the read: %q", err.Error())
	}
}

// UR-937 criterion d9df7bab.
// TestCase 13cf06be-b11e-42e0-bf39-a3332ad874ee
func TestEpicBriefingPrintsOneObjectWithRecordsAndLeadsAsSeparateKeys(t *testing.T) {
	var seen []*http.Request
	epicBriefingServer(t, 200, epicBriefingAnswer, &seen)
	out, err := runRoot(t, "epics", "briefing", "476")
	if err != nil {
		t.Fatalf("epics briefing failed: %v", err)
	}
	decoder := json.NewDecoder(strings.NewReader(out))
	var printed map[string]json.RawMessage
	if err := decoder.Decode(&printed); err != nil {
		t.Fatalf("output is not a JSON object: %v\n%s", err, out)
	}
	if decoder.More() {
		t.Errorf("output holds more than one JSON value:\n%s", out)
	}
	for _, key := range []string{"files", "traces", "epics", "impact_assessment", "planning_contexts", "engineering_constraints", "leads"} {
		if _, ok := printed[key]; !ok {
			t.Errorf("output has no top-level key %q:\n%s", key, out)
		}
	}
	var leads map[string]json.RawMessage
	if err := json.Unmarshal(printed["leads"], &leads); err != nil {
		t.Fatalf("leads is not an object: %v", err)
	}
	for _, key := range []string{"files", "traces", "epics", "impact_assessment", "planning_contexts", "engineering_constraints"} {
		if _, ok := leads[key]; ok {
			t.Errorf("the record %q is inside leads", key)
		}
	}
	if !strings.Contains(string(printed["leads"]), "cmd/epic_gates.go") || strings.Contains(string(printed["files"]), "cmd/epic_gates.go") {
		t.Errorf("the lead is not kept apart from files:\n%s", out)
	}
}

// SR-5050 criterion 4b6bcafb: the two planning rows of the reference loop
// name the command, and the binary has it.
// TestCase 8157cace-59c3-4e3b-8439-76e787a64fa4
func TestCLIReferencePlanningRowsNameTheEpicBriefing(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	for _, prefix := range []string{"| Session entry |", "| Epic plan, review and approval |"} {
		if row := phaseRow(t, loop, prefix); !strings.Contains(row, "`epics briefing <id>") {
			t.Errorf("the %s row does not name `epics briefing <id>`", prefix)
		}
	}
	command, _, err := rootCmd.Find([]string{"epics", "briefing"})
	if err != nil || command.Name() != "briefing" {
		t.Errorf("the rows name `epics briefing`, which this binary lacks")
	}
}

// The supported reads that give the briefing's records on an older server.
const (
	briefingEpicRead   = "modernpath epics get 476 --fields shared_context,planning_contexts,impact_assessment,engineering_constraints --json"
	briefingBundleRead = "modernpath epics gates review-bundle 476 --phase plan-ready --json"
	briefingNoPathRead = "This server has no read of traces by file path; read them with epics briefing --path on a newer Core."
)

// SR-5342 criterion af8608e0: a route-not-found 404 keeps the older-server
// sentence and names, once, the supported reads of the briefing's records as
// runnable commands; with --path it says once that no read of traces by file
// path exists, and prints no command with a placeholder.
// TestCase 7a8ed1a6-9f39-4d54-ade4-97616bb6bc9d
func TestEpicBriefingOnAnOlderServerNamesTheReadsThatGiveItsRecords(t *testing.T) {
	sentence := "The server has no GET /api/work/epics/476/briefing route; it is older than this CLI"
	for _, body := range []string{routeNotFoundBodyNew, `{"errors":{"detail":"Not Found"}}`} {
		for _, paths := range [][]string{nil, {"cmd/epics.go"}, {"z/last.go", "a/first, one.go"}} {
			var seen []*http.Request
			epicBriefingServer(t, 404, body, &seen)
			args := []string{"epics", "briefing", "476"}
			for _, path := range paths {
				args = append(args, "--path", path)
			}
			out, err := runRoot(t, args...)
			if err == nil {
				t.Fatalf("%s %v: the command did not fail; output:\n%s", body, paths, out)
			}
			msg := err.Error()
			if refusal, ok := err.(serverRefusalError); !ok || refusal.status != 404 {
				t.Errorf("%s %v: error %T does not keep the server status 404", body, paths, err)
			}
			if !strings.HasPrefix(msg, "Epic briefing (server 404):") || strings.Count(msg, sentence) != 1 {
				t.Errorf("%s %v: message does not keep the refusal and the older-server sentence once:\n%s", body, paths, msg)
			}
			for _, read := range []string{briefingEpicRead, briefingBundleRead} {
				if got := strings.Count(msg, read); got != 1 {
					t.Errorf("%s %v: %q appears %d times, want once:\n%s", body, paths, read, got, msg)
				}
				if strings.Index(msg, read) < strings.Index(msg, sentence) {
					t.Errorf("%s %v: %q comes before the older-server sentence:\n%s", body, paths, read, msg)
				}
				if got := strings.Count(out, read); got > 1 {
					t.Errorf("%s %v: the output names %q %d times:\n%s", body, paths, read, got, out)
				}
			}
			wantNoPath := 0
			if len(paths) > 0 {
				wantNoPath = 1
			}
			if got := strings.Count(msg, briefingNoPathRead); got != wantNoPath {
				t.Errorf("%s %v: the no-path-read sentence appears %d times, want %d:\n%s", body, paths, got, wantNoPath, msg)
			}
			// No command with a placeholder: every printed command is runnable.
			for _, text := range []string{msg, out} {
				for _, bad := range []string{"traces list", "<", ">"} {
					if strings.Contains(text, bad) {
						t.Errorf("%s %v: the text holds %q, a placeholder or unrunnable read:\n%s", body, paths, bad, text)
					}
				}
			}
		}
	}
}

// SR-5342 criterion 92485600: any other failure, or a success, names no
// replacing reads.
// TestCase 982f9d28-d01a-4e39-a7ba-1a7fc6f8ef66
func TestEpicBriefingNamesNoReplacingReadsUnlessTheRouteIsMissing(t *testing.T) {
	noReads := func(t *testing.T, label, text string) {
		t.Helper()
		for _, read := range []string{"modernpath epics get", "review-bundle", "modernpath traces list"} {
			if strings.Contains(text, read) {
				t.Errorf("%s names a replacing read %q:\n%s", label, read, text)
			}
		}
	}

	var seen []*http.Request
	epicBriefingServer(t, 200, epicBriefingAnswer, &seen)
	out, err := runRoot(t, "epics", "briefing", "476", "--path", "cmd/epics.go")
	if err != nil {
		t.Fatalf("success: %v", err)
	}
	noReads(t, "success", out)

	for _, tc := range []struct {
		status int
		body   string
		want   string
	}{
		{404, `{"error":"Epic not found"}`, "Epic briefing (server 404): Epic not found\nRun 'modernpath status' to check the System binding."},
		{401, `{"error":"Unauthorized"}`, "server rejected the session token"},
		{500, `{"error":"Internal Server Error"}`, "Epic briefing (server 500): Internal Server Error"},
		{404, `<html>Not Found</html>`, "Epic briefing (server 404): this server has no Epic briefing read; it needs a newer Core"},
		{404, ``, "Epic briefing (server 404): this server has no Epic briefing read; it needs a newer Core"},
	} {
		var seen []*http.Request
		epicBriefingServer(t, tc.status, tc.body, &seen)
		out, err := runRoot(t, "epics", "briefing", "476", "--path", "cmd/epics.go")
		label := fmt.Sprintf("server %d %q", tc.status, tc.body)
		if err == nil {
			t.Fatalf("%s: the command did not fail; output:\n%s", label, out)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: message %q does not say %q", label, err.Error(), tc.want)
		}
		if strings.Contains(err.Error(), "older than this CLI") {
			t.Errorf("%s: reads as an older server: %q", label, err.Error())
		}
		noReads(t, label, err.Error()+"\n"+out)
	}
}
