package cmd

import (
	"bytes"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func flagNames(c *cobra.Command) []string {
	var names []string
	collect := func(f *pflag.Flag) {
		if !f.Hidden && f.Name != "help" {
			names = append(names, f.Name)
		}
	}
	c.LocalNonPersistentFlags().VisitAll(collect)
	localPersistentFlags(c).VisitAll(collect)
	return names
}

// The installed CLI reference is rendered from the binary's own command tree
// so it cannot drift from the build that wrote it (tooling self-sufficiency
// plan C4, USER:2026-09-12). These checks pin what makes it usable as a
// lookup: every visible command is there with its flags, the loop commands carry the
// prerequisites their long help was given (plan B1–B7), and the rendering is
// deterministic so `install --check` compares bytes, not luck.
// availableCommands walks the tree by cobra's own notion of availability,
// independently of the renderer's visibleCommands, so a command the renderer
// drops fails here instead of vanishing from both sides.
func availableCommands(c *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, s := range c.Commands() {
		if !s.IsAvailableCommand() {
			continue
		}
		out = append(out, s)
		out = append(out, availableCommands(s)...)
	}
	return out
}

func TestCLIReferenceRendersEveryVisibleCommandAndFlag(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	available := availableCommands(rootCmd)
	if len(available) < 40 {
		t.Fatalf("only %d available commands walked — the walk is broken", len(available))
	}
	for _, c := range available {
		if !strings.Contains(ref, "## `"+c.CommandPath()+"`") {
			t.Errorf("reference has no section for %q", c.CommandPath())
		}
		for _, name := range flagNames(c) {
			if !strings.Contains(ref, "`--"+name+"`") && !strings.Contains(ref, ", --"+name+"`") {
				t.Errorf("reference never lists flag --%s of %q", name, c.CommandPath())
			}
		}
	}
	for _, want := range []string{
		"## `modernpath requirements create`",
		"## `modernpath epics plan show`",
		"## `modernpath epics plan save`",
		"## `modernpath epics plan approve-implementation`",
		"## `modernpath epics plan approve-completion`",
		"## `modernpath reverse-engineer record`",
		"## `modernpath reverse-engineer review`",
		"## `modernpath reverse-engineer accept`",
		"## Global flags",
		"`--api-url`",
	} {
		if !strings.Contains(ref, want) {
			t.Errorf("reference is missing %q", want)
		}
	}
	if strings.Contains(ref, "modernpath help") || strings.Contains(ref, "modernpath completion") {
		t.Error("reference lists cobra's own help or completion commands")
	}
	if strings.Contains(ref, "| `-h, --help`") {
		t.Error("reference lists cobra's -h flag, which appears only under the executing command")
	}
}

// referenceSection returns just the section the reference devotes to one
// command path, so a flag can be asserted where a reader would look for it
// rather than anywhere in the document.
func referenceSection(t *testing.T, ref, path string) string {
	t.Helper()
	head := "## `" + path + "`\n"
	i := strings.Index(ref, head)
	if i < 0 {
		t.Fatalf("reference has no section for %q", path)
	}
	rest := ref[i+len(head):]
	if j := strings.Index(rest, "\n## "); j >= 0 {
		return rest[:j]
	}
	return rest
}

// Exercise inherited non-root flags independently of the retired process groups.
func TestCLIReferenceListsInheritedGroupFlagsUnderEachSubcommand(t *testing.T) {
	root := &cobra.Command{Use: "example"}
	root.PersistentFlags().String("api-url", "", "Server URL")
	group := &cobra.Command{Use: "documents"}
	group.PersistentFlags().String("format", "text", "Output format")
	leaf := &cobra.Command{Use: "read", Run: func(*cobra.Command, []string) {}}
	group.AddCommand(leaf)
	root.AddCommand(group)
	section := referenceSection(t, renderCLIReference(root), "example documents read")
	if !strings.Contains(section, "`--format`") || !strings.Contains(section, "Inherited from `example documents`") {
		t.Fatal("child section omits the inherited group flag or its owner")
	}
	if strings.Contains(section, "`--api-url`") {
		t.Fatal("root global flags are repeated under a child command")
	}
}

// The reference is the document the installed rdd skills call "the current
// CLI reference" and the only place an agent can read how a phase maps onto
// this binary's commands and what each input file holds. The retired
// mp-process-cli skill carried that; PR #936 dropped it without moving it
// here, and a reverse-engineering session then found `record --help` naming
// no field at all. These checks pin the loop section and the file contracts
// so a future command change cannot leave the how behind again.
func TestCLIReferenceCarriesTheLoopAndTheFileContracts(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	for _, want := range []string{
		"## Operating the delivery loop",
		"### Operation lookup",
		"### Refusals and what clears them",
		"[rdd-start](rdd/skills/rdd-start/SKILL.md)", "[rdd-small-change](rdd/skills/rdd-small-change/SKILL.md)",
		"[rdd-epic-plan](rdd/skills/rdd-epic-plan/SKILL.md)", "[rdd-epic-build](rdd/skills/rdd-epic-build/SKILL.md)",
		"[rdd-epic-complete](rdd/skills/rdd-epic-complete/SKILL.md)", "[rdd-autopilot](rdd/skills/rdd-autopilot/SKILL.md)",
		"[rdd-reverse-engineer](rdd/skills/rdd-reverse-engineer/SKILL.md)", "[rdd-reverse-engineer-verify](rdd/skills/rdd-reverse-engineer-verify/SKILL.md)",
		"[rdd-reverse-engineer-accept](rdd/skills/rdd-reverse-engineer-accept/SKILL.md)", "[rdd-pr-review](rdd/skills/rdd-pr-review/SKILL.md)",
		"[rdd-modernize](rdd/skills/rdd-modernize/SKILL.md)", "one store command per shell call",
		"[Tooling gaps](#tooling-gaps)",
		// Epic 288 (B5): the nested-workspace refusal is in the glossary.
		"below an already bound workspace",
	} {
		if !strings.Contains(loop, want) {
			t.Errorf("the loop section before the command tree is missing %q", want)
		}
	}
	// Every command the phase table names must exist, or the table sends an
	// agent to a command the binary does not have.
	for _, path := range []string{
		"epics plan save", "epics plan show", "epics plan approve-implementation",
		"epics plan submit-review", "epics plan approve-completion", "epics plan history",
		"epics build record", "epics briefing", "epics impact add",
		"requirements create", "requirements update", "requirements get", "requirements obsolete", "requirements set-context",
		"reverse-engineer record", "reverse-engineer check", "reverse-engineer review", "reverse-engineer accept",
		"evidence record", "evidence latest", "traces list",
		"test-cases create", "backlog create", "backlog update", "epics create", "epics update",
		"constraints create", "constraints update", "constraints discard", "constraints delete",
		"constraints accept", "constraints deactivate", "constraints list", "constraints get",
	} {
		if !strings.Contains(loop, "`"+path) && !strings.Contains(loop, "`"+strings.TrimPrefix(path, "epics plan ")) {
			t.Errorf("the phase table never names %q", path)
		}
		if _, _, err := rootCmd.Find(strings.Fields(path)); err != nil {
			t.Errorf("the loop section names %q, which this binary lacks: %v", path, err)
		}
	}
	for section, keys := range map[string][]string{
		"modernpath reverse-engineer record": {
			"modernpath reverse-engineer schema", "server JSON Schema", "existing_requirement_conflict",
		},
		"modernpath reverse-engineer review": {
			`"requirements"`, "current",
		},
		"modernpath reverse-engineer accept":           {`"requirements"`, `"source"`, `"reason"`, "current"},
		"modernpath epics plan":                        {`"body"`, `"requirements"`, `"traces"`, "current", "ownership"},
		"modernpath epics plan approve-implementation": {"USER:", "IN_PROGRESS"},
		"modernpath epics plan approve-completion":     {"USER:", "DONE"},
		"modernpath evidence record": {
			"test_case_id", "criterion", "result",
		},
		"modernpath traces list": {"implements, verifies, derives or relates"},
	} {
		body := referenceSection(t, ref, section)
		for _, key := range keys {
			if !strings.Contains(body, key) {
				t.Errorf("section %q does not document %q", section, key)
			}
		}
	}
}

func TestCLIReferenceIsDeterministic(t *testing.T) {
	a := renderCLIReference(rootCmd)
	b := renderCLIReference(rootCmd)
	if a != b {
		t.Fatal("two renders of the same tree differ — install --check would report drift on every run")
	}
	for _, stamp := range []string{"Auto generated by", "20"} {
		if strings.Contains(a, "###### "+stamp) {
			t.Fatalf("reference carries a timestamp-like footer %q", stamp)
		}
	}
}

func TestCLIReferenceOmitsRepositoryInternals(t *testing.T) {
	reference := renderCLIReference(rootCmd)
	for _, internal := range []string{
		"ModernPath/modernpath-v1", "req-driven-dev", "modernpath-core/",
		"tools/modernpath/", "internal/kit/",
	} {
		if strings.Contains(reference, internal) {
			t.Errorf("customer command reference exposes repository internals: %q", internal)
		}
	}
}

// Epic 436 (SR-4917 criterion 8e973534, SR-4918 criterion b278d386): the
// reference documents the eight `constraints` commands, the one file shape
// with an example, the "Constraints" row of the pass table and the glossary
// rows of the lifecycle refusals, so the rdd-constraint skill and the person
// accepting a rule find the how here.
// TestCase 88e91340-58e8-4fdf-a93f-7a0c419c6b72
func TestCLIReferenceDocumentsTheConstraintsCommands(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	leaves := []string{"create", "update", "discard", "delete", "accept", "deactivate", "list", "get"}
	for _, leaf := range leaves {
		if !strings.Contains(ref, "## `modernpath constraints "+leaf+"`") {
			t.Errorf("reference has no section for constraints %s", leaf)
		}
	}
	row := phaseRow(t, loop, "| Constraints |")
	for _, want := range []string{
		"[rdd-constraint](rdd/skills/rdd-constraint/SKILL.md)", "`constraints create --file`", "`constraints update <ref> --file`",
		"`constraints accept <ref> --reason \"USER:", "`constraints deactivate <ref> --reason \"USER:",
		"`constraints discard <ref>`", "`constraints delete <ref>`",
		"`constraints list", "--state active", "`constraints get <ref>`", "--agent",
	} {
		if !strings.Contains(row, want) {
			t.Errorf("the Constraints row of the pass table does not name %q", want)
		}
	}
	for _, code := range []string{"human_decision_required", "nothing_to_accept", "nothing_to_discard", "not_active", "active_must_be_deactivated"} {
		if !strings.Contains(loop, "| `"+code+"` | server 422 |") {
			t.Errorf("the refusal glossary has no server 422 row for %q", code)
		}
	}
	if !strings.Contains(loop, "`unsupported constraint field`") {
		t.Error("the refusal glossary has no cli row for the constraint file refusals")
	}
	// Epic 556 (SR-4918 criterion d6e13478): the example carries the optional rulebook key.
	example := `{"title":"...","statement":"...","rationale":"...","verification_method":"...","rulebook":"..."}`
	for _, section := range []string{"modernpath constraints create", "modernpath constraints update"} {
		body := referenceSection(t, ref, section)
		for _, want := range []string{example, "`--file -`", "title", "statement", "verification_method", "rationale", "USER:", "unsupported constraint field"} {
			if !strings.Contains(body, want) {
				t.Errorf("section %q does not document %q", section, want)
			}
		}
	}
	for _, section := range []string{"modernpath constraints accept", "modernpath constraints deactivate"} {
		body := referenceSection(t, ref, section)
		for _, want := range []string{`--reason "USER:<date>: ..."`, "--reason must be the human's decision beginning USER:", "`--agent`"} {
			if !strings.Contains(body, want) {
				t.Errorf("section %q does not document %q", section, want)
			}
		}
	}
	if body := referenceSection(t, ref, "modernpath constraints list"); !strings.Contains(body, "proposed|active|deactivated") || !strings.Contains(body, "rev") {
		t.Errorf("constraints list does not document its --state values and row shape:\n%s", body)
	}
	if body := referenceSection(t, ref, "modernpath constraints get"); !strings.Contains(body, "revisions") || !strings.Contains(body, "audit events") {
		t.Errorf("constraints get does not document the revisions and audit events it prints:\n%s", body)
	}
}

// phaseRow returns the one phase-map row that starts with the given cell, so a
// command can be asserted in the phase an agent reads it under.
func TestDeliveryReferenceDocumentsToolingGapScopeAndRetirementStatus(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	_, tooling, found := strings.Cut(ref, "### Tooling gaps\n")
	if !found {
		t.Fatal("the installed CLI reference has no Tooling gaps section")
	}
	tooling, _, _ = strings.Cut(tooling, "\n### ")
	text := strings.Join(strings.Fields(tooling), " ")
	for _, phrase := range []string{
		"read the bound System name with `modernpath status`",
		"If the name contains `modernpath` (case-insensitive)",
		"`modernpath backlog create --file <report.json> --focus` with kind `tooling`",
		"A focus failure creates no report",
		"For every other System, create no missing-capability report or backlog item",
	} {
		if !strings.Contains(text, phrase) {
			t.Errorf("the installed Tooling gaps section is missing %q", phrase)
		}
	}
	submit := "`epics plan submit-review <id> --reason` moves the Epic and its delivery requirements to IN_REVIEW. Retirement targets keep their prior lifecycle status."
	if !strings.Contains(strings.Join(strings.Fields(ref), " "), submit) {
		t.Error("the delivery reference must distinguish delivery requirements from retirement targets during submission")
	}
}

func phaseRow(t *testing.T, loop, prefix string) string {
	t.Helper()
	for _, line := range strings.Split(loop, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	t.Fatalf("the phase map has no row starting %q", prefix)
	return ""
}

// Epic 298 (SR-3816, TC-1401): the phase map names the backlog disposition
// write where the skills ask for it — routing at plan save and in triage,
// closing after completion approval — so the kit's tool-neutral sentences
// resolve to a command here and nowhere else.
func TestCLIReferencePhaseMapNamesTheBacklogDispositionWrite(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	loop := ref[:strings.Index(ref, "## Global flags")]
	for _, want := range []struct{ row, text string }{
		{"| Epic plan, review and approval |", "`backlog update"},
		{"| Epic plan, review and approval |", "ROUTED to <epic id>"},
		{"| Epic build and verify |", "`backlog update"},
		{"| Epic completion |", "`backlog update"},
		{"| Epic completion |", "CLOSED by <epic id>"},
	} {
		if row := phaseRow(t, loop, want.row); !strings.Contains(row, want.text) {
			t.Errorf("the %s row does not carry %q: %s", want.row, want.text, row)
		}
	}
}

// renderedLoop is the loop section the reference renders before the
// command tree.
func renderedLoop() string {
	ref := renderCLIReference(rootCmd)
	return ref[:strings.Index(ref, "## Global flags")]
}

// glossaryRow returns the refusal glossary row keyed on the given text.
func glossaryRow(t *testing.T, loop, key string) string {
	t.Helper()
	for _, line := range strings.Split(loop, "\n") {
		if strings.HasPrefix(line, "| `"+key+"`") {
			return line
		}
	}
	t.Fatalf("the refusal glossary has no row keyed %q", key)
	return ""
}

// UR-270.3: the glossary names both trace refusals, each with its cause and
// what clears it.
func TestUR270_3GlossaryNamesTheTraceRefusals(t *testing.T) {
	loop := renderedLoop()
	for _, key := range []string{"trace requirement outside plan", "trace criterion has other epic"} {
		cells := strings.Split(strings.Trim(glossaryRow(t, loop, key), "| "), " | ")
		if len(cells) != 4 || cells[1] != "server 422" || cells[2] == "" || cells[3] == "" {
			t.Errorf("the %q row must give origin server 422, the cause and what clears it: %q", key, cells)
		}
	}
}

// SR-5442 criterion 2d761bc0: the trace_endpoints_held row says the build
// record revives a stale or deleted trace of the same kind unless the approved
// plan removes it, and names the holder only when it is of the same System.
// TestCase 473b6572-1c43-48e4-ab0e-fcce875c90d8
func TestGlossaryNamesTheTraceEndpointsHeldRefusal(t *testing.T) {
	cells := strings.Split(strings.Trim(glossaryRow(t, renderedLoop(), "trace_endpoints_held"), "| "), " | ")
	if len(cells) != 4 || cells[1] != "server 409" {
		t.Fatalf("the trace_endpoints_held row must give origin server 409, the cause and what clears it: %q", cells)
	}
	row := strings.Join(cells, " | ")
	for _, want := range []string{
		"stale or deleted trace of the same link kind is revived",
		"is revived unless the approved plan removes it",
		"names the holder by id, link kind and status only when it belongs to the same System",
		"an active `implements` trace of a requirement to the file, in either direction, and an active trace of any link kind of a TestCase to its file are kept",
		"an inactive trace in the other direction does not block",
		"traces list --entity-type <type> [--entity-id <id>] --status deleted",
	} {
		if !strings.Contains(row, want) {
			t.Errorf("the trace_endpoints_held row does not say %q: %s", want, row)
		}
	}
	// Epic 629 G1: --entity-type is required, so every traces list hint names it.
	assertTraceListHintsNameTheEntityType(t, "the trace_endpoints_held row", row)
}

// Epic 629 G1, H1: each `traces list` the text suggests with flags carries
// --entity-type, the flag the command requires (`traces list --help` aside).
func assertTraceListHintsNameTheEntityType(t *testing.T, where, text string) {
	t.Helper()
	text = strings.Join(strings.Fields(text), " ")
	for i := strings.Index(text, "traces list --"); i >= 0; {
		hint := text[i:]
		if end := strings.IndexAny(hint, "`|"); end >= 0 {
			hint = hint[:end]
		}
		if !strings.HasPrefix(hint, "traces list --entity-type ") && !strings.HasPrefix(hint, "traces list --help") {
			t.Errorf("%s suggests %q without --entity-type", where, hint)
		}
		next := strings.Index(text[i+1:], "traces list --")
		if next < 0 {
			break
		}
		i += 1 + next
	}
}

// Epic 629 H1: no `traces list` example anywhere in the rendered reference
// lacks --entity-type.
// TestCase 473b6572-1c43-48e4-ab0e-fcce875c90d8
func TestRenderedReferenceTraceListHintsNameTheEntityType(t *testing.T) {
	assertTraceListHintsNameTheEntityType(t, "the rendered CLI reference", renderCLIReference(rootCmd))
}

// Epic 629 H1: the Unreleased CHANGELOG entries give runnable traces list
// examples.
// TestCase 473b6572-1c43-48e4-ab0e-fcce875c90d8
func TestUnreleasedChangelogTraceListHintsNameTheEntityType(t *testing.T) {
	body, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	start := strings.Index(text, "## Unreleased")
	if start < 0 {
		// A release cut renamed the section: nothing is unreleased to check.
		return
	}
	section := text[start:]
	if end := strings.Index(section[1:], "\n## "); end >= 0 {
		section = section[:1+end]
	}
	assertTraceListHintsNameTheEntityType(t, "the CHANGELOG's Unreleased section", section)
}

// SR-5442, Epic 629 F9/G1: the CLI guide says what the build record keeps,
// revives and refuses, and its recovery hint names the required flags.
// TestCase 473b6572-1c43-48e4-ab0e-fcce875c90d8
func TestCLIGuideDescribesTheTraceEndpointsHeldRefusal(t *testing.T) {
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		body, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		guide := strings.Join(strings.Fields(string(body)), " ")
		start := strings.Index(guide, "An active `implements` trace of a requirement")
		if start < 0 {
			t.Fatalf("%s has no build-record holder paragraph", path)
		}
		paragraph := guide[start:]
		paragraph = paragraph[:strings.Index(paragraph, "In a linked git worktree")]
		for _, want := range []string{
			"An active `implements` trace of a requirement to the file, in either direction, and an active trace of any link kind of a TestCase to its file are kept",
			"An inactive trace in the other direction does not block",
			"names its id, link kind and status only when that trace belongs to the same System",
			"`traces list --entity-type <type> [--entity-id <id>] --status deleted`",
		} {
			if !strings.Contains(paragraph, want) {
				t.Errorf("%s does not say %q:\n%s", path, want, paragraph)
			}
		}
		assertTraceListHintsNameTheEntityType(t, path, paragraph)
	}
}

// UR-271.5: the lifecycle block and the rdd-completion-review row name the
// return as the recorded not-yet step out of IN_REVIEW.
func TestUR271_5LifecycleAndCompletionRowNameTheReturn(t *testing.T) {
	loop := renderedLoop()
	if !strings.Contains(loop, "not-yet returns IN_REVIEW to IN_PROGRESS") {
		t.Error("missing return lifecycle")
	}
	row := phaseRow(t, loop, "| Epic completion |")
	for _, want := range []string{"epics plan return-to-implementation <id> --reason", "[rdd-epic-complete](rdd/skills/rdd-epic-complete/SKILL.md)"} {
		if !strings.Contains(row, want) {
			t.Errorf("completion lookup missing %q", want)
		}
	}
}

// SR-1636.2: epics plan --help states the trace rule and stale trace behavior.
func TestSR1636_2PlanHelpStatesTheTraceRule(t *testing.T) {
	out, err := runRoot(t, "epics", "plan", "--help")
	help := strings.Join(strings.Fields(out), " ")
	if err != nil || !strings.Contains(help, "An Epic's plan is one JSON object") {
		t.Fatalf("epics plan --help printed no plan help (err %v): %q", err, out)
	}
	for _, want := range []string{
		"Adding, changing or removing a trace needs every touched requirement in the plan",
		"Listing a stale trace does not implicitly revive it",
		"remove_traces names undeleted active or stale traces",
		"Deleted, unknown, foreign-System and out-of-plan IDs are refused",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("epics plan --help does not state %q", want)
		}
	}
}

