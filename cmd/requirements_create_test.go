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

// Epic 599, 609223cf
func TestRequirementCreatePostsBoundNativeContentAndReturnsPlanIdentity(t *testing.T) {
	for kind, state := range map[string]string{"user": "DRAFT", "system": "PROPOSED"} {
		t.Run(kind, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/api/compliance/"+kind+"-requirements" {
					t.Errorf("request = %s %s", r.Method, r.URL.Path)
				}
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if payload["system_id"] != float64(4) || payload["title"] != "New behavior" || payload["description"] != "Requested outcome" || (kind == "system" && len(payload) != 3) || (kind == "user" && (len(payload) != 4 || payload["epic_id"] != float64(64))) {
					t.Errorf("payload = %#v", payload)
				}
				w.WriteHeader(http.StatusCreated)
				fmt.Fprintf(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":%q,"display_ref":"UR-1-0","system_id":4,"title":"New behavior","work_status":%q,"revision":0,"description":"Large content omitted from receipt"}}`, kind+"_requirement", state)
			}))
			defer server.Close()
			input := `{"title":"New behavior","description":"Requested outcome"}`
			file := "-"
			if kind == "user" {
				file = filepath.Join(t.TempDir(), "requirement.json")
				if err := os.WriteFile(file, []byte(input), 0600); err != nil {
					t.Fatal(err)
				}
			}
			command := newRequirementCreateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			args := []string{"--kind", kind, "--file", file, "--json"}
			if kind == "user" {
				args = append(args, "--epic", "64")
			}
			command.SetArgs(args)
			command.SetIn(strings.NewReader(input))
			var out bytes.Buffer
			command.SetOut(&out)
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
			var receipt map[string]json.RawMessage
			if err := json.Unmarshal(out.Bytes(), &receipt); err != nil {
				t.Fatal(err)
			}
			assertJSONKeys(t, receipt, []string{"display_ref", "id", "requirement_kind", "revision", "system_id", "title", "work_status"})
			if !strings.Contains(out.String(), "11111111-1111-4111-8111-111111111111") || !strings.Contains(out.String(), kind+"_requirement") || !strings.Contains(out.String(), state) {
				t.Fatalf("missing plan identity: %s", out.String())
			}
		})
	}
}

func TestRequirementCreateRejectsBadContentBeforeLoadingWorkspace(t *testing.T) {
	for _, input := range []string{
		`{}`, `{"title":" "}`, `{"title":4}`, `{"title":"New","id":"11111111-1111-4111-8111-111111111111"}`,
		`{"title":"New","system_id":8}`, `{"title":"New","tenant_id":9}`, `{"title":"New","work_status":"DONE"}`,
		`{"title":"New","revision":4}`, `{"title":"New","release_id":3}`, `{"title":"New","criteria":[]}`,
		`{"title":"New","actor":"Wrong kind"}`, `{"title":"New","priority":"high"}`, `{"title":"New","description":[]}`, `null`, `[]`, `{"title":"New"} {}`,
	} {
		t.Run(input, func(t *testing.T) {
			command := newRequirementCreateCommand(func() (*cliEnv, error) { t.Fatal("invalid content loaded workspace"); return nil, nil })
			command.SetArgs([]string{"--kind", "system", "--file", "-"})
			command.SetIn(strings.NewReader(input))
			if err := command.Execute(); err == nil {
				t.Fatal("invalid content accepted")
			}
		})
	}
	command := newRequirementCreateCommand(func() (*cliEnv, error) { t.Fatal("invalid kind loaded workspace"); return nil, nil })
	command.SetArgs([]string{"--kind", "epic", "--file", "-"})
	if err := command.Execute(); err == nil {
		t.Fatal("invalid kind accepted")
	}
}

