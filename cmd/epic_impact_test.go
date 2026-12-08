package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Epic 527: `modernpath epics impact list|add|update|remove` change and list
// single findings of an Epic's impact assessment. Every test drives the root
// command against a test server that answers as the Epic detail and the Epic
// update routes do: `{"data": {...}}` with `target_architecture_id` and
// `impact_assessment`, which is null when the Epic has no finding.

type epicImpactRequest struct {
	method, path, body string
}

type epicImpactStore struct {
	t *testing.T
	// The stored assessment as JSON, "null" when the Epic has none.
	stored string
	// A non-zero writeStatus refuses every PUT with writeBody.
	writeStatus int
	writeBody   string
	seen        []epicImpactRequest
	assigned    int
}

const (
	epicImpactFirst  = `{"id":"impact-aaa","target_type":"system_requirement","target_id":"8f3e4432-3623-4f4f-aebc-55626db66faa","display_ref":"SR-5070","description":"The update writes the whole object.","proposed_action":"Keep; add commands beside it."}`
	epicImpactSecond = `{"id":"impact-bbb","target_type":"code","target_id":null,"display_ref":"cmd/epic_records.go","description":"Checks only object or null.","proposed_action":"Leave as it is."}`
	epicImpactTwo    = `{"version":1,"items":[` + epicImpactFirst + `,` + epicImpactSecond + `]}`
)

func epicImpactServer(t *testing.T, systemID int, stored string) *epicImpactStore {
	t.Helper()
	store := &epicImpactStore{t: t, stored: stored}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		store.seen = append(store.seen, epicImpactRequest{r.Method, r.URL.RequestURI(), string(body)})
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/work/epics/527" {
			w.WriteHeader(404)
			_, _ = io.WriteString(w, `{"error":"Epic not found"}`)
			return
		}
		if r.Method == "PUT" {
			if store.writeStatus != 0 {
				w.WriteHeader(store.writeStatus)
				_, _ = io.WriteString(w, store.writeBody)
				return
			}
			store.put(body)
		}
		_, _ = io.WriteString(w, `{"data":{"id":527,"title":"Impact assessment from the CLI","process_status":"PROPOSED","target_architecture_id":105,"impact_assessment":`+store.stored+`}}`)
	}))
	t.Cleanup(server.Close)
	cobraWorkspace(t, server, systemID)
	return store
}

// put stores what the server would: a new finding gets an id, a missing
// target_id or display_ref is stored as null, and no finding is stored as null.
func (s *epicImpactStore) put(body []byte) {
	var sent struct {
		Epic struct {
			Impact *struct {
				Items []map[string]any `json:"items"`
			} `json:"impact_assessment"`
		} `json:"epic"`
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		s.t.Fatalf("the PUT body is not JSON: %v\n%s", err, body)
	}
	if sent.Epic.Impact == nil || len(sent.Epic.Impact.Items) == 0 {
		s.stored = "null"
		return
	}
	for _, item := range sent.Epic.Impact.Items {
		if _, ok := item["id"]; !ok {
			s.assigned++
			item["id"] = fmt.Sprintf("impact-new-%d", s.assigned)
		}
		for _, key := range []string{"target_id", "display_ref"} {
			if _, ok := item[key]; !ok {
				item[key] = nil
			}
		}
	}
	stored, _ := json.Marshal(map[string]any{"version": 1, "items": sent.Epic.Impact.Items})
	s.stored = string(stored)
}

func (s *epicImpactStore) writes() []epicImpactRequest {
	var writes []epicImpactRequest
	for _, r := range s.seen {
		if r.method != "GET" {
			writes = append(writes, r)
		}
	}
	return writes
}

func epicImpactFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "finding.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func epicImpactJSON(t *testing.T, text string) any {
	t.Helper()
	var value any
	decoder := json.NewDecoder(strings.NewReader(text))
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, text)
	}
	if decoder.More() {
		t.Fatalf("more than one JSON value:\n%s", text)
	}
	return value
}

