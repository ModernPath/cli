package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequirementUpdateCommandIsAvailable(t *testing.T) {
	command, _, err := rootCmd.Find([]string{"requirements", "update"})
	if err != nil || command.Name() != "update" {
		t.Fatalf("requirements update must resolve to the draft update command, got %v (%v)", command.Name(), err)
	}
}

func TestRequirementUpdateRejectsNonObjectWithPlainError(t *testing.T) {
	for _, payload := range []string{`[]`, `[{}]`, `null`, `true`, `42`, `"title"`} {
		t.Run(payload, func(t *testing.T) {
			command := newRequirementUpdateCommand(func() (*cliEnv, error) {
				t.Fatal("invalid input loaded workspace")
				return nil, nil
			})
			command.SetArgs([]string{"SR-3-0", "--file", "-"})
			command.SetIn(strings.NewReader(payload))
			if err := command.Execute(); err == nil || err.Error() != "input must be a JSON object" {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

// Epic 599, ef981fad
func TestRequirementUpdateSendsPartialContentInOneRequest(t *testing.T) {
	for _, target := range []string{"11111111-1111-4111-8111-111111111111", "SR-3-0", "sr-3-0", "UR-3-0"} {
		t.Run(target, func(t *testing.T) {
			kind, ref := "system", "SR-3-0"
			if strings.HasPrefix(target, "UR-") {
				kind, ref = "user", "UR-3-0"
			}
			state := map[string]string{"11111111-1111-4111-8111-111111111111": "PROPOSED", "SR-3-0": "DRAFT", "sr-3-0": "IN_PLANNING", "UR-3-0": "READY_FOR_IMPLEMENTATION"}[target]
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != "PATCH" || !strings.EqualFold(r.URL.Path, "/api/v1/systems/4/requirements/"+kind+"/"+target) {
					t.Errorf("request = %s %s", r.Method, r.URL.Path)
				}
				var payload map[string]any
				_ = json.NewDecoder(r.Body).Decode(&payload)
				if payload["description"] != "Clarified" || len(payload) != 1 {
					t.Errorf("payload = %#v", payload)
				}
				fmt.Fprintf(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":%q,"display_ref":%q,"system_id":4,"title":"Existing title","work_status":%q,"revision":0,"result":"updated"}}`, kind+"_requirement", ref, state)
			}))
			defer server.Close()
			command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			command.SetArgs([]string{target, "--kind", kind, "--file", "-", "--json"})
			command.SetIn(strings.NewReader(`{"description":"Clarified"}`))
			var out bytes.Buffer
			command.SetOut(&out)
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
			if requests != 1 || !strings.Contains(out.String(), "Existing title") {
				t.Fatalf("requests=%d receipt=%s", requests, out.String())
			}
		})
	}
}

func TestRequirementUpdateOptionalReasonAndPublishedContext(t *testing.T) {
	for _, reason := range []string{"", "Human wording decision"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if payload["context"] != "Billing" {
				t.Errorf("payload = %#v", payload)
			}
			if reason != "" && payload["reason"] != reason {
				t.Errorf("reason = %#v", payload)
			}
			if reason == "" {
				if _, ok := payload["reason"]; ok {
					t.Error("omitted reason sent")
				}
			}
			fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-1","system_id":4,"title":"Accepted","work_status":"DONE","revision":1,"context":"Billing","context_name":"Billing","result":"updated"}}`)
		}))
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		args := []string{"SR-3-1", "--file", "-", "--json"}
		if reason != "" {
			args = append(args, "--reason", reason)
		}
		command.SetArgs(args)
		command.SetIn(strings.NewReader(`{"context":"Billing"}`))
		if err := command.Execute(); err != nil {
			t.Error(err)
		}
		server.Close()
	}
}

