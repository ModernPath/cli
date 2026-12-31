package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	requirementsCmd.AddCommand(newRequirementCreateCommand(cliEnvLoad))
}

func newRequirementCreateCommand(load func() (*cliEnv, error)) *cobra.Command {
	command := &cobra.Command{
		Use: "create", Short: "Create a requirement in the bound System", Args: cobra.NoArgs,
		Long: `Create a user or system requirement for new behavior. Supply a JSON object
with title and optional content fields using --file or --file - for stdin.
A requirement belongs to an Epic or is a small change. For a user requirement,
name its Epic with --epic or its small change's system requirement with --small-change.
For a system requirement, --epic is optional.
The server assigns its UUID, display reference, revision 0 and DRAFT
status. Use the returned kind and UUID in an Epic plan to propose acceptance
criteria and requirement changes. Example: {"title":"Rotate signing keys","description":"Keys can be rotated without interrupting requests"}.` + epicDraftHelp,
	}
	command.Flags().String("kind", "", "requirement kind: user or system (required)")
	command.Flags().String("file", "", "requirement content JSON file, or - for stdin (required)")
	command.Flags().Int64("epic", 0, "Epic id for the new requirement")
	command.Flags().String("small-change", "", "system requirement UUID or display reference for a small change")
	command.Flags().Bool("json", false, "emit the creation receipt as JSON")
	_ = command.MarkFlagRequired("kind")
	_ = command.MarkFlagRequired("file")
	command.RunE = func(cmd *cobra.Command, _ []string) error {
		kind, _ := cmd.Flags().GetString("kind")
		if kind != "user" && kind != "system" {
			return fmt.Errorf("--kind must be user or system")
		}
		// cd567cb4: validate placement before loading the workspace or looking up a reference.
		epic, _ := cmd.Flags().GetInt64("epic")
		smallChange, _ := cmd.Flags().GetString("small-change")
		hasEpic, hasChange := cmd.Flags().Changed("epic"), cmd.Flags().Changed("small-change")
		if kind == "user" && hasEpic == hasChange {
			return fmt.Errorf("--kind user requires exactly one of --epic or --small-change")
		}
		if kind == "system" && hasChange {
			return fmt.Errorf("--small-change is only valid with --kind user")
		}
		if hasEpic && epic <= 0 {
			return fmt.Errorf("--epic requires a positive Epic id")
		}
		if hasChange && !requirementUUIDPattern.MatchString(smallChange) {
			if inferred, valid := requirementKindFromDisplayRef(smallChange); !valid || inferred != "system" {
				return fmt.Errorf("--small-change requires a system requirement UUID or SR-<number>-<revision>")
			}
		}
		path, _ := cmd.Flags().GetString("file")
		payload, err := readObjectInput(cmd, path)
		if err != nil {
			return err
		}
		if err := validateRequirementCreate(payload, kind); err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("requirement creation requires a bound System")
		}
		payload["system_id"] = env.SystemID
		if hasEpic {
			payload["epic_id"] = epic
		}
		if hasChange {
			if !requirementUUIDPattern.MatchString(smallChange) {
				route := fmt.Sprintf("/api/compliance/requirements/by-ref/%s?system_id=%d", strings.ToUpper(smallChange), env.SystemID)
				body, err := nativeGetData(env, route, "small change requirement", true)
				if err != nil {
					return err
				}
				data := body["data"].(map[string]any)
				entity := data["entity"].(map[string]any)
				if !strings.EqualFold(str(data, "display_id"), smallChange) || !requirementUUIDPattern.MatchString(str(entity, "id")) {
					return fmt.Errorf("--small-change lookup returned a different reference or missing identity")
				}
				smallChange = str(entity, "id")
			}
			payload["small_change_requirement_id"] = smallChange
		}
		status, body, err := env.write("POST", "/api/compliance/"+kind+"-requirements", payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("requirement creation refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("requirement creation response is missing its data object")
		}
		if sid, ok := numberAsInt(data["system_id"]); !ok || sid != int64(env.SystemID) {
			return fmt.Errorf("created requirement belongs to a different System or has no System identity")
		}
		id, _ := data["id"].(string)
		ref, _ := data["display_ref"].(string)
		title, _ := data["title"].(string)
		revision, validRevision := numberAsInt(data["revision"])
		if !requirementUUIDPattern.MatchString(id) || ref == "" || strings.TrimSpace(title) == "" || data["requirement_kind"] != kind+"_requirement" ||
			(data["work_status"] != "DRAFT" && data["work_status"] != "PROPOSED") || !validRevision || revision != 0 {
			return fmt.Errorf("requirement creation response is missing its identity or initial state")
		}
		return writeRecord(cmd, map[string]any{
			"id": id, "display_ref": ref, "requirement_kind": data["requirement_kind"],
			"title": data["title"], "system_id": data["system_id"], "work_status": data["work_status"], "revision": data["revision"],
		})
	}
	return command
}

func validateRequirementCreate(payload map[string]any, kind string) error {
	return validateRequirementContent(payload, kind, true)
}

func validateRequirementContent(payload map[string]any, kind string, requireTitle bool) error {
	if len(payload) == 0 && !requireTitle {
		return fmt.Errorf("requirement content must contain at least one editable field")
	}
	allowed := map[string]bool{}
	for _, field := range strings.Fields("title description context context_name release_note detail_md") {
		allowed[field] = true
	}
	fields := "actor intended_use"
	if kind == "system" {
		fields = "boundary rationale verification_method"
	}
	for _, field := range strings.Fields(fields) {
		allowed[field] = true
	}
	for field, value := range payload {
		if !allowed[field] {
			return fmt.Errorf("unsupported %s requirement field %q", kind, field)
		}
		if value != nil {
			if _, ok := value.(string); !ok {
				return fmt.Errorf("requirement field %q must be a string or null", field)
			}
		}
	}
	title, hasTitle := payload["title"]
	titleText, _ := title.(string)
	if (requireTitle || hasTitle) && strings.TrimSpace(titleText) == "" {
		return fmt.Errorf("requirement title is required")
	}
	return nil
}

func validateRequirementGrouping(payload map[string]any) error {
	context, hasContext := payload["context"]
	name, hasName := payload["context_name"]
	if !hasContext && !hasName {
		return nil
	}
	contextText, ok := context.(string)
	if !ok || strings.TrimSpace(contextText) == "" || len(contextText) > 255 {
		return fmt.Errorf("context must contain 1 to 255 bytes of nonblank text")
	}
	if !hasName {
		name = context
	}
	nameText, ok := name.(string)
	if !ok || strings.TrimSpace(nameText) == "" || len(nameText) > 255 {
		return fmt.Errorf("context_name must contain 1 to 255 bytes of nonblank text")
	}
	return nil
}
