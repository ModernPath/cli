package cmd

// Epic 545, the system requirement "requirements proposal save documents its
// file and refuses before sending what the server refuses": the help of
// requirements proposal save and cancel and its rendered reference (criterion
// fcde4f4f, TC-W-7), the checks before sending (criterion 117686fd, TC-W-8)
// and the sentence of a refused completion with the glossary rows (criterion
// 7e08b595, TC-W-9).

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

const proposalSaveFields = "expected_revision, expected_generation, proposal_id, content, criteria, traces, remove_traces, user_requirement_id, scenario_id, supporting_system_requirement_ids and no_user_requirement_reason"

func proposalHelp(t *testing.T, op string) string {
	t.Helper()
	c := newRequirementProposalCommand(func() (*cliEnv, error) { return nil, nil })
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs([]string{op, "--help"})
	if err := c.Execute(); err != nil {
		t.Fatalf("proposal %s --help: %v", op, err)
	}
	return out.String()
}

// proposalExample is the JSON object the help gives after its "Example file" line.
func proposalExample(t *testing.T, help string) map[string]any {
	t.Helper()
	i := strings.Index(help, "Example file")
	if i < 0 {
		t.Fatalf("requirements proposal save --help gives no example file:\n%s", help)
	}
	rest := help[i:]
	start := strings.Index(rest, "{")
	end := strings.Index(rest, "\n}")
	if start < 0 || end < start {
		t.Fatalf("the example file is not a JSON object:\n%s", rest)
	}
	example, err := decodeObject(strings.NewReader(rest[start : end+2]))
	if err != nil {
		t.Fatalf("the example file does not parse: %v\n%s", err, rest[start:end+2])
	}
	return example
}

// TestCase b309c68c-514e-4bec-b2d7-f9ef142fe34e
func TestTCW7_b309c68c_ProposalHelpDocumentsTheFileAndTheReferenceRendersIt(t *testing.T) {
	save := g1Folded(proposalHelp(t, "save"))
	ref := renderCLIReference(rootCmd)
	saveRef := g1Folded(referenceSection(t, ref, "modernpath requirements proposal save"))
	cancelRef := g1Folded(referenceSection(t, ref, "modernpath requirements proposal cancel"))
	// Each sentence the criterion asks for, in the help and in the reference install renders.
	for place, text := range map[string]string{"save --help": save, "the CLI reference's save section": saveRef} {
		for _, field := range strings.FieldsFunc(proposalSaveFields, func(r rune) bool { return r == ',' || r == ' ' }) {
			if field == "and" {
				continue
			}
			if !strings.Contains(text, "`"+field+"`") {
				t.Errorf("%s does not name the top-level field %q", place, field)
			}
		}
		for _, want := range []string{
			// The content fields of each kind, without context and context_name.
			"a user requirement takes `title`, `description`, `detail_md`, `release_note`, `actor` and `intended_use`",
			"a system requirement takes `title`, `description`, `detail_md`, `release_note`, `boundary`, `rationale` and `verification_method`",
			// A criterion and a trace.
			"A criterion has `id`, `kind`, `position`, `status` (`active` or `retired`), `statement`, `given`, `when` and `then`",
			"A trace has `id`, `source_type`, `source_id`, `source_integer_id`, `target_type`, `target_id`, `target_integer_id` and `link_kind`",
			// What happens to criteria and traces.
			"a criterion left out or marked `retired` is retired at completion",
			"A criterion whose text changes gets a new `id`",
			"a trace to a new criterion goes in a later save, with the `id` the save printed",
			// Review 3, note 1: a sent list replaces, a left-out key keeps.
			"A `criteria`, `traces` or `remove_traces` list the file sends replaces that list of the current generation; a key the file leaves out keeps it",
			"so a later save that adds a trace sends every trace the earlier save added too",
			"Example file",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", place, want)
			}
		}
	}
	// The sentence that lists the content fields names neither context nor context_name.
	if i := strings.Index(save, "a user requirement takes"); i >= 0 {
		contentLine := save[i:]
		if j := strings.Index(contentLine, ". "); j >= 0 {
			contentLine = contentLine[:j]
		}
		if strings.Contains(contentLine, "context") {
			t.Errorf("the content fields in save --help name context or context_name: %q", contentLine)
		}
	}

	// The example passes the command's own check, and keeps the earlier save's trace beside the new one.
	example := proposalExample(t, proposalHelp(t, "save"))
	if err := validateProposalInput(example, "system", "save"); err != nil {
		t.Errorf("the help's example file fails the command's own check: %v", err)
	}
	traces, _ := example["traces"].([]any)
	if len(traces) < 2 {
		t.Errorf("the example of a later save must keep the earlier save's trace beside the new one: %v", example["traces"])
	}
	if _, has := example["criteria"]; !has {
		t.Errorf("the example of a later save must send its criteria, so none is retired: %v", example)
	}

	cancel := g1Folded(proposalHelp(t, "cancel"))
	for place, text := range map[string]string{"cancel --help": cancel, "the CLI reference's cancel section": cancelRef} {
		for _, field := range []string{"`proposal_id`", "`expected_generation`"} {
			if !strings.Contains(text, field) {
				t.Errorf("%s does not name %s", place, field)
			}
		}
	}

	// The example in the rendered reference is the help's, and passes the same check.
	if example := proposalExample(t, referenceSection(t, ref, "modernpath requirements proposal save")); validateProposalInput(example, "system", "save") != nil {
		t.Errorf("the CLI reference's example file fails the command's own check")
	}
	// The reference install wrote: the workspace's copy, where the module is checked out in it.
	installed, err := os.ReadFile("../../../../.modernpath/cli-reference.md")
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(installed) != ref {
		t.Errorf(".modernpath/cli-reference.md differs from the rendered reference; run modernpath install with the rebuilt CLI")
	}
}