// The messages the CLI prints for the structured plan refusals (the server's
// error.message), which their glossary rows are keyed on.
const (
	reasonRequiredMessage      = "Give the human's answer as a non-empty reason, such as a USER: source."
	invalidActorMessage        = "Name an agent with a non-empty agent slug, or send no actor so the signed-in person is the actor."
	presentationRequiredPrefix = "Present the exact completion bundle the human answered"
	presentationChangedPrefix  = "The completion bundle changed after the human saw it"
)

// SR-1636.1: the glossary names the two trace refusals by their bare text and
// the reason, actor and return-bundle refusals by the message the CLI prints,
// each with its origin, error code, cause and what clears it.
func TestSR1636_1GlossaryKeysTheRefusalsOnTheirPrintedText(t *testing.T) {
	loop := renderedLoop()
	for _, want := range []struct{ key, origin, code string }{
		{"trace requirement outside plan", "server 422", ""},
		{"trace criterion has other epic", "server 422", ""},
		{reasonRequiredMessage, "server 422", "`reason_required`"},
		{invalidActorMessage, "server 422", "`invalid_actor`"},
	} {
		cells := strings.Split(strings.Trim(glossaryRow(t, loop, want.key), "| "), " | ")
		if len(cells) != 4 || !strings.HasPrefix(cells[1], want.origin) || !strings.Contains(cells[1], want.code) || cells[2] == "" || cells[3] == "" {
			t.Errorf("the %q row must give origin %s, error code %s, the cause and what clears it: %q", want.key, want.origin, want.code, cells)
		}
	}
}