// requireEpicImpactPut checks the one write of a command: PUT on the Epic,
// with `epic.impact_assessment` equal to want and no other field.
func requireEpicImpactPut(t *testing.T, write epicImpactRequest, want string) {
	t.Helper()
	if write.method != "PUT" || write.path != "/api/work/epics/527" {
		t.Errorf("write = %s %s, want PUT /api/work/epics/527", write.method, write.path)
	}
	wantBody := epicImpactJSON(t, `{"epic":{"impact_assessment":`+want+`}}`)
	if got := epicImpactJSON(t, write.body); !reflect.DeepEqual(got, wantBody) {
		t.Errorf("PUT body =\n%s\nwant\n%s", write.body, `{"epic":{"impact_assessment":`+want+`}}`)
	}
}

// SR-5070 criterion 4b4bf010.
// TestCase c5f0ee97-936b-41dc-8881-ba04b69d30ff
func TestEpicImpactListPrintsTheStoredAssessmentAndSendsNoWrite(t *testing.T) {
	store := epicImpactServer(t, 105, epicImpactTwo)
	out, err := runRoot(t, "epics", "impact", "list", "527")
	if err != nil {
		t.Fatalf("epics impact list failed: %v\n%s", err, out)
	}
	if len(store.seen) != 1 || store.seen[0].method != "GET" || store.seen[0].path != "/api/work/epics/527" {
		t.Fatalf("requests = %v, want one GET /api/work/epics/527", store.seen)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "{") || !reflect.DeepEqual(epicImpactJSON(t, out), epicImpactJSON(t, epicImpactTwo)) {
		t.Errorf("output is not the stored assessment:\n%s", out)
	}

	withJSON, err := runRoot(t, "epics", "impact", "list", "527", "--json")
	if err != nil {
		t.Fatalf("epics impact list --json failed: %v", err)
	}
	if withJSON != out {
		t.Errorf("--json changed the output:\n%s\nwithout it:\n%s", withJSON, out)
	}
	if len(store.seen) != 2 || store.seen[1] != store.seen[0] {
		t.Errorf("--json changed the request: %v", store.seen)
	}

	// An Epic with no impact assessment: items is empty.
	empty := epicImpactServer(t, 105, "null")
	out, err = runRoot(t, "epics", "impact", "list", "527")
	if err != nil {
		t.Fatalf("epics impact list on an Epic with none failed: %v\n%s", err, out)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "{") || !reflect.DeepEqual(epicImpactJSON(t, out), epicImpactJSON(t, `{"version":1,"items":[]}`)) {
		t.Errorf("an Epic with none does not print version 1 with empty items:\n%s", out)
	}
	if len(empty.writes()) != 0 {
		t.Errorf("list sent a write: %v", empty.writes())
	}

	// An Epic of another System is refused.
	epicImpactServer(t, 7, epicImpactTwo)
	out, err = runRoot(t, "epics", "impact", "list", "527")
	if err == nil || !strings.Contains(err.Error(), "does not belong to the bound System 7") {
		t.Errorf("an Epic of another System: err=%v, want the bound System refusal; output:\n%s", err, out)
	}
	if strings.Contains(out, "impact-aaa") {
		t.Errorf("an Epic of another System was printed:\n%s", out)
	}
}

