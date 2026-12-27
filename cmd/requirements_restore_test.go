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

// Epic 623 (SR-5402): requirements restore --dry-run, then --digest.

const restoreAnswer623 = `{"data":{"dry_run":true,"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","title":"Draft","work_status":"PROPOSED","revision":0,
"event":{"id":"66666666-6666-4666-8666-666666666666","inserted_at":"2026-12-23T10:00:00Z","user_id":7,"reason":"Mistaken edit"},
"criteria_reactivated":[{"id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","position":2,"statement":"B holds"}],
"traces_revived":[{"id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","link_kind":"implements","source_type":"system_requirement","source_id":"11111111-1111-4111-8111-111111111111","target_type":"source_file","target_id":"cccccccc-cccc-4ccc-8ccc-cccccccccccc"}],
"already_present":[{"type":"criterion","id":"dddddddd-dddd-4ddd-8ddd-dddddddddddd"}],
"cannot_restore":[{"type":"trace","id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","reason":"endpoint_missing"}],
"results_to_rerun":[{"criterion_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","test_case_id":"ffffffff-ffff-4fff-8fff-ffffffffffff"}],
"added_by_event":[{"type":"criterion","id":"99999999-9999-4999-8999-999999999999"}],
"digest":"sha256:restore1"}}`

// SR-5402 (Epic 623), criterion 2c0721e9:
// TestCase 430e0310-57a1-4ab9-a1c0-e25420909e43
func TestRequirementsRestorePrintsThePreviewAndItsDigestAndSaysWhenTheServerDoesNotSupportIt(t *testing.T) {
	// The dry run, with and without --event.
	for _, event := range []string{"", "66666666-6666-4666-8666-666666666666"} {
		var request map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/api/v1/systems/4/requirements/system/SR-3-0/restore/dry-run" {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
			_ = json.NewDecoder(r.Body).Decode(&request)
			fmt.Fprint(w, restoreAnswer623)
		}))
		command := newRequirementRestoreCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		args := []string{"SR-3-0", "--dry-run"}
		if event != "" {
			args = append(args, "--event", event)
		}
		command.SetArgs(args)
		var out bytes.Buffer
		command.SetOut(&out)
		if err := command.Execute(); err != nil {
			t.Fatal(err)
		}
		server.Close()
		if (event == "" && len(request) != 0) || (event != "" && request["event_id"] != event) {
			t.Errorf("dry run body = %#v", request)
		}
		want := []string{
			"Restore from event 66666666-6666-4666-8666-666666666666 (2026-12-23T10:00:00Z, by user 7): Mistaken edit",
			"reactivate criterion aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa (position 2): B holds",
			"revive trace bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb: system_requirement 11111111-1111-4111-8111-111111111111 implements source_file cccccccc-cccc-4ccc-8ccc-cccccccccccc",
			"already present: criterion dddddddd-dddd-4ddd-8ddd-dddddddddddd",
			"cannot restore trace eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee: endpoint_missing",
			"run again: criterion aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa and test case ffffffff-ffff-4fff-8fff-ffffffffffff",
			"added by the edit, kept: criterion 99999999-9999-4999-8999-999999999999",
			"Restore with --digest sha256:restore1.",
		}
		if got := strings.TrimSpace(out.String()); got != strings.Join(want, "\n") {
			t.Fatalf("dry run output:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
		}
	}

	// The restore sends the digest and the reason.
	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/systems/4/requirements/system/11111111-1111-4111-8111-111111111111/restore" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&sent)
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"PROPOSED","revision":0,"result":"updated","restored_from_event":"66666666-6666-4666-8666-666666666666","criteria_reactivated":["aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"],"traces_revived":[]}}`)
	}))
	command := newRequirementRestoreCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"11111111-1111-4111-8111-111111111111", "--kind", "system", "--digest", "sha256:restore1", "--reason", "Undo the mistaken edit", "--json"})
	var out bytes.Buffer
	command.SetOut(&out)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	server.Close()
	if sent["digest"] != "sha256:restore1" || sent["reason"] != "Undo the mistaken edit" || !strings.Contains(out.String(), "restored_from_event") {
		t.Fatalf("restore body = %#v, output = %s", sent, out.String())
	}

	// Refused before anything is sent.
	for _, args := range [][]string{
		{"SR-3-0", "--digest", "sha256:x"},
		{"SR-3-0", "--dry-run", "--digest", "sha256:x"},
		{"SR-3-0", "--dry-run", "--event", "not-a-uuid"},
		{"11111111-1111-4111-8111-111111111111", "--dry-run"},
	} {
		command := newRequirementRestoreCommand(func() (*cliEnv, error) { t.Fatal("refused restore loaded the workspace"); return nil, nil })
		command.SetArgs(args)
		if err := command.Execute(); err == nil {
			t.Fatalf("%v was not refused", args)
		}
	}

	// An older server: route not found.
	for _, args := range [][]string{{"SR-3-0", "--dry-run"}, {"SR-3-0", "--digest", "sha256:x", "--reason", "Undo"}} {
		older := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":{"code":"route_not_found","message":"Not Found"},"errors":{"detail":"Not Found"}}`)
		}))
		command := newRequirementRestoreCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, older, 4), nil })
		command.SetArgs(args)
		err := command.Execute()
		older.Close()
		if err == nil || !strings.Contains(err.Error(), "The server does not support requirements restore") {
			t.Fatalf("older server error = %v", err)
		}
	}
}
