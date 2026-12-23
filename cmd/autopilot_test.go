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

const grantTestID = "11111111-1111-4111-8111-111111111111"
const grantTestInput = `{"epic_ids":[7],"expires_at":"2099-11-17T13:00:00Z","exclusions":["billing"],"source":"USER: fixture only"}`

func TestAutopilotCreatesExplicitGrant(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// SR-5333: create reads the grant list once before it sends the create.
		if r.Method == "GET" && r.URL.Path == "/api/work/autopilot-grants" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"items": []any{}, "next_offset": nil}})
			return
		}
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		if r.Method != "POST" || r.URL.Path != "/api/work/autopilot-grants" || r.Header.Get("Authorization") == "" || b["system_id"] != float64(4) || b["source"] != "USER: fixture only" {
			t.Errorf("create %s %s %#v", r.Method, r.URL, b)
		}
		b["id"] = grantTestID
		b["granted_by_id"] = 5
		b["inserted_at"] = "2026-11-17T12:00:00Z"
		_ = json.NewEncoder(w).Encode(map[string]any{"data": b})
	}))
	defer s.Close()
	cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
	cmd.SetArgs([]string{"create", "--file", "-", "--json"})
	cmd.SetIn(strings.NewReader(grantTestInput))
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["id"] != grantTestID || result["granted_by_id"] != float64(5) || !strings.Contains(out.String(), "billing") {
		t.Fatal(out.String())
	}
}

func TestAutopilotRejectsInvalidTermsBeforeCredentials(t *testing.T) {
	for _, input := range []string{`{}`, `{"granted_by_id":5}`, `{"epic_ids":[],"expires_at":"2099-11-17T13:00:00Z","exclusions":[],"source":"USER: fixture"}`, `{"epic_ids":[7],"expires_at":"tomorrow","exclusions":[],"source":"USER: fixture"}`} {
		cmd := newAutopilotCommand(func() (*cliEnv, error) { t.Fatal("invalid input loaded credentials"); return nil, nil })
		cmd.SetArgs([]string{"create", "--file", "-"})
		cmd.SetIn(strings.NewReader(input))
		if err := cmd.Execute(); err == nil {
			t.Fatalf("accepted %s", input)
		}
	}
}

func TestAutopilotRefusalsAreNonzero(t *testing.T) {
	for _, code := range []string{"invalid_grant", "not_found", "forbidden"} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(403)
			fmt.Fprintf(w, `{"error":{"code":%q,"message":"stop"}}`, code)
		}))
		cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
		cmd.SetArgs([]string{"create", "--file", "-", "--json"})
		cmd.SetIn(strings.NewReader(grantTestInput))
		err := cmd.Execute()
		s.Close()
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Fatalf("%s: %v", code, err)
		}
	}
}

// TestCase c9142566-974b-4f63-94fc-2eca62f22643
func TestAutopilotReadsAndChecksScopedGrant(t *testing.T) {
	grant := `{"id":"` + grantTestID + `","system_id":4,"granted_by_id":5,"inserted_at":"2026-11-17T12:00:00Z","epic_ids":[7],"expires_at":"2099-11-17T13:00:00Z","exclusions":["billing"],"source":"USER: fixture only","expired":false}`
	summary := strings.Replace(grant, `"exclusions":["billing"],"source":"USER: fixture only",`, "", 1)
	for _, tc := range []struct {
		name, suffix, query, response, refusal string
		args                                   []string
	}{
		{"get", "/" + grantTestID, "system_id=4", grant, "", []string{grantTestID}},
		{"list", "", "limit=1&offset=3&system_id=4", `{"items":[` + summary + `],"next_offset":4}`, "", []string{"--limit", "1", "--offset", "3"}},
		{"check", "/" + grantTestID + "/check", "epic_id=7&system_id=4", grant, "", []string{grantTestID, "--epic", "7"}},
		{"check", "/" + grantTestID + "/check", "epic_id=10&system_id=4", "", "epic_out_of_scope", []string{grantTestID, "--epic", "010"}},
		{"check", "/" + grantTestID + "/check", "epic_id=8&system_id=4", strings.Replace(grant, `"epic_ids":[7]`, `"epic_ids":[8]`, 1), "", []string{grantTestID, "--epic", "008"}},
		{"check", "/" + grantTestID + "/check", "epic_id=8&system_id=4", "", "epic_out_of_scope", []string{grantTestID, "--epic", "8"}},
		{"check", "/" + grantTestID + "/check", "epic_id=7&system_id=4", "", "grant_expired", []string{grantTestID, "--epic", "7"}},
		{"get", "/" + grantTestID, "system_id=4", "", "grant_not_found", []string{grantTestID}},
	} {
		t.Run(tc.name+tc.refusal, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/work/autopilot-grants"+tc.suffix || r.URL.RawQuery != tc.query || r.Header.Get("Authorization") == "" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				if tc.refusal != "" {
					status := http.StatusUnprocessableEntity
					if tc.refusal == "grant_not_found" {
						status = http.StatusNotFound
					}
					w.WriteHeader(status)
					fmt.Fprintf(w, `{"error":{"code":%q,"message":"stop"}}`, tc.refusal)
					return
				}
				fmt.Fprintf(w, `{"data":%s}`, tc.response)
			}))
			defer s.Close()
			cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
			cmd.SetArgs(append(append([]string{tc.name}, tc.args...), "--json"))
			var out bytes.Buffer
			cmd.SetOut(&out)
			err := cmd.Execute()
			if tc.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), tc.refusal) || out.Len() != 0 {
					t.Fatalf("expected %s without a success receipt, got %v, %q", tc.refusal, err, out.String())
				}
				return
			}
			if err != nil || !strings.Contains(out.String(), grantTestID) || (tc.name != "list" && !strings.Contains(out.String(), "billing")) {
				t.Fatalf("expected read, got %v, %q", err, out.String())
			}
		})
	}
}

