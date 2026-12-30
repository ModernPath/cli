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

// psServer answers the Proof Set routes of Release 12 with canned answers, by
// "METHOD path" below the Release, and keeps every request but the probe.
type psServer struct {
	server  *httptest.Server
	mu      sync.Mutex
	seen    []rvRequest
	answers map[string]psAnswer
}

type psAnswer struct {
	status int
	body   string
}

func newPSServer(t *testing.T, answers map[string]psAnswer) *psServer {
	t.Helper()
	s := &psServer{answers: answers}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.mu.Lock()
		s.seen = append(s.seen, rvRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, body: body})
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("system_id") != "4" && r.URL.Path != "/api/import/capabilities" {
			t.Errorf("%s %s is not scoped to the bound System", r.Method, r.URL)
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/compliance/releases/12" {
			_, _ = io.WriteString(w, `{"data":{"modernization":{"chain_stops":[]}}}`)
			return
		}
		answer, ok := s.answers[r.Method+" "+strings.TrimPrefix(r.URL.Path, "/api/compliance/releases/12")]
		// Epic 641: a server that takes no proof files, unless a test says else.
		if !ok && r.URL.Path == "/api/import/capabilities" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		// Epic 632: a record of steps reads the names of their golden files first.
		if !ok && r.Method == http.MethodGet && r.URL.Path == "/api/compliance/releases/12/proof-set" {
			_, _ = io.WriteString(w, `{"data":{"proof_set":null}}`)
			return
		}
		if !ok {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			answer = psAnswer{404, `{"error":"not_found"}`}
		}
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, answer.body)
	}))
	t.Cleanup(s.server.Close)
	return s
}

// run runs `modernization <args>` in dir, or in the bound folder when dir is
// empty, and gives stdout and stderr apart.
func (s *psServer) run(t *testing.T, dir string, args ...string) (string, string, error) {
	t.Helper()
	env := nativeCLIEnv(t, s.server, 4)
	if dir != "" {
		t.Chdir(dir)
	}
	command := newModernizationCommand(func() (*cliEnv, error) { return env, nil })
	command.SilenceUsage, command.SilenceErrors = true, true
	command.SetArgs(args)
	var out, errOut bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&errOut)
	err := command.Execute()
	return out.String(), errOut.String(), err
}

func (s *psServer) last(t *testing.T) rvRequest {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.seen) == 0 {
		t.Fatal("the server received nothing")
	}
	return s.seen[len(s.seen)-1]
}

func wantText(t *testing.T, got string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %q in:\n%s", part, got)
		}
	}
}

func wantError(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("no error")
	}
	wantText(t, err.Error(), parts...)
}

func proofSetFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "proof-set.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const proofSetView = `{"number":3,"pushed_by":{"id":"p","name":"Ivan S."},"pushed_at":"2026-12-22T08:42:00Z","agent":"claude-code","copied_from_release_id":null,"has_baseline":false,"steps":[{"key":"unit","kind":"tests","surface":null,"required":true,"description":"Unit tests","how_to_run":{"script":"build/test.ps1","command":"pwsh build/test.ps1","needs":"Docker"}},{"key":"partner","kind":"comparison","surface":"output","required":false,"description":null,"how_to_run":{"script":null,"command":null,"needs":null}}]}`

