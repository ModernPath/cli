package cmd

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

func init() { requirementsCmd.AddCommand(newRequirementProposalCommand(cliEnvLoad)) }

func newRequirementProposalCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "proposal", Short: "Save, discover or cancel a standalone published requirement proposal"}
	for _, operation := range []string{"save", "get", "cancel"} {
		op := operation
		c := &cobra.Command{Use: op + " <requirement-UUID>", Short: map[string]string{"save": "Save exact proposed content without changing accepted content", "get": "Discover the current open proposal without mutation selectors", "cancel": "Cancel a selected proposal generation"}[op], Long: proposalLong[op], Args: cobra.ExactArgs(1)}
		c.Flags().String("kind", "", "requirement kind: user or system")
		c.Flags().Bool("json", false, "emit the complete canonical receipt")
		if op != "get" {
			c.Flags().String("file", "", "proposal JSON file, or - for stdin (required)")
			_ = c.MarkFlagRequired("file")
			c.Flags().String("reason", "", "attributed reason, 1 to 2000 bytes (required)")
			_ = c.MarkFlagRequired("reason")
		}
		c.RunE = func(cmd *cobra.Command, args []string) error {
			kind, _ := cmd.Flags().GetString("kind")
			kind = strings.TrimSuffix(kind, "_requirement")
			if !requirementUUIDPattern.MatchString(args[0]) || (kind != "user" && kind != "system") {
				return fmt.Errorf("proposal operations require a native requirement UUID and --kind user or system")
			}
			payload := map[string]any{}
			if op != "get" {
				path, _ := cmd.Flags().GetString("file")
				var err error
				payload, err = readObjectInput(cmd, path)
				if err != nil {
					return err
				}
				reason, _ := cmd.Flags().GetString("reason")
				if !validSmallChangeReason(reason) {
					return fmt.Errorf("--reason must contain 1 to 2000 bytes of nonblank text")
				}
				if err = validateProposalInput(payload, kind, op); err != nil {
					return err
				}
				payload["reason"] = reason
			}
			env, err := load()
			if err != nil {
				return err
			}
			if env.SystemID <= 0 {
				return fmt.Errorf("proposal operations require a bound System")
			}
			route := fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s/proposal", env.SystemID, kind, url.PathEscape(args[0]))
			var status int
			var body map[string]any
			if op == "get" {
				status, body, err = env.get(route)
			} else {
				method := "PUT"
				if op == "cancel" {
					method = "DELETE"
				}
				status, body, err = env.write(method, route, payload)
			}
			if err != nil {
				return err
			}
			if status < 200 || status >= 300 {
				return serverRefusal("proposal "+op+" refused", status, body)
			}
			data, ok := body["data"].(map[string]any)
			if !ok {
				return fmt.Errorf("proposal response is missing its data object")
			}
			if err = validateProposalReceipt(data, kind, args[0], env.SystemID, payload, op); err != nil {
				return err
			}
			return writeRecord(cmd, data)
		}
		root.AddCommand(c)
	}
	return root
}