// proposalRun runs requirements proposal <op> with `file` against a server
// that counts the requests it receives.
func proposalRun(t *testing.T, op, file string) (error, int64) {
	t.Helper()
	var requests int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requests, 1)
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":{"reason":"invalid_proposal_input","message":"refused by the test server"}}`))
	}))
	defer server.Close()
	c := newRequirementProposalCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	c.SetArgs([]string{op, standaloneRequirementID, "--kind", "system", "--file", "-", "--reason", "Prepare repair"})
	c.SetIn(strings.NewReader(file))
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	err := c.Execute()
	return err, atomic.LoadInt64(&requests)
}

// TestCase 9422120e-d8b6-4623-b429-8113b7b8ba43
func TestTCW8_9422120e_ProposalSaveAndCancelRefuseBeforeSending(t *testing.T) {
	base := `"expected_revision":7,"expected_generation":0`
	trace := `{"source_type":"system_requirement","source_id":"` + standaloneRequirementID + `","target_type":"source_file","target_id":"` + standaloneVersionID + `","link_kind":"implements"`
	for _, tc := range []struct {
		name, op, file string
		wants          []string
	}{
		{"an unknown top-level field in save", "save", `{` + base + `,"description":"x"}`,
			[]string{`unsupported proposal field "description"`, "save takes " + proposalSaveFields}},
		{"two unknown top-level fields name the first in order", "save", `{` + base + `,"zeta":1,"alpha":2}`,
			[]string{`unsupported proposal field "alpha"`, "save takes " + proposalSaveFields}},
		{"an unknown top-level field in cancel", "cancel", `{"proposal_id":"` + standaloneProposalID + `","expected_generation":1,"expected_revision":7}`,
			[]string{`unsupported proposal field "expected_revision"`, "cancel takes proposal_id and expected_generation"}},
		{"two field names in one key in save", "save", `{` + base + `,"expected_revision expected_generation":7}`,
			[]string{`unsupported proposal field "expected_revision expected_generation"`, "save takes " + proposalSaveFields}},
		{"content and criteria in one key in save", "save", `{` + base + `,"content criteria":{"title":"T"}}`,
			[]string{`unsupported proposal field "content criteria"`, "save takes " + proposalSaveFields}},
		{"two field names in one key in cancel", "cancel", `{"proposal_id":"` + standaloneProposalID + `","expected_generation":1,"proposal_id expected_generation":1}`,
			[]string{`unsupported proposal field "proposal_id expected_generation"`, "cancel takes proposal_id and expected_generation"}},
		{"context in content", "save", `{` + base + `,"content":{"title":"T","context":"BILL"}}`,
			[]string{`content field "context"`, "requirements set-context"}},
		{"a null context in content", "save", `{` + base + `,"content":{"context":null}}`,
			[]string{`content field "context"`, "requirements set-context"}},
		{"context_name in content", "save", `{` + base + `,"content":{"context_name":"Billing"}}`,
			[]string{`content field "context_name"`, "requirements set-context"}},
		{"repository_key in a trace", "save", `{` + base + `,"traces":[` + trace + `,"repository_key":"app"}]}`,
			[]string{`trace field "repository_key"`, "reverse-engineer record"}},
		{"path in a trace", "save", `{` + base + `,"traces":[` + trace + `,"path":"lib/app.ex"}]}`,
			[]string{`trace field "path"`, "reverse-engineer record"}},
		{"revision in a trace", "save", `{` + base + `,"traces":[` + trace + `,"revision":"abc123"}]}`,
			[]string{`trace field "revision"`, "reverse-engineer record"}},
		{"a null revision in a trace", "save", `{` + base + `,"traces":[` + trace + `,"revision":null}]}`,
			[]string{`trace field "revision"`, "reverse-engineer record"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err, requests := proposalRun(t, tc.op, tc.file)
			if err == nil {
				t.Fatalf("the file was accepted: %s", tc.file)
			}
			if requests != 0 {
				t.Errorf("%d requests were sent before the refusal %v", requests, err)
			}
			for _, want := range tc.wants {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the refusal %q does not say %q", err.Error(), want)
				}
			}
			if strings.Contains(err.Error(), "refused by the test server") {
				t.Errorf("the refusal came from the server: %v", err)
			}
		})
	}
	// A file without them reaches the server (the counter counts).
	if _, requests := proposalRun(t, "save", `{`+base+`,"content":{"title":"T"},"traces":[`+trace+`}]}`); requests != 1 {
		t.Errorf("a valid file sent %d requests, want 1", requests)
	}
}