// SR-5444 (criterion 9d31f22a), TestCase 28b182be-1c76-4248-8499-32cf0ee8e6fc:
// the CLI warns before it sends a Proof Set text that looks like a secret.
func TestProofSetSecretWarning(t *testing.T) {
	begin := "-----BEGIN RSA " + "PRIVATE KEY-----"
	cases := []struct {
		text  string
		warns bool
	}{
		{"run.sh --password=hunter2", true},
		{"DB_PASSWORD=hunter2 run.sh", true},
		{"API_TOKEN: abc123", true},
		{`{"client_secret": "abc123"}`, true},
		{"passphrase = horse", true},
		{"SSH_KEY=NAME", true},
		{"psql postgres://app:hunter2@localhost/db", true},
		{"redis://:hunter2@localhost", true},
		{begin, true},
		{"PASSWORD=$HOME-hunter2", true},
		{"USER_TOKEN=$TOKEN DB_PASSWORD=hunter2 run.sh", true},
		{"USER_TOKEN=$TOKEN DB_PASSWORD=$DB_PASSWORD run.sh", false},
		{"run.sh --password=$DB_PASSWORD", false},
		{`run.sh --password="${DB_PASSWORD}" --fast`, false},
		{"TOKEN=${{ secrets.API_TOKEN }} run.sh", false},
		{"TOKEN: ${{ TOKEN }}", false},
		{"set PASSWORD=%DB_PASSWORD%", false},
		{"pwsh -c \"run -Password:$env:DB_PASSWORD\"", false},
		{"psql postgres://app:$DB_PASSWORD@localhost/db", false},
		{"psql postgres://app@localhost/db", false},
		{"Needs the password: ask the team lead for it", true},
		{"Needs a password in DB_PASSWORD", false},
		{"dotnet test --filter Tokens", false},
	}
	for _, c := range cases {
		for _, field := range []string{"description", "script", "command", "needs"} {
			step := map[string]any{"key": "unit"}
			if field == "description" {
				step[field] = c.text
			} else {
				step["how_to_run"] = map[string]any{field: c.text}
			}
			got := proofSetSecretWarnings(map[string]any{"steps": []any{map[string]any{"key": "first"}, step}})
			if (len(got) == 1) != c.warns {
				t.Errorf("%q in %s: %v", c.text, field, got)
			}
			if c.warns && len(got) == 1 && !strings.HasPrefix(got[0], "Warning: step unit: "+field+" ") {
				t.Errorf("the warning names neither step nor field: %q", got[0])
			}
		}
	}

	for _, extra := range [][]string{{}, {"--dry-run"}} {
		s := newPSServer(t, map[string]psAnswer{"PUT /proof-set": {200, `{"data":{"dry_run":false,"changed":true,"proof_set":` + proofSetView + `}}`}})
		file := proofSetFile(t, `{"steps":[{"key":"unit","how_to_run":{"command":"run --password=hunter2"}}]}`)
		out, errOut, err := s.run(t, "", append([]string{"proof-set", "set", "--release-id", "12", "--file", file}, extra...)...)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, errOut, "Warning: step unit: command ", "environment variable")
		if strings.Contains(out+errOut, "hunter2") {
			t.Fatalf("the warning repeats the text:\n%s", errOut)
		}
		// It is a warning: the Proof Set is still sent.
		if s.last(t).method != http.MethodPut {
			t.Fatal("nothing was sent")
		}
	}
}

