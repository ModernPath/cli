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
		{"| Session entry |", "`constraints list --state active`"},
		{"| Session entry |", "`constraints get <ref>`"},
		{"| Epic plan, review and approval |", "`constraints list --state active`"},
		{"| Epic plan, review and approval |", "`constraints get <ref>`"},
		{"| Epic plan, review and approval |", "EC ref"},
		{"| Epic build and verify |", "`constraints list --state active`"},
		{"| Epic build and verify |", "`constraints get <ref>`"},
		{"| Epic plan, review and approval |", "`engineering_constraints`"},
		{"| Epic plan, review and approval |", "`planning_contexts`"},
		{"| Epic plan, review and approval |", "`EC-<number>`"},
		{"| Epic plan, review and approval |", "revision"},
		{"| Epic plan, review and approval |", "severity `note`"},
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
		{"| Epic plan, review and approval |", "`constraints review record <id> --file run.json`"},
		{"| Epic plan, review and approval |", "`constraints review show <id>`"},
		{"| Epic plan, review and approval |", "`constraints link approve <id> --file approve.json --reason \"USER:<date>: ...\"`"},
		{"| Epic plan, review and approval |", "link state"},
		{"| Epic plan, review and approval |", "`link_states`"},
		{"| Epic plan, review and approval |", "`constraint_review`"},
		{"| Epic plan, review and approval |", "`constraints link approve`"},
		{"| Epic completion |", "`constraints review show <id>`"},
		{"| Epic completion |", "link state"},
		{"| Constraints |", "`constraints review record <epic-id> --file run.json"},
		{"| Constraints |", "`constraints review show <epic-id>"},
		{"| Constraints |", "`constraints link approve <epic-id> --file approve.json --reason \"USER:<date>: ...\""},
		{"| Constraints |", "`requirements get <ref> --fields link_state`"},
		// Epic 629 H1: --entity-type is required; governed_by is read from the requirement's side.
		{"| Constraints |", "`traces list --entity-type system_requirement --entity-id <id> --relation governed_by`"},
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

// Epic 557 (SR-5193 criterion b940aa07): the Verify, Review publish and
// complete and Constraints rows name `constraints link attest` and the marks;
// the PR review row is unchanged; the glossary has a four-cell row for each
// attest refusal, for the local refusals and for a CLI-constant `--agent`
// slug; `leafDispositions` classifies the leaf (tree_smoke_test.go).
// TestCase d6c37705-64f1-4e8c-978e-8704334c4250
func TestCLIReferenceNamesTheLinkEvidence_d6c37705(t *testing.T) {
	loop := renderedLoop()
	for _, want := range []struct{ row, text string }{
		{"| Epic build and verify |", "`constraints review show <id> --json`"},
		{"| Epic build and verify |", "`constraints link attest <id> --file evidence.json --agent <slug>`"},
		{"| Epic build and verify |", "`constraints link attest <id> --file evidence.json --reason \"USER:<date>: ...\"`"},
		{"| Epic build and verify |", "test-kind link"},
		{"| Epic build and verify |", "Met by test, Attested, Measured or No evidence yet"},
		{"| Epic completion |", "`constraints review show <id>`"},
		{"| Epic completion |", "Met by test"},
		{"| Epic completion |", "Attested by <person> on <date> · agent <slug> (<confidence>)"},
		{"| Epic completion |", "`review.link_states[].link_state.links[].evidence`"},
		{"| Epic completion |", "no review writes evidence"},
		{"| Epic completion |", "`constraints link attest <id> --file evidence.json --reason \"USER:<date>: ...\"`"},
		{"| Constraints |", "`constraints link attest <epic-id> --file evidence.json [--requirement <ref>] [--agent <slug>] [--reason \"USER:<date>: ...\"] [--git-sha <sha>]`"},
		{"| Constraints |", `{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation"`},
		{"| Constraints |", `"kind":"measurement","value":120,"unit":"ms","target":"at most 200 ms"`},
		{"| Constraints |", "Met by test"},
		{"| Constraints |", "Attested by <person> on <date> · agent <slug> (<confidence>)"},
		{"| Constraints |", "Measured <value> <unit> against <target>"},
		{"| Constraints |", "No evidence yet"},
		{"| Constraints |", "`requirements get <ref> --fields link_state`"},
	} {
		if row := phaseRow(t, loop, want.row); !strings.Contains(row, want.text) {
			t.Errorf("the %s row does not carry %q: %s", want.row, want.text, row)
		}
	}
	if row := phaseRow(t, loop, "| PR review |"); strings.Contains(row, "attest") || !strings.Contains(row, "no store command writes, no review is recorded") {
		t.Errorf("the PR review row must stay as it was: %s", row)
	}
	for _, code := range []string{"link_not_approved", "evidence_kind_mismatch", "attestation_incomplete", "invalid_confidence", "invalid_commit", "evidence_too_large", "constraint_not_found"} {
		cells := strings.Split(strings.Trim(glossaryRow(t, loop, code), "| "), " | ")
		if len(cells) != 4 || cells[1] != "server 422" || !strings.Contains(cells[2], "`constraints link attest`") || strings.TrimSpace(cells[3]) == "" {
			t.Errorf("the %s row must give server 422, the attest cause and what clears it: %q", code, cells)
		}
	}
	if row := glossaryRow(t, loop, "evidence_kind_mismatch"); !strings.Contains(row, "test-kind") {
		t.Errorf("the evidence_kind_mismatch row does not say a test-kind link takes no evidence: %s", row)
	}
	cells := strings.Split(strings.Trim(glossaryRow(t, loop, "no commit: run inside the repository or pass --git-sha"), "| "), " | ")
	if len(cells) != 4 || cells[1] != "cli" || !strings.Contains(cells[0], "`attestation entry <i> needs") || !strings.Contains(cells[0], "`measurement entry <i> needs") || !strings.Contains(cells[0], "`unsupported evidence field`") || !strings.Contains(cells[2], "nothing was sent") || !strings.Contains(cells[3], "`--git-sha`") {
		t.Errorf("the local attest refusals row must be a cli row that sent nothing, cleared by the file or --git-sha: %q", cells)
	}
	if row := glossaryRow(t, loop, "unsupported constraint field"); !strings.Contains(row, "`constraints link attest`") {
		t.Errorf("the --reason row does not cover constraints link attest: %s", row)
	}
	if row := glossaryRow(t, loop, "human_decision_required"); !strings.Contains(row, "`constraints link attest`") {
		t.Errorf("the human_decision_required row does not name link attest: %s", row)
	}
	cells = strings.Split(strings.Trim(glossaryRow(t, loop, "--agent mp-cli"), "| "), " | ")
	if len(cells) != 4 || !strings.Contains(cells[2], "person's form") || !strings.Contains(cells[3], "`--reason \"USER:<date>: ...\"`") || !strings.Contains(cells[3], "`claude-code`") {
		t.Errorf("the --agent mp-cli row must say a CLI-constant slug records the person's form and needs --reason: %q", cells)
	}
	if d, ok := leafDispositions["constraints link attest"]; !ok || d.kind != dispExecute || !strings.Contains(strings.Join(d.args, " "), "--file - --agent smoke") {
		t.Errorf("leafDispositions must execute `constraints link attest` with a stdin fixture: %#v", d)
	}
}
