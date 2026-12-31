package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	requirementsCmd.AddCommand(newRequirementUpdateCommand(cliEnvLoad))
}

func newRequirementUpdateCommand(load func() (*cliEnv, error)) *cobra.Command {
	command := &cobra.Command{
		Use: "update <uuid|display-ref>", Short: "Update requirement content, grouping or verified completion", Args: cobra.ExactArgs(1),
		Long: `Update draft content from a JSON object using --file or --file - for stdin.
Accepts every content field supported by requirements create, including context,
and optional criteria and traces arrays. Omission preserves each array; criteria
and traces replace their lists: a supplied array replaces its editable set, and
[] clears it, so a criterion or trace left out is retired or removed. To add,
send add_criteria and add_traces instead: entries have the shape of criteria and
traces entries, and every record not named stays as it is. Add mode never retires
or removes and needs no digest. An add_criteria entry may name an existing
criterion only with its stored text and status active: to keep it, move it, or
make a retired criterion active again. An add_traces entry may name an existing
trace only with its endpoints and link kind: to keep it, or revive a removed one
by its id. Anything else is refused as criterion_exists or trace_exists with the
id it names. One file cannot combine add_criteria or add_traces with criteria or
traces. To undo an edit that retired or removed by mistake, use requirements
restore. An edit that would retire a
criterion (left out, or sent as retired or superseded), remove or change a trace,
or clear a current test result needs --dry-run first and then --digest: the dry
run prints what the edit would retire, remove and clear and a digest, and writes
nothing; write the same file with --digest <digest>. Without a digest such an
edit is refused as dry_run_required; after the records change it is refused as
dry_run_outdated, so run the dry run again. Trace relations are implements,
verifies, derives and relates; proof and modernizes traces cannot be edited. Content edits require unowned,
never-published PROPOSED, BLOCKED, DEFERRED or standalone IN_PROGRESS
requirements. Standalone IN_PROGRESS drafts have revision 0 and no active Epic
ownership. Drafts in planning
Epics can be edited, but need a fresh plan review before implementation approval.
Context-only edits follow set-context rules: context is required, and without
context_name the requirement takes the name the System's list gives that context
(see requirements contexts), or the code for a new context; leave the name out
for a listed context. A code or name that conflicts with the list is refused.
Evidence and accepted versions stay unchanged, including on DONE requirements.
Active Epic-owned work must return to planning first.
On editable drafts, unchanged content fields alongside a grouping change also
preserve evidence; requests containing content fields still require a draft.
An IN_PROGRESS requirement can be changed by its holder. Read the current lock
with requirements get --fields work_lock. To take over, use requirements take-over
after confirming the current holder and revision. --reason optionally records why in the Audit Trail.
Unchanged values write nothing. Published content changes use requirements proposal save; accepted content stays visible.
For a standalone start, send only work_status IN_PROGRESS in the JSON file; it
cannot be combined with content, criteria, traces or source. The optional
--reason flag records why the start was requested. If the server prompts for
Release placement, review the prompt and retry with --release-choice <file>.
The server owns mandatory moves; an optional Keep choice applies only to
requirements already in another delivery Release. Start leaves revision 0 and
does not publish content. IN_REVIEW is not supported here.
For verified completion, send work_status DONE. New completion takes the
person's words once, as --reason "USER:<the person's words>" (a "source"
in the file still works and wins; an older server needs both); a refused
update reports its blockers. For ordinary new
completion, the requirement must be confirmed, unowned, never-published
PROPOSED or standalone IN_PROGRESS with at least one active criterion, active scoped implementation/test source
traces and complete current passing proof for every active criterion. Independently recorded passing pairs combine;
revision numbers and historical outcomes do not determine readiness. Changed content
must be saved before completion. Published proposals require proposal_id and
proposal_generation. New standalone completion declares either no_user_requirement_reason
or user_requirement_id, scenario_id and supporting_system_requirement_ids.
A no-UR reason never waives current proof; human completion remains separate.
Completion publishes an immutable version and increments revision once. Retrying an
unowned DONE UUID returns unchanged without new approval or fabricated history.
UUIDs require --kind user or system; an exact display reference infers its kind.

Example: modernpath requirements update SR-12-0 --file add.json   (add.json: {"add_criteria":[{"id":"<new uuid>","statement":"..."}]}; the id makes a retry safe)
Example: modernpath requirements update SR-12-0 --dry-run --file edit.json
Example: modernpath requirements update SR-12-0 --file edit.json --digest sha256:<the digest the dry run printed>`,
	}
	command.Flags().String("kind", "", "requirement kind for UUIDs: user or system")
	command.Flags().String("file", "", "requirement content JSON file, or - for stdin (required)")
	command.Flags().String("reason", "", "explanation recorded in the Audit Trail (required for new completion)")
	addReleaseChoiceFlag(command)
	command.Flags().Bool("json", false, "emit the update receipt as JSON")
	// SR-5335, SR-5336 (Epic 619): preview a draft edit, then write it with its digest.
	command.Flags().Bool("dry-run", false, "print what the edit would retire, remove and clear and its digest; write nothing")
	command.Flags().String("digest", "", "the digest a dry run of the same edit printed; needed when the edit retires, removes, changes or clears")
	_ = command.MarkFlagRequired("file")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		kind, _ := cmd.Flags().GetString("kind")
		kind = strings.TrimSuffix(kind, "_requirement")
		id := strings.ToLower(args[0])
		isUUID := requirementUUIDPattern.MatchString(id)
		if isUUID {
			if kind != "user" && kind != "system" {
				return fmt.Errorf("UUID requirement updates require --kind user or system")
			}
		} else {
			inferred, valid := requirementKindFromDisplayRef(args[0])
			if !valid {
				return fmt.Errorf("requirement must be a UUID or exact UR-<number>-<revision>/SR-<number>-<revision> reference")
			}
			if kind != "" && kind != inferred {
				return fmt.Errorf("--kind conflicts with requirement reference %q", args[0])
			}
			kind = inferred
		}
		path, _ := cmd.Flags().GetString("file")
		payload, err := readObjectInput(cmd, path)
		if err != nil {
			return err
		}
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		digest, _ := cmd.Flags().GetString("digest")
		if dryRun && cmd.Flags().Changed("digest") {
			return fmt.Errorf("--digest is for the write; leave it out with --dry-run")
		}
		if _, lifecycle := payload["work_status"]; dryRun && lifecycle {
			return fmt.Errorf("a dry run previews a draft edit; leave work_status out of the file")
		}
		if cmd.Flags().Changed("digest") && strings.TrimSpace(digest) == "" {
			return fmt.Errorf("--digest must be the digest the dry run printed")
		}
		completion := payload["work_status"] == "DONE"
		starting := payload["work_status"] == "IN_PROGRESS"
		if starting && len(payload) != 1 {
			return fmt.Errorf("standalone start must contain only work_status IN_PROGRESS")
		}
		if err := validateRequirementUpdate(payload, kind, completion); err != nil {
			return err
		}
		if status, exists := payload["work_status"]; exists && status != "DONE" && status != "IN_PROGRESS" {
			return fmt.Errorf("unsupported requirement lifecycle update %q", status)
		}
		if err := validateRequirementGrouping(payload); err != nil {
			return err
		}
		groupingOnly := true
		for field := range payload {
			if field != "context" && field != "context_name" {
				groupingOnly = false
			}
		}
		reason, _ := cmd.Flags().GetString("reason")
		if cmd.Flags().Changed("reason") {
			if strings.TrimSpace(reason) == "" || len(reason) > 2000 {
				return fmt.Errorf("--reason must contain 1 to 2000 bytes of nonblank text")
			}
			payload["reason"] = strings.TrimSpace(reason)
		}
		choice, err := readReleaseChoice(cmd)
		if err != nil {
			return err
		}
		if choice != nil && !starting {
			return fmt.Errorf("--release-choice is only valid when starting a requirement IN_PROGRESS")
		}
		if choice != nil {
			payload["release_choice"] = choice
		}
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("requirement update requires a bound System")
		}
		route := fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s", env.SystemID, kind, url.PathEscape(id))
		if dryRun {
			return requirementUpdateDryRun(cmd, env, route+"/dry-run", payload)
		}
		if strings.TrimSpace(digest) != "" {
			payload["digest"] = strings.TrimSpace(digest)
		}
		status, body, err := env.write("PATCH", route, payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			if status == 409 {
				if err := releaseChoiceRequired(body); err != nil {
					return err
				}
				// SR-5336: name the dry run to run with the same file.
				if problem, ok := body["error"].(map[string]any); ok && str(problem, "reason") == "dry_run_required" {
					return fmt.Errorf("%w\nRun: %s", serverRefusal("requirement update refused", status, body), dryRunCommand(args[0], kind, isUUID, path))
				}
			}
			return serverRefusal("requirement update refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("requirement update response is missing its data object")
		}
		if completion {
			if err := validateCompletionReceipt(data, kind, args[0], env.SystemID, payload); err != nil {
				return err
			}
			return writeRecord(cmd, data)
		}
		if starting {
			if err := validateStartReceipt(data, kind, args[0], env.SystemID); err != nil {
				return err
			}
			return writeRecord(cmd, data)
		}
		sid, _ := numberAsInt(data["system_id"])
		revision, validRevision := numberAsInt(data["revision"])
		state := str(data, "work_status")
		validIdentity := requirementUUIDPattern.MatchString(str(data, "id"))
		if isUUID {
			validIdentity = validIdentity && strings.EqualFold(str(data, "id"), id)
		} else {
			validIdentity = validIdentity && strings.EqualFold(str(data, "display_ref"), args[0])
		}
		validState := revision == 0 && (state == "PROPOSED" || state == "BLOCKED" || state == "DEFERRED" || state == "IN_PROGRESS")
		if groupingOnly {
			validState = revision >= 0 && (state == "PROPOSED" || state == "BLOCKED" || state == "DEFERRED" || state == "DONE" || state == "OBSOLETE" || (revision == 0 && state == "IN_PROGRESS"))
			// Without context_name the server answers with the list's name; any
			// nonblank name confirms the request then.
			returned, _ := data["context_name"].(string)
			name, named := payload["context_name"]
			validIdentity = validIdentity && data["context"] == payload["context"] &&
				strings.TrimSpace(returned) != "" && (!named || returned == name)
		}
		if !validIdentity || sid != int64(env.SystemID) || data["requirement_kind"] != kind+"_requirement" ||
			str(data, "display_ref") == "" || strings.TrimSpace(str(data, "title")) == "" || !validRevision || !validState {
			return fmt.Errorf("requirement update response does not confirm the requested draft identity and state")
		}
		return writeRecord(cmd, data)
	}
	return command
}

