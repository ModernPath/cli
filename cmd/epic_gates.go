package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func init() { epicsCmd.AddCommand(newEpicGatesCommand(cliEnvLoad)) }

var reviewUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func newEpicGatesCommand(load func() (*cliEnv, error)) *cobra.Command {
	group := &cobra.Command{Use: "gates", Short: "Check named RDD preconditions and record Epic verification and reviews", Long: epicGatesHelp + epicDraftHelp}
	check := &cobra.Command{Use: "check <epic-id>", Short: "Record a gate check and return readiness and every missing condition", Args: cobra.ExactArgs(1)}
	check.Flags().String("phase", "plan-ready", "plan-ready | implementation | completion-review | completion")
	check.Flags().Bool("json", false, "Emit the complete readiness report as JSON")
	check.Flags().String("git-sha", "", "Full Git SHA for the audit record (defaults to checkout HEAD)")
	check.RunE = func(cmd *cobra.Command, args []string) error {
		phase, _ := cmd.Flags().GetString("phase")
		switch phase {
		case "plan-ready", "implementation", "completion-review", "completion":
		default:
			return fmt.Errorf("invalid phase %q", phase)
		}
		revision, _ := cmd.Flags().GetString("git-sha")
		provenance, err := epicCheckGitProvenance(revision, cmd.Flags().Changed("git-sha"))
		if err != nil {
			return err
		}
		provenance["phase"] = phase
		data, err := epicGateCall(cmd, load, args[0], "POST", "/gates/check", provenance)
		if err != nil {
			return err
		}
		machine, _ := cmd.Flags().GetBool("json")
		if machine {
			if err := writeCommandJSON(cmd, data); err != nil {
				return err
			}
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "Epic %s · %s · ready: %v\n", args[0], phase, data["ready"])
			writePlanReviews(cmd.OutOrStdout(), data)
			writeGateBlockers(cmd.OutOrStdout(), data["blockers"])
			fmt.Fprintf(cmd.OutOrStdout(), "RDD skills: %v\n", data["skills"])
		}
		if data["ready"] != true {
			return fmt.Errorf("Epic %s has unresolved %s conditions", args[0], phase)
		}
		return nil
	}
	group.AddCommand(check)
	for _, op := range []struct {
		name, suffix, help string
		write              bool
	}{
		{"review-bundle", "/review-bundle", "Read current content and evidence for separate review", false},
		{"presentation", "/completion-presentation", "Read current content, reviews and completion readiness", false},
		{"review", "/phase-reviews", "Record an attributable independent plan or implementation review", true},
		{"resolve", "/resolve-finding", "Record the resolution of a material review finding", true},
		{"decision", "/answer-decision", "Record an explicit answer to a declared human decision", true},
		{"declare-decision", "/declare-decision", "Retain a decision question and issue its identity for the plan", true},
		{"confirm-removal", "/confirm-removal", "Record a workspace member's confirmation of a requirement the saved plan retires", true},
		{"recover-legacy", "/recover-legacy", "Apply an explicit human decision to return an active legacy plan to planning", true},
	} {
		op := op
		c := &cobra.Command{Use: op.name + " <epic-id>", Short: op.help, Long: epicGateOperationHelp[op.name], Args: cobra.ExactArgs(1)}
		c.Flags().Bool("json", false, "Emit JSON")
		if op.name == "review-bundle" {
			c.Flags().String("phase", "", "Include Epic context, reviews and readiness for this phase")
		}
		if op.write {
			c.Flags().String("file", "-", "JSON input file, or - for standard input")
		}
		c.RunE = func(cmd *cobra.Command, args []string) error {
			var payload any
			method := "GET"
			suffix := op.suffix
			load := load
			if op.write {
				method = "POST"
				file, _ := cmd.Flags().GetString("file")
				object, err := commandObject(cmd, file)
				if err != nil {
					return err
				}
				payload = object
				// Epic 624 (SR-5405): the file is checked against the server's
				// schema before it is sent; the schema read and the write share
				// one environment load.
				if op.name == "review" {
					load = onceLoad(load)
					if err := checkReviewFile(cmd, load, args[0], object); err != nil {
						return err
					}
				}
				// {"items":[...]} declares or answers a batch in one call (Epic 321).
				if _, batch := object["items"]; batch && (op.name == "decision" || op.name == "declare-decision") {
					suffix += "s"
				}
			}
			if op.name == "review-bundle" {
				phase, _ := cmd.Flags().GetString("phase")
				if phase != "" {
					switch phase {
					case "plan-ready", "implementation", "completion-review", "completion":
						suffix += "?phase=" + phase
					default:
						return fmt.Errorf("invalid phase %q", phase)
					}
				}
			}
			data, err := epicGateCall(cmd, load, args[0], method, suffix, payload)
			if err != nil {
				return err
			}
			return writeCommandJSON(cmd, data)
		}
		group.AddCommand(c)
	}
	group.AddCommand(newEpicGatesSchemaCommand(load))
	return group
}

