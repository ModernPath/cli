package cmd

// Epic 571, An agent sets up a Modernization Release from the CLI.
//
// TC-RS-C1 (e12e9ca8-ee75-44eb-9d89-d827b53e0e4e), criteria a15b2c51 and
// 1e1a2066: roadmap apply prints a result's summary under the result's line,
// an error's message after the separator the command prints before a
// server's message with no other sentence for its reason, the confirmation to
// add after scope_overlap and replacing_initiatives, and unknown_field's
// allowed fields.
//
// TC-RS-C2 (83bb356e-7c48-42e6-b27c-ce660a997ccd), criterion 68b3607a:
// roadmap apply --help lists each operation with all its fields and the
// words on the confirmations, and the reference's refusal table has a row
// for each refusal of create_release and update_release.
//
// The tests drive the root command against recorded server answers and read
// the rendered reference; on the base of this Epic none of the new output,
// help lines or rows exists, so each fails on its first assertion.

import (
	"net/http"
	"strings"
	"testing"
)

const rsCreatePlan = `{"request_id":"rs-create","operations":[{"op":"create_release","ref":"orders","name":"Orders modernization","release_type":"modernization","legacy_system_id":12}]}`

func rsLines(out string) []string { return strings.Split(strings.TrimRight(out, "\n"), "\n") }

func rsLineAfter(t *testing.T, out, line string) string {
	t.Helper()
	lines := rsLines(out)
	for i, l := range lines {
		if l == line {
			if i+1 < len(lines) {
				return lines[i+1]
			}
			return ""
		}
	}
	t.Fatalf("the output has no line %q:\n%s", line, out)
	return ""
}

// e12e9ca8-ee75-44eb-9d89-d827b53e0e4e
func TestRSC1_ReceiptPrintsEachSummaryUnderItsResultAndAnOldReceiptAsBefore(t *testing.T) {
	summary := "Created a Modernization Release that replaces Legacy orders, with the protected Initiative Additional work (INIT-41). Scope: Order confirmations and Order pricing, the contexts of Legacy orders that no other open Release covers."
	reply := `{"data":{"replayed":false,"results":[
	 {"op":"create_release","index":1,"release_id":12,"name":"Orders modernization","release_type":"modernization","legacy_system_id":12,"in_place":false,"scope":["OCONF","OPRICE"],"follows_release_id":null,"additional_work":{"line_id":"44444444-4444-4444-8444-444444444444","display_number":41},"summary":"` + summary + `"},
	 {"op":"update_release","index":2,"release_id":9,"name":"Spring sale","summary":"Update release Spring orders: name Spring sale"}],
	 "new_contexts":[],"actor":{"id":5,"name":"Rita Release Owner"},"agent":"claude-code"}}`
	server, _ := roadmapServer(t, http.StatusOK, reply)
	cobraWorkspace(t, server, 1)
	plan := writeRoadmapPlan(t, "plan.json", rsCreatePlan)

	out, err := runRoot(t, "roadmap", "apply", "--file", plan)
	if err != nil {
		t.Fatalf("roadmap apply: %v\n%s", err, out)
	}
	if got := rsLineAfter(t, out, "1. create_release release_id=12 name=Orders modernization"); got != "  "+summary {
		t.Errorf("the line under the create's result = %q; want its summary", got)
	}
	if got := rsLineAfter(t, out, "2. update_release release_id=9 name=Spring sale"); got != "  Update release Spring orders: name Spring sale" {
		t.Errorf("the line under the update's result = %q; want its summary", got)
	}

	old := `{"data":{"replayed":true,"results":[{"op":"create_release","index":1,"release_id":12,"name":"Autumn"}],
	 "new_contexts":[],"actor":{"id":5,"name":"Rita Release Owner"},"agent":null}}`
	server, _ = roadmapServer(t, http.StatusOK, old)
	cobraWorkspace(t, server, 1)
	plan = writeRoadmapPlan(t, "plan.json", rsCreatePlan)
	out, err = runRoot(t, "roadmap", "apply", "--file", plan)
	if err != nil {
		t.Fatalf("roadmap apply of an old receipt: %v\n%s", err, out)
	}
	if got := rsLineAfter(t, out, "1. create_release release_id=12 name=Autumn"); got != "Originally applied by Rita Release Owner (user 5)." {
		t.Errorf("an old receipt prints %q under its result; want the person's line, as before:\n%s", got, out)
	}
}

