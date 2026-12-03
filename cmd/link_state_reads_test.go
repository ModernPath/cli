package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Epic 554 (SR-5141 criterion 22c606a4): the reads that carry a requirement's
// link state. `requirements get` prints `link_state` and accepts it in
// --fields with the default fields unchanged; `epics gates check` prints the
// constraint_review blocker with its causes and exits nonzero through the
// renderer it already has; `traces list` names governed_by in its help.

func linkStateDetailServer(t *testing.T, linkState string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compliance/requirements/by-ref/SR-5139-0" {
			t.Errorf("request path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":{"entity":{"id":"11111111-1111-4111-8111-111111111111","system_id":4,"title":"The store","work_status":"PROPOSED"},"display_id":"SR-5139-0","criteria":[],"traces_from":[],"traces_to":[],"link_state":` + linkState + `}}`))
	}))
}

func runRequirementGet(t *testing.T, server *httptest.Server, args ...string) (string, error) {
	t.Helper()
	root := newRequirementGetCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
	root.SetArgs(args)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	err := root.Execute()
	return out.String(), err
}

// TestCase 16a6687d-9068-45ad-b867-f16bc6b61580
// TestCase 66d161d2-5ac9-46e1-a5b8-f0fa6f5d53ef (Epic 557: the marks)
func TestRequirementGetPrintsTheLinkStateOnRequest_66d161d2_6512b8a0(t *testing.T) {
	// Epic 557 (SR-5193 criterion 475806fb; UR-978 scenario 6512b8a0): each link carries its mark after the kind.
	person := `{"by":{"id":4,"name":"Ivan Stankevichus"},"at":"2026-12-03T10:00:00Z","commit":"0123456789abcdef0123456789abcdef01234567","words":"USER:2026-12-03: I read the controllers"}`
	agent := `{"slug":"claude-code","model":"claude-fable-5-1","confidence":"high","at":"2026-12-03T09:00:00Z","commit":"0123456789abcdef0123456789abcdef01234567","files":[],"rationale":"r","by":{"id":4,"name":"Ivan Stankevichus"}}`
	approved := `{"state":"approved","approved_at":"2026-11-30T09:30:00Z","approved_by":{"id":4,"name":"Ivan Stankevichus"},"reason":"USER:2026-11-30: the links hold","causes":[],"notes":[],"links":[{"constraint":"EC-7","title":"Core, not Repo","revision":2,"evidence_kind":"test","criteria":["a"],"trace_status":"active","evidence":{"mark":"met_by_test","criteria":[{"id":"a","state":"pass"}]}},{"constraint":"EC-9","title":"Traces","revision":1,"evidence_kind":"attestation","criteria":[],"trace_status":"active","evidence":{"mark":"attested","person":` + person + `,"agent":` + agent + `}}],"proposals":[]}`
	withLinks := func(links string) string {
		return `{"state":"approved","approved_at":"2026-11-30T09:30:00Z","approved_by":{"id":4,"name":"Ivan Stankevichus"},"reason":"USER:x","causes":[],"notes":[],"links":[` + links + `],"proposals":[]}`
	}
	for _, tc := range []struct{ linkState, want string }{
		{approved, "link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-7 rev 2 (test · Met by test) · governed by EC-9 rev 1 (attestation · Attested by Ivan Stankevichus on 2026-12-03 · agent claude-code (high))\n"},
		{withLinks(`{"constraint":"EC-28","revision":1,"evidence_kind":"test","criteria":["a","b"],"trace_status":"active","evidence":{"mark":"no_evidence","criteria":[{"id":"a","state":"pass"},{"id":"b","state":"missing"}]}}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-28 rev 1 (test · No evidence yet: 1 pass, 1 missing)\n"},
		{withLinks(`{"constraint":"EC-28","revision":1,"evidence_kind":"test","criteria":[],"trace_status":"active","evidence":{"mark":"no_evidence","criteria":[],"note":"no_criteria"}}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-28 rev 1 (test · No evidence yet: no criteria named)\n"},
		{withLinks(`{"constraint":"EC-9","revision":1,"evidence_kind":"attestation","criteria":[],"trace_status":"active","evidence":{"mark":"attested","person":null,"agent":` + agent + `}}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-9 rev 1 (attestation · Attested by agent claude-code (high) on 2026-12-03)\n"},
		{withLinks(`{"constraint":"EC-9","revision":1,"evidence_kind":"attestation","criteria":[],"trace_status":"active","evidence":{"mark":"no_evidence","person":null,"agent":null}}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-9 rev 1 (attestation · No evidence yet)\n"},
		{withLinks(`{"constraint":"EC-12","revision":1,"evidence_kind":"measurement","criteria":[],"trace_status":"active","evidence":{"mark":"measured","measurement":{"value":120,"unit":"ms","target":"at most 200 ms","at":"2026-12-03T09:00:00Z","by":{"id":4,"name":"Ivan Stankevichus"},"agent":"claude-code","commit":null,"files":["bench.txt"]}}}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-12 rev 1 (measurement · Measured 120 ms against at most 200 ms)\n"},
		{withLinks(`{"constraint":"EC-12","revision":1,"evidence_kind":"measurement","criteria":[],"trace_status":"active","evidence":{"mark":"no_evidence","measurement":null}}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-12 rev 1 (measurement · No evidence yet)\n"},
		// A link served without evidence (an older server) keeps the Epic 554 form.
		{withLinks(`{"constraint":"EC-7","revision":2,"evidence_kind":"test","criteria":[],"trace_status":"active"}`),
			"link_state: Approved on 2026-11-30 by Ivan Stankevichus · governed by EC-7 rev 2 (test)\n"},
		{`{"state":"outdated","approved_at":"2026-11-30T09:30:00Z","approved_by":{"id":4,"name":"Ivan Stankevichus"},"reason":"USER:x","causes":["text_changed","constraint_accepted:EC-29","constraint_revised:EC-7"],"notes":[],"links":[{"constraint":"EC-7","revision":2,"evidence_kind":"test","criteria":[],"trace_status":"active"}],"proposals":[]}`,
			"link_state: Outdated · text changed since approval, EC-29 accepted since approval, EC-7 revised since approval · governed by EC-7 rev 2 (test)\n"},
		{`{"state":"proposed","approved_at":null,"approved_by":null,"reason":null,"causes":[],"notes":[],"links":[],"proposals":[{"constraint":"EC-9","revision":1,"reason":"r","evidence_kind":"attestation"},{"constraint":"EC-7","revision":2,"reason":"r","evidence_kind":"test"}]}`,
			"link_state: Review proposed · 2 proposals\n"},
		{`{"state":"never_run","approved_at":null,"approved_by":null,"reason":null,"causes":[],"notes":[],"links":[],"proposals":[]}`, "link_state: Never reviewed\n"},
		{`null`, "link_state: —\n"},
	} {
		server := linkStateDetailServer(t, tc.linkState)
		out, err := runRequirementGet(t, server, "SR-5139-0", "--fields", "link_state")
		server.Close()
		if err != nil {
			t.Fatalf("--fields link_state: %v\n%s", err, out)
		}
		if !strings.Contains(out, tc.want) {
			t.Errorf("text output lacks %q:\n%s", tc.want, out)
		}
	}

	// --json passes the link state through as served.
	server := linkStateDetailServer(t, approved)
	defer server.Close()
	out, err := runRequirementGet(t, server, "SR-5139-0", "--fields", "link_state", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(out), &record); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	state, _ := record["link_state"].(map[string]any)
	if state["state"] != "approved" {
		t.Fatalf("--json link_state = %#v", record["link_state"])
	}

	// The default fields are unchanged: link_state is read only on request or with --full.
	out, err = runRequirementGet(t, server, "SR-5139-0", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "link_state") {
		t.Fatalf("the default fields must not carry link_state:\n%s", out)
	}
	out, err = runRequirementGet(t, server, "SR-5139-0", "--full", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"link_state"`) {
		t.Fatalf("--full must carry link_state:\n%s", out)
	}
}

// TestCase 16a6687d-9068-45ad-b867-f16bc6b61580
func TestEpicGatesCheckPrintsTheConstraintReviewBlockerWithItsCauses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"ready":false,"skills":["rdd-plan"],"blockers":[
			{"code":"constraint_review","entity_id":null,"message":"Approve each requirement's link state against the System's Active Engineering Constraints before the plan is ready.","causes":["SR-5139: never reviewed","SR-5140: review awaits approval","UR-956: text changed since approval","SR-5141: EC-29 accepted since approval","SR-5142: EC-7 revised since approval"]}]}}`))
	}))
	defer server.Close()
	run := func(args ...string) string {
		t.Helper()
		command := newEpicGatesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 105), nil })
		command.SetArgs(append([]string{"check", "554", "--phase", "plan-ready", "--git-sha", strings.Repeat("a", 40)}, args...))
		var out bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&bytes.Buffer{})
		command.SilenceUsage = true
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "unresolved plan-ready conditions") {
			t.Fatalf("a gate blocked by constraint_review must exit nonzero with its phase: %v", err)
		}
		return out.String()
	}
	text := run()
	want := "- constraint_review: Approve each requirement's link state against the System's Active Engineering Constraints before the plan is ready.\n  causes: SR-5139: never reviewed, SR-5140: review awaits approval, UR-956: text changed since approval, SR-5141: EC-29 accepted since approval, SR-5142: EC-7 revised since approval\n"
	if !strings.Contains(text, want) {
		t.Fatalf("the text does not name the blocker with each requirement and its cause:\n%s", text)
	}
	var report struct {
		Blockers []map[string]any `json:"blockers"`
	}
	machine := run("--json")
	if err := json.Unmarshal([]byte(machine), &report); err != nil || len(report.Blockers) != 1 {
		t.Fatalf("json output: %s %v", machine, err)
	}
	causes, _ := json.Marshal(report.Blockers[0]["causes"])
	if report.Blockers[0]["code"] != "constraint_review" || string(causes) != `["SR-5139: never reviewed","SR-5140: review awaits approval","UR-956: text changed since approval","SR-5141: EC-29 accepted since approval","SR-5142: EC-7 revised since approval"]` {
		t.Fatalf("--json must pass the blocker and its causes through as served: %s", machine)
	}
}

// TestCase 16a6687d-9068-45ad-b867-f16bc6b61580
func TestTraceListHelpNamesGovernedByAndKeepsTheRevisionOutOfEntityTypes(t *testing.T) {
	command := newTraceListCommand(neverLoad(t))
	long := strings.Join(strings.Fields(command.Long), " ")
	for _, want := range []string{
		"or governed_by, the trace from a requirement to the revision of an Engineering Constraint it is held to",
		"a governed_by trace is stale when its constraint is deactivated",
		"only a person's link-state approval (constraints link approve) writes a governed_by trace",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("the traces list help does not say %q:\n%s", want, long)
		}
	}
	relation := command.Flags().Lookup("relation")
	if relation == nil || !strings.Contains(relation.Usage, "governed_by") {
		t.Errorf("--relation help does not name governed_by: %#v", relation)
	}
	entityType := command.Flags().Lookup("entity-type")
	if entityType == nil || strings.Contains(entityType.Usage, "engineering_constraint_revision") {
		t.Errorf("--entity-type must not list the revision, a target type only: %#v", entityType)
	}
	command.SetArgs([]string{"--entity-type", "engineering_constraint_revision"})
	command.SetOut(&bytes.Buffer{})
	command.SetErr(&bytes.Buffer{})
	if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "unsupported --entity-type") {
		t.Errorf("the revision type must be refused as an --entity-type: %v", err)
	}
}
