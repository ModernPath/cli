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

// TC: 8ffc91e1-8528-4b53-a46c-999546812c6b
func TestRequirementTakeoverHasSeparateConfirmationCommand(t *testing.T) {
	command, _, err := requirementsCmd.Find([]string{"take-over"})
	if err != nil || command.Name() != "take-over" {
		t.Fatalf("take-over must be a separate requirement command: %v", err)
	}
	for _, name := range []string{"confirm-holder", "confirm-revision"} {
		if command.Flags().Lookup(name) == nil {
			t.Errorf("take-over confirmation requires --%s", name)
		}
	}
}

// TC: 8ffc91e1-8528-4b53-a46c-999546812c6b
func TestRequirementTakeoverConfirmationAndRetry(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	for _, holder := range []string{"371587357603790855", "unassigned"} {
		t.Run(holder, func(t *testing.T) {
			var requests int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodPost || r.URL.Path != "/api/v1/systems/4/requirements/user/"+id+"/take-over" {
					t.Errorf("request = %s %s", r.Method, r.URL.Path)
				}
				var payload map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				want := holder
				if want == "unassigned" {
					want = "null"
				}
				if len(payload) != 3 || string(payload["confirmed"]) != "true" ||
					string(payload["observed_holder_id"]) != want {
					t.Errorf("confirmation = %s", payload)
				}
				if string(payload["observed_lock_revision"]) == "6" {
					w.WriteHeader(http.StatusConflict)
					fmt.Fprint(w, `{"error":{"code":"takeover_stale","message":"The requirement holder changed. Read the current holder and confirm again."}}`)
					return
				}
				if string(payload["observed_lock_revision"]) != "7" {
					t.Errorf("revision = %s", payload["observed_lock_revision"])
				}
				fmt.Fprintf(w, `{"data":{"id":%q,"system_id":4,"requirement_kind":"user_requirement","work_status":"IN_PROGRESS","work_lock":{"revision":8},"audit_event_id":"transfer-id"}}`, id)
			}))
			defer server.Close()

			run := func(revision string) (string, error) {
				command := newRequirementTakeoverCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
				command.SetArgs([]string{id, "--kind", "user", "--confirm-holder", holder, "--confirm-revision", revision, "--json"})
				var out bytes.Buffer
				command.SetOut(&out)
				returnOutput := command.Execute()
				return out.String(), returnOutput
			}

			first, err := run("7")
			if err != nil || !strings.Contains(first, "transfer-id") {
				t.Fatalf("takeover receipt = %q, error = %v", first, err)
			}
			retry, err := run("7")
			if err != nil || retry != first {
				t.Fatalf("retry receipt = %q, error = %v", retry, err)
			}
			_, err = run("6")
			if err == nil || !strings.Contains(err.Error(), "confirm again") {
				t.Fatalf("stale refusal = %v", err)
			}
			if requests != 3 {
				t.Errorf("requests = %d", requests)
			}
		})
	}
}

func TestEpicTakeoverSendsObservedScope(t *testing.T) {
	for _, status := range []string{"IN_REVIEW", "PROPOSED", "BLOCKED", "DEFERRED"} {
		t.Run(status, func(t *testing.T) { testEpicTakeover(t, status) })
	}
}

func testEpicTakeover(t *testing.T, status string) {
	const id = "11111111-1111-4111-8111-111111111111"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		if !strings.Contains(string(payload["observed_scope"]), `"holder_id":"371587357603790855"`) || !strings.Contains(string(payload["observed_scope"]), `"lock_revision":7`) {
			t.Errorf("scope = %s", payload["observed_scope"])
		}
		fmt.Fprintf(w, `{"data":{"id":%q,"system_id":4,"requirement_kind":"user_requirement","work_status":%q,"work_lock":{"revision":8,"epic_id":613}}}`, id, status)
	}))
	defer server.Close()
	command := newRequirementTakeoverCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{id, "--kind", "user", "--confirm-holder", "371587357603790855", "--confirm-revision", "7", "--observed-scope", `[{"requirement_kind":"user_requirement","requirement_id":"11111111-1111-4111-8111-111111111111","holder_id":"371587357603790855","lock_revision":7}]`})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestTakeoverKeepsPublishedStandaloneRequirementDone(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"data":{"id":%q,"system_id":4,"requirement_kind":"system_requirement","work_status":"DONE","work_lock":{"revision":3,"holder":{"id":"73"}}}}`, id)
	}))
	defer server.Close()
	command := newRequirementTakeoverCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{id, "--kind", "system", "--confirm-holder", "42", "--confirm-revision", "2"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
}