// SR-1636.3: the wrong-state row is keyed on the stable part of every printed
// lifecycle message and lists each plan write with the state it needs.
func TestSR1636_3WrongStateRowIsKeyedOnThePrintedLifecycleMessage(t *testing.T) {
	row := glossaryRow(t, renderedLoop(), "; the Epic is")
	for _, want := range []string{
		"`invalid_lifecycle_state`", "server 409",
		"`save` and `approve-implementation` need PROPOSED", "`submit-review` IN_PROGRESS",
		"`return-to-implementation` and `approve-completion` IN_REVIEW",
	} {
		if !strings.Contains(row, want) {
			t.Errorf("the wrong-state row does not say %q: %s", want, row)
		}
	}
}

// SR-1638.3: the reference, both CLI guides and the return help show the return
// with its completion bundle, after epics gates presentation, and name its
// refusals by their printed messages.
func TestReturnUsesCurrentStateWithoutAFile(t *testing.T) {
	loop := renderedLoop()
	for _, rule := range []string{"on current state", "even when readiness fails", "retains ownership"} {
		if !strings.Contains(strings.Join(strings.Fields(loop), " "), rule) {
			t.Errorf("missing return rule %q", rule)
		}
	}
	row := phaseRow(t, loop, "| Epic completion |")
	for _, want := range []string{"epics plan return-to-implementation <id> --reason", "[rdd-epic-complete](rdd/skills/rdd-epic-complete/SKILL.md)"} {
		if !strings.Contains(row, want) {
			t.Errorf("completion row omits %s", want)
		}
	}
	kit, err := os.ReadFile("../internal/kit/assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(kit), "return-to-implementation") || strings.Contains(string(kit), "--file <presentation.json>") {
		t.Fatal("guide has obsolete bundle upload")
	}
	help, err := runRoot(t, "epics", "plan", "return-to-implementation", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(help, "--reason string") || strings.Contains(help, "--file string") {
		t.Fatal(help)
	}
}

// SR-1638.4: the CHANGELOG section that lists the return with --file names its
// refusals by their printed messages and the server change. A release cut
// renames Unreleased to the release, so the section is found by the entry.
func TestSR1638_4ChangelogListsTheReturnWithItsBundle(t *testing.T) {
	data, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	entry := "`epics plan return-to-implementation <id> --file <presentation.json>"
	var text string
	for _, section := range strings.Split(string(data), "\n## ") {
		if section = strings.Join(strings.Fields(section), " "); strings.Contains(section, entry) {
			text = section
			break
		}
	}
	if text == "" {
		t.Fatalf("no CHANGELOG section says %q", entry)
	}
	for _, want := range []string{
		reasonRequiredMessage, invalidActorMessage, presentationRequiredPrefix, presentationChangedPrefix,
		"Requires the matching server changes",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the CHANGELOG section listing the return does not say %q", want)
		}
	}
}