// SR-5444 (criteria cab594ee and 0f5e5272): the commands around the Proof Set.
func TestProofSetCommands(t *testing.T) {
	answers := map[string]psAnswer{
		"PUT /proof-set":       {200, `{"data":{"dry_run":false,"changed":true,"proof_set":` + proofSetView + `}}`},
		"GET /proof-set":       {200, `{"data":{"proof_set":` + proofSetView + `}}`},
		"POST /proof-set/copy": {200, `{"data":{"dry_run":true,"changed":true,"proof_set":` + proofSetView + `}}`},
		"DELETE /proof-set":    {200, `{"data":{"dry_run":true,"deleted":true,"versions":3,"candidates":["unit","partner"]}}`},
	}
	s := newPSServer(t, answers)
	file := proofSetFile(t, `{"steps":[{"key":"unit","kind":"tests"}]}`)

	out, _, err := s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", file, "--agent", "claude-code")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Stored as version 3.", "unit", "partner")
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"agent": "claude-code", "steps": []any{map[string]any{"key": "unit", "kind": "tests"}}}) {
		t.Fatalf("sent %v", got)
	}

	out, _, err = s.run(t, "", "proof-set", "show", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Proof Set of Release 12: version 3, no baseline yet", "2026-12-22 08:42 UTC by Ivan S. through claude-code",
		"unit", "tests, required", "partner", "comparison, output, not required", "Unit tests", "Script: build/test.ps1", "Command: pwsh build/test.ps1", "Needs: Docker")

	out, _, err = s.run(t, "", "proof-set", "copy", "--release-id", "12", "--from-release", "9", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Dry run: nothing was written.", "It would be stored as version 3.")
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"from_release_id": float64(9), "dry_run": true}) {
		t.Fatalf("sent %v", got)
	}

	out, _, err = s.run(t, "", "proof-set", "delete", "--release-id", "12", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Dry run: nothing was written.", "It would delete 3 versions, with the recorded runs of: unit, partner.")
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"dry_run": true}) {
		t.Fatalf("sent %v", got)
	}

	s.answers["PUT /proof-set"] = psAnswer{200, `{"data":{"dry_run":false,"changed":false,"proof_set":` + proofSetView + `}}`}
	s.answers["GET /proof-set"] = psAnswer{200, `{"data":{"proof_set":null,"message":"No Proof Set is defined for this Release."}}`}
	out, _, _ = s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", file)
	wantText(t, out, "Nothing changed: version 3 holds the same steps.")
	out, _, _ = s.run(t, "", "proof-set", "show", "--release-id", "12")
	wantText(t, out, "No Proof Set is defined for this Release.")
	out, _, _ = s.run(t, "", "proof-set", "show", "--release-id", "12", "--json")
	if !json.Valid([]byte(out)) {
		t.Fatalf("not JSON: %s", out)
	}

	s.answers["PUT /proof-set"] = psAnswer{422, `{"error":"invalid_proof_set","step":"unit","field":"kind","message":"The kind is tests or comparison."}`}
	_, _, err = s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", file)
	wantError(t, err, "proof-set set refused for step unit, field kind (server 422)", "The kind is tests or comparison.")

	before := len(s.seen)
	_, _, err = s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", proofSetFile(t, `{"steps":[],"dry_run":true}`))
	wantError(t, err, `"dry_run"`)
	_, _, err = s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", file, "--agent", "Claude Code")
	wantError(t, err, "is not an agent name")
	if len(s.seen) != before {
		t.Fatal("a refused command reached the server")
	}
}

const stepRecordAnswer = `{"data":{"run":{"id":"run-1","sha":"abc","system_id":4},"results":[],"dry_run":false,"already_recorded":false,"record_id":"r","release":{"id":12,"name":"Move to .NET 10"},"proof_set":{"number":2,"has_baseline":true},"commit_chain":{"commits":1,"cut":false,"reached_root":true},"steps":[
{"step":"unit","could_not_run":null,"note":null,"counts":{"passed":5,"failed":1,"errored":0,"skipped":2,"inconclusive":0,"cases":9,"skipped_cases":3},"comparison":{"against":"baseline","red":4,"changed":3,"missing":1,"new":0,"skipped_accepted":1},"red_tests":[
{"unit":"N.C","name":"Adds","group":"changed","red":true,"reason":"fail","baseline":{"outcome":"pass","cases":1,"skipped":0},"now":{"outcome":"fail","cases":1,"skipped":0}},
{"unit":"N.C","name":"Gone","group":"missing","red":true,"reason":"missing","baseline":{"outcome":"pass","cases":1,"skipped":0},"now":null},
{"unit":"N.C","name":"Muted","group":"changed","red":true,"reason":"skipped","baseline":{"outcome":"pass","cases":1,"skipped":0},"now":{"outcome":"skip","cases":1,"skipped":1}},
{"unit":"N.C","name":"Less","group":"changed","red":true,"reason":"fewer_cases","baseline":{"outcome":"pass","cases":3,"skipped":0},"now":{"outcome":"pass","cases":2,"skipped":0}}]},
{"step":"partner","could_not_run":"No VPN.","note":null,"counts":{"passed":0,"failed":0,"errored":0,"skipped":0,"inconclusive":0,"cases":0,"skipped_cases":0},"comparison":null,"red_tests":[]}],
"replaced":["unit"],"not_in_record":["screens"]}}`

