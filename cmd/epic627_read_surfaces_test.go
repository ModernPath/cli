package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const epic627Initiative = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

// epic627Server answers /api/systems and hands every other request to fn,
// counting the requests fn sees.
func epic627Server(t *testing.T, fn func(w http.ResponseWriter, r *http.Request)) *int {
	t.Helper()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		requests++
		w.Header().Set("Content-Type", "application/json")
		fn(w, r)
	}))
	t.Cleanup(server.Close)
	cobraWorkspace(t, server)
	return &requests
}

// Epic 627, SR-5438 criterion bd18e9a4 (S1c).
// TestCase 05b4da9e-2757-48fc-9252-3723868bd974
func TestSR5438EpicsListSendsTheFiltersPrintsTheNewFieldsAndRefusesAnOlderServer(t *testing.T) {
	var got url.Values
	answer := `{"data":{"items":[{"id":17,"title":"Cart","process_status":"IN_PROGRESS","release_id":7,"initiative":{"id":"` + epic627Initiative + `","title":"Pay"}}],"next_cursor":null}}`
	requests := epic627Server(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		_, _ = w.Write([]byte(answer))
	})

	out, err := runRoot(t, "epics", "list", "--release", "7", "--initiative", epic627Initiative, "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("release_id") != "7" || got.Get("initiative") != epic627Initiative {
		t.Fatalf("epics list must send release_id and initiative: %#v", got)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("not JSON: %v %q", err, out)
	}
	item := printed["items"].([]any)[0].(map[string]any)
	if item["process_status"] != "IN_PROGRESS" || item["release_id"] != float64(7) ||
		item["initiative"].(map[string]any)["id"] != epic627Initiative || item["initiative"].(map[string]any)["title"] != "Pay" {
		t.Fatalf("epics list --json must print process_status, release_id and initiative as answered: %#v", item)
	}

	*requests = 0
	if _, err := runRoot(t, "epics", "list", "--initiative", "not-a-uuid"); err == nil || *requests != 0 {
		t.Fatalf("--initiative with a non-UUID must be refused before any request: %v (%d requests)", err, *requests)
	}

	for _, older := range []string{
		`{"data":{"items":[{"id":17,"title":"Cart"}],"next_cursor":null}}`,
		`{"data":{"items":[{"id":17,"title":"Cart","process_status":"IN_PROGRESS","release_id":8,"initiative":null}],"next_cursor":null}}`,
		`{"data":{"items":[{"id":17,"title":"Cart","process_status":"IN_PROGRESS","release_id":7,"initiative":{"id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","title":"Other"}}],"next_cursor":null}}`,
	} {
		answer = older
		args := []string{"epics", "list", "--release", "7", "--json"}
		if strings.Contains(older, "bbbbbbbb") {
			args = []string{"epics", "list", "--initiative", epic627Initiative, "--json"}
		}
		out, err := runRoot(t, args...)
		if err == nil || !strings.Contains(err.Error(), "older server") || strings.Contains(out, "Cart") || strings.Contains(out, "items") {
			t.Fatalf("a filtered list answered without the filter must fail naming an older server and print nothing: %v %q (answer %s)", err, out, older)
		}
	}

	answer = `{"data":{"items":[{"id":17,"title":"Cart"}],"next_cursor":null}}`
	out, err = runRoot(t, "epics", "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"id": 17`) || !strings.Contains(out, `"title": "Cart"`) || strings.Contains(out, "process_status") {
		t.Fatalf("an unfiltered list of id and title items must print as today: %q", out)
	}
}

