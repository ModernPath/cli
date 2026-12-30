package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"net/url"
	"regexp"
	"strings"
)

func newRequirementGetCommand(load func() (*cliEnv, error)) *cobra.Command {
	cmd := &cobra.Command{Use: "get <uuid|display-ref>", Short: "Read a concise requirement record", Args: cobra.ExactArgs(1),
		Long: "Read a requirement in the bound System. Use --fields work_lock to read the current holder and lock revision. Use --fields delivery_releases,retained_releases or --full to include its current delivery Releases and retained completion history. The read also prints criteria_source (published, recorded or none) and planned_in_epic: when an Epic is changing the requirement it prints the Epic and the command that shows its planned criteria, when an Epic retires it it says so, and with none it says there is no published version and no active criteria. The criteria shown are the stored ones, never an Epic plan's. An older server serves neither field and nothing is printed for them."}
	kind := ""
	cmd.Flags().StringVar(&kind, "kind", "", "requirement kind for UUIDs: user or system (*_requirement names also accepted)")
	cmd.Flags().Bool("json", false, "Emit selected fields as JSON")
	cmd.Flags().String("version", "", "read one raw immutable accepted version by UUID")
	addRecordReadFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		isUUID := requirementUUIDPattern.MatchString(args[0])
		effectiveKind := strings.TrimSuffix(kind, "_requirement")
		entityType := ""
		if isUUID {
			if effectiveKind != "user" && effectiveKind != "system" {
				return fmt.Errorf("UUID requirement reads require --kind user or system")
			}
			entityType = map[string]string{"user": "user-requirements", "system": "system-requirements"}[effectiveKind]
		} else {
			inferred, valid := requirementKindFromDisplayRef(args[0])
			if !valid {
				return fmt.Errorf("requirement must be a UUID or exact UR-<number>-<revision>/SR-<number>-<revision> reference")
			}
			if effectiveKind != "" && effectiveKind != inferred {
				return fmt.Errorf("--kind conflicts with requirement reference %q", args[0])
			}
			effectiveKind = inferred
		}
		if cmd.Flags().Changed("version") {
			version, _ := cmd.Flags().GetString("version")
			if !isUUID || !requirementUUIDPattern.MatchString(version) {
				return fmt.Errorf("--version requires native requirement and version UUIDs")
			}
			for _, flag := range []string{"fields", "full"} {
				if cmd.Flags().Changed(flag) {
					return fmt.Errorf("--version returns the raw immutable snapshot; %s selection is not supported", flag)
				}
			}
			env, err := load()
			if err != nil {
				return err
			}
			if env.SystemID <= 0 {
				return fmt.Errorf("version reads require a bound System")
			}
			route := fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s/versions/%s", env.SystemID, effectiveKind, url.PathEscape(args[0]), url.PathEscape(version))
			body, err := nativeGetData(env, route, "requirement version", false)
			if err != nil {
				return err
			}
			data := body["data"].(map[string]any)
			sid, _ := numberAsInt(data["system_id"])
			if sid != int64(env.SystemID) || data["requirement_kind"] != effectiveKind+"_requirement" || !strings.EqualFold(str(data, "requirement_id"), args[0]) || !strings.EqualFold(str(data, "id"), version) {
				return fmt.Errorf("version response does not confirm requested requirement and version identity")
			}
			return writeRecord(cmd, data)
		}
		allowed := requirementDetailFields(effectiveKind)
		if err := validateRecordSelection(cmd, allowed); err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		var route string
		if isUUID {
			route = "/api/compliance/" + entityType + "/" + url.PathEscape(args[0]) + "?system_id=" + fmt.Sprint(env.SystemID)
		} else {
			params := url.Values{"system_id": {fmt.Sprint(env.SystemID)}}
			route = "/api/compliance/requirements/by-ref/" + url.PathEscape(args[0]) + "?" + params.Encode()
		}
		body, err := nativeGetData(env, route, "requirement detail", true)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		entity, _ := data["entity"].(map[string]any)
		record := make(map[string]any, len(entity)+8)
		for key, value := range entity {
			record[key] = value
		}
		record["display_ref"] = data["display_id"]
		record["requirement_kind"] = map[string]string{"user": "user_requirement", "system": "system_requirement"}[effectiveKind]
		// Epic 554 (SR-5141): link_state is the requirement's standing against
		// the System's Active Engineering Constraints, read on request or with --full.
		// SR-5468: criteria_source and planned_in_epic as served, beside the criteria.
		for _, key := range []string{"created_by", "criteria", "traces_from", "traces_to", "audit_events", "delivery_releases", "retained_releases", "link_state", "criteria_source", "planned_in_epic"} {
			if value, exists := data[key]; exists {
				record[key] = value
			}
		}
		// An older server omits the markers: they stay absent, never none or null.
		defaults := []string{"title", "work_status"}
		for _, key := range requirementMarkerFields {
			if _, exists := record[key]; exists {
				defaults = append(defaults, key)
			}
		}
		selected, err := selectRecordFields(cmd, record, defaults, allowed,
			[]string{"id", "requirement_kind", "display_ref"})
		if err != nil {
			return err
		}
		for _, key := range requirementMarkerFields {
			if _, exists := record[key]; !exists {
				delete(selected, key)
			}
		}
		// In text, link_state reads as the face does: the state words, the
		// causes and each link as "governed by EC-<n> rev <r> (<evidence kind> · <mark>)",
		// the mark being Met by test, Attested ..., Measured ... or No evidence yet (Epic 557).
		if machine, _ := cmd.Flags().GetBool("json"); !machine {
			if raw, selectedState := selected["link_state"]; selectedState && raw != nil {
				selected["link_state"] = linkStateSummary(raw)
			}
			// SR-5468: the markers read as sentences.
			if raw, ok := selected["planned_in_epic"]; ok && raw != nil {
				selected["planned_in_epic"] = plannedInEpicSummary(raw)
			}
			if source, ok := selected["criteria_source"].(string); ok && source == "none" {
				selected["criteria_source"] = "none: no published version and no active criteria"
			}
		}
		return writeRecord(cmd, selected)
	}
	return cmd
}

