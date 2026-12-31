package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// Epic 554 (SR-5141 criterion 09c20bdf): `constraints review record`,
// `constraints review show` and `constraints link approve` against the
// httptest store of constraints_test.go. The file and the reason are checked
// before the workspace loads (neverLoad); the request paths and bodies are the
// HTTP contract of the Epic's constraint-review routes; the receipts print the
// Epic, each requirement's ref and link state, or the review's counts.

const (
	reviewEpicPath        = "/api/v1/systems/4/epics/554/constraint-review"
	reviewRequirementPath = "/api/v1/systems/4/requirements/system/SR-5139/constraint-review"
)

const validReviewFile = `{"requirements":[{"ref":"SR-5139","proposals":[{"constraint":"EC-7","reason":"the store writes the traces","evidence_kind":"test"}],"judged":["EC-7","EC-9"]}],"gaps":[{"constraint":"EC-12","note":"no requirement carries it"}]}`

const validApproveFile = `{"requirements":[{"ref":"SR-5139","links":[{"constraint":"EC-7","evidence_kind":"test","criteria":["22222222-2222-4222-8222-222222222222"]}]},{"ref":"SR-5140","links":[]}]}`

func reviewCounts(requirements, proposals, gaps, awaiting int) map[string]any {
	return map[string]any{"requirements": requirements, "proposals": proposals, "gaps": gaps, "awaiting_approval": awaiting}
}

func constraintReviewRecord(scope map[string]any, counts map[string]any) map[string]any {
	return map[string]any{
		"id": "33333333-3333-4333-8333-333333333333", "scope": scope,
		"recorded_at": "2026-11-30T10:00:00Z", "recorded_by": map[string]any{"id": 4, "name": "Ivan Stankevichus"},
		"actor":            map[string]any{"kind": "agent", "agent_slug": "rdd-plan"},
		"active_revisions": []any{map[string]any{"constraint": "EC-7", "revision": 2}},
		"requirements": []any{map[string]any{"ref": "SR-5139", "kind": "system_requirement", "id": "11111111-1111-4111-8111-111111111111", "title": "The store",
			"judged": []any{"EC-7", "EC-9"}, "proposals": []any{map[string]any{"constraint": "EC-7", "title": "Core, not Repo", "revision": 2, "reason": "the store writes the traces", "evidence_kind": "test"}}}},
		"gaps":   []any{map[string]any{"constraint": "EC-12", "title": "Logs are JSON", "revision": 1, "note": "no requirement carries it"}},
		"counts": counts,
	}
}

func linkStateRow(ref, kind, state string, links, proposals int, causes ...string) map[string]any {
	linkRows := make([]any, 0, links)
	for i := 0; i < links; i++ {
		// Epic 557: a served link carries its derived evidence; a test-kind link approved with no criteria reads No evidence yet.
		linkRows = append(linkRows, map[string]any{"constraint": "EC-7", "title": "Core, not Repo", "revision": 2, "evidence_kind": "test", "criteria": []any{}, "trace_status": "active",
			"evidence": map[string]any{"mark": "no_evidence", "criteria": []any{}, "note": "no_criteria"}})
	}
	proposalRows := make([]any, 0, proposals)
	for i := 0; i < proposals; i++ {
		proposalRows = append(proposalRows, map[string]any{"constraint": "EC-9", "title": "Traces", "revision": 1, "reason": "r", "evidence_kind": "attestation"})
	}
	causeRows := make([]any, 0, len(causes))
	for _, cause := range causes {
		causeRows = append(causeRows, cause)
	}
	linkState := map[string]any{"state": state, "approved_at": nil, "approved_by": nil, "reason": nil, "causes": causeRows, "notes": []any{}, "links": linkRows, "proposals": proposalRows}
	if state == "approved" || state == "outdated" {
		linkState["approved_at"] = "2026-11-30T09:30:00Z"
		linkState["approved_by"] = map[string]any{"id": 4, "name": "Ivan Stankevichus"}
		linkState["reason"] = "USER:2026-11-30: the links hold"
	}
	return map[string]any{"ref": ref, "kind": kind, "id": "11111111-1111-4111-8111-111111111111", "title": "t", "link_state": linkState}
}