// e12e9ca8-ee75-44eb-9d89-d827b53e0e4e
func TestRSC1_DryRunErrorPrintsTheMessageAndNoOtherSentence(t *testing.T) {
	message := "Only a Modernization Release has a scope and a reference revision."
	reply := `{"data":{"dry_run":true,"operations":[{"index":1,"op":"create_release","summary":"Create release","release":null}],
	 "errors":[{"index":1,"op":"create_release","reason":"release_not_modernization","message":"` + message + `"}]}}`
	server, _ := roadmapServer(t, http.StatusOK, reply)
	cobraWorkspace(t, server, 1)
	plan := writeRoadmapPlan(t, "plan.json", rsCreatePlan)

	out, _ := runRoot(t, "roadmap", "apply", "--file", plan, "--dry-run")
	want := "error: operation 1 (create_release): release_not_modernization — " + message
	if !strings.Contains(out, want+"\n") {
		t.Errorf("the dry run's error line is not %q:\n%s", want, out)
	}
	if strings.Contains(out, roadmapPlanReasons["release_not_modernization"]) {
		t.Errorf("the dry run adds the set_selection sentence to a create_release error:\n%s", out)
	}

	// An error of create_release or update_release with no message gets no sentence either.
	bare := `{"data":{"dry_run":true,"operations":[],"errors":[{"index":1,"op":"update_release","reason":"selection_release_mismatch"}]}}`
	server, _ = roadmapServer(t, http.StatusOK, bare)
	cobraWorkspace(t, server, 1)
	plan = writeRoadmapPlan(t, "plan.json", rsCreatePlan)
	out, _ = runRoot(t, "roadmap", "apply", "--file", plan, "--dry-run")
	if !strings.Contains(out, "error: operation 1 (update_release): selection_release_mismatch\n") {
		t.Errorf("an update_release error without a message prints more than its reason:\n%s", out)
	}

	// An error of another operation that carries a message prints the message and no other sentence.
	other := `{"data":{"dry_run":true,"operations":[],"errors":[{"index":1,"op":"update_line","reason":"selection_release_mismatch","message":"Confirm orders keeps its decisions."}]}}`
	server, _ = roadmapServer(t, http.StatusOK, other)
	cobraWorkspace(t, server, 1)
	plan = writeRoadmapPlan(t, "plan.json", rsCreatePlan)
	out, _ = runRoot(t, "roadmap", "apply", "--file", plan, "--dry-run")
	if !strings.Contains(out, "error: operation 1 (update_line): selection_release_mismatch — Confirm orders keeps its decisions.\n") {
		t.Errorf("an update_line error with a message prints more than its message:\n%s", out)
	}
}

// e12e9ca8-ee75-44eb-9d89-d827b53e0e4e
func TestRSC1_RefusedApplyAndProtectedDefaultPrintTheirMessages(t *testing.T) {
	message := "Only a Modernization Release has a scope and a reference revision."
	refused := `{"error":"release_not_modernization","index":1,"errors":[{"index":1,"op":"update_release","reason":"release_not_modernization","message":"` + message + `"}]}`
	server, _ := roadmapServer(t, http.StatusUnprocessableEntity, refused)
	cobraWorkspace(t, server, 1)
	plan := writeRoadmapPlan(t, "plan.json", rsCreatePlan)

	_, err := runRoot(t, "roadmap", "apply", "--file", plan)
	if err == nil || !strings.Contains(err.Error(), "operation 1: release_not_modernization — "+message) {
		t.Errorf("the refused apply's line lacks the message: %v", err)
	}
	if err != nil && strings.Contains(err.Error(), roadmapPlanReasons["release_not_modernization"]) {
		t.Errorf("the refused apply adds the set_selection sentence: %v", err)
	}

	protected := `{"data":{"dry_run":true,"operations":[],"errors":[{"index":1,"op":"archive_line","reason":"default_initiative_protected","message":"Additional work is managed by the system."}]}}`
	server, _ = roadmapServer(t, http.StatusOK, protected)
	cobraWorkspace(t, server, 1)
	plan = writeRoadmapPlan(t, "plan.json", rsCreatePlan)
	out, _ := runRoot(t, "roadmap", "apply", "--file", plan, "--dry-run")
	if !strings.Contains(out, "error: operation 1 (archive_line): default_initiative_protected — Additional work is managed by the system.\n") {
		t.Errorf("default_initiative_protected prints without its message:\n%s", out)
	}
}