// Completion metadata belongs only to updates; creation retains its content contract.
func validateRequirementUpdate(payload map[string]any, kind string, completion bool) error {
	content := make(map[string]any)
	if completion {
		if err := validateProposalSelection(payload); err != nil {
			return err
		}
		if err := validateSmallChangeOutcome(payload, false); err != nil {
			return err
		}
	}
	for key, value := range payload {
		switch key {
		case "work_status":
			if value != "IN_PROGRESS" && !completion {
				return fmt.Errorf("unsupported %s requirement field %q", kind, key)
			}
		case "source":
			if !completion {
				return fmt.Errorf("unsupported %s requirement field %q", kind, key)
			}
			source, ok := value.(string)
			if !ok || !strings.HasPrefix(source, "USER:") || strings.TrimSpace(strings.TrimPrefix(source, "USER:")) == "" {
				return fmt.Errorf("source must name a USER decision")
			}
		case "proposal_id", "proposal_generation", "no_user_requirement_reason", "user_requirement_id", "scenario_id", "supporting_system_requirement_ids":
			if !completion {
				return fmt.Errorf("%s is only valid for completion", key)
			}
		case "criteria", "traces", "add_criteria", "add_traces":
			if completion {
				return fmt.Errorf("completion cannot contain content, criteria or traces")
			}
			// SR-5401 (Epic 623): add_criteria and add_traces entries have the
			// shape of criteria and traces entries; Core decides the rest.
			if err := validateUpdateArray(strings.TrimPrefix(key, "add_"), value); err != nil {
				return err
			}
		default:
			content[key] = value
		}
	}
	if len(content) > 0 {
		if completion {
			return fmt.Errorf("completion cannot contain content edits")
		}
		return validateRequirementContent(content, kind, false)
	}
	if len(payload) == 0 {
		return fmt.Errorf("requirement content must contain at least one editable field")
	}
	return nil
}