// Epic 545 (criteria fcde4f4f and 117686fd): the help of save and cancel names
// the file's fields and the checks the command makes before it sends anything.
var proposalLong = map[string]string{
	"save": `Save a pending change to a published (DONE) requirement that no Epic owns: the
exact proposed content, which waits for a person's completion approval while the
accepted content stays in force. requirements update with work_status DONE,
proposal_id and proposal_generation applies it.

The file is one JSON object (--file, or - for stdin) with these top-level fields:
  ` + "`expected_revision`" + `          the requirement's current revision (required)
  ` + "`expected_generation`" + `        0 for the first save, else the current generation (required)
  ` + "`proposal_id`" + `                the proposal's id, required after the first save
  ` + "`content`" + `                    the requirement's fields to change
  ` + "`criteria`" + `                   the proposal's criteria, at most 200
  ` + "`traces`" + `                     traces to add beside the requirement's own
  ` + "`remove_traces`" + `              ids of the requirement's traces to remove
  ` + "`user_requirement_id`" + `, ` + "`scenario_id`" + ` and ` + "`supporting_system_requirement_ids`" + `
                               the user requirement scenario the change proves, or
  ` + "`no_user_requirement_reason`" + ` why it has none

In ` + "`content`" + `, a user requirement takes ` + "`title`, `description`, `detail_md`, `release_note`, `actor` and `intended_use`" + `; a system requirement takes ` + "`title`, `description`, `detail_md`, `release_note`, `boundary`, `rationale` and `verification_method`" + `. A requirement moves to another context with requirements set-context.

A criterion has ` + "`id`, `kind`, `position`, `status` (`active` or `retired`), `statement`, `given`, `when` and `then`" + `; leave ` + "`id`" + ` out for a new criterion. A criterion whose text changes gets a new ` + "`id`" + `. When ` + "`criteria`" + ` is sent, a criterion left out or marked ` + "`retired`" + ` is retired at completion.

A trace has ` + "`id`, `source_type`, `source_id`, `source_integer_id`, `target_type`, `target_id`, `target_integer_id` and `link_kind`" + `; a trace to a new criterion goes in a later save, with the ` + "`id`" + ` the save printed.

A ` + "`criteria`, `traces` or `remove_traces`" + ` list the file sends replaces that list of the current generation; a key the file leaves out keeps it, so a later save that adds a trace sends every trace the earlier save added too.

Before it sends anything, the command refuses a top-level field it does not take, ` + "`context` or `context_name`" + ` in ` + "`content`" + ` (requirements set-context changes a context), and ` + "`repository_key`, `path` or `revision`" + ` in a trace (reverse-engineer record links a source file by its path).

The receipt gives the proposal's ` + "`proposal_id`" + `, ` + "`proposal_generation`" + `, canonical ` + "`content`, `criteria`" + ` (with the ids the server gave) and ` + "`traces`" + `, and ` + "`saved_by`, `saved_at` and `reason`" + ` of the save that made the generation.

Example file (a later save: it keeps the criteria and the implements trace the
first save added, and adds the test link to the criterion that save gave
44444444-4444-4444-8444-444444444444):
{
  "expected_revision": 3,
  "expected_generation": 1,
  "proposal_id": "22222222-2222-4222-8222-222222222222",
  "content": {"description": "Refunds are compared with the ledger every night."},
  "criteria": [
    {"id": "33333333-3333-4333-8333-333333333333", "kind": "criterion", "position": 0, "status": "active", "statement": "A matched refund is marked reconciled"},
    {"id": "44444444-4444-4444-8444-444444444444", "kind": "criterion", "position": 1, "status": "active", "statement": "An unmatched refund older than 90 days is flagged"}
  ],
  "traces": [
    {"source_type": "system_requirement", "source_id": "11111111-1111-4111-8111-111111111111", "target_type": "source_file", "target_id": "55555555-5555-4555-8555-555555555555", "link_kind": "implements"},
    {"source_type": "test_case", "source_id": "66666666-6666-4666-8666-666666666666", "target_type": "criterion", "target_id": "44444444-4444-4444-8444-444444444444", "link_kind": "verifies"}
  ],
  "no_user_requirement_reason": "Internal reconciliation check"
}`,
	"cancel": `Cancel the pending change. The file holds exactly ` + "`proposal_id`" + ` and
` + "`expected_generation`" + `, the generation the cancellation closes; the command refuses any
other field before it sends anything. The accepted content and its history stay
as they are.`,
}

// proposalFields lists the top-level fields a save or a cancel file takes.
func proposalFields(op string) []string {
	if op == "save" {
		return []string{"expected_revision", "expected_generation", "proposal_id", "content", "criteria", "traces", "remove_traces", "user_requirement_id", "scenario_id", "supporting_system_requirement_ids", "no_user_requirement_reason"}
	}
	return []string{"proposal_id", "expected_generation"}
}

// fieldWords joins fields as "a, b and c".
func fieldWords(fields []string) string {
	if len(fields) < 2 {
		return strings.Join(fields, "")
	}
	return strings.Join(fields[:len(fields)-1], ", ") + " and " + fields[len(fields)-1]
}

func validSmallChangeReason(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= 2000
}