func dataJSON(data map[string]any) string {
	blob, _ := json.Marshal(map[string]any{"data": data})
	return string(blob)
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsReviewRecordRefusesAnInvalidFileBeforeLoading(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`[]`, "JSON object"},
		{`{}`, `"requirements"`},
		{`{"requirements":{}}`, `"requirements"`},
		{`{"requirements":[{"proposals":[],"judged":[]}]}`, `"ref"`},
		{`{"requirements":[{"ref":"SR-5139","proposals":{},"judged":[]}]}`, `"proposals"`},
		{`{"requirements":[{"ref":"SR-5139","proposals":[],"judged":"EC-7"}]}`, `"judged"`},
		{`{"requirements":[{"ref":"SR-5139","proposals":[{"constraint":"EC-7","reason":"r"}],"judged":[]}]}`, `"evidence_kind"`},
		{`{"requirements":[{"ref":"SR-5139","proposals":[{"constraint":"EC-7","reason":"r","evidence_kind":"review"}],"judged":[]}]}`, "test, attestation or measurement"},
		{`{"requirements":[{"ref":"SR-5139","proposals":[{"reason":"r","evidence_kind":"test"}],"judged":[]}]}`, `"constraint"`},
		{`{"requirements":[{"ref":"SR-5139","proposals":[{"constraint":"EC-7","evidence_kind":"test"}],"judged":[]}]}`, `"reason"`},
		{`{"requirements":[],"gaps":[{"note":"n"}]}`, `"constraint"`},
		{`{"requirements":[],"gaps":{}}`, `"gaps"`},
		{`{"requirements":[],"actor":{"kind":"agent"}}`, `unsupported constraint review field "actor"`},
		{`{"requirements":[],"reason":"USER:x"}`, `unsupported constraint review field "reason"`},
	} {
		_, err := runConstraints(t, neverLoad(t), tc.input, "review", "record", "554", "--file", "-")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("review record with %s: error = %v; want %q", tc.input, err, tc.want)
		}
	}
	if _, err := runConstraints(t, neverLoad(t), validReviewFile, "review", "record", "x", "--file", "-"); err == nil || !strings.Contains(err.Error(), "positive integer") {
		t.Errorf("review record with a bad Epic id: error = %v", err)
	}
	if _, err := runConstraints(t, neverLoad(t), validReviewFile, "review", "record", "554", "--file", "-", "--requirement", "nope"); err == nil || !strings.Contains(err.Error(), "UR-<number>") {
		t.Errorf("review record with a bad --requirement: error = %v", err)
	}
	two := `{"requirements":[{"ref":"SR-5139","proposals":[],"judged":[]},{"ref":"SR-5140","proposals":[],"judged":[]}]}`
	if _, err := runConstraints(t, neverLoad(t), two, "review", "record", "554", "--file", "-", "--requirement", "SR-5139"); err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Errorf("review record --requirement with two entries: error = %v", err)
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsReviewRecordPostsTheFileAndPrintsTheReceipt(t *testing.T) {
	var calls []constraintCall
	review := constraintReviewRecord(map[string]any{"kind": "epic", "id": 554}, reviewCounts(6, 9, 2, 6))
	server := constraintServer(t, 201, dataJSON(map[string]any{"review": review}), &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	out, err := runConstraints(t, load, validReviewFile, "review", "record", "554", "--file", "-")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Epic 554 · constraint review recorded · 6 requirements · 9 proposals · 2 gaps · 6 await approval\n" {
		t.Fatalf("text receipt = %q", out)
	}
	if len(calls) != 1 || calls[0].method != "POST" || calls[0].path != reviewEpicPath {
		t.Fatalf("calls = %#v", calls)
	}
	body := calls[0].body
	requirements, _ := body["requirements"].([]any)
	gaps, _ := body["gaps"].([]any)
	if len(requirements) != 1 || len(gaps) != 1 {
		t.Fatalf("record body = %#v", body)
	}
	entry, _ := requirements[0].(map[string]any)
	proposals, _ := entry["proposals"].([]any)
	proposal, _ := proposals[0].(map[string]any)
	if entry["ref"] != "SR-5139" || proposal["constraint"] != "EC-7" || proposal["evidence_kind"] != "test" {
		t.Fatalf("record body requirements = %#v", requirements)
	}
	if _, has := body["actor"]; has {
		t.Fatalf("record without --agent sent an actor: %#v", body)
	}

	// --agent rides the body as the actor; --json prints the review as served.
	calls = nil
	out, err = runConstraints(t, load, validReviewFile, "review", "record", "554", "--file", "-", "--agent", "rdd-plan", "--json")
	if err != nil {
		t.Fatal(err)
	}
	actor, _ := calls[0].body["actor"].(map[string]any)
	if actor["kind"] != "agent" || actor["agent_slug"] != "rdd-plan" {
		t.Fatalf("actor = %#v", calls[0].body["actor"])
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil || printed["id"] != "33333333-3333-4333-8333-333333333333" || printed["counts"] == nil {
		t.Fatalf("--json receipt = %s (%v)", out, err)
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsReviewRecordForOneRequirementPostsToItsRoute(t *testing.T) {
	for _, tc := range []struct{ ref, path, receipt string }{
		{"SR-5139", reviewRequirementPath, "SR-5139 · constraint review recorded · 1 requirement · 1 proposal · 0 gaps · 1 awaits approval\n"},
		{"UR-956-0", "/api/v1/systems/4/requirements/user/UR-956-0/constraint-review", "UR-956-0 · constraint review recorded · 1 requirement · 1 proposal · 0 gaps · 1 awaits approval\n"},
	} {
		var calls []constraintCall
		review := constraintReviewRecord(map[string]any{"kind": "system_requirement", "id": "11111111-1111-4111-8111-111111111111", "ref": tc.ref}, reviewCounts(1, 1, 0, 1))
		server := constraintServer(t, 201, dataJSON(map[string]any{"review": review}), &calls)
		load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }
		file := `{"requirements":[{"ref":"` + tc.ref + `","proposals":[{"constraint":"EC-7","reason":"r","evidence_kind":"test"}],"judged":["EC-7"]}]}`
		out, err := runConstraints(t, load, file, "review", "record", "554", "--file", "-", "--requirement", tc.ref)
		server.Close()
		if err != nil {
			t.Fatal(err)
		}
		if out != tc.receipt {
			t.Errorf("receipt = %q", out)
		}
		if len(calls) != 1 || calls[0].method != "POST" || calls[0].path != tc.path {
			t.Errorf("calls = %#v", calls)
		}
		if requirements, _ := calls[0].body["requirements"].([]any); len(requirements) != 1 {
			t.Errorf("the single-requirement body must hold that one entry: %#v", calls[0].body)
		}
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsReviewShowPrintsEachRequirementsLinkState(t *testing.T) {
	rows := []any{
		linkStateRow("UR-956", "user_requirement", "outdated", 1, 0, "text_changed", "constraint_accepted:EC-29"),
		linkStateRow("SR-5139", "system_requirement", "proposed", 0, 2),
		linkStateRow("SR-5140", "system_requirement", "approved", 2, 0),
		linkStateRow("SR-5141", "system_requirement", "never_run", 0, 0),
	}
	review := constraintReviewRecord(map[string]any{"kind": "epic", "id": 554}, reviewCounts(6, 9, 2, 6))
	var calls []constraintCall
	server := constraintServer(t, 200, dataJSON(map[string]any{"review": review, "link_states": rows, "active_constraints": 3, "rulebooks": map[string]string{"EC-7": "Platform"}}), &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	out, err := runConstraints(t, load, "", "review", "show", "554")
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].method != "GET" || calls[0].path != reviewEpicPath || calls[0].hasBody {
		t.Fatalf("calls = %#v", calls)
	}
	for _, want := range []string{
		"Epic 554 · constraint review recorded 2026-11-30T10:00:00Z by Ivan Stankevichus\n",
		"UR-956  Outdated  text changed since approval, EC-29 accepted since approval  1 link\n  EC-7 rev 2  test  No evidence yet: no criteria named\nSR-5139",
		"SR-5139  Review proposed  2 proposals\nSR-5140",
		"SR-5140  Approved on 2026-11-30 by Ivan Stankevichus  2 links\n  EC-7 rev 2  test  No evidence yet: no criteria named\n  EC-7 rev 2  test  No evidence yet: no criteria named\nSR-5141",
		"SR-5141  Never reviewed\n",
		"gaps:\n  EC-12 rev 1  no requirement carries it\n",
		"6 requirements · 9 proposals · 2 gaps · 6 await approval · 3 active constraints\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("show output lacks %q:\n%s", want, out)
		}
	}

	// --json prints the answer as served, link states included.
	out, err = runConstraints(t, load, "", "review", "show", "554", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	if states, _ := printed["link_states"].([]any); len(states) != 4 || printed["review"] == nil {
		t.Fatalf("--json output = %s", out)
	}

	// One requirement reads its own route.
	calls = nil
	if _, err := runConstraints(t, load, "", "review", "show", "554", "--requirement", "SR-5139"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].method != "GET" || calls[0].path != reviewRequirementPath {
		t.Fatalf("calls = %#v", calls)
	}
}

// SR-5326 criterion 20d1ba69: an Epic filter preserves totals and gaps and only serves the selected requirement.
func TestConstraintsReviewShowFiltersEpicRequirement(t *testing.T) {
	selected := linkStateRow("SR-5139", "system_requirement", "proposed", 0, 2)
	other := linkStateRow("SR-5140", "system_requirement", "approved", 2, 0)
	other["id"] = "22222222-2222-4222-8222-222222222222"
	review := constraintReviewRecord(map[string]any{"kind": "epic", "id": 554}, reviewCounts(6, 9, 2, 6))
	historicReview := constraintReviewRecord(map[string]any{"kind": "epic", "id": 554}, reviewCounts(2, 3, 0, 2))
	historicReview["requirements"] = []any{other}
	filteredHistoricReview := constraintReviewRecord(map[string]any{"kind": "epic", "id": 554}, reviewCounts(2, 3, 0, 2))
	filteredHistoricReview["requirements"] = []any{}

	for _, tc := range []struct {
		name   string
		rows   []any
		review map[string]any
		refuse bool
	}{
		{name: "filtered", rows: []any{selected}, review: review},
		{name: "no review", rows: []any{selected}},
		{name: "selected requirement has no recorded entry", rows: []any{selected}, review: filteredHistoricReview},
		{name: "unfiltered link states", rows: []any{selected, other}, review: review, refuse: true},
		{name: "wrong link state", rows: []any{other}, review: review, refuse: true},
		{name: "no selected link state", rows: []any{}, review: review, refuse: true},
		{name: "unfiltered historic review", rows: []any{selected}, review: historicReview, refuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []constraintCall
			server := constraintServer(t, 200, dataJSON(map[string]any{
				"review": tc.review, "link_states": tc.rows, "active_constraints": 3,
				"rulebooks": map[string]string{"EC-7": "Platform"},
			}), &calls)
			defer server.Close()
			load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }
			args := []string{"review", "show", "554", "--filter-requirement", " sr-5139 "}

			for _, machine := range []bool{false, true} {
				calls = nil
				command := args
				if machine {
					command = append(command, "--json")
				}
				cmd := newConstraintsCommand(load)
				cmd.SilenceUsage = true
				cmd.SilenceErrors = true
				cmd.SetArgs(command)
				var stdout bytes.Buffer
				cmd.SetOut(&stdout)
				err := cmd.Execute()
				out := stdout.String()
				if len(calls) != 1 || calls[0].path != reviewEpicPath+"?requirement=SR-5139" {
					t.Fatalf("calls = %#v", calls)
				}
				if tc.refuse {
					if err == nil || !strings.Contains(err.Error(), "--filter-requirement SR-5139") || out != "" {
						t.Fatalf("expected a filter refusal and empty output, got %v and %q", err, out)
					}
					continue
				}
				if err != nil || !strings.Contains(out, "SR-5139") || !strings.Contains(out, "Platform") {
					t.Fatalf("filtered review: %v %q", err, out)
				}
				if !machine && tc.review != nil && (!strings.Contains(out, "Epic totals") || !strings.Contains(out, "no requirement carries it")) {
					t.Fatalf("filtered review lacks Epic totals or gaps: %q", out)
				}
			}
		})
	}

	for _, extra := range [][]string{{"--filter-requirement", "SR-1", "--requirement", "SR-1"}, {"--filter-requirement", "SR-1-0"}, {"--filter-requirement", ""}} {
		if _, err := runConstraints(t, neverLoad(t), "", append([]string{"review", "show", "554"}, extra...)...); err == nil {
			t.Fatal(extra)
		}
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsReviewShowWithoutAReviewStillPrintsTheLinkStates(t *testing.T) {
	rows := []any{linkStateRow("SR-5139", "system_requirement", "never_run", 0, 0)}
	var calls []constraintCall
	server := constraintServer(t, 200, dataJSON(map[string]any{"review": nil, "link_states": rows, "active_constraints": 1}), &calls)
	defer server.Close()
	out, err := runConstraints(t, func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }, "", "review", "show", "554")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Epic 554 · no constraint review\n") || !strings.Contains(out, "SR-5139  Never reviewed\n") {
		t.Fatalf("show output without a review = %q", out)
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsLinkApproveRefusesANonUserReasonOrAnInvalidFileLocally(t *testing.T) {
	for _, args := range [][]string{
		{"link", "approve", "554", "--file", "-"},
		{"link", "approve", "554", "--file", "-", "--reason", ""},
		{"link", "approve", "554", "--file", "-", "--reason", "   "},
		{"link", "approve", "554", "--file", "-", "--reason", "USER:"},
		{"link", "approve", "554", "--file", "-", "--reason", "USER:   "},
		{"link", "approve", "554", "--file", "-", "--reason", "approved by Ivan"},
		{"link", "approve", "554", "--file", "-", "--reason", "user: lower case"},
	} {
		_, err := runConstraints(t, neverLoad(t), validApproveFile, args...)
		if err == nil || err.Error() != "--reason must be the human's decision beginning USER:" {
			t.Errorf("%v: error = %v", args, err)
		}
	}
	reason := "USER:2026-11-30: the links hold"
	for _, tc := range []struct{ input, want string }{
		{`{}`, `"requirements"`},
		{`{"requirements":[{"links":[]}]}`, `"ref"`},
		{`{"requirements":[{"ref":"SR-5139"}]}`, `"links"`},
		{`{"requirements":[{"ref":"SR-5139","links":{}}]}`, `"links"`},
		{`{"requirements":[{"ref":"SR-5139","links":[{"evidence_kind":"test"}]}]}`, `"constraint"`},
		{`{"requirements":[{"ref":"SR-5139","links":[{"constraint":"EC-7"}]}]}`, `"evidence_kind"`},
		{`{"requirements":[{"ref":"SR-5139","links":[{"constraint":"EC-7","evidence_kind":"review"}]}]}`, "test, attestation or measurement"},
		{`{"requirements":[{"ref":"SR-5139","links":[{"constraint":"EC-7","evidence_kind":"test","criteria":"x"}]}]}`, `"criteria"`},
		{`{"requirements":[],"reason":"USER:x"}`, `unsupported link approval field "reason"`},
	} {
		_, err := runConstraints(t, neverLoad(t), tc.input, "link", "approve", "554", "--file", "-", "--reason", reason)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("link approve with %s: error = %v; want %q", tc.input, err, tc.want)
		}
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsLinkApprovePostsTheReasonAndPrintsTheStates(t *testing.T) {
	rows := []any{
		linkStateRow("SR-5139", "system_requirement", "approved", 2, 0),
		linkStateRow("SR-5140", "system_requirement", "approved", 0, 0),
	}
	var calls []constraintCall
	server := constraintServer(t, 200, dataJSON(map[string]any{"requirements": rows}), &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }
	reason := "USER:2026-11-30: the links hold"

	out, err := runConstraints(t, load, validApproveFile, "link", "approve", "554", "--file", "-", "--reason", reason, "--agent", "rdd-plan")
	if err != nil {
		t.Fatal(err)
	}
	if out != "SR-5139  Approved on 2026-11-30 by Ivan Stankevichus  2 links\nSR-5140  Approved on 2026-11-30 by Ivan Stankevichus  0 links\n" {
		t.Fatalf("approve receipt = %q", out)
	}
	if len(calls) != 1 || calls[0].method != "POST" || calls[0].path != reviewEpicPath+"/approve" {
		t.Fatalf("calls = %#v", calls)
	}
	body := calls[0].body
	requirements, _ := body["requirements"].([]any)
	actor, _ := body["actor"].(map[string]any)
	if body["reason"] != reason || len(requirements) != 2 || actor["agent_slug"] != "rdd-plan" {
		t.Fatalf("approve body = %#v", body)
	}
	first, _ := requirements[0].(map[string]any)
	links, _ := first["links"].([]any)
	link, _ := links[0].(map[string]any)
	if first["ref"] != "SR-5139" || link["constraint"] != "EC-7" || link["evidence_kind"] != "test" {
		t.Fatalf("approve body requirements = %#v", requirements)
	}

	// --json prints the approved rows as served.
	out, err = runConstraints(t, load, validApproveFile, "link", "approve", "554", "--file", "-", "--reason", reason, "--json")
	if err != nil {
		t.Fatal(err)
	}
	var printed []any
	if err := json.Unmarshal([]byte(out), &printed); err != nil || len(printed) != 2 {
		t.Fatalf("--json receipt = %s (%v)", out, err)
	}

	// One requirement approves through its own route with that one entry.
	calls = nil
	one := `{"requirements":[{"ref":"SR-5139","links":[]}]}`
	if _, err := runConstraints(t, load, one, "link", "approve", "554", "--file", "-", "--reason", reason, "--requirement", "SR-5139"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].path != reviewRequirementPath+"/approve" {
		t.Fatalf("calls = %#v", calls)
	}
}

// TestCase 93d47ed5-014d-4ac8-8ae0-0aa56392a50b
func TestConstraintsReviewCommandsPrintTheServersRefusal(t *testing.T) {
	reason := "USER:2026-11-30: the links hold"
	for _, tc := range []struct {
		args  []string
		stdin string
		code  string
	}{
		{[]string{"review", "record", "554", "--file", "-"}, validReviewFile, "epic_not_proposed"},
		{[]string{"review", "record", "554", "--file", "-"}, validReviewFile, "constraint_not_active"},
		{[]string{"review", "show", "554"}, "", "requirement_outside_plan"},
		{[]string{"link", "approve", "554", "--file", "-", "--reason", reason}, validApproveFile, "criterion_outside_requirement"},
	} {
		var calls []constraintCall
		server := constraintServer(t, 422, `{"error":{"code":"`+tc.code+`","message":"the server's words about `+tc.code+`"}}`, &calls)
		load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }
		_, err := runConstraints(t, load, tc.stdin, tc.args...)
		server.Close()
		if err == nil || !strings.Contains(err.Error(), "server 422") || !strings.Contains(err.Error(), "the server's words about "+tc.code) {
			t.Errorf("%v: error = %v", tc.args, err)
		}
	}
}

// Epic 557 (SR-5193 criterion 475806fb; UR-978 scenario 6512b8a0): under each
// approved or outdated requirement's line, `constraints review show` prints one
// indented line per link with its kind and mark words, the person first when
// both forms attested; --json prints the answer as served, evidence included.
// TestCase 66d161d2-5ac9-46e1-a5b8-f0fa6f5d53ef
func TestConstraintsReviewShowPrintsEachLinksMark_66d161d2_6512b8a0(t *testing.T) {
	attested := evidenceLink("EC-7", 2, "attestation", map[string]any{"mark": "attested", "person": personEvidence(), "agent": agentEvidence()})
	agentOnly := evidenceLink("EC-9", 1, "attestation", map[string]any{"mark": "attested", "person": nil, "agent": agentEvidence()})
	met := evidenceLink("EC-28", 1, "test", map[string]any{"mark": "met_by_test", "criteria": []any{map[string]any{"id": "a", "state": "pass"}, map[string]any{"id": "b", "state": "pass"}}})
	unmet := evidenceLink("EC-28", 1, "test", map[string]any{"mark": "no_evidence", "criteria": []any{map[string]any{"id": "a", "state": "pass"}, map[string]any{"id": "b", "state": "missing"}}})
	measured := evidenceLink("EC-12", 1, "measurement", map[string]any{"mark": "measured", "measurement": map[string]any{"value": 120, "unit": "ms", "target": "at most 200 ms", "at": "2026-12-03T09:00:00Z", "by": map[string]any{"id": 4, "name": "Ivan Stankevichus"}, "agent": "claude-code", "commit": attestCommit, "files": []any{}}})
	none := evidenceLink("EC-12", 1, "measurement", map[string]any{"mark": "no_evidence", "measurement": nil})
	rows := []any{
		attestRow("SR-5139", attested, met),
		attestRow("SR-5140", agentOnly, unmet),
		attestRow("SR-5141", measured, none),
	}
	outdated := linkStateRow("UR-978", "user_requirement", "outdated", 0, 0, "constraint_revised:EC-7")
	outdated["link_state"].(map[string]any)["links"] = []any{attested}
	rows = append(rows, outdated)
	var calls []constraintCall
	server := constraintServer(t, 200, dataJSON(map[string]any{"review": nil, "link_states": rows, "active_constraints": 4}), &calls)
	defer server.Close()
	load := func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil }

	out, err := runConstraints(t, load, "", "review", "show", "557")
	if err != nil {
		t.Fatal(err)
	}
	want := "Epic 557 · no constraint review\n" +
		"SR-5139  Approved on 2026-11-30 by Ivan Stankevichus  2 links\n" +
		"  EC-7 rev 2  attestation  Attested by Ivan Stankevichus on 2026-12-03 · agent claude-code (high)\n" +
		"  EC-28 rev 1  test  Met by test\n" +
		"SR-5140  Approved on 2026-11-30 by Ivan Stankevichus  2 links\n" +
		"  EC-9 rev 1  attestation  Attested by agent claude-code (high) on 2026-12-03\n" +
		"  EC-28 rev 1  test  No evidence yet: 1 pass, 1 missing\n" +
		"SR-5141  Approved on 2026-11-30 by Ivan Stankevichus  2 links\n" +
		"  EC-12 rev 1  measurement  Measured 120 ms against at most 200 ms\n" +
		"  EC-12 rev 1  measurement  No evidence yet\n" +
		"UR-978  Outdated  EC-7 revised since approval  1 link\n" +
		"  EC-7 rev 2  attestation  Attested by Ivan Stankevichus on 2026-12-03 · agent claude-code (high)\n"
	if out != want {
		t.Fatalf("show output = %q\nwant %q", out, want)
	}

	out, err = runConstraints(t, load, "", "review", "show", "557", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	states, _ := printed["link_states"].([]any)
	first, _ := states[0].(map[string]any)
	state, _ := first["link_state"].(map[string]any)
	links, _ := state["links"].([]any)
	link, _ := links[0].(map[string]any)
	evidence, _ := link["evidence"].(map[string]any)
	if evidence["mark"] != "attested" || evidence["person"] == nil || evidence["agent"] == nil {
		t.Fatalf("--json must pass each link's evidence through as served: %s", out)
	}
}

// SR-2614 TestCase 93bf6e92-5c35-4b49-95f4-a67fca9089e0
func TestLinkReviewIsOptional(t *testing.T) {
	out, err := runRoot(t, "constraints", "review", "--help")
	if err != nil || !strings.Contains(out, "only on request") || strings.Contains(out, "blocker constraint_review") {
		t.Fatalf("unexpected link review guidance: %v %s", err, out)
	}
}
