package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Epic 599, 00c27e2e, 644d4fbf, 2b0d90ed, 38b65f4c, fa3ac488
func TestEpicPickUp(t *testing.T) {
	for action, state := range map[string]string{"propose": "PROPOSED", "start-planning": "IN_PLANNING", "start-building": "IN_PROGRESS", "hand-back": "READY_FOR_IMPLEMENTATION", "block": "BLOCKED", "defer": "DEFERRED", "resume": "IN_REVIEW"} {
		t.Run(action, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/systems" {
					healthyProbe(w, r)
					return
				}
				calls++
				if r.Method != "POST" || r.URL.Path != "/api/work/epics/42/"+action || r.URL.Query().Get("system_id") != "1" {
					t.Errorf("request %v %v", r.Method, r.URL)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if action == "start-building" {
					if body["focus_source"] != "cli" {
						t.Errorf("focus = %v", body)
					}
					delete(body, "focus_source")
				}
				// SR-5473, 78da312d. Also check omission on the first request.
				if calls == 2 && (action == "block" || action == "defer") {
					if body["reason"] != "Waiting for review" {
						t.Errorf("reason = %v", body)
					}
					delete(body, "reason")
				}
				if len(body) != 0 {
					t.Errorf("unexpected input %v", body)
				}
				fmt.Fprintf(w, `{"id":42,"process_status":%q,"assignee_id":null}`, state)
			}))
			defer server.Close()
			cobraWorkspace(t, server)
			out, err := runRoot(t, "epics", action, "42")
			if err != nil || calls != 1 || !strings.Contains(out, state) {
				t.Fatalf("calls=%d out=%q err=%v", calls, out, err)
			}
			if action == "block" || action == "defer" {
				out, err = runRoot(t, "epics", action, "42", "--reason", "Waiting for review")
				if err != nil || calls != 2 || !strings.Contains(out, state) {
					t.Fatalf("calls=%d out=%q err=%v", calls, out, err)
				}
			}
		})
	}
}

// Epic 599, fa3ac488. A conflict requires another explicit invocation.
func TestEpicResumeObservedScope(t *testing.T) {
	const scope = `[{"holder_id":null,"lock_revision":4,"requirement_id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system"}]`
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if calls == 1 {
			w.WriteHeader(http.StatusConflict)
			fmt.Fprintf(w, `{"error":{"code":"takeover_confirmation_required","holder":null,"revision":4,"lock_revision":4,"scope":%s,"message":"Review the previous lock"}}`, scope)
			return
		}
		got, _ := json.Marshal(body["observed_scope"])
		if body["confirmed"] != true || body["observed_holder_id"] != nil || body["observed_lock_revision"] != float64(4) || string(got) != scope || len(body) != 4 {
			t.Errorf("confirmation=%v", body)
		}
		fmt.Fprint(w, `{"id":42,"process_status":"IN_REVIEW","assignee_id":3}`)
	}))
	defer server.Close()
	cobraWorkspace(t, server)
	out, err := runRoot(t, "epics", "resume", "42")
	if err == nil || calls != 1 || !strings.Contains(out, "lock_revision") || !strings.Contains(out, "11111111-1111-4111-8111-111111111111") {
		t.Fatalf("calls=%d out=%q err=%v", calls, out, err)
	}
	out, err = runRoot(t, "epics", "resume", "42", "--confirm-holder", "unassigned", "--confirm-revision", "4", "--observed-scope", scope)
	if err != nil || calls != 2 || !strings.Contains(out, "IN_REVIEW") {
		t.Fatalf("calls=%d out=%q err=%v", calls, out, err)
	}
}