func TestRequirementCreateReportsRefusalsAndRejectsUnscopedReceipts(t *testing.T) {
	for _, scenario := range []struct {
		name     string
		status   int
		response string
		want     string
	}{
		{"refusal", 422, `{"errors":{"title":["is invalid"]}}`, "requirement creation refused"},
		{"foreign", 201, `{"data":{"system_id":99}}`, "different System"},
		{"missing identity", 201, `{"data":{"system_id":4}}`, "identity"},
		{"wrong state", 201, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"user_requirement","display_ref":"UR-3-0","system_id":4,"title":"New","work_status":"IN_PLANNING","revision":0}}`, "initial state"},
		{"published", 201, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"user_requirement","display_ref":"UR-3-1","system_id":4,"title":"New","work_status":"DRAFT","revision":1}}`, "initial state"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(scenario.status)
				_, _ = w.Write([]byte(scenario.response))
			}))
			defer server.Close()
			command := newRequirementCreateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			command.SetArgs([]string{"--kind", "user", "--epic", "64", "--file", "-"})
			command.SetIn(strings.NewReader(`{"title":"New behavior"}`))
			if err := command.Execute(); err == nil || !strings.Contains(err.Error(), scenario.want) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestRequirementCreateEmptyObjectExplainsMissingTitle(t *testing.T) {
	err := validateRequirementCreate(map[string]any{}, "system")
	if err == nil || err.Error() != "requirement title is required" {
		t.Fatalf("error = %v", err)
	}
}

// cd567cb4, 2d160092-dcff-45f4-aa49-0be17bb9861e
func TestRequirementCreatePlacement(t *testing.T) {
	help := newRequirementCreateCommand(nil).Long
	for _, text := range []string{"belongs to an Epic or is a small change", "--epic", "--small-change"} {
		if !strings.Contains(help, text) {
			t.Errorf("help omits %q", text)
		}
	}
	const id = "11111111-1111-4111-8111-111111111111"
	for _, tc := range []struct{ kind, flag, value string }{
		{"user", "--epic", "64"}, {"system", "--epic", "64"}, {"user", "--small-change", id}, {"user", "--small-change", "SR-9-4"},
	} {
		t.Run(tc.kind+tc.flag+tc.value, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					if tc.value != "SR-9-4" || r.URL.RequestURI() != "/api/compliance/requirements/by-ref/SR-9-4?system_id=4" {
						t.Errorf("unexpected lookup %s", r.URL)
					}
					fmt.Fprintf(w, `{"data":{"entity":{"id":%q,"system_id":4},"display_id":"SR-9-4"}}`, id)
					return
				}
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
					return
				}
				if r.Method != "POST" || len(payload) != 3 || (tc.flag == "--epic" && payload["epic_id"] != float64(64)) || (tc.flag == "--small-change" && payload["small_change_requirement_id"] != id) {
					t.Errorf("unexpected placement %v", payload)
				}
				fmt.Fprintf(w, `{"data":{"id":"22222222-2222-4222-8222-222222222222","requirement_kind":%q,"display_ref":"UR-1-0","system_id":4,"title":"New behavior","work_status":"DRAFT","revision":0}}`, tc.kind+"_requirement")
			}))
			defer server.Close()
			command := newRequirementCreateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			command.SetArgs([]string{"--kind", tc.kind, "--file", "-", tc.flag, tc.value})
			command.SetIn(strings.NewReader(`{"title":"New behavior"}`))
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, args := range [][]string{{"user"}, {"user", "--epic", "12", "--small-change", id}, {"system", "--small-change", id}} {
		command := newRequirementCreateCommand(func() (*cliEnv, error) { t.Fatal("loaded workspace"); return nil, nil })
		command.SetArgs(append([]string{"--file", "-", "--kind"}, args...))
		command.SetIn(strings.NewReader(`{"title":"New behavior"}`))
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "--small-change") || (args[0] == "user" && !strings.Contains(err.Error(), "--epic")) {
			t.Errorf("placement %v: %v", args, err)
		}
	}
}