// e12e9ca8-ee75-44eb-9d89-d827b53e0e4e
func TestRSC1_ScopeOverlapAndReplacingInitiativesPrintTheConfirmationToAdd(t *testing.T) {
	overlap := `{"index":1,"op":"update_release","reason":"scope_overlap","message":"Other open Releases already cover contexts of Legacy orders: Warehouse upkeep (Warehouse) covers Pick list; Store upkeep (Store) covers Order pricing. Confirm to save.",
	 "releases":[{"id":31,"name":"Warehouse upkeep"},{"id":32,"name":"Store upkeep"}]}`
	replacing := `{"index":1,"op":"update_release","reason":"replacing_initiatives","message":"These Initiatives replace part of the legacy system and become new work: Confirm orders, Price orders. Confirm to save.",
	 "initiatives":[{"id":"55555555-5555-4555-8555-555555555555","title":"Confirm orders"},{"id":"66666666-6666-4666-8666-666666666666","title":"Price orders"}]}`
	overlapLine := `Confirm on the person's word with "confirm_overlap": [31, 32] in this operation.`
	replacingLine := `Confirm on the person's word with "confirm_new_work": ["55555555-5555-4555-8555-555555555555", "66666666-6666-4666-8666-666666666666"] in this operation.`

	for _, c := range []struct {
		name, errorJSON, reason, confirm string
	}{
		{"scope_overlap", overlap, "scope_overlap", overlapLine},
		{"replacing_initiatives", replacing, "replacing_initiatives", replacingLine},
	} {
		t.Run(c.name+" in a dry run", func(t *testing.T) {
			server, _ := roadmapServer(t, http.StatusOK, `{"data":{"dry_run":true,"operations":[],"errors":[`+c.errorJSON+`]}}`)
			cobraWorkspace(t, server, 1)
			plan := writeRoadmapPlan(t, "plan.json", rsCreatePlan)
			out, _ := runRoot(t, "roadmap", "apply", "--file", plan, "--dry-run")
			var errorLine string
			for _, line := range rsLines(out) {
				if strings.HasPrefix(line, "error: operation 1 (update_release): "+c.reason+" — ") {
					errorLine = line
				}
			}
			if errorLine == "" {
				t.Fatalf("no error line with the message:\n%s", out)
			}
			if got := rsLineAfter(t, out, errorLine); got != "  "+c.confirm {
				t.Errorf("the line after the error = %q; want %q", got, "  "+c.confirm)
			}
		})
		t.Run(c.name+" in a refused apply", func(t *testing.T) {
			server, _ := roadmapServer(t, http.StatusUnprocessableEntity, `{"error":"`+c.reason+`","index":1,"errors":[`+c.errorJSON+`]}`)
			cobraWorkspace(t, server, 1)
			plan := writeRoadmapPlan(t, "plan.json", rsCreatePlan)
			_, err := runRoot(t, "roadmap", "apply", "--file", plan)
			if err == nil || !strings.Contains(err.Error(), "\n  "+c.confirm) {
				t.Errorf("the refused apply does not say %q: %v", c.confirm, err)
			}
		})
	}
}

// e12e9ca8-ee75-44eb-9d89-d827b53e0e4e
func TestRSC1_UnknownFieldPrintsTheAllowedFields(t *testing.T) {
	refused := `{"error":"unknown_field","index":1,"op":"create_release","field":"colour",
	 "allowed":["ref","name","target_period","deadline","roadmap_horizon","release_type","legacy_system_id","scope","confirm_overlap"]}`
	server, _ := roadmapServer(t, http.StatusUnprocessableEntity, refused)
	cobraWorkspace(t, server, 1)
	plan := writeRoadmapPlan(t, "plan.json", rsCreatePlan)
	_, err := runRoot(t, "roadmap", "apply", "--file", plan, "--dry-run")
	want := "allowed fields: ref, name, target_period, deadline, roadmap_horizon, release_type, legacy_system_id, scope, confirm_overlap"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("the unknown_field refusal does not print %q: %v", want, err)
	}
}