func TestRequirementUpdateValidatesContentBeforeLoadingWorkspace(t *testing.T) {
	for _, payload := range []string{`{}`, `null`, `[]`, `{"title":" "}`, `{"title":null}`, `{"description":42}`, `{"revision":1}`, `{"tenant_id":4}`, `{"system_id":4}`, `{"change_epic_id":3}`, `{"release_id":3}`, `{"actor":"wrong kind"}`, `{"expected_ref":"SR-3-0"}`, `{"context":null}`, `{"context_name":"Orphan"}`, `{"context":" "}`, `{"context":"Billing","context_name":" "}`} {
		t.Run(payload, func(t *testing.T) {
			command := newRequirementUpdateCommand(func() (*cliEnv, error) { t.Fatal("invalid input loaded workspace"); return nil, nil })
			command.SetArgs([]string{"SR-3-0", "--file", "-"})
			command.SetIn(strings.NewReader(payload))
			if err := command.Execute(); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
	for _, args := range [][]string{{"bad-id"}, {"11111111-1111-4111-8111-111111111111"}, {"SR-3-0", "--kind", "user"}} {
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { t.Fatal("invalid identity loaded workspace"); return nil, nil })
		command.SetArgs(append(args, "--file", "-"))
		command.SetIn(strings.NewReader(`{"title":"Valid"}`))
		if err := command.Execute(); err == nil {
			t.Fatal("invalid identity accepted")
		}
	}
}

// SR-4698. Standalone work has no Release placement.
func TestRequirementUpdateStandaloneStartForwardsOnlyState(t *testing.T) {
	choice := `{"action":"keep","target_release_id":8,"requirements":[{"kind":"system_requirement","id":"11111111-1111-4111-8111-111111111111","expected_release_id":7}]}`
	choicePath := filepath.Join(t.TempDir(), "choice.json")
	if err := os.WriteFile(choicePath, []byte(choice), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got map[string]any
		_ = json.NewDecoder(r.Body).Decode(&got)
		if len(got) != 1 || got["work_status"] != "IN_PROGRESS" {
			t.Errorf("payload = %#v", got)
		}
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"IN_PROGRESS","revision":0,"result":"updated"}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-", "--release-choice", choicePath})
	command.SetIn(strings.NewReader(`{"work_status":"IN_PROGRESS"}`))
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestRequirementUpdateRejectsMixedOrUnsupportedLifecycleStart(t *testing.T) {
	for _, input := range []string{`{"work_status":"IN_PROGRESS","title":"Mixed"}`, `{"work_status":"IN_PROGRESS","source":"marker"}`, `{"work_status":"IN_REVIEW"}`, `{"work_status":"PROPOSED"}`} {
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { t.Fatal("invalid start loaded workspace"); return nil, nil })
		command.SetArgs([]string{"SR-3-0", "--file", "-"})
		command.SetIn(strings.NewReader(input))
		if err := command.Execute(); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}

func TestRequirementUpdateStartRefusalExplainsOlderServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		fmt.Fprint(w, `{"error":"release_choice_required","release_choice":{"target_release":{"id":8,"name":"Active"},"requirements":[{"id":"11111111-1111-4111-8111-111111111111","display_ref":"SR-3-0","release_id":null,"release_name":"Base","move_required":true}]}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-"})
	command.SetIn(strings.NewReader(`{"work_status":"IN_PROGRESS"}`))
	err := command.Execute()
	if err == nil || !strings.Contains(err.Error(), "older server") || strings.Contains(err.Error(), "--release-choice") {
		t.Fatalf("error = %v", err)
	}
}

func TestRequirementUpdateStartRejectsFalseOrMismatchedReceipt(t *testing.T) {
	for i, receipt := range []string{
		`{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"PROPOSED","revision":0,"result":"updated"}}`,
		`{"data":{"id":"22222222-2222-4222-8222-222222222222","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"IN_PROGRESS","revision":0,"result":"updated"}}`,
		`{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"IN_PROGRESS","revision":1,"result":"updated"}}`,
		`{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"IN_PROGRESS","revision":0,"result":"proposed"}}`,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, receipt) }))
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		args := []string{"SR-3-0", "--file", "-"}
		if i == 1 {
			args = []string{"33333333-3333-4333-8333-333333333333", "--kind", "system", "--file", "-"}
		}
		command.SetArgs(args)
		command.SetIn(strings.NewReader(`{"work_status":"IN_PROGRESS"}`))
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "start identity") {
			t.Errorf("receipt error = %v", err)
		}
		server.Close()
	}
}

func TestRequirementUpdateStartForwardsOptionalReason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got map[string]any
		_ = json.NewDecoder(r.Body).Decode(&got)
		if got["work_status"] != "IN_PROGRESS" || got["reason"] != "Reviewed start" {
			t.Errorf("payload = %#v", got)
		}
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Draft","work_status":"IN_PROGRESS","revision":0,"result":"updated"}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-", "--reason", "Reviewed start"})
	command.SetIn(strings.NewReader(`{"work_status":"IN_PROGRESS"}`))
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestRequirementUpdateAcceptsContentEditReceiptInProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Edited draft","work_status":"IN_PROGRESS","revision":0,"result":"updated"}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-"})
	command.SetIn(strings.NewReader(`{"description":"Edited"}`))
	if err := command.Execute(); err != nil {
		t.Fatalf("IN_PROGRESS draft edit receipt rejected: %v", err)
	}
}