func validateStartReceipt(data map[string]any, kind, requested string, systemID int) error {
	invalid := fmt.Errorf("requirement update response does not confirm the requested start identity and state")
	sid, _ := numberAsInt(data["system_id"])
	revision, validRevision := numberAsInt(data["revision"])
	ref := str(data, "display_ref")
	inferred, validRef := requirementKindFromDisplayRef(ref)
	refParts := strings.Split(ref, "-")
	refRevision, refErr := strconv.ParseInt(refParts[len(refParts)-1], 10, 64)
	if !validRevision || revision != 0 || sid != int64(systemID) || !validRef || inferred != kind ||
		refErr != nil || refRevision != 0 ||
		data["requirement_kind"] != kind+"_requirement" || !requirementUUIDPattern.MatchString(str(data, "id")) ||
		strings.TrimSpace(str(data, "title")) == "" || str(data, "work_status") != "IN_PROGRESS" {
		return invalid
	}
	if result := str(data, "result"); result != "updated" && result != "unchanged" {
		return invalid
	}
	if requirementUUIDPattern.MatchString(requested) {
		if !strings.EqualFold(str(data, "id"), requested) {
			return invalid
		}
	} else if !strings.EqualFold(ref, requested) {
		return invalid
	}
	return nil
}

func validateUpdateArray(field string, value any) error {
	items, ok := value.([]any)
	if !ok {
		return fmt.Errorf("%s must be an array", field)
	}
	allowed := "id kind position status given when then statement"
	if field == "traces" {
		allowed = "id source_type source_id source_integer_id target_type target_id target_integer_id link_kind repository_key path revision"
	}
	seen := map[string]bool{}
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok || len(item) == 0 {
			return fmt.Errorf("%s entries must be nonempty objects", field)
		}
		for key, val := range item {
			if !strings.Contains(" "+allowed+" ", " "+key+" ") {
				return fmt.Errorf("unsupported %s field %q", field, key)
			}
			if val == nil && ((field == "criteria" && (key == "given" || key == "when" || key == "then" || key == "statement")) || (field == "traces" && key == "revision")) {
				continue
			}
			if key == "position" || key == "source_integer_id" || key == "target_integer_id" {
				n, ok := val.(json.Number)
				if !ok {
					return fmt.Errorf("%s must be an integer", key)
				}
				i, err := n.Int64()
				if err != nil || i < 0 || (key != "position" && i == 0) {
					return fmt.Errorf("%s must be a valid integer", key)
				}
				continue
			}
			text, ok := val.(string)
			if !ok {
				return fmt.Errorf("%s must be a string", key)
			}
			if key == "source_id" || key == "target_id" {
				if !requirementUUIDPattern.MatchString(text) {
					return fmt.Errorf("%s must be a UUID", key)
				}
			}
			if key == "id" {
				if !requirementUUIDPattern.MatchString(text) || seen[strings.ToLower(text)] {
					return fmt.Errorf("%s has an invalid or duplicate id", field)
				}
				seen[strings.ToLower(text)] = true
			}
			if key == "kind" && text != "scenario" && text != "criterion" {
				return fmt.Errorf("invalid criterion kind")
			}
			if key == "status" && text != "active" && text != "superseded" && text != "retired" {
				return fmt.Errorf("invalid criterion status")
			}
			if key == "link_kind" && text != "implements" && text != "verifies" && text != "derives" && text != "relates" {
				return fmt.Errorf("invalid trace relation")
			}
		}
	}
	return nil
}

