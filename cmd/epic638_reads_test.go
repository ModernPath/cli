package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
)

// Epic 638: the requirement reads show in-flight criteria (SR-5468) and
// requirements get --fields prints each field asked for (SR-5470).

func epic638DetailServer(t *testing.T, markers string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"title":"Keys rotate","work_status":"DONE"},"display_id":"SR-9-4","criteria":[{"id":"criterion","status":"retired"}],"traces_from":[],"traces_to":[]` + markers + `}}`))
	}))
	t.Cleanup(server.Close)
	return server
}

// SR-5468 criterion 70bd855b.
// TestCase 7c1967d1-0082-409c-9617-358f680526e3
func TestSR5468RequirementsGetPrintsTheEpicAndSourceLines(t *testing.T) {
	cases := []struct {
		markers, want string
	}{
		{`,"criteria_source":"published","planned_in_epic":{"epic_id":41,"role":"revises"}`,
			"Epic 41 is changing this requirement; its planned criteria: epics plan show 41 --fields plan --json"},
		{`,"criteria_source":"published","planned_in_epic":{"epic_id":42,"role":"retires"}`,
			"Epic 42 retires this requirement"},
		{`,"criteria_source":"none","planned_in_epic":null`,
			"no published version and no active criteria"},
	}
	for _, c := range cases {
		server := epic638DetailServer(t, c.markers)
		out, err := runRequirementGet(t, server, "SR-9-4")
		if err != nil || !strings.Contains(out, c.want) {
			t.Fatalf("requirements get must print %q: %v %q", c.want, err, out)
		}

		out, err = runRequirementGet(t, server, "SR-9-4", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var printed map[string]any
		if err := json.Unmarshal([]byte(out), &printed); err != nil {
			t.Fatalf("not JSON: %v %q", err, out)
		}
		var served map[string]any
		_ = json.Unmarshal([]byte(`{`+strings.TrimPrefix(c.markers, ",")+`}`), &served)
		for _, key := range []string{"criteria_source", "planned_in_epic"} {
			got, _ := json.Marshal(printed[key])
			want, _ := json.Marshal(served[key])
			if _, ok := printed[key]; !ok || string(got) != string(want) {
				t.Fatalf("--json must pass %s through as served: %q", key, out)
			}
		}
	}

	// An older server omits both keys: no line, and absent, not none.
	older := epic638DetailServer(t, "")
	for _, args := range [][]string{{"SR-9-4"}, {"SR-9-4", "--json"}, {"SR-9-4", "--full"}, {"SR-9-4", "--fields", "planned_in_epic,criteria_source"}} {
		out, err := runRequirementGet(t, older, args...)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out, "criteria_source") || strings.Contains(out, "planned_in_epic") ||
			strings.Contains(out, "no published version") || strings.Contains(out, "is changing this requirement") {
			t.Fatalf("against an older server %v must print no marker line: %q", args, out)
		}
	}
}

// SR-5468 criterion 70bd855b: requirements list --criteria passes the
// markers and refuses a server that serves criteria without criteria_source.
// TestCase 7c1967d1-0082-409c-9617-358f680526e3
func TestSR5468RequirementsListCriteriaPassesTheMarkersAndRefusesAnOlderServer(t *testing.T) {
	item := `{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","system_id":1,"display_ref":"SR-16-1","work_status":"IN_PROGRESS","context":null,"title":"Firewall","title_truncated":false,"description":null,"description_truncated":false`
	criteria := `,"criteria":[{"id":"22222222-2222-4222-8222-222222222222","position":1,"kind":"criterion","statement":"Blocks","given":null,"when":null,"then":null}]`
	markers := `,"criteria_source":"recorded","planned_in_epic":{"epic_id":41,"role":"revises"}`
	answer := ""
	requests := epic627Server(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(answer))
	})

	answer = `{"data":{"items":[` + item + criteria + markers + `}],"next_cursor":null}}`
	out, err := runRoot(t, "requirements", "list", "--criteria", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("not JSON: %v %q", err, out)
	}
	row := printed["items"].([]any)[0].(map[string]any)
	planned, _ := row["planned_in_epic"].(map[string]any)
	if row["criteria_source"] != "recorded" || planned["epic_id"] != float64(41) || planned["role"] != "revises" {
		t.Fatalf("requirements list --criteria --json must pass criteria_source and planned_in_epic: %q", out)
	}

	answer = `{"data":{"items":[` + item + criteria + `,"criteria_source":"none","planned_in_epic":null}],"next_cursor":null}}`
	out, err = runRoot(t, "requirements", "list", "--criteria", "--json")
	if err != nil || !strings.Contains(out, `"planned_in_epic": null`) || !strings.Contains(out, `"criteria_source": "none"`) {
		t.Fatalf("a null planned_in_epic must print as null: %v %q", err, out)
	}

	answer = `{"data":{"items":[` + item + criteria + `}],"next_cursor":null}}`
	if _, err := runRoot(t, "requirements", "list", "--criteria", "--json"); err == nil || !strings.Contains(err.Error(), "does not serve criteria_source yet") {
		t.Fatalf("criteria without criteria_source must be refused naming criteria_source: %v", err)
	}

	answer = `{"data":{"items":[` + item + `}],"next_cursor":null}}`
	if _, err := runRoot(t, "requirements", "list", "--criteria", "--json"); err == nil || !strings.Contains(err.Error(), "the item has no criteria list") {
		t.Fatalf("an item without criteria keeps the older-server refusal: %v", err)
	}

	*requests = 0
	if _, err := runRoot(t, "requirements", "list", "--criteria"); err == nil || err.Error() != "--criteria needs --json" || *requests != 0 {
		t.Fatalf("requirements list --criteria stays JSON-only: %v (%d requests)", err, *requests)
	}
}