// Epic 329 (A6), test case bd44c890, criterion a7fba45b: the reference's
// completion row closes only backlog, gap and tooling records by the Epic and
// never an assumed default; its triage row delegates routing plan-delivered
// records to rdd-plan, directly routes an assumed default only for its first
// routing without a plan save or return to planning, and says moving one that
// is already routed needs the person's own words; the
// help of `backlog update` says where the USER: source goes for each
// disposition and that after its first routing an assumed default's
// disposition_ref changes only to a USER: source. The phrases are read with
// a6Plain, so they may wrap or carry Markdown code marks.

// a6Plain folds whitespace, drops Markdown code and emphasis marks, makes
// typographic quotes plain and lowers letters, as the kit's phrase tests do.
func a6Plain(text string) string {
	plain := strings.NewReplacer("`", "", "*", "", "’", "'").Replace(text)
	return strings.ToLower(strings.Join(strings.Fields(plain), " "))
}

func TestA6BD44C890ReferenceCompletionRowClosesNoAssumedDefault(t *testing.T) {
	row := phaseRow(t, renderedLoop(), "| Epic completion |")
	for _, want := range []string{"CLOSED by <epic id>", "[rdd-epic-complete](rdd/skills/rdd-epic-complete/SKILL.md)", "never an assumption"} {
		if !strings.Contains(row, want) {
			t.Errorf("completion lookup missing %q", want)
		}
	}
}