// SR-5070 criterion bb5121b9.
// TestCase 6855675e-8641-4103-a9f5-44164371767d
func TestEpicImpactAddKeepsStoredFindingsAndPrintsTheNewOnes(t *testing.T) {
	one := `{"target_type":"test_case","target_id":"c5f0ee97-936b-41dc-8881-ba04b69d30ff","display_ref":"TC-1","description":"New test.","proposed_action":"Add it."}`
	two := `{"target_type":"code","display_ref":"cmd/epic_impact.go","description":"New file.","proposed_action":"Create it."}`

	// One finding as a plain object.
	store := epicImpactServer(t, 105, epicImpactTwo)
	out, err := runRoot(t, "epics", "impact", "add", "527", "--file", epicImpactFile(t, one))
	if err != nil {
		t.Fatalf("epics impact add failed: %v\n%s", err, out)
	}
	if len(store.seen) != 2 || store.seen[0].method != "GET" || store.seen[0].path != "/api/work/epics/527" {
		t.Fatalf("requests = %v, want the Epic read and then one write", store.seen)
	}
	requireEpicImpactPut(t, store.seen[1], `{"version":1,"items":[`+epicImpactFirst+`,`+epicImpactSecond+`,`+one+`]}`)
	// The stored findings keep their order in the raw body, before the new one.
	body := store.seen[1].body
	first, second, added := strings.Index(body, "impact-aaa"), strings.Index(body, "impact-bbb"), strings.Index(body, "New test.")
	if first < 0 || first > second || second > added {
		t.Errorf("the body does not hold the stored findings in their order before the new one:\n%s", body)
	}
	printed, ok := epicImpactJSON(t, out).(map[string]any)
	if !ok {
		t.Fatalf("add did not print a JSON object:\n%s", out)
	}
	items, _ := printed["items"].([]any)
	if len(printed) != 1 || len(items) != 1 {
		t.Fatalf("add did not print {\"items\": [the one new finding]}:\n%s", out)
	}
	if item, _ := items[0].(map[string]any); item["id"] != "impact-new-1" || item["description"] != "New test." {
		t.Errorf("add did not print the new finding with the id of the answer:\n%s", out)
	}

	// {"items": [...]} with two findings, on an Epic with none; --json changes nothing.
	store = epicImpactServer(t, 105, "null")
	out, err = runRoot(t, "epics", "impact", "add", "527", "--json", "--file", epicImpactFile(t, `{"items":[`+one+`,`+two+`]}`))
	if err != nil {
		t.Fatalf("epics impact add with items failed: %v\n%s", err, out)
	}
	if len(store.writes()) != 1 {
		t.Fatalf("add with items sent %d writes, want 1", len(store.writes()))
	}
	requireEpicImpactPut(t, store.writes()[0], `{"version":1,"items":[`+one+`,`+two+`]}`)
	printed, _ = epicImpactJSON(t, out).(map[string]any)
	items, _ = printed["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("add with two findings printed %d, want 2:\n%s", len(items), out)
	}
	for i, want := range []string{"impact-new-1", "impact-new-2"} {
		if item, _ := items[i].(map[string]any); item["id"] != want {
			t.Errorf("printed finding %d has id %v, want %s", i, item["id"], want)
		}
	}

	// Refused before any request: an id, a key that is not one of the five.
	for _, tc := range []struct{ name, file, key string }{
		{"id", `{"id":"impact-mine","target_type":"code","display_ref":"a.go","description":"d","proposed_action":"p"}`, `"id"`},
		{"other key", `{"target_type":"code","display_ref":"a.go","description":"d","proposed_action":"p","severity":"high"}`, `"severity"`},
		{"id in items", `{"items":[` + one + `,{"id":"impact-mine","target_type":"code","display_ref":"a.go","description":"d","proposed_action":"p"}]}`, `"id"`},
		{"other key in items", `{"items":[{"target_type":"code","display_ref":"a.go","description":"d","proposed_action":"p","notes":"n"}]}`, `"notes"`},
	} {
		store = epicImpactServer(t, 105, epicImpactTwo)
		out, err = runRoot(t, "epics", "impact", "add", "527", "--file", epicImpactFile(t, tc.file))
		if err == nil || !strings.Contains(err.Error(), tc.key) {
			t.Errorf("%s: err=%v, want a refusal that names the key %s; output:\n%s", tc.name, err, tc.key, out)
		}
		if len(store.seen) != 0 {
			t.Errorf("%s: %d requests were sent, want none", tc.name, len(store.seen))
		}
	}
}