func TestRequirementUpdateAcceptsCompletionReceiptFromInProgressDraft(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-1","system_id":4,"title":"Verified","work_status":"DONE","revision":1,"result":"completed","source":"USER:approved","reason":"Approved","version_id":"22222222-2222-4222-8222-222222222222","approved_by_id":5,"approved_at":"2026-10-26T12:00:00Z"}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-", "--reason", "Approved"})
	command.SetIn(strings.NewReader(`{"work_status":"DONE","source":"USER:approved"}`))
	if err := command.Execute(); err != nil {
		t.Fatalf("completion from IN_PROGRESS draft rejected: %v", err)
	}
}

func TestRequirementUpdatePreservesActionableServerRefusalsAndChecksReceipt(t *testing.T) {
	for _, tc := range []struct {
		status         int
		response, want string
	}{
		{422, `{"error":{"reason":"validation_failed","details":{"context":["should be at most 255 character(s)"]}}}`, "context: should be at most"},
		{404, `{"error":{"reason":"not_found"}}`, "not_found"},
		{409, `{"error":{"reason":"requirement_in_progress","message":"Requirement is approved; return to planning before editing."}}`, "return to planning"},
		{409, `{"error":{"reason":"requirement_already_published","message":"DONE requirements need a follow-up Epic."}}`, "follow-up Epic"},
		{200, `{"data":{"id":"11111111-1111-4111-8111-111111111111","system_id":99}}`, "draft identity"},
		{200, `{"data":{"id":"22222222-2222-4222-8222-222222222222","system_id":4}}`, "draft identity"},
		{200, `{"data":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"requirement_kind":"system_requirement","display_ref":"SR-3-1","title":"Published","work_status":"DONE","revision":1}}`, "draft identity"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); fmt.Fprint(w, tc.response) }))
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		command.SetArgs([]string{"11111111-1111-4111-8111-111111111111", "--kind", "system", "--file", "-"})
		command.SetIn(strings.NewReader(`{"title":"Corrected"}`))
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("error = %v, want %q", err, tc.want)
		}
		server.Close()
	}
}

// requirementGroupingReceipt is the update route's receipt for a grouping-only
// change of SR-3-0 in System 4.
func requirementGroupingReceipt(context, contextName, result string) string {
	return fmt.Sprintf(`{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Existing title","work_status":"PROPOSED","revision":0,"context":%q,"context_name":%q,"result":%q}}`,
		context, contextName, result)
}

// Epic 340 (G1), test case 9022296b: requirements update with a grouping-only
// file without context_name sends the file as it is and accepts the non-blank
// name the server returns, the list's name, updated or unchanged.
func TestRequirementUpdateGroupingOnlyAcceptsTheNameTheServerReturns(t *testing.T) {
	for _, tc := range []struct{ file, context, contextName, result string }{
		{`{"context":"BILLING"}`, "BILLING", "Billing", "updated"},
		{`{"context":"SHIPPING"}`, "SHIPPING", "Shipping", "unchanged"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				_ = json.NewDecoder(r.Body).Decode(&payload)
				if len(payload) != 1 || payload["context"] != tc.context {
					t.Errorf("payload = %#v; want only the context %s", payload, tc.context)
				}
				fmt.Fprint(w, requirementGroupingReceipt(tc.context, tc.contextName, tc.result))
			}))
			defer server.Close()
			command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			command.SetArgs([]string{"SR-3-0", "--file", "-", "--json"})
			command.SetIn(strings.NewReader(tc.file))
			var out bytes.Buffer
			command.SetOut(&out)
			if err := command.Execute(); err != nil {
				t.Fatalf("requirements update refused the server's receipt: %v", err)
			}
			for _, want := range []string{`"context_name": "` + tc.contextName + `"`, `"result": "` + tc.result + `"`} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("receipt lacks %s:\n%s", want, out.String())
				}
			}
		})
	}
}

// Epic 340 (G1), test case 9022296b, guard: a grouping-only receipt with
// another context, or with a blank name, is still refused.
func TestRequirementUpdateGroupingOnlyStillRefusesAnotherContextOrABlankName(t *testing.T) {
	for _, receipt := range []string{
		requirementGroupingReceipt("OTHER", "Billing", "updated"),
		requirementGroupingReceipt("BILLING", "", "updated"),
		requirementGroupingReceipt("BILLING", "  ", "updated"),
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, receipt) }))
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		command.SetArgs([]string{"SR-3-0", "--file", "-"})
		command.SetIn(strings.NewReader(`{"context":"BILLING"}`))
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "draft identity") {
			t.Errorf("receipt %s: error = %v; want the receipt refused", receipt, err)
		}
		server.Close()
	}
}