// writeGateBlockers prints one "- <code>: <message>" line per blocker of a
// readiness report, each followed by what put a plan review out of date
// (causes:; trace_ids stays in --json) and the other Epics whose build named a
// file of the plan (epics:). epics gates check and the next gate of epics
// build record (Epic 622, SR-5397) print it.
// writePlanReviews prints a PROPOSED Epic's plan reviews of the planning cycle
// and how many of three are left (Epic 652, SR-5524). A report without
// plan_reviews prints nothing.
func writePlanReviews(out io.Writer, report map[string]any) {
	reviews, ok := report["plan_reviews"].(map[string]any)
	if !ok {
		return
	}
	count, countOK := numberAsInt(reviews["count"])
	remaining, remainingOK := numberAsInt(reviews["remaining"])
	if !countOK || !remainingOK {
		return
	}
	fmt.Fprintf(out, "plan reviews: %d of 3 (%d left)\n", count, remaining)
}

func writeGateBlockers(out io.Writer, raw any) {
	blockers, _ := raw.([]any)
	for _, item := range blockers {
		b, ok := item.(map[string]any)
		if !ok {
			continue
		}
		fmt.Fprintf(out, "- %s: %s\n", b["code"], b["message"])
		if causes := blockerCauses(b["causes"]); len(causes) > 0 {
			fmt.Fprintf(out, "  causes: %s\n", strings.Join(causes, ", "))
		}
		if epics := blockerEpicIDs(b["epic_ids"]); len(epics) > 0 {
			fmt.Fprintf(out, "  epics: %s\n", strings.Join(epics, ", "))
		}
	}
}

// blockerEpicIDs reads a blocker's `epic_ids`, a list of whole numbers, as
// the text to print. A JSON number decodes as float64 or json.Number.
func blockerEpicIDs(raw any) []string {
	list, _ := raw.([]any)
	ids := make([]string, 0, len(list))
	for _, item := range list {
		switch id := item.(type) {
		case float64:
			if id == float64(int64(id)) {
				ids = append(ids, strconv.FormatInt(int64(id), 10))
			}
		case json.Number:
			if whole, err := id.Int64(); err == nil {
				ids = append(ids, strconv.FormatInt(whole, 10))
			}
		}
	}
	return ids
}

// blockerCauses reads a blocker's `causes`, a list of names.
func blockerCauses(raw any) []string {
	list, _ := raw.([]any)
	names := make([]string, 0, len(list))
	for _, item := range list {
		if name, ok := item.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

func epicGateCall(cmd *cobra.Command, load func() (*cliEnv, error), address, method, suffix string, payload any) (map[string]any, error) {
	id, err := strconv.ParseInt(address, 10, 64)
	if err != nil || id <= 0 {
		return nil, fmt.Errorf("Epic ID must be a positive integer")
	}
	env, err := load()
	if err != nil {
		return nil, err
	}
	var status int
	var response map[string]any
	path := epicScopedPath(env, id, suffix)
	if method == "GET" {
		status, response, err = env.get(path)
	} else {
		status, response, err = env.write(method, path, payload)
	}
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		if problem, ok := response["error"].(map[string]any); ok && problem["gate"] != nil {
			_ = writeCommandJSON(cmd, problem["gate"])
		}
		return nil, serverRefusal("Epic gate", status, codedRefusal(response))
	}
	data, ok := response["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Epic gate response is missing data")
	}
	return data, nil
}