// 83bb356e-7c48-42e6-b27c-ce660a997ccd
func TestRSC2_ApplyHelpListsEveryFieldOfEachOperationAndTheConfirmations(t *testing.T) {
	out, err := runRoot(t, "roadmap", "apply", "--help")
	if err != nil {
		t.Fatalf("roadmap apply --help: %v\n%s", err, out)
	}
	lines := map[string]bool{}
	for _, line := range rsLines(out) {
		lines[strings.TrimSpace(line)] = true
	}
	for _, want := range []string{
		"create_release: ref, name, target_period, deadline, roadmap_horizon, release_type, legacy_system_id, scope, confirm_overlap",
		"update_release: release_id, name, target_period, deadline, roadmap_horizon, release_type, legacy_system_id, scope, confirm_new_work, confirm_overlap",
		"create_line: ref, horizon, release_id, release_ref, text, goal_label, line_type, epic_id, context, work_kind, planning_context",
		"update_line: line_id, text, goal_label, line_type, horizon, release_id, release_ref, context, work_kind, planning_context",
		"reorder: horizon, release_id, release_ref, line_ids",
		"move_epic: epic_id, release_id, release_ref, horizon",
		"archive_line: line_id",
		"set_selection: line_id, line_ref, rows, clear",
		"link_epic: line_id, epic_id",
	} {
		if !lines[want] {
			t.Errorf("the help has no line %q", want)
		}
	}
	flat := c1FoldedText(out)
	for _, want := range []string{
		`"release_type" is "delivery" or "modernization"`,
		`"legacy_system_id" names the System a Modernization Release replaces: the bound System's own id modernizes it in place.`,
		`"scope" lists context codes of the legacy System, or null for every context; without it a create takes the scope New release gives the Release.`,
		"That is the scope of the open Release of this System it continues; else, when open Releases of other Systems cover some but not all of the legacy System's contexts other than Unclassified (its requirements with no context), the ones of those they leave uncovered; else every context, also when they cover all of those.",
		`update_release changes an open Release other than Base`,
		`"confirm_overlap" lists the ids of the Releases a scope_overlap refusal names`,
		`"confirm_new_work" lists the ids of the Initiatives a replacing_initiatives refusal names`,
		"Add a confirmation only on the person's word, after they have read the refusal.",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("the help does not say %q", want)
		}
	}
	if t.Failed() {
		t.Logf("roadmap apply --help printed:\n%s", out)
	}
}

// 83bb356e-7c48-42e6-b27c-ce660a997ccd
func TestRSC2_RefusalTableHasARowForEachRefusalOfTheReleaseOperations(t *testing.T) {
	loop := renderedLoop()
	cells := func(key string) []string {
		return strings.Split(strings.Trim(glossaryRow(t, loop, key), "| "), " | ")
	}
	for _, key := range []string{
		"unknown_field", "ref_required", "duplicate_ref", "name_required", "invalid_slug", "release_slug_taken",
		"invalid_release", "unknown_context", "invalid_scope", "release_not_modernization", "scope_overlap",
		"release_not_found", "release_not_open", "no_change_requested", "selection_release_mismatch",
		"reference_revision_fixed", "replacing_initiatives", "legacy_system_deleted",
		"release_created_in_plan", "same_legacy_system_twice", "release_change_not_first",
	} {
		row := cells(key)
		if len(row) != 4 || !strings.Contains(row[1], "server 422") || row[2] == "" || row[3] == "" {
			t.Errorf("the %s row must give origin server 422, the cause and a way forward: %q", key, row)
			continue
		}
		if !strings.Contains(row[2], "`roadmap apply`") {
			t.Errorf("the %s row does not name roadmap apply: %q", key, row[2])
		}
	}
	shared := map[string][]string{
		"unknown_field":              {"set_selection"},
		"ref_required":               {"create_release", "create_line"},
		"duplicate_ref":              {"create_release", "create_line"},
		"invalid_release":            {"create_release", "update_release"},
		"release_not_found":          {"update_release", "create_line", "update_line", "reorder", "move_epic"},
		"release_not_open":           {"update_release", "create_line", "update_line", "reorder", "move_epic", "link_epic"},
		"release_not_modernization":  {"create_release", "update_release", "set_selection"},
		"selection_release_mismatch": {"update_release", "update_line", "reorder", "move_epic", "link_epic"},
		"no_change_requested":        {"update_release", "update_line"},
	}
	for key, operations := range shared {
		row := cells(key)
		if len(row) != 4 {
			continue
		}
		for _, op := range operations {
			if !strings.Contains(row[2], "`"+op+"`") || !strings.Contains(row[3], "`"+op+"`") {
				t.Errorf("the %s row does not give the cause and a way forward for %s: %q", key, op, row)
			}
		}
	}
	if row := cells("unknown_field"); len(row) == 4 && !strings.Contains(row[2], "any operation") {
		t.Errorf("the unknown_field row does not give the cause for a field of any operation: %q", row[2])
	}
	// The rows the table had keep the commands they name.
	for key, names := range map[string][]string{
		"release_closed":                 {"`roadmap apply`", "`set_selection`"},
		"release_not_open_modernization": {"`roadmap recording --release`"},
		"rulebook_name_required":         {"`rulebooks create`", "`rename`"},
	} {
		row := glossaryRow(t, loop, key)
		for _, name := range names {
			if !strings.Contains(row, name) {
				t.Errorf("the %s row no longer names %s: %s", key, name, row)
			}
		}
	}
}