func TestAutopilotRejectsMalformedReadReceipts(t *testing.T) {
	const summary = `{"id":"` + grantTestID + `","system_id":4,"granted_by_id":5,"inserted_at":"2026-11-17T12:00:00Z","epic_ids":[7],"expires_at":"2099-11-17T13:00:00Z","expired":false}`
	grant := strings.TrimSuffix(summary, "}") + `,"source":"USER: fixture","exclusions":[]}`
	for _, tc := range []struct {
		name string
		args []string
		data string
	}{
		{"missing next offset", []string{"list"}, `{"items":[]}`},
		{"nonadvancing next offset", []string{"list", "--limit", "1"}, `{"items":[` + summary + `],"next_offset":0}`},
		{"oversized page", []string{"list", "--limit", "1"}, `{"items":[` + summary + "," + summary + `],"next_offset":null}`},
		{"wrong System", []string{"get", grantTestID}, strings.Replace(grant, `"system_id":4`, `"system_id":8`, 1)},
		{"wrong grant", []string{"get", grantTestID}, strings.Replace(grant, grantTestID, "77777777-7777-4777-8777-777777777777", 1)},
		{"invalid recording time", []string{"get", grantTestID}, strings.Replace(grant, "2026-11-17T12:00:00Z", "yesterday", 1)},
		{"expired check success", []string{"check", grantTestID, "--epic", "7"}, strings.Replace(grant, `"expired":false`, `"expired":true`, 1)},
		{"octal scope mismatch", []string{"check", grantTestID, "--epic", "010"}, strings.Replace(grant, `"epic_ids":[7]`, `"epic_ids":[8]`, 1)},
		{"out-of-scope check success", []string{"check", grantTestID, "--epic", "8"}, grant},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"data":%s}`, tc.data)
			}))
			defer s.Close()
			cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
			cmd.SetArgs(tc.args)
			var out bytes.Buffer
			cmd.SetOut(&out)
			if err := cmd.Execute(); err == nil || out.Len() != 0 {
				t.Fatalf("expected refusal without a receipt, got %v, %q", err, out.String())
			}
		})
	}
}

func TestGrantReadReportsUnsupportedRouteAndKeepsBindingHint(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
	cmd.SetArgs([]string{"get", grantTestID})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "Core version") || !strings.Contains(err.Error(), "modernpath status") || stdout.Len() != 0 {
		t.Fatalf("expected compatibility and binding guidance with empty stdout, got %v, %q", err, stdout.String())
	}
}

func TestAutopilotGrantListPrintsJSONWithOrWithoutFlag(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"items":[],"next_offset":null}}`)
	}))
	defer s.Close()
	for _, args := range [][]string{{"list"}, {"list", "--json"}} {
		cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
		var out bytes.Buffer
		cmd.SetArgs(args)
		cmd.SetOut(&out)
		if err := cmd.Execute(); err != nil || !json.Valid(out.Bytes()) {
			t.Fatalf("args %v: %q, %v", args, out.String(), err)
		}
	}
}

// SR-4971-1: the Core-version hint starts on its own line, not after a literal backslash-n.
func TestGrantReadCoreVersionHintIsOnItsOwnLine(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
	cmd.SetArgs([]string{"get", grantTestID})
	cmd.SetOut(&bytes.Buffer{})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected a refusal for an unknown grant route")
	}
	msg := err.Error()
	if strings.Contains(msg, `\n`) || !strings.Contains(msg, "\nVerify that the Core version supports autopilot grant reads.") {
		t.Fatalf("expected the Core-version hint on its own line, got %q", msg)
	}
}
