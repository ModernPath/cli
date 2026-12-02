package cmd

import (
	"strings"
	"testing"
)

// Epic 437 (SR-4922 criterion 16cae995, SR-4923): the pass-to-command map
// names the Active Engineering Constraints read where the three passes read
// the planning contexts, and the Cold review row names the bundle field the
// reviewer reads and the `EC-<number>` citation with the revision. The
// sentence of each row resolves the kit's tool-neutral wording to a command.
// TestCase 0b25817c-93cf-4e46-b471-bb4227e342cc
func TestCLIReferencePhaseMapNamesTheConstraintsRead(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	for _, want := range []struct{ row, text string }{
		{"| Session entry and scope |", "`constraints list --state active`"},
		{"| Session entry and scope |", "`constraints get <ref>`"},
		{"| Plan |", "`constraints list --state active`"},
		{"| Plan |", "`constraints get <ref>`"},
		{"| Plan |", "EC ref"},
		{"| Implement |", "`constraints list --state active`"},
		{"| Implement |", "`constraints get <ref>`"},
		{"| Cold review |", "`engineering_constraints`"},
		{"| Cold review |", "`planning_contexts`"},
		{"| Cold review |", "`EC-<number>`"},
		{"| Cold review |", "revision"},
		{"| Cold review |", "severity `note`"},
	} {
		if row := phaseRow(t, loop, want.row); !strings.Contains(row, want.text) {
			t.Errorf("the %s row does not carry %q: %s", want.row, want.text, row)
		}
	}
}

// Epic 554 (SR-5141 criterion eb600a06): the rows Plan, Cold review,
// Implementation approval, Review publish and complete and Constraints name
// the constraint review commands, and the refusal glossary has a row for each
// new code.
// TestCase d1deda34-3e7c-4c1d-9608-caba170b00bb
func TestCLIReferencePhaseMapNamesTheConstraintReviewCommands(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	for _, want := range []struct{ row, text string }{
		{"| Plan |", "`constraints review record <id> --file run.json`"},
		{"| Plan |", "`constraints review show <id>`"},
		{"| Plan |", "`constraints link approve <id> --file approve.json --reason \"USER:<date>: ...\"`"},
		{"| Plan |", "link state"},
		{"| Cold review |", "`link_states`"},
		{"| Implementation approval |", "`constraints review show <id>`"},
		{"| Implementation approval |", "`constraint_review`"},
		{"| Implementation approval |", "`constraints link approve`"},
		{"| Review, publish and complete |", "`constraints review show <id>`"},
		{"| Review, publish and complete |", "link state"},
		{"| Constraints |", "`constraints review record <epic-id> --file run.json"},
		{"| Constraints |", "`constraints review show <epic-id>"},
		{"| Constraints |", "`constraints link approve <epic-id> --file approve.json --reason \"USER:<date>: ...\""},
		{"| Constraints |", "`requirements get <ref> --fields link_state`"},
		{"| Constraints |", "`traces list --relation governed_by`"},
		{"| Constraints |", "Never reviewed, Review proposed, Approved on <date> by <person>, Outdated"},
	} {
		if row := phaseRow(t, loop, want.row); !strings.Contains(row, want.text) {
			t.Errorf("the %s row does not carry %q: %s", want.row, want.text, row)
		}
	}
	for _, code := range []string{"constraint_not_active", "criterion_outside_requirement", "invalid_evidence_kind", "requirement_outside_plan", "requirement_owned", "epic_not_proposed", "review_too_large", "no_active_constraints", "governed_by_trace_not_planned"} {
		cells := strings.Split(strings.Trim(glossaryRow(t, loop, code), "| "), " | ")
		if len(cells) != 4 {
			t.Errorf("the %s row has %d cells, want 4: %q", code, len(cells), cells)
		}
	}
	if row := glossaryRow(t, loop, "human_decision_required"); !strings.Contains(row, "`constraints link approve`") {
		t.Errorf("the human_decision_required row does not name link approve: %s", row)
	}
	if row := glossaryRow(t, loop, "constraint_review"); !strings.Contains(row, "gate") || !strings.Contains(row, "`constraints link approve") {
		t.Errorf("the constraint_review gate row does not name the approval that clears it: %s", row)
	}
}