func TestA6BD44C890ReferenceTriageRowLimitsTheRoutingTemplate(t *testing.T) {
	loop := renderedLoop()
	row := phaseRow(t, loop, "| Epic build and verify |")
	if !strings.Contains(row, "backlog update <uuid> --file") || !strings.Contains(row, "[rdd-epic-build](rdd/skills/rdd-epic-build/SKILL.md)") {
		t.Fatal("missing triage command or procedure")
	}
	start := strings.Index(loop, "For an assumed default,")
	if start < 0 {
		t.Fatal("missing assumption routing instructions")
	}
	loop, _, _ = strings.Cut(loop[start:], "\n\n")
	for _, want := range []string{`{"disposition":"ROUTED to <epic id>"}`, "first routing", "disposition_ref", "ACCEPTED with USER:<their words>", "REJECTED with USER:<their words>"} {
		if !strings.Contains(loop, want) {
			t.Errorf("triage lookup missing %q", want)
		}
	}
}

func TestA6BD44C890BacklogUpdateHelpPlacesTheUserSource(t *testing.T) {
	cmd := newBacklogCommand(func() (*cliEnv, error) { t.Fatal("help loaded the workspace"); return nil, nil })
	cmd.SetArgs([]string{"update", "--help"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	help := a6Plain(out.String())
	if !strings.Contains(help, "update a backlog record from a json object") {
		t.Fatalf("backlog update --help printed no update help: %q", help)
	}
	for _, want := range []string{
		"every change of an assumed default's disposition but its first routing needs a user: source",
		"after with for accepted with and rejected with",
		"in the same file's disposition_ref for closed by, deferred, open and routed to",
		"after its first routing an assumed default's disposition_ref changes only to a user: source",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("the help of backlog update does not say %q: %s", want, help)
		}
	}
}

// g1ContextRefusals are the refusals of a context that disagrees with the
// System's list of contexts (Epic 340, G1). Since 25 November recording
// accepts a requirement without a context, so context_required is gone.
var g1ContextRefusals = []string{"context_name_mismatch", "context_code_conflict", "context_name_conflict", "invalid_context"}

// g1GlossaryCells returns the four cells of the glossary row keyed on key, or
// nil, without stopping the test, so every missing row is reported.
func g1GlossaryCells(loop, key string) []string {
	for _, line := range strings.Split(loop, "\n") {
		if strings.HasPrefix(line, "| `"+key+"`") {
			return strings.Split(strings.Trim(line, "| "), " | ")
		}
	}
	return nil
}

func g1Folded(text string) string { return strings.Join(strings.Fields(text), " ") }

// Epic 340 (G1), test case 94c50400: the Record existing behavior row of the
// pass-to-command map names requirements contexts. The check runs this test by
// its name.
func TestG1ListRecordRowNamesRequirementsContexts(t *testing.T) {
	row := phaseRow(t, renderedLoop(), "| Record existing behavior |")
	if !strings.Contains(row, "`requirements contexts") {
		t.Errorf("the Record existing behavior row does not name `requirements contexts`: %s", row)
	}
}

// g1NameRule is the name rule of the System's list of contexts (Epic 340, G1,
// 11 November: a human name wins), as the help of requirements contexts gives
// it.
var g1NameRule = []string{
	"the one most of the code's requirements with a name carry, ties broken alphabetically, and the code itself only when none of them has a name",
	"A requirement has no name when its name is null, blank or exactly its code; a name that differs from the code only in letter case is a name.",
	"Its other names are the other names its requirements carry, in alphabetical order; the code is one of them when some of its requirements have no name and others have one.",
}

// Epic 340 (G1), test case 94c50400: the rendered section of requirements
// contexts, from its help in requirements_context_list.go, gives the name
// rule. The check runs this test by its name.
func TestG1ListReferenceGivesTheNameRule(t *testing.T) {
	section := g1Folded(referenceSection(t, renderCLIReference(rootCmd), "modernpath requirements contexts"))
	for _, want := range g1NameRule {
		if !strings.Contains(section, want) {
			t.Errorf("the requirements contexts section does not give the name rule %q", want)
		}
	}
}

// g1GuideParagraph returns the CLI guide's paragraph, folded, that holds
// anchor, or "".
func g1GuideParagraph(guide, anchor string) string {
	for _, paragraph := range strings.Split(guide, "\n\n") {
		if folded := g1Folded(paragraph); strings.Contains(folded, anchor) {
			return folded
		}
	}
	return ""
}

// Epic 340 (G1), test case e62a7b48: the refusal glossary has a row keyed on
// each context refusal, with the origin server 422, a cause that names
// reverse-engineer record and what clears it, the invalid_context row naming a
// context_name without a context, and no context_required row; and the section
// on reverse-engineer record and the CLI guide's recording paragraph say that a
// given context is checked against the System's list and that a requirement
// may be recorded without one (25 November). The check runs this test by its
// name.
func TestG1RecordingReferenceChecksTheContextAgainstTheList(t *testing.T) {
	loop := renderedLoop()
	for _, key := range g1ContextRefusals {
		cells := g1GlossaryCells(loop, key)
		if cells == nil {
			t.Errorf("the refusal glossary has no row keyed %q", key)
			continue
		}
		if len(cells) != 4 || cells[1] != "server 422" || !strings.Contains(cells[2], "reverse-engineer record") || cells[3] == "" {
			t.Errorf("the %q row must give origin server 422, a cause naming reverse-engineer record and what clears it: %q", key, cells)
		}
		if strings.Contains(strings.Join(cells, " | "), "needs a context") {
			t.Errorf("the %q row still says that a requirement needs a context: %q", key, cells)
		}
	}
	if cells := g1GlossaryCells(loop, "invalid_context"); len(cells) == 4 && !strings.Contains(cells[2], "a `context_name` without a context") {
		t.Errorf("the invalid_context row's cause does not name a `context_name` without a context: %q", cells[2])
	}
	if cells := g1GlossaryCells(loop, "context_required"); cells != nil {
		t.Errorf("the refusal glossary still has a context_required row: %q", cells)
	}

	guide, err := fs.ReadFile(kit.Assets(), "assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]string{
		"the reverse-engineer record section": g1Folded(referenceSection(t, renderCLIReference(rootCmd), "modernpath reverse-engineer record")),
		"the CLI guide's recording paragraph": g1GuideParagraph(string(guide), "The server checks the requirements of one request in order"),
	}
	for name, text := range texts {
		if text == "" {
			t.Errorf("%s is missing", name)
			continue
		}
		for _, want := range []string{
			"Give every new requirement a context from the System's list of contexts",
			"is recorded without a context",
			"requirements contexts",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
		if strings.Contains(text, "needs a context") {
			t.Errorf("%s still says that a requirement needs a context", name)
		}
	}
}

// Epic 340 (G1), test case b71f8e62: the rendered sections of requirements
// set-context and requirements update say that a requirement takes the name
// the System's list gives a listed context, no longer that a missing name
// defaults to the code; and the glossary rows of the refusals regrouping shares
// with recording name both commands. The check runs this test by its name.
func TestG1RegroupReferenceGivesTheListsNameAndRefusals(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	for path, stale := range map[string]string{
		"modernpath requirements set-context": "defaults to --context",
		"modernpath requirements update":      "context_name defaults to context",
	} {
		section := g1Folded(referenceSection(t, ref, path))
		if !strings.Contains(section, "takes the name the System's list gives that context") {
			t.Errorf("the %s section does not say that a requirement takes the name the System's list gives that context", path)
		}
		if strings.Contains(section, stale) {
			t.Errorf("the %s section still says %q", path, stale)
		}
	}
	loop := renderedLoop()
	for _, key := range []string{"context_code_conflict", "context_name_conflict", "invalid_context"} {
		cells := g1GlossaryCells(loop, key)
		if len(cells) != 4 || !strings.Contains(cells[2], "requirements set-context") || !strings.Contains(cells[2], "requirements update") {
			t.Errorf("the %q row's cause must name requirements set-context and requirements update: %q", key, cells)
		}
	}
}

// Epic 341 (G3), test case 3981fe20 (TC-G3-19): the kit's copy of the CLI
// guide, opened as the tests above open it, says that each requirement entry
// may carry what_it_has, that a different value replaces the stored one
// without a new revision and that check fails on a value the server refuses;
// its roadmap selection section gives the basis recorded its words as one of
// the codes, like B4's codes, and no longer calls it a planned change (B4
// wrote "a planned change (Epic 341) adds recorded"). The phrases are compared
// with g3Plain.
func TestG3_3981fe20_CLIGuideGivesTheRulesForWhatItHas(t *testing.T) {
	body, err := os.ReadFile("../internal/kit/assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := g3Plain(string(body))
	for _, phrase := range []string{
		"Each requirement entry may carry what_it_has",
		"replaces the stored one without a new revision",
		"check also fails on a what_it_has value the server refuses",
	} {
		if !strings.Contains(guide, g3Plain(phrase)) {
			t.Errorf("the kit's CLI guide does not say %q", phrase)
		}
	}
	section, names := b4f3GuideSelectionSection(string(body))
	if section == "" {
		t.Fatal("the kit's CLI guide has no section whose heading names a selection and that documents roadmap selection")
	}
	if phrase := "recorded by reverse engineering"; !strings.Contains(g3Plain(section), phrase) {
		t.Errorf("the CLI guide's roadmap selection section (%s) does not give the basis recorded the words %q", strings.Join(names, "; "), phrase)
	}
	if phrase := `- recorded, "recorded by reverse engineering"`; !strings.Contains(g3Plain(section), phrase) {
		t.Errorf("the CLI guide's roadmap selection section (%s) does not list the code recorded as %q, as it lists B4's codes", strings.Join(names, "; "), phrase)
	}
	if stale := "a planned change"; strings.Contains(g3Plain(section), stale) {
		t.Errorf("the CLI guide's roadmap selection section (%s) still calls the basis recorded %q", strings.Join(names, "; "), stale)
	}
}

// Epic 341 (G3), test case 3981fe20 (TC-G3-19): the CLI reference's section on
// reverse-engineer record gives the rules of what_it_has, says the receipt
// lists it and names the refusals invalid_what_it_has and requirement_deleted.
func TestG3_3981fe20_RecordReferenceGivesTheRulesForWhatItHas(t *testing.T) {
	section := g3Plain(referenceSection(t, renderCLIReference(rootCmd), "modernpath reverse-engineer record"))
	for _, phrase := range []string{
		"what_it_has",
		"replaces the stored one without a new revision",
		"the receipt lists what_it_has",
		"invalid_what_it_has",
		"requirement_deleted",
		"(requirement_deleted), which names the entry's position, kind and id; the request writes nothing",
	} {
		if !strings.Contains(section, phrase) {
			t.Errorf("the reverse-engineer record section of the CLI reference does not say %q", phrase)
		}
	}
}

// Epic 341 (G3), test case 3981fe20 (TC-G3-19): the refusal glossary has a row
// keyed on invalid_what_it_has and one keyed on requirement_deleted, each with
// the origin server 422, a cause naming reverse-engineer record and what clears
// it; the row of requirement_in_progress and requirement_owned names
// reverse-engineer record in its cause.
func TestG3_3981fe20_GlossaryNamesTheWhatItHasRefusals(t *testing.T) {
	loop := renderedLoop()
	for _, key := range []string{"invalid_what_it_has", "requirement_deleted"} {
		cells := g1GlossaryCells(loop, key)
		if cells == nil {
			t.Errorf("the refusal glossary has no row keyed %q", key)
			continue
		}
		if len(cells) != 4 || cells[1] != "server 422" || !strings.Contains(g3Plain(cells[2]), "reverse-engineer record") || strings.TrimSpace(cells[3]) == "" {
			t.Errorf("the %q row must give origin server 422, a cause naming reverse-engineer record and what clears it: %q", key, cells)
		}
	}
	key := "requirement_in_progress` / `requirement_owned"
	cells := g1GlossaryCells(loop, key)
	if len(cells) != 4 {
		t.Errorf("the refusal glossary has no four-cell row keyed %q: %q", key, cells)
	} else if !strings.Contains(g3Plain(cells[2]), "reverse-engineer record") {
		t.Errorf("the cause of the %q row does not name reverse-engineer record: %q", key, cells[2])
	}
}