// SR-5470 criterion f3a370da.
// TestCase b0313a7e-71a1-4a0f-b874-789209d43f5f
func TestSR5470RequirementsGetFieldsPrintsTheFieldAskedFor(t *testing.T) {
	server := epic638DetailServer(t, "")
	out, err := runRequirementGet(t, server, "SR-9-4", "--fields", "work_status")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 0 || lines[len(lines)-1] != "work_status: DONE" {
		t.Fatalf("--fields work_status must print the line 'work_status: DONE' after the identity lines: %q", out)
	}
	for _, identity := range []string{"display_ref: SR-9-4", "id: 11111111-1111-4111-8111-111111111111", "requirement_kind: system_requirement"} {
		if !strings.Contains(out, identity+"\n") {
			t.Fatalf("--fields must keep the identity line %q: %q", identity, out)
		}
	}

	out, err = runRequirementGet(t, server, "SR-9-4", "--fields", "work_status", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil || printed["work_status"] != "DONE" {
		t.Fatalf("--fields work_status --json must hold work_status DONE: %v %q", err, out)
	}

	requests := 0
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests++ }))
	t.Cleanup(refusing.Close)
	_, err = runRequirementGet(t, refusing, "SR-9-4", "--fields", "workstatus")
	if err == nil || !strings.Contains(err.Error(), `unknown field "workstatus"`) || !strings.Contains(err.Error(), "available fields:") ||
		!strings.Contains(err.Error(), "work_status") || requests != 0 {
		t.Fatalf("an unknown field must be refused before any request, naming it and the available fields: %v (%d requests)", err, requests)
	}
}

// TestCase aca8a5d4-5bd0-4dd9-a022-d2a783cf7eaf (SR-5512, criterion 3758fed1; Epic 648)
func TestSR5512RequirementsGetFieldsPrintInKeyOrder(t *testing.T) {
	server := epic638DetailServer(t, "")
	out, err := runRequirementGet(t, server, "SR-9-4", "--fields", "description,work_status")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if key, _, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, " ") {
			keys = append(keys, key)
		}
	}
	want := []string{"description", "display_ref", "id", "requirement_kind", "work_status"}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("--fields description,work_status must print %v in key order, got %v: %q", want, keys, out)
	}
	out, err = runRequirementGet(t, server, "SR-9-4", "--fields", "description,work_status", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(printed))
	for key := range printed {
		got = append(got, key)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("--json must hold exactly %v, got %v", want, got)
	}
}
