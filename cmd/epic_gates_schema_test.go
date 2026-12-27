package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// Epic 624 (UR-1028, SR-5405): epics gates review checks the file against the
// server's review schema before it sends it, and epics gates schema review
// prints the server's schema and example.

const testCriterionID = "11111111-1111-4111-8111-111111111111"

// testReviewSchema is the shape Core answers (EpicPhaseRecords.review_schema/3).
func testReviewSchema(phase string) map[string]any {
	ids := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	text := map[string]any{"type": "string", "minLength": float64(1)}
	return map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"required":             []any{"phase", "reviewer_context", "criteria", "obligations", "reason", "findings", "scope_implemented"},
		"additionalProperties": false,
		"properties": map[string]any{
			"phase":            map[string]any{"type": "string", "const": phase},
			"reviewer_context": text,
			"criteria":         ids,
			"obligations":      ids,
			"reason":           text,
			"findings": map[string]any{"type": "array", "items": map[string]any{
				"type":     "object",
				"required": []any{"severity", "description"},
				"properties": map[string]any{
					"severity":    map[string]any{"type": "string", "enum": []any{"material", "note"}},
					"description": text,
					"resolution":  text,
				},
			}},
			"scope_implemented": map[string]any{"type": "boolean"},
			"resolutions":       map[string]any{"type": "array", "maxItems": float64(200), "items": map[string]any{"type": "object"}},
		},
	}
}

func testReviewExample(phase string) map[string]any {
	return map[string]any{
		"phase": phase, "reviewer_context": "<the context the review ran in>",
		"criteria": []any{testCriterionID}, "obligations": []any{testCriterionID},
		"reason": "<the review's conclusion>", "findings": []any{}, "scope_implemented": false,
	}
}

// reviewServer answers the schema read and the review write as Core does,
// and records every request.
type reviewServer struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
	posted   []map[string]any
	refused  []string // the error code of each refused review write
	schema   func(w http.ResponseWriter, r *http.Request)
}