// SR-5070 criterion a1c6b0b8.
// TestCase e50433c7-8ed8-4287-ac8e-086849e77060
func TestEpicImpactUpdateAndRemoveChangeOneFindingAndPrintTheAssessment(t *testing.T) {
	updatedSecond := `{"id":"impact-bbb","target_type":"code","target_id":null,"display_ref":"cmd/epic_records.go","description":"Checks only object or null.","proposed_action":"Document the shape in its help."}`

	// update: one field replaced in that finding, everything else unchanged.
	store := epicImpactServer(t, 105, epicImpactTwo)
	out, err := runRoot(t, "epics", "impact", "update", "527", "impact-bbb", "--file", epicImpactFile(t, `{"proposed_action":"Document the shape in its help."}`))
	if err != nil {
		t.Fatalf("epics impact update failed: %v\n%s", err, out)
	}
	if len(store.writes()) != 1 {
		t.Fatalf("update sent %d writes, want 1; requests: %v", len(store.writes()), store.seen)
	}
	want := `{"version":1,"items":[` + epicImpactFirst + `,` + updatedSecond + `]}`
	requireEpicImpactPut(t, store.writes()[0], want)
	if body := store.writes()[0].body; strings.Index(body, "impact-aaa") > strings.Index(body, "impact-bbb") {
		t.Errorf("update changed the order of the findings:\n%s", body)
	}
	if !reflect.DeepEqual(epicImpactJSON(t, out), epicImpactJSON(t, want)) {
		t.Errorf("update did not print the resulting assessment:\n%s", out)
	}

	// update: both fields.
	store = epicImpactServer(t, 105, epicImpactTwo)
	if _, err = runRoot(t, "epics", "impact", "update", "527", "impact-aaa", "--file", epicImpactFile(t, `{"description":"D2","proposed_action":"P2"}`)); err != nil {
		t.Fatalf("epics impact update with both fields failed: %v", err)
	}
	if len(store.writes()) != 1 {
		t.Fatalf("update with both fields sent %d writes, want 1", len(store.writes()))
	}
	requireEpicImpactPut(t, store.writes()[0], `{"version":1,"items":[{"id":"impact-aaa","target_type":"system_requirement","target_id":"8f3e4432-3623-4f4f-aebc-55626db66faa","display_ref":"SR-5070","description":"D2","proposed_action":"P2"},`+epicImpactSecond+`]}`)

	// update: another key, and no key, are refused before any request.
	for _, tc := range []struct{ file, want string }{
		{`{"description":"d","target_type":"code"}`, `"target_type"`},
		{`{"id":"impact-ccc","description":"d"}`, `"id"`},
		{`{}`, "description"},
	} {
		store = epicImpactServer(t, 105, epicImpactTwo)
		_, err = runRoot(t, "epics", "impact", "update", "527", "impact-bbb", "--file", epicImpactFile(t, tc.file))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("update with %s: err=%v, want a refusal that names %s", tc.file, err, tc.want)
		}
		if len(store.seen) != 0 {
			t.Errorf("update with %s sent %d requests, want none", tc.file, len(store.seen))
		}
	}

	// remove: the stored assessment without that finding.
	store = epicImpactServer(t, 105, epicImpactTwo)
	out, err = runRoot(t, "epics", "impact", "remove", "527", "impact-aaa")
	if err != nil {
		t.Fatalf("epics impact remove failed: %v\n%s", err, out)
	}
	if len(store.writes()) != 1 {
		t.Fatalf("remove sent %d writes, want 1; requests: %v", len(store.writes()), store.seen)
	}
	requireEpicImpactPut(t, store.writes()[0], `{"version":1,"items":[`+epicImpactSecond+`]}`)
	if !reflect.DeepEqual(epicImpactJSON(t, out), epicImpactJSON(t, `{"version":1,"items":[`+epicImpactSecond+`]}`)) {
		t.Errorf("remove did not print the resulting assessment:\n%s", out)
	}

	// remove of the only finding sends null and prints the empty form of list.
	store = epicImpactServer(t, 105, `{"version":1,"items":[`+epicImpactFirst+`]}`)
	out, err = runRoot(t, "epics", "impact", "remove", "527", "impact-aaa", "--json")
	if err != nil {
		t.Fatalf("epics impact remove of the only finding failed: %v\n%s", err, out)
	}
	if len(store.writes()) != 1 {
		t.Fatalf("remove of the only finding sent %d writes, want 1", len(store.writes()))
	}
	requireEpicImpactPut(t, store.writes()[0], `null`)
	if !strings.HasPrefix(strings.TrimSpace(out), "{") || !reflect.DeepEqual(epicImpactJSON(t, out), epicImpactJSON(t, `{"version":1,"items":[]}`)) {
		t.Errorf("remove of the only finding did not print version 1 with empty items:\n%s", out)
	}

	// A finding id the stored assessment does not hold: refused, no write.
	for _, stored := range []string{epicImpactTwo, "null"} {
		for _, args := range [][]string{
			{"epics", "impact", "update", "527", "impact-zzz", "--file", epicImpactFile(t, `{"description":"d"}`)},
			{"epics", "impact", "remove", "527", "impact-zzz"},
		} {
			store = epicImpactServer(t, 105, stored)
			out, err = runRoot(t, args...)
			if err == nil || !strings.Contains(err.Error(), "impact-zzz") {
				t.Errorf("%s on %s: err=%v, want a refusal that names impact-zzz; output:\n%s", args[2], stored, err, out)
			}
			if len(store.writes()) != 0 {
				t.Errorf("%s of an unknown finding sent a write: %v", args[2], store.writes())
			}
		}
	}
}