// Epic 627, SR-5439 criterion 67297f2a (S2b).
// TestCase 19325c9f-22c0-4383-b7c4-d1426a2f73e6
func TestSR5439BacklogGetReadsByNumberAndChecksTheAnswer(t *testing.T) {
	const id = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	var paths []string
	status, answer := 200, ""
	record := func(number int) string {
		return `{"data":{"backlog":{"id":"` + id + `","display_number":` + itoa(number) + `,"display_ref":"Tooling ` + itoa(number) + `","system_id":1,"kind":"tooling","title":"Numbered","disposition":"OPEN"}}}`
	}
	epic627Server(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.EscapedPath())
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	})

	for _, arg := range []string{"1936", "Tooling 1936"} {
		answer = record(1936)
		out, err := runRoot(t, "backlog", "get", arg, "--json")
		if err != nil || !strings.Contains(out, id) {
			t.Fatalf("backlog get %q must print the record: %v %q", arg, err, out)
		}
	}
	if len(paths) != 2 || paths[0] != "/api/v1/backlog/1936" || paths[1] != "/api/v1/backlog/Tooling%201936" {
		t.Fatalf("backlog get must send the number or reference URL-escaped: %#v", paths)
	}

	answer = record(1937)
	if _, err := runRoot(t, "backlog", "get", "1936", "--json"); err == nil || !strings.Contains(err.Error(), "display_number") {
		t.Fatalf("an answer with another display_number must be refused: %v", err)
	}

	status, answer = 422, `{"error":{"message":"invalid Backlog UUID"}}`
	if _, err := runRoot(t, "backlog", "get", "1936"); err == nil || !strings.Contains(err.Error(), "reads Backlog records by UUID only") {
		t.Fatalf("an older server's 422 must say it reads Backlog records by UUID only: %v", err)
	}

	// Build note a486a67e: any other value is sent, and the server's 422 prints as served.
	const served = "invalid Backlog ID: use a UUID, a display number or a reference such as Tooling 1936"
	status, answer = 422, `{"error":{"message":"`+served+`"}}`
	paths = nil
	_, err := runRoot(t, "backlog", "get", "Epic 12")
	if err == nil || !strings.Contains(err.Error(), served) || strings.Contains(err.Error(), "UUID only") || len(paths) != 1 {
		t.Fatalf("a malformed value must reach the server and print its 422 as served: %v %#v", err, paths)
	}
}

// Epic 627, SR-5440 criterion 7ff4194b (S3b).
// TestCase ecb2e44f-a590-48d9-8aa7-6e7863b145c3
func TestSR5440RequirementsListCriteriaPrintsCriteriaAndRefusesAnOlderServer(t *testing.T) {
	item := `{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","system_id":1,"display_ref":"SR-16-1","work_status":"PROPOSED","context":null,"title":"Firewall","title_truncated":false,"description":null,"description_truncated":false`
	criteria := `,"criteria":[{"id":"22222222-2222-4222-8222-222222222222","position":1,"kind":"criterion","statement":"Blocks","given":null,"when":null,"then":null}],"criteria_source":"recorded","planned_in_epic":null` // Epic 638 (SR-5468): with criteria the server serves their markers.
	var got url.Values
	answer := ""
	requests := epic627Server(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		_, _ = w.Write([]byte(answer))
	})

	answer = `{"data":{"items":[` + item + criteria + `}],"next_cursor":null}}`
	out, err := runRoot(t, "requirements", "list", "--criteria", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("include") != "criteria" {
		t.Fatalf("--criteria must send include=criteria: %#v", got)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("not JSON: %v %q", err, out)
	}
	printedCriteria, _ := printed["items"].([]any)[0].(map[string]any)["criteria"].([]any)
	if len(printedCriteria) != 1 || printedCriteria[0].(map[string]any)["statement"] != "Blocks" {
		t.Fatalf("requirements list --criteria --json must print each item's criteria: %q", out)
	}

	answer = `{"data":{"items":[` + item + `}],"next_cursor":null}}`
	if _, err := runRoot(t, "requirements", "list", "--criteria", "--json"); err == nil || !strings.Contains(err.Error(), "older server") {
		t.Fatalf("an item without criteria must fail naming an older server: %v", err)
	}

	// Build note 4b7aa262: --criteria without --json is refused before any request.
	*requests = 0
	if _, err := runRoot(t, "requirements", "list", "--criteria"); err == nil || err.Error() != "--criteria needs --json" || *requests != 0 {
		t.Fatalf("--criteria without --json must be refused before any request: %v (%d requests)", err, *requests)
	}

	out, err = runRoot(t, "requirements", "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got.Has("include") || strings.Contains(out, "criteria") {
		t.Fatalf("without --criteria the request and output are as today: %#v %q", got, out)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