var fullGitSHA = regexp.MustCompile(`(?i)^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

func epicCheckGitProvenance(override string, explicit bool) (map[string]any, error) {
	provenance := map[string]any{"git_sha": nil, "git_sha_source": "unavailable", "git_dirty": nil}
	if explicit {
		if !fullGitSHA.MatchString(override) {
			return nil, fmt.Errorf("--git-sha must be a full 40- or 64-character hexadecimal Git SHA")
		}
		provenance["git_sha"] = strings.ToLower(override)
		provenance["git_sha_source"] = "explicit"
		return provenance, nil
	}
	head := gitOut(".", "rev-parse", "HEAD")
	if !fullGitSHA.MatchString(head) {
		return provenance, nil
	}
	provenance["git_sha"] = strings.ToLower(head)
	provenance["git_sha_source"] = "checkout"
	status, err := exec.Command("git", "status", "--porcelain").Output()
	if err == nil {
		provenance["git_dirty"] = len(strings.TrimSpace(string(status))) > 0
	}
	return provenance, nil
}

// codedRefusal makes a {code, message} refusal print as "<code> — <message>",
// as a refused batch item does (SR-5436, Epic 626: decision_not_in_plan on the
// single answer route). A refusal with other plain fields, such as
// invalid_lifecycle_state with current_state, prints the same way. Shapes that
// refusalBodyText prints in their own form (a batch item, a field, details, a
// reason, a winner or blockers) are kept.
func codedRefusal(response map[string]any) map[string]any {
	problem, ok := response["error"].(map[string]any)
	if !ok || str(problem, "code") == "" || str(problem, "message") == "" || response["index"] != nil {
		return response
	}
	for _, own := range []string{"index", "field", "details", "reason", "winner", "blockers"} {
		if _, has := problem[own]; has {
			return response
		}
	}
	coded := map[string]any{}
	for key, value := range response {
		coded[key] = value
	}
	coded["error"] = str(problem, "code") + " — " + str(problem, "message")
	return coded
}

// epicGateOperationHelp is the long help of a gates subcommand that has one.
var epicGateOperationHelp = map[string]string{
	// SR-5330 (Epic 617): which readiness a reviewer reads.
	"review-bundle": `Read current content and evidence for separate review.

Without --phase the answer is the review snapshot. With --phase it also holds
the Epic, its reviews, the readiness of that phase and the source files:

  plan-ready         the readiness a plan review reads
  implementation     implementation is the entry readiness before implementation
                     approval; it expects an Epic In planning
  completion-review  completion-review is the readiness an implementation review
                     reads; the review is still recorded with phase implementation
  completion         the readiness before completion approval

review.test_cases holds the TestCase of each criterion obligation and project
check, and each TestCase a verifies trace of plan.traces names, keyed by
TestCase UUID. review.missing_test_cases lists each one the bundle could not
include, in plan order (criteria, checks, then traces as obligation trace),
including a criterion whose id is missing or not a UUID, with its index in its
plan list (counted from 1) and the reason: no_test_case, not_found or
other_system.

With --phase, epic.shared_context equals the shared_context of epics get
when the Epic has one, and is null when it has none (epics get then shows
{}). epic.shared_context, review.planning_contexts and
review.impact_assessment are always present: null (or, for
planning_contexts, a null release and initiative) when the Epic has none.

review.previous_decision_definitions (SR-5435) lists, for each decision in
plan.verification.decisions that has no definition in the current planning
cycle, its latest definition of an earlier cycle as {id, title, question,
options, declared_at, planning_cycle: "previous"}, in plan order. It does not
count for any gate: declare the question again with epics gates
declare-decision, put the new ID in plan.verification.decisions, save the
plan, then answer it. The list is empty when no listed decision lacks a
current definition.`,
	// SR-5436 (Epic 626): the refusals of an answer.
	"decision": `Record an explicit answer to a declared human decision.

The file (--file, or standard input) is {"decision_id", "answer", "source"},
or {"items": [...]} with up to 200 such answers in one atomic batch. The
source starts with USER: and holds the person's own answer.

A decision declared in this planning cycle that the saved plan does not list
is refused with decision_not_in_plan: add its ID to
plan.verification.decisions, save the plan with epics plan save, then answer
it. A decision of an earlier planning cycle is refused with
decision_from_previous_cycle. Any other unknown ID, an ID that is not a UUID,
an answer that is not text or a source without USER: is refused with
invalid_human_decision. A refused batch names the item's index and writes
nothing.`,
	// The finding shape is what Core.Planning.EpicPhaseRecords keeps.
	"review": `Record an attributable independent plan or implementation review.

The file (--file, or standard input) is one JSON object:

  {"phase": "plan" | "implementation",
   "reviewer_context": "<the separate context the review ran in>",
   "criteria": ["<each active criterion UUID of the plan, once>"],
   "obligations": ["<each obligation id in verification.criteria, once>"],
   "reason": "<the review's conclusion>",
   "findings": [{"severity": "material" | "note", "description": "<what is wrong and what to change>"}],
   "scope_implemented": true | false,
   "resolutions": [{"review_id": "<earlier review UUID>", "finding_id": "<its finding UUID>", "reason": "<resolution>"}]}

A finding has two fields: severity, material or note, and a description that
is not empty. The server gives each finding an id and stores no other field.
Use "findings": [] when there are none. Example finding:

  {"severity": "material", "description": "Criterion 'Order total' has no test for an order with no items. Add a test case and its verifies trace."}

An unresolved material finding blocks the gates until epics gates resolve
records its resolution. A plan review needs a reviewer_context other than the
plan's author_context. An implementation review that confirms all approved
scope sends "scope_implemented": true. Any other top-level field is refused.

resolutions is optional (Epic 622): up to 200 findings of earlier reviews of
the same phase in the current planning cycle, each resolved in the same write
as epics gates resolve would. A new note may carry its disposition:

  {"severity": "note", "description": "<the note>", "resolution": "<its disposition>"}

A material finding cannot carry a resolution. One stale or invalid item
refuses the whole write and names its index: invalid_resolution,
finding_not_found, finding_already_resolved or duplicate_items; more than 200
items is too_many_items. The answer is the stored review with resolutions (the
stored resolution records) and next_gate, the readiness of the gate that
follows for the Epic's status; it counts as the read-back. An Initiative round
review takes no resolutions.

Before it sends the file, the command reads the server's schema for the
file's phase (epics gates schema review) and checks the file against it. A
missing or unknown phase is refused first. Each fault prints as
"<field path>: <rule>", such as "scope_implemented: required" or
"findings[0].severity: must be one of material, note", and nothing is sent.
A file that passes is sent unchanged. On a server without the schema route
the command says so once and sends the file unchecked; any other failure of
the schema read sends nothing. Use epics gates schema review --phase <phase>
<id> for an example file with the Epic's current ids.`,
	// SR-4625 (criterion f5431133): the rules are the ones
	// Core.Planning.EpicPhaseRecords check_question applies, and the example
	// refusal is its message for a key it refuses.
	"declare-decision": `Declare a decision question of a Draft, Proposed or In planning Epic. The reply is the stored
record: the decision ID is its content.id, not its top-level id. Add
content.id to plan.verification.decisions and save the plan, then record
the person's answer with epics gates decision. In a batch reply, each
item's id is a decision ID.

The file (--file, or standard input) is one JSON object:

  {"question": "<the background and the question>",
   "title": "<one line that names the choice>",
   "options": [{"key": "A", "text": "<first alternative>", "recommended": true},
               {"key": "B", "text": "<second alternative>"}],
   "addressee": "<email of the workspace member the question waits for>"}

question is required. title, options and addressee are optional, and a
question takes no other field.

  question   the background and the question, as a string that is not blank.
  title      one line of 1 to 120 characters after trimming, with no line
             break or other control character. Your move shows it on the
             decision card.
  options    2 to 6 alternatives. An option needs key and text, can have
             recommended, and takes no other field:
               key          a string of 1 to 8 ASCII letters or digits, such as
                            "A" or "B", different in each option ("A" and "a"
                            are different)
               text         a string of 1 to 1000 characters that is not blank
               recommended  optional: true or false, false when left out; true
                            on at most one option
  addressee  the email of a member of the Epic's workspace, matched without
             regard to case or surrounding spaces. The reply names them as
             addressee {id, name}.

The server refuses a question that breaks a rule with invalid_human_decision
and writes nothing. The refusal names the field and says what to fix, for
example:

  invalid_human_decision — options: The first option has the key "tested_no_cap". Use a key of 1 to 8 ASCII letters or digits, such as A or B.

A batch, {"items": [<question>, ...]}, declares 1 to 200 distinct questions in
input order in one call, all or nothing. It prints
{"items":[{"index","id","question","title","options","addressee"}]}, with
title null and options empty for a question declared without them, and
addressee {id, name} only for an item that names one. A refused batch writes
nothing and names the item:
<code> — item <index> (<identity>) — <field>: <message>

<index> counts from 0, so item 1 is the second question, while an option is
named by its place, first to sixth. The <field>: part is printed only when
the refusal names a field.`,
}