// SR-5070 criterion 8e8522cf.
// TestCase 82d701f6-aa6c-4af5-aacf-dde8be9e0b7b
func TestEpicImpactWritesPrintTheServerRefusal(t *testing.T) {
	finding := `{"target_type":"code","display_ref":"a.go","description":"d","proposed_action":"p"}`
	for _, refusal := range []struct {
		status int
		body   string
		want   []string
	}{
		{409, `{"error":"Epic planning fields are editable only while the Epic is PROPOSED"}`,
			[]string{"server 409", "Epic planning fields are editable only while the Epic is PROPOSED"}},
		{422, `{"errors":{"impact_assessment":["each item must be a valid finding"]}}`,
			[]string{"server 422", "impact_assessment: each item must be a valid finding"}},
	} {
		for _, args := range [][]string{
			{"epics", "impact", "add", "527", "--file", epicImpactFile(t, finding)},
			{"epics", "impact", "update", "527", "impact-aaa", "--file", epicImpactFile(t, `{"description":"d"}`)},
			{"epics", "impact", "remove", "527", "impact-aaa"},
		} {
			store := epicImpactServer(t, 105, epicImpactTwo)
			store.writeStatus, store.writeBody = refusal.status, refusal.body
			out, err := runRoot(t, args...)
			if err == nil {
				t.Errorf("%s, server %d: the command did not fail; output:\n%s", args[2], refusal.status, out)
				continue
			}
			for _, want := range refusal.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%s, server %d: refusal %q does not say %q", args[2], refusal.status, err.Error(), want)
				}
			}
			if len(store.writes()) != 1 {
				t.Errorf("%s, server %d: %d writes were sent, want the one the server refused", args[2], refusal.status, len(store.writes()))
			}
			if strings.Contains(out, `"items"`) {
				t.Errorf("%s, server %d: a refusal printed an assessment:\n%s", args[2], refusal.status, out)
			}
		}
	}
}

// UR-941 criterion be0d859b.
// TestCase e8489655-4a51-465e-a2a2-4ea679190b8c
func TestEpicImpactAddUpdateRemoveLeaveTheOtherFindingsAsTheyWere(t *testing.T) {
	store := epicImpactServer(t, 105, epicImpactTwo)
	stored := func() []any {
		t.Helper()
		value, _ := epicImpactJSON(t, store.stored).(map[string]any)
		items, _ := value["items"].([]any)
		return items
	}
	first, second := epicImpactJSON(t, epicImpactFirst), epicImpactJSON(t, epicImpactSecond)

	added := `{"target_type":"user_requirement","target_id":"9c573b63-cf6d-401f-92b3-2feeee693b99","display_ref":"UR-941","description":"New requirement.","proposed_action":"Publish it."}`
	if out, err := runRoot(t, "epics", "impact", "add", "527", "--file", epicImpactFile(t, added)); err != nil {
		t.Fatalf("add failed: %v\n%s", err, out)
	}
	items := stored()
	if len(items) != 3 || !reflect.DeepEqual(items[0], first) || !reflect.DeepEqual(items[1], second) {
		t.Fatalf("add did not leave the two stored findings as they were, with their ids:\n%s", store.stored)
	}
	third := items[2]

	if out, err := runRoot(t, "epics", "impact", "update", "527", "impact-aaa", "--file", epicImpactFile(t, `{"description":"Changed."}`)); err != nil {
		t.Fatalf("update failed: %v\n%s", err, out)
	}
	items = stored()
	if len(items) != 3 || !reflect.DeepEqual(items[1], second) || !reflect.DeepEqual(items[2], third) {
		t.Fatalf("update did not leave the findings it does not name as they were:\n%s", store.stored)
	}
	changed, _ := items[0].(map[string]any)
	if changed["id"] != "impact-aaa" || changed["description"] != "Changed." || changed["proposed_action"] != "Keep; add commands beside it." {
		t.Fatalf("update did not change only the description of impact-aaa:\n%s", store.stored)
	}

	if out, err := runRoot(t, "epics", "impact", "remove", "527", "impact-bbb"); err != nil {
		t.Fatalf("remove failed: %v\n%s", err, out)
	}
	items = stored()
	if len(items) != 2 || !reflect.DeepEqual(items[0], any(changed)) || !reflect.DeepEqual(items[1], third) {
		t.Fatalf("remove did not leave the findings it does not name as they were:\n%s", store.stored)
	}

	out, err := runRoot(t, "epics", "impact", "list", "527")
	if err != nil {
		t.Fatalf("list failed: %v\n%s", err, out)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "{") || !reflect.DeepEqual(epicImpactJSON(t, out), epicImpactJSON(t, store.stored)) {
		t.Errorf("list does not print the stored result:\n%s\nstored:\n%s", out, store.stored)
	}
	if got := len(store.writes()); got != 3 {
		t.Errorf("the four commands sent %d writes, want 3", got)
	}
}

