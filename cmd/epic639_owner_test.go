package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Epic 639 (SR-5506): the CLI prints the criterion, path and owner of a
// criterion_has_other_owner refusal.

var epic639Forms = []struct {
	owner string
	want  string
}{
	{`{"kind":"system_requirement","id":"s1","ref":"SR-12-2","epic_id":31}`, "is held by SR-12-2 in Epic 31."},
	{`{"kind":"system_requirement","id":"s1","ref":"SR-12-2","epic_id":null}`, "is held by SR-12-2."},
	{`{"kind":null,"id":null,"ref":null,"epic_id":44}`, "is held by Epic 44."},
	{`{"kind":"user_requirement","id":"u9","ref":null,"epic_id":45}`, "is held by Epic 45."},
	{`{"other_system":true}`, "is held by a requirement in another System."},
}

func epic639Refusal(owner string, inFile bool) string {
	path := "requirements[1].criteria[0].id"
	if !inFile {
		path = "requirements[1]"
	}
	return fmt.Sprintf(`{"error":{"reason":"criterion_has_other_owner","message":"Held.","criterion_id":"c1","path":%q,"in_file":%t,"owner":%s}}`, path, inFile, owner)
}

func epic639Run(t *testing.T, status int, answer string, args ...string) (string, error) {
	t.Helper()
	out, _, _, err := epic639RunRoot(t, status, answer, args...)
	return out, err
}

// epic639RunRoot runs the command and the root's error handling as main does
// (beginCommandRun, finishCommandRun), and returns standard output, standard
// error and the exit code.
func epic639RunRoot(t *testing.T, status int, answer string, args ...string) (string, string, int, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, answer)
	}))
	defer server.Close()
	command := newEpicPlanCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 7), nil })
	// The root command silences usage and errors (root.go); this one does the same.
	command.SilenceUsage, command.SilenceErrors = true, true
	command.SetIn(strings.NewReader(`{"body":"Plan","requirements":[]}`))
	command.SetArgs(args)
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&bytes.Buffer{})
	var err error
	code := 0
	var stderr []byte
	captureStderr(t, func() {
		beginCommandRun(append([]string{"epics", "plan"}, args...))
		err = command.Execute()
		code = finishCommandRun(err)
	}, &stderr)
	return out.String(), string(stderr), code, err
}

// TestCase 18a9d114-13c3-4451-aa97-f3727e019842 (SR-5506, criterion 303b5665)
func TestSR5506PlanSaveAndApprovalPrintTheCriterionPathAndOwner(t *testing.T) {
	for _, args := range [][]string{{"save", "42"}, {"approve-implementation", "42", "--reason", "USER: go"}} {
		for _, form := range epic639Forms {
			out, err := epic639Run(t, 422, epic639Refusal(form.owner, true), args...)
			want := "criterion c1 at requirements[1].criteria[0].id " + form.want
			if err == nil || !strings.Contains(out, want) {
				t.Errorf("%s with owner %s: want %q and an error, got %q, %v", args[0], form.owner, want, out, err)
			}
			for _, absent := range []string{"<nil>", "kind", "SR-12-2 in Epic 0"} {
				if strings.Contains(out, absent) {
					t.Errorf("%s with owner %s printed %q: %q", args[0], form.owner, absent, out)
				}
			}
		}
		out, err := epic639Run(t, 422, epic639Refusal(epic639Forms[0].owner, false), args...)
		if want := "criterion c1 of requirements[1] (not in the file) is held by SR-12-2 in Epic 31."; err == nil || !strings.Contains(out, want) {
			t.Errorf("%s not in the file: want %q, got %q, %v", args[0], want, out, err)
		}
		// An older server's refusal prints as before.
		out, err = epic639Run(t, 422, `{"error":"criterion has other owner"}`, args...)
		if err == nil || !strings.Contains(err.Error(), "criterion has other owner") || strings.Contains(out, "is held by") {
			t.Errorf("%s older server: got %q, %v", args[0], out, err)
		}
	}

	// The dry run prints the same line for each conflict.
	var conflicts []string
	var wants []string
	for i, form := range epic639Forms {
		conflicts = append(conflicts, fmt.Sprintf(`{"code":"criterion_has_other_owner","criterion_id":"c%d","path":"requirements[%d].criteria[0].id","in_file":true,"owner":%s}`, i, i, form.owner))
		wants = append(wants, fmt.Sprintf("criterion c%d at requirements[%d].criteria[0].id %s", i, i, form.want))
	}
	conflicts = append(conflicts, `{"code":"criterion_has_other_owner","criterion_id":"c9","path":"requirements[3]","in_file":false,"owner":{"other_system":true}}`)
	wants = append(wants, "criterion c9 of requirements[3] (not in the file) is held by a requirement in another System.")
	answer := `{"data":{"would_save":false,"conflicts":[` + strings.Join(conflicts, ",") + `]}}`
	out, err := epic639Run(t, 200, answer, "save", "42", "--dry-run")
	if err != nil || strings.TrimSpace(out) != strings.Join(wants, "\n") {
		t.Fatalf("dry run printed:\n%s\nwant:\n%s\n(%v)", out, strings.Join(wants, "\n"), err)
	}
}