const epicGatesHelp = `Check Epic readiness and record independent reviews and human decisions.

check <id> --phase plan-ready|implementation|completion-review|completion records
current readiness in the Audit Trail. A passing check does not authorize an
implementation or completion transition; each is a separate human decision.
When a plan review is out of date, the line after its blocker names the causes,
and the next line the other Epics (epics:) when the cause is other_epic_build;
--json also lists the changed stored traces in trace_ids.

Record actual outcomes with evidence record. Each criterion is ready when its
required TestCases have passing current results and scoped source and test
Traces. Builds and regression suites remain development checks. A changed result
within review scope requires a renewed implementation review.

Record a separate review with --file:
  review: {"phase":"plan|implementation","reviewer_context":"separate context",
    "criteria":["uuid"],"obligations":["uuid"],"reason":"review conclusion",
    "findings":[],"scope_implemented":false}
review checks the file against the server's schema before it sends it.
schema review --phase plan|implementation <id> prints that schema and an
example with the Epic's current ids; fill its reviewer_context and reason.
  resolve: {"review_id":"uuid","finding_id":"uuid","reason":"resolution"}
  declare-decision: {"question":"Background and the question","title":"One-line title naming the choice","options":[{"key":"A","text":"First alternative","recommended":true},{"key":"B","text":"Second alternative"}],"addressee":"name@example.com"}
addressee is optional: the email of the workspace member the question waits for,
matched without regard to case or surrounding spaces; the reply names them as
addressee {id, name}. An email of no workspace member is refused and nothing is written.
title and options are optional. title is one line of 1 to 120 characters after
trimming, with no control character; Your move shows it on the decision card.
options are 2 to 6 options of "key" (1 to 8 ASCII letters or digits, unique,
case-sensitive), "text" (1 to 1000 characters) and an optional boolean
"recommended", true on at most one. Keep the background in the question text.
Any other shape is refused with invalid_human_decision, which names the field
and what to fix, and nothing is written; declare-decision --help has an example.
  decision: {"decision_id":"declared UUID","answer":"human decision","source":"USER:..."}
  confirm-removal: {"requirement_kind":"user_requirement|system_requirement","requirement_id":"uuid","source":"USER:...","reason":"optional comment"}
confirm-removal records a removal_confirmation for one retire entry of the
saved plan of a Draft, Proposed or In planning Epic and prints the record. It counts while the saved
plan holds that entry with the same reason in the current planning cycle; a
changed reason or a return to planning needs a new confirmation.
declare-decision and decision also take a batch, {"items":[<object>, ...]}: 1 to 200
distinct items written in input order in one call, all or nothing. A batch declare
prints {"items":[{"index","id","question","title","options","addressee"}]}, with
addressee {id, name} only for an item that names one. A refused batch writes nothing and
names the failing item: <code> — item <index> (<identity>) — <field>: <message>,
the <field>: part only when the refusal names one. A refused single declare-decision
reads <code> — <field>: <message>.

Returning active work to planning requires an authorized workspace member’s explicit
human decision. It releases requirement ownership and retains draft content,
prior decisions and proof for retained criterion identities. A new plan review
and implementation approval are required. Completion approval is separate.
`