// SR-5072 criterion f44b0812: the help of `epics impact add` and the Epic
// records section of the CLI guide, in docs/cli.md and its packaged copy.
// TestCase 261907d5-043e-44ee-b342-b7f9d2016304
func TestEpicImpactAddHelpAndTheCLIGuideDocumentAFinding(t *testing.T) {
	fold := func(text string) string { return strings.Join(strings.Fields(text), " ") }
	texts := map[string]string{}

	command, _, err := rootCmd.Find([]string{"epics", "impact", "add"})
	if err != nil || command.Name() != "add" {
		t.Errorf("this binary has no `epics impact add`")
	} else {
		texts["the help of epics impact add"] = fold(command.Long)
	}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		raw, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; the core image tests the module
		// alone. Its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		guide := string(raw)
		// The Epic records section of the guide is "Read and update Epics".
		start := strings.Index(guide, "\n### Read and update Epics\n")
		if start < 0 {
			t.Fatalf("%s has no section Read and update Epics", path)
		}
		section := guide[start+1:]
		if end := strings.Index(section, "\n### "); end >= 0 {
			section = section[:end]
		}
		texts["the Epic records section of "+path] = fold(section)
		if strings.Count(section, `"proposed_action"`) != 1 || !strings.Contains(section, "```json") {
			t.Errorf("the Epic records section of %s does not give one example file of a finding", path)
		}
	}
	for name, text := range texts {
		for _, want := range []string{
			"`target_type`", "`target_id`", "`display_ref`", "`description`", "`proposed_action`",
			"`user_requirement`", "`system_requirement`", "`test_case`", "`code`",
			"One or both of `target_id` and `display_ref` are required.",
			"The server assigns the `id`",
			"The Epic must be PROPOSED.",
			"read and then write the whole assessment",
			"of two writers at the same moment one change can be lost",
		} {
			if name == "the help of epics impact add" {
				want = strings.ReplaceAll(want, "`", "")
			}
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
	}
	for _, name := range []string{"list", "add", "update", "remove"} {
		if !strings.Contains(texts["the Epic records section of ../internal/kit/assets/cli-guide/cli.md"], "modernpath epics impact "+name+" <epic-id>") {
			t.Errorf("the CLI guide does not name `modernpath epics impact %s <epic-id>`", name)
		}
	}
}

// SR-5072 criterion 6fb953ab: the "Plan" row of the reference loop names the
// command, and the binary has it.
// TestCase ef41f130-a62f-4c51-a75f-64f8ba5a2908
func TestCLIReferencePlanRowNamesEpicsImpactAdd(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	if row := phaseRow(t, loop, "| Epic plan, review and approval |"); !strings.Contains(row, "`epics impact add <id> --file") {
		t.Errorf("the Epic plan, review and approval row does not name `epics impact add <id> --file`")
	}
	command, _, err := rootCmd.Find([]string{"epics", "impact", "add"})
	if err != nil || command.Name() != "add" {
		t.Errorf("the row names `epics impact add`, which this binary lacks")
	}
}