// TestCase ec69c1de-8560-4930-9682-4b2aadd6b361 (SR-5506, criterion f5467b7d)
func TestSR5506RefusalsWithJSONWriteTheErrorObject(t *testing.T) {
	for _, args := range [][]string{{"save", "42", "--json"}, {"approve-implementation", "42", "--reason", "USER: go", "--json"}} {
		for _, inFile := range []bool{true, false} {
			for _, form := range epic639Forms {
				answer := epic639Refusal(form.owner, inFile)
				out, stderr, code, _ := epic639RunRoot(t, 422, answer, args...)
				if code != 1 {
					t.Errorf("%s --json owner %s in_file %t: exit %d, want 1", args[0], form.owner, inFile, code)
				}
				if strings.TrimSpace(stderr) != "" {
					t.Errorf("%s --json owner %s: standard error is not empty: %q", args[0], form.owner, stderr)
				}
				var got map[string]any
				if err := json.Unmarshal([]byte(out), &got); err != nil {
					t.Fatalf("%s --json printed no single JSON object: %v\n%s", args[0], err, out)
				}
				var envelope map[string]any
				_ = json.Unmarshal([]byte(answer), &envelope)
				if want, _ := envelope["error"].(map[string]any); !reflect.DeepEqual(got, want) {
					t.Errorf("%s --json wrote %#v, want %#v", args[0], got, want)
				}
			}
		}
	}
}

// TestCase 18a9d114-13c3-4451-aa97-f3727e019842 (SR-5506, criterion 303b5665):
// the refusal line is printed once, on standard output, and the command exits 1.
func TestSR5506RefusalLinePrintsOnceAndExitsOne(t *testing.T) {
	for _, args := range [][]string{{"save", "42"}, {"approve-implementation", "42", "--reason", "USER: go"}} {
		out, stderr, code, _ := epic639RunRoot(t, 422, epic639Refusal(epic639Forms[0].owner, true), args...)
		line := "criterion c1 at requirements[1].criteria[0].id is held by SR-12-2 in Epic 31."
		if strings.Count(out+stderr, line) != 1 || !strings.Contains(out, line) || code != 1 {
			t.Errorf("%s: want the line once on standard output and exit 1, got stdout %q stderr %q exit %d", args[0], out, stderr, code)
		}
	}
}

// TestCase 18a9d114-13c3-4451-aa97-f3727e019842 (SR-5506, criterion 303b5665)
func TestSR5506GlossaryHasACriterionOwnerRow(t *testing.T) {
	for _, line := range strings.Split(referenceLoop, "\n") {
		if strings.HasPrefix(line, "| `criterion_has_other_owner`") {
			if !strings.Contains(line, "approve-implementation") || !strings.Contains(line, "another System") {
				t.Fatalf("glossary row lacks the commands or the other-System form: %q", line)
			}
			return
		}
	}
	t.Fatal("no glossary row for criterion_has_other_owner")
}