func TestRequirementUpdateForwardsCriteriaAndTraces(t *testing.T) {
	for _, input := range []string{`{"criteria":[],"traces":[]}`, `{"criteria":[{"kind":"criterion","statement":"works","position":1}],"traces":[{"source_type":"system_requirement","source_id":"11111111-1111-4111-8111-111111111111","target_type":"source_file","repository_key":"app","path":"src/a.go","link_kind":"implements"}]}`} {
		t.Run(input, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var got, want map[string]any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(input), &want); err != nil {
					t.Fatal(err)
				}
				a, _ := json.Marshal(got)
				b, _ := json.Marshal(want)
				if string(a) != string(b) {
					t.Errorf("payload = %s, want %s", a, b)
				}
				fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Existing","work_status":"PROPOSED","revision":0}}`)
			}))
			defer server.Close()
			command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			command.SetArgs([]string{"SR-3-0", "--file", "-"})
			command.SetIn(strings.NewReader(input))
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRequirementUpdateRejectsInvalidCollections(t *testing.T) {
	for _, input := range []string{
		`{"criteria":null}`, `{"traces":{}}`, `{"criteria":[null]}`,
		`{"criteria":[{"id":"bad"}]}`, `{"criteria":[{"kind":"bad"}]}`, `{"criteria":[{"id":null}]}`, `{"criteria":[{"kind":null}]}`, `{"criteria":[{"status":null}]}`, `{"criteria":[{"position":null}]}`, `{"traces":[{"source_id":null}]}`,
		`{"criteria":[{"status":"bad"}]}`, `{"criteria":[{"position":1.5}]}`,
		`{"criteria":[{"owner_id":1}]}`, `{"traces":[{"link_kind":"modernizes"}]}`,
		`{"traces":[{"source_id":"bad"}]}`, `{"traces":[{"approved_by_id":1}]}`,
		`{"criteria":[{"id":"11111111-1111-4111-8111-111111111111"},{"id":"11111111-1111-4111-8111-111111111111"}]}`,
		`{"boundary":"x","actor":"wrong kind"}`, `{"criteria":[`,
	} {
		t.Run(input, func(t *testing.T) {
			command := newRequirementUpdateCommand(func() (*cliEnv, error) { t.Fatal("invalid input loaded workspace"); return nil, nil })
			command.SetArgs([]string{"SR-3-0", "--file", "-"})
			command.SetIn(strings.NewReader(input))
			if err := command.Execute(); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
}

func TestRequirementUpdateForwardsNullableCriterionTextFromFile(t *testing.T) {
	input := `{"criteria":[{"id":"11111111-1111-4111-8111-111111111111","kind":"criterion","given":null,"when":null,"then":null,"statement":"works"},{"kind":"scenario","given":"context","when":"action","then":"outcome","statement":null}]}`
	path := filepath.Join(t.TempDir(), "update.json")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got, want map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(input), &want); err != nil {
			t.Fatal(err)
		}
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want)
		if string(a) != string(b) {
			t.Errorf("payload = %s, want %s", a, b)
		}
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Existing","work_status":"PROPOSED","revision":0}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", path})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
}