func validateCompletionReceipt(data map[string]any, kind, requested string, systemID int, submitted map[string]any) error {
	invalid := fmt.Errorf("requirement update response does not confirm the requested completion identity and state")
	sid, _ := numberAsInt(data["system_id"])
	revision, validRevision := numberAsInt(data["revision"])
	ref := str(data, "display_ref")
	inferred, validRef := requirementKindFromDisplayRef(ref)
	parts := strings.Split(ref, "-")
	if !validRef || inferred != kind || len(parts) != 3 {
		return invalid
	}
	refRevision, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || refRevision != revision || !validRevision || revision < 0 || sid != int64(systemID) || data["requirement_kind"] != kind+"_requirement" || !requirementUUIDPattern.MatchString(str(data, "id")) || strings.TrimSpace(str(data, "title")) == "" {
		return invalid
	}
	if submitted["proposal_id"] != nil {
		actual, valid := numberAsInt(data["proposal_generation"])
		expected, _ := numberAsInt(submitted["proposal_generation"])
		if data["proposal_id"] != submitted["proposal_id"] || !valid || actual != expected || !requirementUUIDPattern.MatchString(str(data, "version_id")) {
			return invalid
		}
	}
	result := str(data, "result")
	if requirementUUIDPattern.MatchString(requested) {
		if !strings.EqualFold(str(data, "id"), requested) {
			return invalid
		}
	} else {
		requestedParts := strings.Split(requested, "-")
		oldRevision, _ := strconv.ParseInt(requestedParts[2], 10, 64)
		expectedRevision := oldRevision
		if result == "completed" {
			expectedRevision++
		}
		if !strings.EqualFold(parts[0], requestedParts[0]) || parts[1] != requestedParts[1] || revision != expectedRevision {
			return invalid
		}
	}
	if str(data, "work_status") != "DONE" || (result != "completed" && result != "unchanged") {
		return invalid
	}
	if result == "completed" {
		source, decision := str(submitted, "source"), str(submitted, "reason")
		if _, sent := submitted["source"]; !sent {
			// SR-5511 (Epic 648): with no source in the file, the reason is the person's words.
			source = strings.TrimSpace(decision)
		}
		if !strings.HasPrefix(source, "USER:") || strings.TrimSpace(strings.TrimPrefix(source, "USER:")) == "" || strings.TrimSpace(decision) == "" || str(data, "reason") != strings.TrimSpace(decision) {
			return invalid
		}
		actor, _ := numberAsInt(data["approved_by_id"])
		_, dateErr := time.Parse(time.RFC3339Nano, str(data, "approved_at"))
		if (revision != 1 && submitted["proposal_id"] == nil) || !requirementUUIDPattern.MatchString(str(data, "version_id")) || actor <= 0 || dateErr != nil || strings.TrimSpace(str(data, "reason")) == "" {
			return invalid
		}
	} else if data["version_id"] != nil && !requirementUUIDPattern.MatchString(str(data, "version_id")) {
		return invalid
	}
	return nil
}