// Epic 555 (SR-5167 criterion 9eee0588): the Constraints row names
// --workspace, the glossary has rows for workspace_admin_required and
// scope_mismatch with what clears them, and the no_active_constraints and
// constraint_review rows say "the System or its Workspace".
// TestCase 3546595c-8dd5-4b74-a231-4f025f7abe4c
func TestCLIReferenceNamesTheWorkspaceConstraintScope(t *testing.T) {
	loop := renderedLoop()
	row := phaseRow(t, loop, "| Constraints |")
	for _, want := range []string{"`--workspace`", "Workspace constraint", "Workspace admin", "`constraints list [--state proposed\\|active\\|deactivated] [--workspace]`"} {
		if !strings.Contains(row, want) {
			t.Errorf("the Constraints row does not carry %q: %s", want, row)
		}
	}
	for _, tc := range []struct{ code, origin, cause, clears string }{
		{"workspace_admin_required", "server 403", "Workspace constraint", "Workspace admin"},
		{"scope_mismatch", "server 422", "Workspace constraint", "`--workspace`"},
	} {
		cells := strings.Split(strings.Trim(glossaryRow(t, loop, tc.code), "| "), " | ")
		if len(cells) != 4 || cells[1] != tc.origin || !strings.Contains(cells[2], tc.cause) || !strings.Contains(cells[3], tc.clears) {
			t.Errorf("the %s row must give %s, the cause and what clears it: %q", tc.code, tc.origin, cells)
		}
	}
	for _, code := range []string{"no_active_constraints", "constraint_review"} {
		row := glossaryRow(t, loop, code)
		if !strings.Contains(row, "the System or its Workspace") {
			t.Errorf("the %s row does not say \"the System or its Workspace\": %s", code, row)
		}
	}
}

// Epic 556 (SR-5171 criterion 926bbfb4): the Constraints row names the file
// key `rulebook` and the `rulebooks` group; the glossary gains the five
// server rows and the `unknown rulebook` cli row with what clears each; the
// file-key row lists rulebook; the scope_mismatch row covers a Workspace
// Rulebook; the constraints group's help and the file help name the key and
// the group; `constraints list` documents --rulebook.
// TestCase 60af815b-fb19-4109-a2ad-eff29f8dabb9
func TestCLIReferenceDocumentsTheRulebooks(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	row := phaseRow(t, loop, "| Constraints |")
	for _, want := range []string{"`rulebook`", "`rulebooks list [--workspace]`", "`rulebooks create <name>`", "`rulebooks rename <name> <new name>`", "`rulebooks reorder <name>...`", "`rulebooks delete <name>`", "Not in a Rulebook", "`constraints list --rulebook <name>`"} {
		if !strings.Contains(row, want) {
			t.Errorf("the Constraints row does not carry %q: %s", want, row)
		}
	}
	for _, code := range []string{"rulebook_name_required", "rulebook_name_taken", "rulebook_ids_mismatch", "rulebook_not_found", "rulebook_scope"} {
		cells := strings.Split(strings.Trim(glossaryRow(t, loop, code), "| "), " | ")
		if len(cells) != 4 || cells[1] != "server 422" || strings.TrimSpace(cells[2]) == "" || strings.TrimSpace(cells[3]) == "" {
			t.Errorf("the %s row must give server 422, the cause and what clears it: %q", code, cells)
		}
	}
	cells := strings.Split(strings.Trim(glossaryRow(t, loop, "unknown rulebook"), "| "), " | ")
	if len(cells) != 4 || cells[1] != "cli" || !strings.Contains(cells[2], "nothing was sent") || !strings.Contains(cells[3], "`rulebooks list") {
		t.Errorf("the unknown rulebook row must be a cli refusal that sent nothing, cleared by the list: %q", cells)
	}
	if row := glossaryRow(t, loop, "unsupported constraint field"); !strings.Contains(row, "rulebook") {
		t.Errorf("the file-key row does not list rulebook: %s", row)
	}
	if row := glossaryRow(t, loop, "scope_mismatch"); !strings.Contains(row, "Workspace Rulebook") || !strings.Contains(row, "`rulebooks rename`") {
		t.Errorf("the scope_mismatch row does not cover a Workspace Rulebook named by a System rulebooks write: %s", row)
	}
	if group := referenceSection(t, ref, "modernpath constraints"); !strings.Contains(group, "'rulebooks' group") || !strings.Contains(group, "Not in a Rulebook") {
		t.Errorf("the constraints group's help does not name the Rulebook and the rulebooks group:\n%s", group)
	}
	for _, section := range []string{"modernpath constraints create", "modernpath constraints update"} {
		body := referenceSection(t, ref, section)
		for _, want := range []string{`"rulebook":"..."`, "`rulebooks list`", `unknown rulebook "<name>"`, "null"} {
			if !strings.Contains(body, want) {
				t.Errorf("section %q does not document %q", section, want)
			}
		}
	}
	if body := referenceSection(t, ref, "modernpath constraints list"); !strings.Contains(body, "--rulebook") || !strings.Contains(body, "<rulebook>  <title>") {
		t.Errorf("constraints list does not document --rulebook and the Rulebook column:\n%s", body)
	}
	if body := referenceSection(t, ref, "modernpath constraints get"); !strings.Contains(body, "rulebook:") {
		t.Errorf("constraints get does not document its rulebook line:\n%s", body)
	}
}