// SR-5401 (Epic 623), criterion f43d8976:
// TestCase d67cf54d-8c7d-4cb7-b057-f8e073891692
func TestRequirementsUpdateAddModeRefusalsAndHelp(t *testing.T) {
	// The add keys reach the server unchanged.
	input := `{"add_criteria":[{"statement":"C holds","position":3}],"add_traces":[{"source_type":"test_case","source_id":"22222222-2222-4222-8222-222222222222","target_type":"criterion","target_id":"33333333-3333-4333-8333-333333333333","link_kind":"verifies"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got, want map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		_ = json.Unmarshal([]byte(input), &want)
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want)
		if r.Method != http.MethodPatch || string(a) != string(b) {
			t.Errorf("request = %s %s", r.Method, a)
		}
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Existing","work_status":"PROPOSED","revision":0,"result":"updated"}}`)
	}))
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-"})
	command.SetIn(strings.NewReader(input))
	command.SetOut(&bytes.Buffer{})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	server.Close()

	// Completion cannot carry the add keys; nothing is sent.
	command = newRequirementUpdateCommand(func() (*cliEnv, error) { t.Fatal("refused update loaded the workspace"); return nil, nil })
	command.SetArgs([]string{"SR-3-0", "--file", "-"})
	command.SetIn(strings.NewReader(`{"work_status":"DONE","source":"USER:yes","add_criteria":[{"statement":"x"}]}`))
	if err := command.Execute(); err == nil {
		t.Fatal("completion with add_criteria was accepted")
	}

	// A criterion_exists or trace_exists refusal prints the id it names.
	for _, refusal := range []struct{ reason, id string }{
		{"criterion_exists", "44444444-4444-4444-8444-444444444444"},
		{"trace_exists", "55555555-5555-4555-8555-555555555555"},
	} {
		refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			fmt.Fprintf(w, `{"error":{"reason":%q,"id":%q,"message":"Record %s already exists."}}`, refusal.reason, refusal.id, refusal.id)
		}))
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, refusing, 4), nil })
		command.SetArgs([]string{"SR-3-0", "--file", "-"})
		command.SetIn(strings.NewReader(input))
		err := command.Execute()
		refusing.Close()
		if err == nil || !strings.Contains(err.Error(), refusal.reason) || !strings.Contains(err.Error(), refusal.id) {
			t.Fatalf("refusal = %v", err)
		}
	}

	help, err := runRoot(t, "requirements", "update", "--help")
	if err != nil {
		t.Fatal(err)
	}
	normalized := strings.Join(strings.Fields(help), " ")
	for _, want := range []string{
		"add_criteria", "add_traces",
		"Add mode never retires or removes and needs no digest",
		"criteria and traces replace their lists",
		"criterion_exists", "trace_exists",
	} {
		if !strings.Contains(normalized, want) {
			t.Errorf("requirements update --help does not say %q", want)
		}
	}
}

// SR-4698. Old invocations parse but the removed decision is absent from help.
func TestReleaseChoiceFlagHidden(t *testing.T) {
	c := newRequirementUpdateCommand(nil)
	if flag := c.Flags().Lookup("release-choice"); flag == nil || !flag.Hidden {
		t.Fatal("expected a hidden compatibility flag")
	}
	if strings.Contains(c.Long, "--release-choice") {
		t.Fatal(c.Long)
	}
}

// TestCase 6024f3cd-291d-484f-93f4-a39b76cd492c (SR-5511, criterion cd3dacc3)
func TestSR5511CompletionReceiptForReasonAlone(t *testing.T) {
	const words = "USER:2026-12-30: done"
	for _, tc := range []struct {
		name, requested, file, receipt string
	}{
		{"requirement", "SR-3-0", `{"work_status":"DONE"}`,
			`{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-1","system_id":4,"title":"Verified","work_status":"DONE","revision":1,"result":"completed","reason":"` + words + `","version_id":"22222222-2222-4222-8222-222222222222","approved_by_id":5,"approved_at":"2026-12-30T12:00:00Z"}}`},
		{"proposal", standaloneRequirementID, `{"work_status":"DONE","proposal_id":"` + standaloneProposalID + `","proposal_generation":2}`,
			`{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-6","system_id":4,"title":"Verified","work_status":"DONE","revision":6,"result":"completed","proposal_id":"` + standaloneProposalID + `","proposal_generation":2,"reason":"` + words + `","version_id":"33333333-3333-4333-8333-333333333333","approved_by_id":5,"approved_at":"2026-12-30T12:00:00Z"}}`},
	} {
		for _, mismatch := range []bool{false, true} {
			receipt := tc.receipt
			if mismatch {
				receipt = strings.Replace(receipt, words, "USER:2026-12-30: something else", 1)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var got map[string]any
				_ = json.NewDecoder(r.Body).Decode(&got)
				if _, has := got["source"]; has || got["reason"] != words {
					t.Errorf("%s: payload = %#v", tc.name, got)
				}
				fmt.Fprint(w, receipt)
			}))
			command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			command.SetArgs([]string{tc.requested, "--kind", "system", "--file", "-", "--reason", words})
			command.SetIn(strings.NewReader(tc.file))
			var out bytes.Buffer
			command.SetOut(&out)
			err := command.Execute()
			server.Close()
			switch {
			case !mismatch && err != nil:
				t.Errorf("%s: the completed receipt for --reason alone was refused: %v", tc.name, err)
			case !mismatch && !strings.Contains(out.String(), "DONE"):
				t.Errorf("%s: the completed record was not printed: %q", tc.name, out.String())
			case mismatch && err == nil:
				t.Errorf("%s: a receipt whose reason differs was accepted", tc.name)
			}
		}
	}
}