// A missing declaration remains a server decision: already-DONE retries need none.
func validateSmallChangeOutcome(payload map[string]any, required bool) error {
	reason, noUR := payload["no_user_requirement_reason"]
	_, ur := payload["user_requirement_id"]
	_, scenario := payload["scenario_id"]
	_, supporting := payload["supporting_system_requirement_ids"]
	if noUR {
		text, ok := reason.(string)
		if !ok || !validSmallChangeReason(text) || ur || scenario || supporting {
			return fmt.Errorf("use one nonblank no_user_requirement_reason or one user requirement scenario with supporting system requirements")
		}
	} else if ur || scenario || supporting {
		if !requirementUUIDPattern.MatchString(str(payload, "user_requirement_id")) || !requirementUUIDPattern.MatchString(str(payload, "scenario_id")) || !supporting {
			return fmt.Errorf("user outcome requires user_requirement_id, scenario_id and supporting_system_requirement_ids")
		}
		if err := validateUUIDArray("supporting_system_requirement_ids", payload["supporting_system_requirement_ids"]); err != nil {
			return err
		}
	} else if required {
		return fmt.Errorf("name a user outcome or no_user_requirement_reason")
	}
	return nil
}

func validateProposalSelection(payload map[string]any) error {
	_, hasID := payload["proposal_id"]
	_, hasGeneration := payload["proposal_generation"]
	if !hasID && !hasGeneration {
		return nil
	}
	generation, valid := numberAsInt(payload["proposal_generation"])
	if !requirementUUIDPattern.MatchString(str(payload, "proposal_id")) || !hasGeneration || !valid || generation <= 0 {
		return fmt.Errorf("proposal_id and positive proposal_generation must be supplied together")
	}
	return nil
}

