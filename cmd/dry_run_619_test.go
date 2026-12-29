package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Epic 619: requirements update --dry-run / --digest (SR-5335, SR-5336) and
// epics plan save --dry-run (SR-5337).

const dryRunAnswer619 = `{"data":{"dry_run":true,"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","title":"Stale target","work_status":"PROPOSED","revision":0,"updated_at":"2026-12-22T10:00:00",
"criteria_retired":[{"id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","position":2,"statement":"Left out"}],
"traces_removed":[{"id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","link_kind":"verifies","source_type":"test_case","source_id":"cccccccc-cccc-4ccc-8ccc-cccccccccccc","target_type":"criterion","target_id":"dddddddd-dddd-4ddd-8ddd-dddddddddddd"}],
"traces_changed":[{"id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","link_kind":"derives","source_type":"system_requirement","source_id":"11111111-1111-4111-8111-111111111111","target_type":"user_requirement","target_id":"ffffffff-ffff-4fff-8fff-ffffffffffff"}],
"results_cleared":[{"criterion_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","test_case_id":"cccccccc-cccc-4ccc-8ccc-cccccccccccc"},{"criterion_id":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","test_case_id":"cccccccc-cccc-4ccc-8ccc-cccccccccccc"}],
"counts":{"criteria_retired":1,"traces_removed":1,"traces_changed":1,"results_cleared":2},"digest_required":true,"digest":"sha256:abc123"}}`