// TestCase a9f57569-32da-40ed-afc5-5ef0a8eaa543
func TestTCW9_a9f57569_RefusedCompletionSentenceAndGlossaryRows(t *testing.T) {
	sentence := sr5511Hint
	for _, file := range []string{
		`{"work_status":"DONE"}`,
		`{"work_status":"DONE","proposal_id":"` + standaloneProposalID + `","proposal_generation":2,"no_user_requirement_reason":"Internal repair"}`,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-request-id", "req-1")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"reason": "attributable_decision_required"}})
		}))
		c := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		c.SetArgs([]string{standaloneRequirementID, "--kind", "system", "--file", "-", "--reason", "Approved"})
		c.SetIn(strings.NewReader(file))
		var out bytes.Buffer
		c.SetOut(&out)
		c.SetErr(&out)
		err := c.Execute()
		server.Close()
		if err == nil {
			t.Fatalf("the refused update returned no error for %s", file)
		}
		text := err.Error()
		code := strings.Index(text, "attributable_decision_required")
		at := strings.Index(text, sentence)
		if code < 0 || at < 0 || at < code {
			t.Errorf("the refusal must print the sentence after the code: %q", text)
		}
	}

	loop := renderedLoop()
	for _, row := range []struct {
		key, origin string
		cause       []string
	}{
		{"attributable_decision_required", "server 403", []string{"USER:"}},
		{"completion_not_ready` with `reason: user_outcome_required", "server 409", []string{"user requirement scenario"}},
		{"completion_not_ready` with `reason: implementation_trace_required", "server 409", []string{"implements"}},
		// Review 3, note 3: the cause as the server decides it.
		{"completion_not_ready` with `reason: missing_criterion_evidence", "server 409", []string{"no current test result linked to the criterion and to a test that verifies it"}},
		{"proposal_stale", "server 409", []string{"cancelled", "applied", "revision"}},
		{"invalid_proposal_input", "server 422", []string{"requirements proposal save"}},
		{"invalid_proposal_trace", "server 422", []string{"bare code"}},
	} {
		cells := g1GlossaryCells(loop, row.key)
		if len(cells) != 4 {
			t.Errorf("the refusal glossary has no four-cell row keyed %q: %q", row.key, cells)
			continue
		}
		if !strings.HasPrefix(cells[1], row.origin) || strings.TrimSpace(cells[2]) == "" || strings.TrimSpace(cells[3]) == "" {
			t.Errorf("the %q row must give origin %s, the cause and what clears it: %q", row.key, row.origin, cells)
		}
		for _, want := range row.cause {
			if !strings.Contains(g3Plain(cells[2]), want) {
				t.Errorf("the cause of the %q row does not say %q: %q", row.key, want, cells[2])
			}
		}
	}
	stale := g3Plain(strings.Join(g1GlossaryCells(loop, "proposal_stale"), " | "))
	for _, want := range []string{"requirements proposal get", "not_found", "read the requirement again"} {
		if !strings.Contains(stale, want) {
			t.Errorf("the proposal_stale row does not say %q: %s", want, stale)
		}
	}
}

// The completion hint of Epic 648 (SR-5511): the person's words once, and what an older server needs.
const sr5511Hint = `work_status DONE needs --reason "USER:<the person's words>"; an older server also needs the same words as "source" in the file`

// TestCase 69b25030-c0a6-4934-81c2-f3d54d0bb154 (SR-5511, criterion 8c16724c)
func TestSR5511RefusedCompletionHintAndLocalSourceCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"reason": "attributable_decision_required"}})
	}))
	defer server.Close()
	run := func(file, reason string) error {
		c := newRequirementUpdateCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
		c.SetArgs([]string{standaloneRequirementID, "--kind", "system", "--file", "-", "--reason", reason})
		c.SetIn(strings.NewReader(file))
		var out bytes.Buffer
		c.SetOut(&out)
		c.SetErr(&out)
		return c.Execute()
	}
	for _, reason := range []string{"Accept the change", "USER:", "USER:   "} {
		err := run(`{"work_status":"DONE"}`, reason)
		if err == nil || !strings.Contains(err.Error(), "attributable_decision_required") || !strings.Contains(err.Error(), sr5511Hint) {
			t.Errorf("reason %q: the refusal must name the code and the hint: %v", reason, err)
		}
	}
	err := run(`{"work_status":"DONE","source":"AGENT:x"}`, "USER:2026-12-30: done")
	if err == nil || !strings.Contains(err.Error(), "source must name a USER decision") {
		t.Errorf("AGENT:x must be refused locally as today: %v", err)
	}
}