func validateProposalInput(payload map[string]any, kind, op string) error {
	// Epic 545 (criterion 117686fd): the first unknown field in name order,
	// followed by the fields the command takes.
	fields := proposalFields(op)
	allowed := make(map[string]bool, len(fields))
	for _, field := range fields {
		allowed[field] = true
	}
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !allowed[key] {
			return fmt.Errorf("unsupported proposal field %q; %s takes %s", key, op, fieldWords(fields))
		}
	}
	generation, ok := numberAsInt(payload["expected_generation"])
	if !ok || generation < 0 {
		return fmt.Errorf("expected_generation must be a nonnegative integer")
	}
	if op == "cancel" || generation > 0 {
		if !requirementUUIDPattern.MatchString(str(payload, "proposal_id")) {
			return fmt.Errorf("proposal_id must name the selected proposal UUID")
		}
	}
	if id, exists := payload["proposal_id"]; exists && !requirementUUIDPattern.MatchString(fmt.Sprint(id)) {
		return fmt.Errorf("proposal_id must be a UUID")
	}
	if op == "cancel" {
		if generation == 0 {
			return fmt.Errorf("cancellation requires a positive expected_generation")
		}
		return nil
	}
	revision, ok := numberAsInt(payload["expected_revision"])
	if !ok || revision < 0 {
		return fmt.Errorf("expected_revision must be a nonnegative integer")
	}
	if raw, exists := payload["content"]; exists {
		content, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("content must be an object")
		}
		// The server refuses a context in a proposal whatever its value.
		for _, field := range []string{"context", "context_name"} {
			if _, has := content[field]; has {
				return fmt.Errorf("proposal content field %q is not saved with a proposal; a published requirement moves to another context with requirements set-context", field)
			}
		}
		if err := validateRequirementContent(content, kind, false); err != nil {
			return err
		}
	}
	// The server refuses a trace that names its source file by path, whatever the value.
	if items, ok := payload["traces"].([]any); ok {
		for _, item := range items {
			if row, ok := item.(map[string]any); ok {
				for _, field := range []string{"repository_key", "path", "revision"} {
					if _, has := row[field]; has {
						return fmt.Errorf("proposal trace field %q is not saved with a proposal; reverse-engineer record links a source file by its path", field)
					}
				}
			}
		}
	}
	for _, field := range []string{"criteria", "traces"} {
		if raw, exists := payload[field]; exists {
			if err := validateUpdateArray(field, raw); err != nil {
				return err
			}
			items := raw.([]any)
			limit := 1000
			if field == "criteria" {
				limit = 200
				for _, v := range items {
					row := v.(map[string]any)
					if row["status"] == "superseded" {
						return fmt.Errorf("proposal criterion status must be active or retired")
					}
				}
			}
			if len(items) > limit {
				return fmt.Errorf("proposal exceeds %s limit %d", field, limit)
			}
		}
	}
	if raw, exists := payload["remove_traces"]; exists {
		if err := validateUUIDArray("remove_traces", raw); err != nil {
			return err
		}
		if len(raw.([]any))+lenAny(payload["traces"]) > 1000 {
			return fmt.Errorf("proposal exceeds 1000 structural declarations")
		}
	}
	return validateSmallChangeOutcome(payload, false)
}

func validateUUIDArray(field string, value any) error {
	items, ok := value.([]any)
	if !ok {
		return fmt.Errorf("%s must be an array of UUIDs", field)
	}
	seen := map[string]bool{}
	for _, v := range items {
		id, ok := v.(string)
		if !ok || !requirementUUIDPattern.MatchString(id) || seen[strings.ToLower(id)] {
			return fmt.Errorf("%s must contain distinct UUIDs", field)
		}
		seen[strings.ToLower(id)] = true
	}
	return nil
}

func validateProposalReceipt(data map[string]any, kind, id string, systemID int, input map[string]any, op string) error {
	invalid := fmt.Errorf("proposal response does not confirm the requested identity and generation")
	sid, _ := numberAsInt(data["system_id"])
	generation, ok := numberAsInt(data["proposal_generation"])
	if sid != int64(systemID) || data["requirement_kind"] != kind+"_requirement" || !strings.EqualFold(str(data, "requirement_id"), id) || !requirementUUIDPattern.MatchString(str(data, "proposal_id")) || !ok || generation <= 0 {
		return invalid
	}
	if selected, exists := input["proposal_id"]; exists && selected != data["proposal_id"] {
		return invalid
	}
	if op == "cancel" {
		expected, _ := numberAsInt(input["expected_generation"])
		if generation != expected || (data["result"] != "cancelled" && data["result"] != "unchanged") {
			return invalid
		}
		return nil
	}
	if (op == "get" && data["result"] != "current") || (op == "save" && data["result"] != "created" && data["result"] != "updated" && data["result"] != "unchanged") {
		return invalid
	}
	baseline, valid := numberAsInt(data["baseline_revision"])
	if !valid || baseline < 0 {
		return invalid
	}
	if expected, exists := input["expected_revision"]; exists {
		revision, _ := numberAsInt(expected)
		if revision != baseline {
			return invalid
		}
	}
	if expected, exists := input["expected_generation"]; exists {
		g, _ := numberAsInt(expected)
		if generation != g+1 {
			return invalid
		}
	}
	if _, ok := data["content"].(map[string]any); !ok {
		return invalid
	}
	for _, field := range []string{"criteria", "traces", "remove_traces"} {
		if _, ok := data[field].([]any); !ok {
			return invalid
		}
	}
	return nil
}