func editFile619(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "edit.json")
	if err := os.WriteFile(path, []byte(`{"criteria":[{"id":"99999999-9999-4999-8999-999999999999","position":1,"status":"active","statement":"Kept"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestCase a9c70dbc-d528-4669-9c5b-576b2bbb3741, criterion 895884f3 (SR-5335):
// "requirements update --dry-run prints the summary and the digest to write with".
func TestRequirementsUpdateDryRunPrintsTheSummaryAndTheDigestToWriteWith(t *testing.T) {
	for _, machine := range []bool{false, true} {
		var request map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || !strings.EqualFold(r.URL.Path, "/api/v1/systems/4/requirements/system/SR-3-0/dry-run") {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
			_ = json.NewDecoder(r.Body).Decode(&request)
			fmt.Fprint(w, dryRunAnswer619)
		}))
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		args := []string{"SR-3-0", "--dry-run", "--file", editFile619(t)}
		if machine {
			args = append(args, "--json")
		}
		command.SetArgs(args)
		var out bytes.Buffer
		command.SetOut(&out)
		if err := command.Execute(); err != nil {
			t.Fatal(err)
		}
		server.Close()
		if _, sent := request["criteria"]; !sent || request["digest"] != nil {
			t.Errorf("dry run body = %#v", request)
		}
		if machine {
			var answer map[string]any
			if err := json.Unmarshal(out.Bytes(), &answer); err != nil || answer["digest"] != "sha256:abc123" || answer["dry_run"] != true {
				t.Fatalf("--json did not print the server's answer: %s", out.String())
			}
			continue
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		want := []string{
			"Requirement 11111111-1111-4111-8111-111111111111: Stale target (PROPOSED, revision 0, updated 2026-12-22T10:00:00).",
			"Would retire 1 criteria, remove 1 traces and clear 2 test results.",
			"retire criterion aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa (position 2): Left out",
			"remove trace bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb: test_case cccccccc-cccc-4ccc-8ccc-cccccccccccc verifies criterion dddddddd-dddd-4ddd-8ddd-dddddddddddd",
			"change trace eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee: system_requirement 11111111-1111-4111-8111-111111111111 derives user_requirement ffffffff-ffff-4fff-8fff-ffffffffffff",
			"clear test results of criterion aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa and test case cccccccc-cccc-4ccc-8ccc-cccccccccccc",
			"clear test results of criterion dddddddd-dddd-4ddd-8ddd-dddddddddddd and test case cccccccc-cccc-4ccc-8ccc-cccccccccccc",
			"Write with --digest sha256:abc123.",
		}
		if strings.Join(lines, "\n") != strings.Join(want, "\n") {
			t.Fatalf("dry run output:\n%s\nwant:\n%s", out.String(), strings.Join(want, "\n"))
		}
	}

	// A file with work_status, or --digest beside --dry-run, is refused before anything is sent.
	for _, args := range [][]string{
		{"SR-3-0", "--dry-run", "--digest", "sha256:abc", "--file", editFile619(t)},
	} {
		command := newRequirementUpdateCommand(func() (*cliEnv, error) {
			t.Fatal("refused dry run loaded the workspace")
			return nil, nil
		})
		command.SetArgs(args)
		if err := command.Execute(); err == nil {
			t.Fatalf("%v was not refused", args)
		}
	}
	command := newRequirementUpdateCommand(func() (*cliEnv, error) {
		t.Fatal("refused dry run loaded the workspace")
		return nil, nil
	})
	command.SetArgs([]string{"SR-3-0", "--dry-run", "--file", "-"})
	command.SetIn(strings.NewReader(`{"work_status":"IN_PROGRESS"}`))
	if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "work_status") {
		t.Fatalf("work_status dry run error = %v", err)
	}
}

// TestCase 2effe4ed-a28c-4565-9833-699e319ffda0, criterion 776bb800 (SR-5336):
// "requirements update sends --digest and its help, guide and refusal name the dry run".
func TestRequirementsUpdateSendsDigestAndItsHelpGuideAndRefusalNameTheDryRun(t *testing.T) {
	// The workspace helpers change the working folder; read the guides first.
	guides := map[string]string{}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		body, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; the core image tests the module
		// alone. Its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		guides[path] = string(body)
	}
	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sent)
		if r.Method != http.MethodPatch {
			t.Errorf("method = %s", r.Method)
		}
		fmt.Fprint(w, `{"data":{"id":"11111111-1111-4111-8111-111111111111","requirement_kind":"system_requirement","display_ref":"SR-3-0","system_id":4,"title":"Kept","work_status":"PROPOSED","revision":0,"result":"updated"}}`)
	}))
	defer server.Close()
	command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	command.SetArgs([]string{"SR-3-0", "--file", editFile619(t), "--digest", " sha256:abc123 ", "--json"})
	command.SetOut(&bytes.Buffer{})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if sent["digest"] != "sha256:abc123" {
		t.Fatalf("write body = %#v", sent)
	}

	// The dry_run_required refusal prints the dry-run command to run.
	for _, target := range []struct{ arg, kind, want string }{
		{"SR-3-0", "", "modernpath requirements update SR-3-0 --dry-run --file "},
		{"11111111-1111-4111-8111-111111111111", "system", "modernpath requirements update 11111111-1111-4111-8111-111111111111 --kind system --dry-run --file "},
	} {
		refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"error":{"reason":"dry_run_required","counts":{"criteria_retired":1,"traces_removed":0,"traces_changed":0,"results_cleared":1},"message":"This edit would retire 1 criteria, remove 0 traces, change 0 traces and clear 1 test results."}}`)
		}))
		file := editFile619(t)
		command := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, refusing, 4), nil })
		args := []string{target.arg, "--file", file}
		if target.kind != "" {
			args = append(args, "--kind", target.kind)
		}
		command.SetArgs(args)
		err := command.Execute()
		refusing.Close()
		if err == nil || !strings.Contains(err.Error(), "dry_run_required") || !strings.Contains(err.Error(), "Run: "+target.want+file) {
			t.Fatalf("refusal = %v", err)
		}
	}

	// Help and both copies of the CLI guide: --dry-run first, then --digest.
	help, err := runRoot(t, "requirements", "update", "--help")
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]string{"requirements update --help": help}
	for path, body := range guides {
		docs[path] = body
	}
	for name, text := range docs {
		normalized := strings.Join(strings.Fields(text), " ")
		for _, want := range []string{"needs --dry-run first and then --digest", "--digest", "dry_run_required", "dry_run_outdated", "requirements update SR-12-0 --dry-run --file edit.json"} {
			if !strings.Contains(normalized, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
	}
}

// TestCase 0e9f81c7-a2ff-4421-a9c5-f19461b1c9af, criterion 38ac8f65 (SR-5337):
// "epics plan save --dry-run prints would-save or each conflict with its owner".
func TestEpicsPlanSaveDryRunPrintsWouldSaveOrEachConflictWithItsOwner(t *testing.T) {
	answers := []string{
		`{"data":{"would_save":true,"conflicts":[]}}`,
		`{"data":{"would_save":false,"conflicts":[
{"code":"already_on_roadmap","kind":"user_requirement","id":"u1","initiative_id":"l1","initiative_title":"Checkout"},
{"code":"already_on_roadmap","kind":"system_requirement","id":"s1","initiative_id":"l2","initiative_title":"Platform"},
{"code":"requirement_owned","kind":"user_requirement","id":"u2","epic_id":12},
{"code":"requirement_in_progress","kind":"system_requirement","id":"s2","epic_id":null},
{"code":"criterion_has_other_owner","criterion_id":"c1","owner":{"kind":"system_requirement","id":"s3","epic_id":null}},
{"code":"criterion_has_other_owner","criterion_id":"c2","owner":{"kind":"user_requirement","id":"u3","epic_id":31}}]}}`,
	}
	wants := []string{
		"Would save.",
		strings.Join([]string{
			`user_requirement u1 is covered by Initiative "Checkout" (l1).`,
			`system_requirement s1 is covered by Initiative "Platform" (l2).`,
			`retire user_requirement u2 is owned by Epic 12.`,
			`retire system_requirement s2 is in progress in standalone work.`,
			`criterion c1 is held by system_requirement s3.`,
			`criterion c2 is held by user_requirement u3 in Epic 31.`,
		}, "\n"),
	}
	// Epic 628 (F3): from standard input and from --file plan.json, and with
	// --json the complete data object of the server's answer.
	planFile := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(planFile, []byte(`{"body":"Plan","requirements":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, answer := range answers {
		var envelope struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal([]byte(answer), &envelope); err != nil {
			t.Fatal(err)
		}
		for _, input := range []string{"stdin", "file"} {
			for _, machine := range []bool{false, true} {
				var sent map[string]any
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost || r.URL.Path != "/api/work/epics/42/plan/dry-run" {
						t.Errorf("request = %s %s", r.Method, r.URL.Path)
					}
					var body map[string]any
					_ = json.NewDecoder(r.Body).Decode(&body)
					sent, _ = body["plan"].(map[string]any)
					fmt.Fprint(w, answer)
				}))
				command := newEpicPlanCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 7), nil })
				args := []string{"save", "42", "--dry-run"}
				if input == "file" {
					args = append(args, "--file", planFile)
					command.SetIn(strings.NewReader(`{"body":"Not this one"}`))
				} else {
					command.SetIn(strings.NewReader(`{"body":"Plan","requirements":[]}`))
				}
				if machine {
					args = append(args, "--json")
				}
				command.SetArgs(args)
				var out bytes.Buffer
				command.SetOut(&out)
				if err := command.Execute(); err != nil {
					t.Fatal(err)
				}
				server.Close()
				if sent["body"] != "Plan" {
					t.Fatalf("%s: dry run sent plan %#v", input, sent)
				}
				if machine {
					var got map[string]any
					if err := json.Unmarshal(out.Bytes(), &got); err != nil {
						t.Fatalf("%s: --json printed no JSON object: %v\n%s", input, err, out.String())
					}
					if !reflect.DeepEqual(got, envelope.Data) {
						t.Fatalf("%s: --json printed\n%#v\nwant the server's data\n%#v", input, got, envelope.Data)
					}
					continue
				}
				if strings.TrimSpace(out.String()) != wants[i] {
					t.Fatalf("%s: output:\n%s\nwant:\n%s", input, out.String(), wants[i])
				}
			}
		}
	}
}