func newReviewServer(t *testing.T) *reviewServer {
	t.Helper()
	s := &reviewServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/work/epics/624/review-schema":
			if s.schema != nil {
				s.schema(w, r)
				return
			}
			phase := r.URL.Query().Get("phase")
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"schema": testReviewSchema(phase), "example": testReviewExample(phase)}})
		case r.Method == "POST" && r.URL.Path == "/api/work/epics/624/phase-reviews":
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			s.mu.Lock()
			s.posted = append(s.posted, body)
			s.mu.Unlock()
			var problems []string
			if body["reviewer_context"] == "<the context the review ran in>" {
				problems = append(problems, "reviewer_context must hold the context the review ran in, not the example's placeholder.")
			}
			if body["reason"] == "<the review's conclusion>" {
				problems = append(problems, "reason must hold the review's conclusion.")
			}
			if len(problems) > 0 {
				s.mu.Lock()
				s.refused = append(s.refused, "incomplete_review")
				s.mu.Unlock()
				w.WriteHeader(http.StatusUnprocessableEntity)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": "incomplete_review", "message": "Cover every current criterion and obligation. " + strings.Join(problems, " ")}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "review-1", "phase": body["phase"]}})
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"route_not_found","message":"Not Found"},"errors":{"detail":"Not Found"}}`))
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *reviewServer) count(method, path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, r := range s.requests {
		if strings.HasPrefix(r, method+" "+path) {
			n++
		}
	}
	return n
}

func (s *reviewServer) total() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

// runGates runs one epics gates command against the server and answers its
// standard output, standard error and error.
func runGates(t *testing.T, srv *reviewServer, stdin string, args ...string) (string, string, error) {
	t.Helper()
	command := newEpicGatesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, srv.Server, 105), nil })
	command.SetArgs(args)
	command.SetIn(strings.NewReader(stdin))
	var out, errOut bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&errOut)
	command.SilenceUsage = true
	command.SilenceErrors = true
	err := command.Execute()
	return out.String(), errOut.String(), err
}

func writeReviewFile(t *testing.T, body any) string {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "review.json")
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// UR-1028
// TestCase c81efbcb-b387-458d-a259-f31a1e746427
func TestReviewWithoutScopeImplementedIsRefusedBeforeSendingAndTheFilledExampleIsRecorded(t *testing.T) {
	srv := newReviewServer(t)
	missing := testReviewExample("plan")
	missing["reviewer_context"], missing["reason"] = "independent reviewer", "Looks right."
	delete(missing, "scope_implemented")
	_, stderr, err := runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, missing))
	if err == nil || !strings.Contains(stderr+err.Error(), "scope_implemented: required") {
		t.Fatalf("a file without scope_implemented must be refused naming it: err=%v stderr=%s", err, stderr)
	}
	if n := srv.count("POST", "/api/work/epics/624/phase-reviews"); n != 0 {
		t.Fatalf("the server got %d review requests, want none", n)
	}

	stdout, _, err := runGates(t, srv, "", "schema", "review", "--phase", "plan", "624")
	if err != nil {
		t.Fatalf("schema review: %v", err)
	}
	var answer map[string]any
	if err := json.Unmarshal([]byte(stdout), &answer); err != nil {
		t.Fatalf("schema review prints JSON: %v\n%s", err, stdout)
	}
	example, _ := answer["example"].(map[string]any)
	_, _, err = runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, example))
	srv.mu.Lock()
	refused := append([]string(nil), srv.refused...)
	srv.mu.Unlock()
	if err == nil || !reflect.DeepEqual(refused, []string{"incomplete_review"}) || !strings.Contains(err.Error(), "reviewer_context") || !strings.Contains(err.Error(), "reason") {
		t.Fatalf("the unchanged example must be refused with incomplete_review naming reviewer_context and reason: %v (refusals %v)", err, refused)
	}

	example["reviewer_context"], example["reason"] = "independent read-only reviewer", "Every criterion is covered."
	stdout, _, err = runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, example))
	if err != nil || !strings.Contains(stdout, "review-1") {
		t.Fatalf("the filled example must be recorded: err=%v out=%s", err, stdout)
	}
}

// SR-5405
// TestCase 5529ea31-5c76-42c5-ac6b-f4fd86bc1622
func TestReviewPrintsEachSchemaFaultAndSendsNothing(t *testing.T) {
	srv := newReviewServer(t)
	file := testReviewExample("plan")
	file["reviewer_context"], file["reason"] = "independent reviewer", "One finding."
	delete(file, "scope_implemented")
	file["findings"] = []any{map[string]any{"severity": "major", "description": "Criterion 1 has no test."}}
	_, stderr, err := runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, file))
	if err == nil {
		t.Fatal("a file with schema faults must exit non-zero")
	}
	for _, line := range []string{"scope_implemented: required", "findings[0].severity: must be one of material, note"} {
		if !strings.Contains(stderr, line+"\n") {
			t.Fatalf("missing fault line %q in:\n%s", line, stderr)
		}
	}
	if n := srv.count("POST", "/api/work/epics/624/phase-reviews"); n != 0 {
		t.Fatalf("the server got %d review requests, want none", n)
	}
	if n := srv.count("GET", "/api/work/epics/624/review-schema"); n != 1 {
		t.Fatalf("schema reads = %d, want 1", n)
	}
}

// SR-5405
// TestCase 5a3ebe5b-d7f6-4f5c-8f01-f4dfd70dab99
func TestValidReviewIsSentUnchangedAndSchemaPrintsTheServerAnswer(t *testing.T) {
	srv := newReviewServer(t)
	file := testReviewExample("implementation")
	file["reviewer_context"], file["reason"] = "independent reviewer", "All approved scope is in place."
	file["scope_implemented"] = true
	file["findings"] = []any{map[string]any{"severity": "note", "description": "Wording.", "id": "kept-by-the-file", "resolution": "Left as is."}}
	file["resolutions"] = []any{}
	if _, _, err := runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, file)); err != nil {
		t.Fatalf("a valid file must be sent: %v", err)
	}
	srv.mu.Lock()
	requests, posted := append([]string(nil), srv.requests...), srv.posted
	srv.mu.Unlock()
	want := []string{"GET /api/work/epics/624/review-schema?phase=implementation&system_id=105", "POST /api/work/epics/624/phase-reviews?system_id=105"}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
	roundTrip := map[string]any{}
	raw, _ := json.Marshal(file)
	_ = json.Unmarshal(raw, &roundTrip)
	if len(posted) != 1 || !reflect.DeepEqual(posted[0], roundTrip) {
		t.Fatalf("posted body = %v, want the file %v", posted, roundTrip)
	}

	stdout, _, err := runGates(t, srv, "", "schema", "review", "--phase", "implementation", "624")
	if err != nil {
		t.Fatalf("schema review: %v", err)
	}
	var answer map[string]any
	if err := json.Unmarshal([]byte(stdout), &answer); err != nil {
		t.Fatalf("schema review prints JSON: %v\n%s", err, stdout)
	}
	expected := map[string]any{}
	raw, _ = json.Marshal(map[string]any{"schema": testReviewSchema("implementation"), "example": testReviewExample("implementation")})
	_ = json.Unmarshal(raw, &expected)
	if !reflect.DeepEqual(answer, expected) {
		t.Fatalf("schema review printed %v, want the server's answer", answer)
	}

	before := srv.total()
	for _, phase := range []string{"completion", ""} {
		if _, _, err := runGates(t, srv, "", "schema", "review", "--phase", phase, "624"); err == nil {
			t.Fatalf("--phase %q must be refused", phase)
		}
	}
	if srv.total() != before {
		t.Fatal("a wrong --phase made a request")
	}
}

// SR-5405
// TestCase 9f2d80df-6b55-4a9e-b1c3-90e65994720e
func TestReviewOnAnOlderServerIsSentUncheckedAndOtherSchemaFailuresSendNothing(t *testing.T) {
	file := testReviewExample("plan")
	file["reviewer_context"], file["reason"] = "independent reviewer", "Fine."
	const notice = "The server has no review schema route; it is older than this CLI. The file is sent unchecked."

	older := newReviewServer(t)
	older.schema = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":{"detail":"Not Found"}}`))
	}
	_, stderr, err := runGates(t, older, "", "review", "624", "--file", writeReviewFile(t, file))
	if err != nil || strings.Count(stderr, notice) != 1 {
		t.Fatalf("an older server gets the file after one notice: err=%v stderr=%q", err, stderr)
	}
	if n := older.count("POST", "/api/work/epics/624/phase-reviews"); n != 1 {
		t.Fatalf("reviews sent = %d, want 1", n)
	}

	for name, answer := range map[string]func(w http.ResponseWriter, r *http.Request){
		"another status": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"code":"boom","message":"Broken"}}`))
		},
		"the Epic's own 404": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"Epic not found"}`))
		},
		"no schema object": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"example":{}}}`))
		},
		"a network error": func(w http.ResponseWriter, _ *http.Request) {
			hijacker, _ := w.(http.Hijacker)
			conn, _, _ := hijacker.Hijack()
			_ = conn.Close()
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newReviewServer(t)
			srv.schema = answer
			_, stderr, err := runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, file))
			if err == nil || strings.Contains(stderr, notice) {
				t.Fatalf("a failed schema read must exit non-zero without the notice: err=%v stderr=%q", err, stderr)
			}
			if n := srv.count("POST", "/api/work/epics/624/phase-reviews"); n != 0 {
				t.Fatalf("reviews sent = %d, want none", n)
			}
		})
	}
}

// SR-5405: the schema arrives over HTTP, so its numbers are json.Number.
// TestCase 3788133b-6566-43cd-8859-1345ae8c1b04
func TestReviewAppliesTheServersMinLengthAndMaxItems(t *testing.T) {
	base := func() map[string]any {
		file := testReviewExample("plan")
		file["reviewer_context"], file["reason"] = "independent reviewer", "Fine."
		return file
	}
	empty := base()
	empty["reason"] = ""
	tooMany := base()
	resolutions := make([]any, 201)
	for i := range resolutions {
		resolutions[i] = map[string]any{}
	}
	tooMany["resolutions"] = resolutions
	for line, file := range map[string]map[string]any{
		"reason: must not be empty":                empty,
		"resolutions: must have at most 200 items": tooMany,
	} {
		t.Run(line, func(t *testing.T) {
			srv := newReviewServer(t)
			_, stderr, err := runGates(t, srv, "", "review", "624", "--file", writeReviewFile(t, file))
			if err == nil || !strings.Contains(stderr, line+"\n") {
				t.Fatalf("missing fault line %q: err=%v stderr=%q", line, err, stderr)
			}
			if n := srv.count("POST", "/api/work/epics/624/phase-reviews"); n != 0 {
				t.Fatalf("the server got %d review requests, want none", n)
			}
		})
	}
}
