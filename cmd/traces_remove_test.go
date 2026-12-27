package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// SR-5403 (Epic 623), criterion 1902a7e7:
// TestCase d191e5b5-6578-4e48-a433-2b427d9dc495
func TestTracesRemoveTestCaseSendsTheTestCaseRouteRefusesMixedFlagsAndSaysWhenTheServerDoesNotSupportIt(t *testing.T) {
	const trace = "11111111-1111-4111-8111-111111111111"
	const testCase = "22222222-2222-4222-8222-222222222222"

	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/systems/4/test-cases/"+testCase+"/traces/"+trace+"/remove" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&sent)
		fmt.Fprintf(w, `{"data":{"trace_id":%q,"test_case_id":%q,"system_id":4,"result":"removed"}}`, trace, testCase)
	}))
	command := newTraceRemoveCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{trace, "--test-case", testCase, "--reason", "The file was deleted", "--json"})
	var out bytes.Buffer
	command.SetOut(&out)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	server.Close()
	if len(sent) != 1 || sent["reason"] != "The file was deleted" || !strings.Contains(out.String(), `"removed"`) {
		t.Fatalf("body = %#v, output = %s", sent, out.String())
	}

	// --test-case with --requirement or --kind, or neither form, is refused before anything is sent.
	for _, args := range [][]string{
		{trace, "--test-case", testCase, "--requirement", "33333333-3333-4333-8333-333333333333", "--reason", "x"},
		{trace, "--test-case", testCase, "--kind", "system", "--reason", "x"},
		{trace, "--reason", "x"},
		{trace, "--test-case", "not-a-uuid", "--reason", "x"},
		{trace, "--test-case", testCase},
	} {
		command := newTraceRemoveCommand(func() (*cliEnv, error) { t.Fatal("refused removal loaded the workspace"); return nil, nil })
		command.SetArgs(args)
		command.SetOut(&bytes.Buffer{})
		command.SetErr(&bytes.Buffer{})
		if err := command.Execute(); err == nil {
			t.Fatalf("%v was not refused", args)
		}
	}

	// An older server: route not found.
	older := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":"route_not_found","message":"Not Found"},"errors":{"detail":"Not Found"}}`)
	}))
	command = newTraceRemoveCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, older, 4), nil })
	command.SetArgs([]string{trace, "--test-case", testCase, "--reason", "Gone"})
	err := command.Execute()
	older.Close()
	if err == nil || !strings.Contains(err.Error(), "The server does not support removing a test-file link") {
		t.Fatalf("older server error = %v", err)
	}

	help, err := runRoot(t, "traces", "remove", "--help")
	if err != nil {
		t.Fatal(err)
	}
	normalized := strings.Join(strings.Fields(help), " ")
	for _, want := range []string{"--test-case", "keeps the TestCase"} {
		if !strings.Contains(normalized, want) {
			t.Errorf("traces remove --help does not say %q", want)
		}
	}
}