// dryRunCommand is the dry run of the same edit, as the operator runs it.
func dryRunCommand(target, kind string, isUUID bool, file string) string {
	command := "modernpath requirements update " + target
	if isUUID {
		command += " --kind " + kind
	}
	return command + " --dry-run --file " + file
}

// requirementUpdateDryRun sends the edit to the dry-run route (SR-5335) and
// prints the requirement as it stands, the summary, one line per item and the
// digest to write with; --json prints the server's answer.
func requirementUpdateDryRun(cmd *cobra.Command, env *cliEnv, route string, payload map[string]any) error {
	status, body, err := env.write("POST", route, payload)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return serverRefusal("requirement update dry run refused", status, body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok || data["dry_run"] != true || !strings.HasPrefix(str(data, "digest"), "sha256:") {
		return fmt.Errorf("requirement update dry run response does not confirm a dry run with a digest")
	}
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		return writeCommandJSON(cmd, data)
	}
	items := func(key string) []map[string]any {
		raw, _ := data[key].([]any)
		list := make([]map[string]any, 0, len(raw))
		for _, entry := range raw {
			if item, ok := entry.(map[string]any); ok {
				list = append(list, item)
			}
		}
		return list
	}
	text := func(item map[string]any, key string) string {
		switch value := item[key].(type) {
		case string:
			return terminalLine(value)
		case json.Number:
			return value.String()
		case float64:
			return strconv.FormatFloat(value, 'f', -1, 64)
		case nil:
			return ""
		default:
			return terminalLine(fmt.Sprint(value))
		}
	}
	retired, removed, changed, cleared := items("criteria_retired"), items("traces_removed"), items("traces_changed"), items("results_cleared")
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "Requirement %s: %s (%s, revision %s, updated %s).\n", text(data, "id"), text(data, "title"), text(data, "work_status"), text(data, "revision"), text(data, "updated_at"))
	fmt.Fprintf(out, "Would retire %d criteria, remove %d traces and clear %d test results.\n", len(retired), len(removed), len(cleared))
	for _, c := range retired {
		fmt.Fprintf(out, "retire criterion %s (position %s): %s\n", text(c, "id"), text(c, "position"), text(c, "statement"))
	}
	trace := func(verb string, t map[string]any) {
		fmt.Fprintf(out, "%s trace %s: %s %s %s %s %s\n", verb, text(t, "id"), text(t, "source_type"), text(t, "source_id"), text(t, "link_kind"), text(t, "target_type"), text(t, "target_id"))
	}
	for _, t := range removed {
		trace("remove", t)
	}
	for _, t := range changed {
		trace("change", t)
	}
	for _, r := range cleared {
		fmt.Fprintf(out, "clear test results of criterion %s and test case %s\n", text(r, "criterion_id"), text(r, "test_case_id"))
	}
	fmt.Fprintf(out, "Write with --digest %s.\n", terminalLine(str(data, "digest")))
	return nil
}