// stepRunFile writes a run file for commit sha with one step of results and
// one that could not run, and returns its path.
func stepRunFile(t *testing.T, sha string) string {
	t.Helper()
	dir := t.TempDir()
	junit := `<testsuite name="s"><testcase classname="c" name="a&lt;b"/></testsuite>`
	if err := os.WriteFile(filepath.Join(dir, "junit.xml"), []byte(junit), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "run.json")
	content := `{"sha":"` + sha + `","steps":[{"step":"unit","tool":{"name":"jest","version":"29"},"script":"test.sh","command":"./test.sh","environment":"Linux","note":"Clean clone.","results":[{"format":"junit","path":"junit.xml"}]},{"step":"partner","could_not_run":"No VPN."}]}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// SR-5445 (criteria 9ffc8ba4 and 7d6fe46e): the record of steps.
func TestModernizationRecordSteps(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	sha := repo.commit(t, "f", "a\n", "First")
	file := stepRunFile(t, sha)

	t.Run("the steps are sent with their tests, their chain and who sent them", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {201, stepRecordAnswer}})
		out, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file, "--agent", "claude-code")
		if err != nil {
			t.Fatal(err)
		}
		body := s.last(t).body
		if _, sent := body["dry_run"]; sent || body["commit_chain"] == nil || body["commit_details"] == nil || body["tests"] != nil {
			t.Fatalf("sent %v", body)
		}
		if got := body["run"]; !reflect.DeepEqual(got, map[string]any{"agent": "claude-code", "channel": "cli", "cli_version": Version}) {
			t.Fatalf("run %v", got)
		}
		want := []any{
			map[string]any{"step": "unit", "tool": map[string]any{"name": "jest", "version": "29"}, "script": "test.sh", "command": "./test.sh", "environment": "Linux", "note": "Clean clone.",
				"tests": []any{map[string]any{"unit": "c", "name": "a<b", "outcome": "pass", "cases": float64(1), "skipped": float64(0)}}},
			map[string]any{"step": "partner", "could_not_run": "No VPN."},
		}
		if !reflect.DeepEqual(body["steps"], want) {
			t.Fatalf("steps %v", body["steps"])
		}
		// A record with red tests is stored and says so; it is no failed command.
		wantText(t, out, `Release 12 "Move to .NET 10" · commit abc · Proof Set version 2, compared with the baseline`,
			"8 tests: 5 passed, 1 failed, 2 skipped", "4 red",
			"red: N.C Adds: failed", "red: N.C Gone: missing", "red: N.C Muted: skipped", "red: N.C Less: 2 cases ran, 3 at the baseline",
			"could not run: No VPN.", "Replaces the earlier candidate of unit.", "Not in this record: screens", "Recorded run run-1.")
		if strings.Contains(out, "Dry run") {
			t.Fatalf("a stored record reads as a dry run:\n%s", out)
		}
	})

	// SR-5445 (criterion 9ffc8ba4): one step without tests keeps no other back.
	t.Run("a step whose files hold no test is sent as could not run", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {201, stepRecordAnswer}})
		empty := proofSetFile(t, `{"sha":"`+sha+`","steps":[{"step":"unit","note":"n","results":[{"path":"empty.xml","format":"junit"}]},{"step":"partner","could_not_run":"No VPN."}]}`)
		if err := os.WriteFile(filepath.Join(filepath.Dir(empty), "empty.xml"), []byte(`<testsuites/>`), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", empty); err != nil {
			t.Fatal(err)
		}
		want := []any{map[string]any{"step": "unit", "note": "n", "could_not_run": "The result files hold no tests."}, map[string]any{"step": "partner", "could_not_run": "No VPN."}}
		if got := s.last(t).body["steps"]; !reflect.DeepEqual(got, want) {
			t.Fatalf("steps %v", got)
		}
	})

	t.Run("a step that was not compared says so", func(t *testing.T) {
		answer := strings.Replace(stepRecordAnswer, `"comparison":{"against":"baseline","red":4,"changed":3,"missing":1,"new":0,"skipped_accepted":1}`, `"comparison":null`, 1)
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {201, answer}})
		out, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, "8 tests: 5 passed, 1 failed, 2 skipped · not compared with the baseline")
	})

	t.Run("a dry run asks for one and says so", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {200, strings.Replace(stepRecordAnswer, `"dry_run":false`, `"dry_run":true`, 1)}})
		out, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file, "--dry-run")
		if err != nil {
			t.Fatal(err)
		}
		if s.last(t).body["dry_run"] != true {
			t.Fatal("no dry run was asked for")
		}
		wantText(t, out, "Dry run: nothing was written.", "red: N.C Gone: missing")
		if strings.Contains(out, "Recorded run") {
			t.Fatalf("a dry run reads as stored:\n%s", out)
		}
	})

	t.Run("a repeated record names the earlier run", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {200, strings.Replace(stepRecordAnswer, `"already_recorded":false`, `"already_recorded":true`, 1)}})
		out, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, "This record was stored before as run run-1. Nothing was written.")
	})

	t.Run("a server that does not know steps is named and not asked again", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {422, `{"error":"invalid_modernization_results"}`}})
		_, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
		wantError(t, err, "does not know steps yet", "Nothing was stored")
		posts := 0
		for _, r := range s.seen {
			if r.method == http.MethodPost {
				posts++
			}
		}
		if posts != 1 {
			t.Fatalf("%d requests", posts)
		}
	})

	t.Run("a dry run of linked tests is not sent again without it", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {422, `{"error":"invalid_modernization_results"}`}})
		linked := proofSetFile(t, `{"sha":"`+sha+`","tests":[{"test_case_id":"`+chainTestCaseID+`","result":"pass","criterion_ids":["`+chainCriterionID+`"]}]}`)
		_, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", linked, "--dry-run")
		wantError(t, err, "invalid_modernization_results", "older server does not know --dry-run")
		if last := s.last(t).body; last["dry_run"] != true || last["run"] != nil || last["steps"] != nil {
			t.Fatalf("sent %v", last)
		}
		_, _, err = s.run(t, repo.dir, "record", "--release-id", "12", "--file", linked, "--agent", "claude-code")
		wantError(t, err, "--agent", "steps")
	})

	t.Run("a refusal gives the step and the sentence", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {422, `{"error":"unknown_step","step":"unit","message":"The Proof Set has no step unit."}`}})
		_, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
		wantError(t, err, "unknown_step", "The Proof Set has no step unit.")
	})

	t.Run("a faulty file is refused before anything is sent", func(t *testing.T) {
		s := newPSServer(t, nil)
		for content, want := range map[string]string{
			`{"sha":"` + sha + `","steps":[]}`:                               "steps",
			`{"sha":"` + sha + `"}`:                                          "tests",
			`{"sha":"` + sha + `","steps":[{"results":[]}]}`:                 "names no step",
			`{"sha":"` + sha + `","steps":[{"step":"unit"}]}`:                "step unit: give results",
			`{"sha":"` + sha + `","steps":[{"step":"unit","covers":["x"]}]}`: `"covers"`,
			`{"sha":"` + sha + `","steps":[{"step":"unit","results":[{"path":"a","format":"junit"}],"could_not_run":"x"}]}`: "also says that it could not run",
			`{"sha":"` + sha + `","steps":[{"step":"unit","results":[{"path":"absent.xml","format":"junit"}]}]}`:            "step unit: ",
			`{"sha":"` + sha + `","steps":[{"step":"unit","results":[{"path":"a","format":"junit","glob":"x"}]}]}`:          `"glob"`,
		} {
			_, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", proofSetFile(t, content))
			wantError(t, err, want)
		}
		_, _, err := s.run(t, t.TempDir(), "record", "--release-id", "12", "--file", file)
		wantError(t, err, "commit chain")
		if len(s.seen) != 0 {
			t.Fatalf("the server received %v", s.seen)
		}
	})
}

const rvFull = "0123456789abcdef0123456789abcdef01234567"

const baselineAnswer = `{"data":{"dry_run":true,"release":{"id":12,"name":"Move to .NET 10"},"proof_set":{"number":2},"commit":"` + rvFull + `","commit_details":{"subject":"Fix flaky date","committed_at":"2026-12-21T10:00:00Z"},"reference_revision":{"current":null,"sets":"` + rvFull + `","also_sets":[{"id":13,"name":"Move the API"}]},"steps":[
{"step":"unit","kind":"tests","required":true,"confirms":true,"reason":null,"against":null,"run":{"id":"run-1","commit":"` + rvFull + `","recorded_at":"2026-12-22T08:42:00Z","person":{"id":"p","name":"Ivan S."},"agent":"claude-code","counts":{"passed":10,"failed":0,"errored":0,"skipped":2,"inconclusive":0,"cases":12,"skipped_cases":3},"agent_note":"Clean clone.\u001b[2J","could_not_run":null,"proof_data":{"stored":false,"message":"No proof data is stored."}},"red_tests":[],"skipped_tests":[{"unit":"c","name":"s1","cases":1},{"unit":"c","name":"s2","cases":1}],"partly_skipped_tests":[{"unit":"c","name":"p","cases":2,"skipped":1}]},
{"step":"partner","kind":"tests","required":false,"confirms":false,"reason":"could not run: No VPN.","against":null,"run":null,"red_tests":[],"skipped_tests":[],"partly_skipped_tests":[]}],"refusals":[],"digest":"sha256:d1"}}`

// SR-5447 (criteria 2877e003 and 50e7f81f): the CLI side of the baseline.
func TestModernizationBaseline(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	head := repo.commit(t, "f", "a\n", "First")
	s := newPSServer(t, map[string]psAnswer{"PUT /proof-set/baseline": {200, baselineAnswer}})

	out, _, err := s.run(t, repo.dir, "baseline", "--release-id", "12", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"checkout_commit": head, "dry_run": true}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Dry run: nothing was written.",
		`Confirm the baseline for the Proof Set of Release 12 "Move to .NET 10", version 2, at commit `+rvFull,
		"Fix flaky date · 2026-12-21", "unit", "green", "12 tests: 10 passed, 2 skipped",
		"Recorded 2026-12-22 08:42 UTC by Ivan S. through claude-code", "Agent's note: Clean clone.",
		"partner", "no baseline: could not run: No VPN. Not required.",
		"Skipped, accepted with this baseline: 2 tests (list them with --json)",
		"With some cases skipped: 1 test", "  No proof data is stored.\n",
		"This sets the reference revision of Release 12 to "+rvFull, `Also of Release 13 "Move the API"`,
		"Digest: sha256:d1", "Only on their explicit word", "--digest sha256:d1", "--words", "--reason")
	if strings.Contains(out, "\u001b") {
		t.Fatal("a note reaches the terminal with its control characters")
	}

	// A dry run that would be refused gives the reasons and no word to ask for.
	s.answers["PUT /proof-set/baseline"] = psAnswer{200, strings.Replace(baselineAnswer, `"refusals":[]`, `"refusals":[{"code":"baseline_not_green","step":"unit","message":"The step unit has 1 red test: Adds."}]`, 1)}
	out, _, err = s.run(t, repo.dir, "baseline", "--release-id", "12", "--commit", rvFull, "--agent", "claude-code", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"commit": rvFull, "agent": "claude-code", "dry_run": true}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "This baseline cannot be confirmed yet:", "The step unit has 1 red test: Adds.")
	if strings.Contains(out, "explicit word") {
		t.Fatalf("it asks for a word that would be refused:\n%s", out)
	}

	confirmed := strings.Replace(baselineAnswer, `"dry_run":true`, `"dry_run":false,"confirmation_id":"c1","confirmed":["unit"]`, 1)
	s.answers["PUT /proof-set/baseline"] = psAnswer{200, confirmed}
	word := []string{"--words", "Yes, this is our baseline.", "--reason", "USER:2026-12-28: Yes, this is our baseline.", "--agent", "claude-code", "--digest", "sha256:d1"}
	out, _, err = s.run(t, repo.dir, append([]string{"baseline", "--release-id", "12", "--commit", "HEAD"}, word...)...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"commit": head, "words": word[1], "source": word[3], "agent": "claude-code", "digest": "sha256:d1"}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Baseline confirmed for unit at commit "+rvFull)

	before := len(s.seen)
	for missing := 0; missing < len(word); missing += 2 {
		rest := append(append([]string{"baseline", "--release-id", "12"}, word[:missing]...), word[missing+2:]...)
		_, _, err := s.run(t, repo.dir, rest...)
		wantError(t, err, word[missing])
	}
	_, _, err = s.run(t, repo.dir, "baseline", "--release-id", "12", "--commit", "no-such-branch", "--dry-run")
	wantError(t, err, "no-such-branch")
	if len(s.seen) != before {
		t.Fatal("a refused command reached the server")
	}

	s.answers["PUT /proof-set/baseline"] = psAnswer{409, `{"error":"dry_run_outdated","message":"What the dry run showed has changed."}`}
	_, _, err = s.run(t, repo.dir, append([]string{"baseline", "--release-id", "12"}, word...)...)
	wantError(t, err, "baseline refused (server 409)", "dry_run_outdated")
}

const proofAnswer = `{"data":{"contract_version":1,"release":{"id":12,"name":"Move to .NET 10","reference_revision":"` + rvFull + `"},"proof_set":{"number":2,"pushed_at":"2026-12-22T08:00:00Z"},"baseline":{"commit":"` + rvFull + `","person":{"id":"p","name":"Ivan S."},"confirmed_at":"2026-12-22T09:20:00Z","words":"Yes.","source":"USER:2026-12-22: Yes.","agent":"claude-code"},"steps":[
{"key":"unit","kind":"tests","surface":null,"required":true,"status":"red","reason":null,"run":{"id":"run-2","commit":"abc","recorded_at":"2026-12-23T07:10:00Z","person":null,"agent":null,"counts":{"passed":9,"failed":1,"errored":0,"skipped":0,"inconclusive":0,"cases":10,"skipped_cases":0},"comparison":{"red":2,"changed":1,"missing":1,"new":3,"skipped_accepted":0},"agent_note":"Linux."},"newest_run":null},
{"key":"partner","kind":"comparison","surface":"output","required":false,"status":"not_up_to_date","reason":{"code":"no_baseline","message":"The current Proof Set version has no baseline for this step.","commit":null,"epic":null,"cut":false},"run":null,"newest_run":null}],"message":null}}`

// SR-5448 (criterion bc94cf5f): the CLI side of the status.
func TestModernizationProof(t *testing.T) {
	differences := `{"data":{"contract_version":1,"step":"unit","run":{"id":"run-2","commit":"abc","recorded_at":"2026-12-23T07:10:00Z"},"against":{"commit":"` + rvFull + `"},"page":1,"page_size":200,"total":201,"differences":[{"unit":"N.C","name":"Gone","group":"missing","red":true,"reason":"missing","baseline":{"outcome":"pass","cases":1,"skipped":0},"now":null},{"unit":"N.C","name":"Fresh","group":"new","red":false,"reason":null,"baseline":null,"now":{"outcome":"pass","cases":1,"skipped":0}}]}}`
	s := newPSServer(t, map[string]psAnswer{
		"GET /modernization/proof":                        {200, proofAnswer},
		"GET /modernization/proof/steps/unit/differences": {200, differences},
	})
	out, _, err := s.run(t, "", "proof", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, `Proof Set of Release 12 "Move to .NET 10": version 2, baseline confirmed by Ivan S. on 2026-12-22 at `+rvFull,
		"unit", "red", "10 tests: 9 passed, 1 failed", "2 red", "Run 2026-12-23 07:10 UTC at abc", "Agent's note: Linux.",
		"partner", "not up to date", "has no baseline for this step.", "Not required.")

	out, _, err = s.run(t, "", "proof", "--release-id", "12", "--step", "unit", "--page", "1")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "red: N.C Gone: missing", "new: N.C Fresh", "Page 1 of 2", "--page 2")
	if got := s.last(t).query; !strings.Contains(got, "page=1") {
		t.Fatalf("query %s", got)
	}
	out, _, err = s.run(t, "", "proof", "--release-id", "12", "--json")
	if err != nil || !json.Valid([]byte(out)) {
		t.Fatalf("%v: %s", err, out)
	}
	_, _, err = s.run(t, "", "proof", "--release-id", "12", "--page", "2")
	wantError(t, err, "--step")

	// A step that is not up to date says why, also when the server names the run
	// that counts, and never reads as compared.
	for code, message := range map[string]string{"could_not_run": "The newest run could not run this step: No SDK.", "not_compared": "The newest run was not compared with the current baseline. Record the step again."} {
		stale := strings.Replace(proofAnswer, `"status":"red","reason":null`, `"status":"not_up_to_date","reason":{"code":"`+code+`","message":"`+message+`","commit":null,"epic":null,"cut":false}`, 1)
		stale = strings.Replace(stale, `"red":2,"changed":1,"missing":1,"new":3`, `"red":0,"changed":0,"missing":0,"new":0`, 1)
		s.answers["GET /modernization/proof"] = psAnswer{200, stale}
		out, _, err = s.run(t, "", "proof", "--release-id", "12")
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, message, "Run 2026-12-23 07:10 UTC at abc")
		if strings.Contains(out, "no difference to the baseline") {
			t.Fatalf("a step that is not up to date reads as compared:\n%s", out)
		}
	}
	s.answers["GET /modernization/proof/steps/unit/differences"] = psAnswer{200, `{"data":{"contract_version":1,"step":"unit","run":{"id":"run-2","commit":"abc","could_not_run":"No SDK."},"against":{"commit":"` + rvFull + `"},"page":1,"page_size":200,"total":0,"differences":[]}}`}
	out, _, err = s.run(t, "", "proof", "--release-id", "12", "--step", "unit")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "unit at abc could not run: No SDK.")
	if strings.Contains(out, "differ") {
		t.Fatalf("a run without results reads as compared:\n%s", out)
	}

	s.answers["GET /modernization/proof"] = psAnswer{200, `{"data":{"contract_version":1,"release":{"id":12,"name":"M"},"proof_set":null,"baseline":null,"steps":[],"message":"No Proof Set is defined for this Release."}}`}
	out, _, _ = s.run(t, "", "proof", "--release-id", "12")
	wantText(t, out, "No Proof Set is defined for this Release.")
}

// SR-5462 (criterion e4c99633): the next step is the last line of the proof.
func TestModernizationProofNextStep(t *testing.T) {
	const none = `{"data":{"contract_version":1,"release":{"id":12,"name":"M"},"proof_set":null,"baseline":null,"steps":[],"message":"No Proof Set is defined for this Release."}}`
	s := newPSServer(t, map[string]psAnswer{})
	print := func(answer string, flags ...string) string {
		t.Helper()
		s.answers["GET /modernization/proof"] = psAnswer{200, answer}
		out, _, err := s.run(t, "", append([]string{"proof", "--release-id", "12"}, flags...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for name, answer := range map[string]string{"a Proof Set": proofAnswer, "no Proof Set": none} {
		before := print(answer)
		stage := func(next string) string {
			return strings.TrimSuffix(answer, "}}") + `,"stage":{"state":"not_run","result":null,"next":` + next + `,"can_delete":true}}}`
		}
		// Text from the platform cannot steer the terminal.
		with := stage(`{"message":"Record a run of \u001b[31munit.","steps":["unit"]}`)
		got := print(with)
		last, ok := strings.CutPrefix(got, before)
		if !ok || !strings.HasPrefix(last, "Next: Record a run of ") || strings.Count(last, "\n") != 1 || strings.Contains(last, "\x1b") {
			t.Errorf("%s with a next step prints\n%s\nafter\n%s", name, got, before)
		}
		if got := print(stage("null")); got != before {
			t.Errorf("%s without a next step prints\n%s\nwant\n%s", name, got, before)
		}
		if got := print(strings.TrimSuffix(answer, "}}") + `,"stage":null}}`); got != before {
			t.Errorf("%s with a null stage prints\n%s\nwant\n%s", name, got, before)
		}
		if out := print(with, "--json"); !strings.Contains(out, `"can_delete"`) || strings.Contains(out, "Next:") {
			t.Errorf("--json prints %s", out)
		}
	}
}