// requirementMarkerFields are the in-flight markers of a requirement read (SR-5468).
var requirementMarkerFields = []string{"criteria_source", "planned_in_epic"}

// plannedInEpicSummary is the line naming the Epic changing a requirement.
func plannedInEpicSummary(raw any) any {
	planned, ok := raw.(map[string]any)
	if !ok {
		return raw
	}
	epic, ok := numberAsInt(planned["epic_id"])
	if !ok {
		return raw
	}
	switch planned["role"] {
	case "revises":
		return fmt.Sprintf("Epic %d is changing this requirement; its planned criteria: epics plan show %d --fields plan --json", epic, epic)
	case "retires":
		return fmt.Sprintf("Epic %d retires this requirement", epic)
	}
	return raw
}

func requirementKindFromDisplayRef(ref string) (string, bool) {
	if requirementDisplayRefPattern.MatchString(ref) && strings.HasPrefix(strings.ToUpper(ref), "UR-") {
		return "user", true
	}
	if requirementDisplayRefPattern.MatchString(ref) && strings.HasPrefix(strings.ToUpper(ref), "SR-") {
		return "system", true
	}
	return "", false
}

var requirementDisplayRefPattern = regexp.MustCompile(`(?i)^(?:UR|SR)-[1-9][0-9]*-[0-9]+$`)

func requirementDetailFields(kind string) []string {
	fields := []string{
		"id", "requirement_kind", "display_ref", "title", "description", "revision", "display_number",
		"embedding_model", "context", "context_name", "work_status", "work_lock", "release_note",
		"detail_md", "delivered_revision", "process_metadata", "completed_at",
		"internal_only", "deleted_at", "tenant_id", "system_id", "created_by_id",
		"change_epic_id", "release_id", "inserted_at", "updated_at", "what_it_has",
		"created_by", "criteria", "traces_from", "traces_to", "audit_events",
		"delivery_releases", "retained_releases", "link_state",
		"criteria_source", "planned_in_epic",
	}
	if kind == "system" {
		return append(fields, "boundary", "rationale", "verification_method", "carried_from_release_id")
	}
	return append(fields, "actor", "intended_use")
}
