package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	cmds := newNativeComplianceCommands(cliEnvLoad)
	for _, cmd := range cmds {
		rootCmd.AddCommand(cmd)
	}
}

func newNativeComplianceCommands(load func() (*cliEnv, error)) []*cobra.Command {
	requirementsCmd.AddCommand(newRequirementGetCommand(load))
	return []*cobra.Command{newTraceCommands(load), newTestCasesCommand(load), newEvidenceCommand(load), newModernizationCommand(load), newSourceFilesCommand(load)}
}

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

func newTraceListCommand(load func() (*cliEnv, error)) *cobra.Command {
	cmd := &cobra.Command{Use: "list", Short: "List traces of one entity, or of every entity of a type", Args: cobra.NoArgs,
		Long: `List the active traces whose source or target is one entity of the
bound System; deleted traces are left out. A trace to a source file is stale
when a later analysis no longer finds the file, and a governed_by trace is
stale when its constraint is deactivated: --status stale lists the stale
traces and --status all lists active and stale traces, never a deleted one.
--status deleted lists the deleted traces only, also one whose other end is
gone, such as a trace that holds the endpoints of a build record. With a status
other than active, each row shows its status.
Without --entity-id, list the traces whose source or target is any entity of
the type: each request returns one page for the whole type, so a read of many
entities does not need one request per entity. An active trace is left out
when no entity of the type at its ends exists in the System, so a page can
hold fewer rows than --limit. Pass the printed next_cursor to --cursor
until no cursor is printed. Each row is id, source, relation and target; id
is the id of the trace, and an endpoint is its type and id (a source_file
endpoint shows repository and path). --relation filters by link kind:
implements, verifies, derives or relates within the System (a replay's relates
traces to its capture reach the legacy system), modernizes, the trace that
links a new requirement to the legacy requirement it modernizes in another
System, or governed_by, the trace from a requirement to the revision of an
Engineering Constraint it is held to (listed from the requirement's side; the
constraint's side is the governs list of constraints get). A requirement's
criteria are entities of their own: list a criterion's traces with
--entity-type criterion. Traces are written by reverse-engineer record, by an
Epic plan at implementation and completion approval, by evidence record when
a test run maps a test case to a criterion, and by roadmap recording; only an
Epic plan writes a modernizes trace, and only a person's link-state approval
(constraints link approve) writes a governed_by trace. A replay's links to its
capture test case and to the capture's passing result, and its break test's
link to the replay, are written only by roadmap recording.`}
	entityType, entityID := "", ""
	cmd.Flags().StringVar(&entityType, "entity-type", "", "entity kind (user_requirement, system_requirement, test_case, system_document, source_file, file_analysis, subsystem, epic, criterion, criterion_test_result, modernization_test_result)")
	cmd.Flags().StringVar(&entityID, "entity-id", "", "entity id; omit to list the traces of every entity of the type")
	cmd.Flags().Bool("json", false, "emit JSON")
	cmd.Flags().Int("limit", 20, "page size (1–200)")
	cmd.Flags().String("cursor", "", "continue from a previous page")
	cmd.Flags().String("relation", "", "filter by trace relation (implements, verifies, derives, relates, modernizes or governed_by)")
	cmd.Flags().String("status", "active", "trace status to list (active, stale, deleted or all; all excludes deleted traces)")
	cmd.MarkFlagRequired("entity-type")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		allowed := map[string]bool{"user_requirement": true, "system_requirement": true, "test_case": true, "system_document": true, "source_file": true, "file_analysis": true, "subsystem": true, "epic": true, "criterion": true, "criterion_test_result": true, "modernization_test_result": true}
		if !allowed[entityType] {
			return fmt.Errorf("unsupported --entity-type %q", entityType)
		}
		if cmd.Flags().Changed("entity-id") && entityID == "" {
			return fmt.Errorf("--entity-id is empty; omit it to list the traces of every entity of the type")
		}
		status, _ := cmd.Flags().GetString("status")
		// SR-5443: deleted lists the deleted traces; all is active and stale.
		if status != "active" && status != "stale" && status != "deleted" && status != "all" {
			return fmt.Errorf("--status must be active, stale, deleted or all")
		}
		env, err := load()
		if err != nil {
			return err
		}
		// A detail read rejects a UUID-backed compliance entity from another System;
		// the trace endpoint also filters every type to the bound System.
		if kind, ok := map[string]string{"user_requirement": "user", "system_requirement": "system", "test_case": "test-case"}[entityType]; ok && entityID != "" {
			detailType := map[string]string{"user": "user-requirements", "system": "system-requirements", "test-case": "test-cases"}[kind]
			if _, err := nativeGetData(env, "/api/compliance/"+detailType+"/"+url.PathEscape(entityID)+"?system_id="+fmt.Sprint(env.SystemID), "entity detail", true); err != nil {
				return err
			}
		}
		limit, _ := cmd.Flags().GetInt("limit")
		cursor, _ := cmd.Flags().GetString("cursor")
		relation, _ := cmd.Flags().GetString("relation")
		if limit < 1 || limit > 200 {
			return fmt.Errorf("--limit must be between 1 and 200")
		}
		p := url.Values{"entity_type": {entityType}, "system_id": {fmt.Sprint(env.SystemID)}, "page": {"true"}, "limit": {fmt.Sprint(limit)}, "status": {status}}
		if entityID != "" {
			p.Set("entity_id", entityID)
		}
		if cursor != "" {
			p.Set("cursor", cursor)
		}
		if relation != "" {
			p.Set("relation", relation)
		}
		body, err := nativeGetData(env, "/api/compliance/traces?"+p.Encode(), "trace list", false)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		machine, _ := cmd.Flags().GetBool("json")
		return writeNativePage(cmd, data, "items", func(item map[string]any) (map[string]any, error) {
			row := map[string]any{"id": item["id"], "source": item["source"], "relation": item["relation"], "target": item["target"]}
			if status != "active" {
				row["status"] = item["status"]
			}
			// SR-5443: --json keeps a deleted row's deleted_at; text rows do not print it.
			if deletedAt, ok := item["deleted_at"]; ok && deletedAt != nil && machine {
				row["deleted_at"] = deletedAt
			}
			return row, nil
		})
	}
	return cmd
}

func newTraceCommands(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "traces", Short: "Read trace relationships"}
	root.AddCommand(newTraceListCommand(load), newTraceRemoveCommand(load))
	return root
}

func newTestCasesCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{
		Use: "test-cases", Short: "Read and update test identities",
		Long: `Create, read and update TestCase identities in the bound System.

To link an existing TestCase to its test source, use a trace-only request with
modernpath reverse-engineer record --file trace.json. This also works for new
small-change tests; it does not accept or publish a requirement. For example:

  {"requirements":[],"traces":[{"source_type":"test_case","source_id":"<test-case-uuid>","target_type":"source_file","repository_key":"<repository-key>","path":"test/example_test.exs","link_kind":"verifies"}]}

Read the scoped links with modernpath traces list --entity-type test_case
--entity-id <test-case-uuid>.`,
	}
	create := &cobra.Command{Use: "create", Short: "Create a test identity in the bound System", Args: cobra.NoArgs}
	createFile := ""
	create.Flags().StringVar(&createFile, "file", "", "JSON object with title (required)")
	_ = create.MarkFlagRequired("file")
	create.Flags().Bool("json", false, "emit JSON")
	create.Long = `Create a TestCase: {"title":"Sign in"}. The CLI supplies system_id; the server owns identity, revision and approval attribution.`
	create.RunE = func(cmd *cobra.Command, _ []string) error {
		payload, err := readObjectInput(cmd, createFile)
		if err != nil {
			return err
		}
		if err := validateTestCaseWrite(payload, true); err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		payload["system_id"] = env.SystemID
		status, body, err := env.write("POST", "/api/compliance/test-cases", payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("test-case creation refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("test-case creation response is missing its data object")
		}
		if sid, ok := numberAsInt(data["system_id"]); !ok || sid != int64(env.SystemID) {
			return fmt.Errorf("created test case belongs to a different System or has no System identity")
		}
		return writeRecord(cmd, selectKeys(data, []string{"id", "title", "revision"}))
	}
	list := &cobra.Command{Use: "list", Short: "List test cases in the bound System", Args: cobra.NoArgs}
	list.Flags().Int("limit", 20, "page size (1–200)")
	list.Flags().String("cursor", "", "continue from a previous page")
	list.Flags().String("query", "", "literal case-insensitive title or UUID match")
	list.Flags().String("order", "id", "order by id or title")
	list.Flags().Bool("json", false, "emit JSON")
	list.RunE = func(cmd *cobra.Command, _ []string) error {
		limit, _ := cmd.Flags().GetInt("limit")
		cursor, _ := cmd.Flags().GetString("cursor")
		query, _ := cmd.Flags().GetString("query")
		order, _ := cmd.Flags().GetString("order")
		if limit < 1 || limit > 200 {
			return fmt.Errorf("--limit must be between 1 and 200")
		}

		if order != "id" && order != "title" {
			return fmt.Errorf("--order must be id or title")
		}
		env, err := load()
		if err != nil {
			return err
		}
		p := url.Values{"system_id": {fmt.Sprint(env.SystemID)}, "limit": {fmt.Sprint(limit)}, "page": {"true"}, "order": {order}}
		if query != "" {
			p.Set("query", query)
		}

		if cursor != "" {
			p.Set("cursor", cursor)
		}
		body, err := nativeGetData(env, "/api/compliance/test-cases?"+p.Encode(), "test-case list", false)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		return writeNativePage(cmd, data, "items", func(item map[string]any) (map[string]any, error) {
			return selectKeys(item, []string{"id", "title", "revision"}), nil
		})
	}
	get := &cobra.Command{Use: "get <uuid>", Short: "Read one test case", Args: cobra.ExactArgs(1)}
	addRecordReadFlags(get)
	get.Flags().Bool("json", false, "emit JSON")
	get.RunE = func(cmd *cobra.Command, args []string) error {
		allowed := []string{"id", "title", "revision", "approved_by_id", "approved_at", "system_id", "inserted_at", "updated_at"}
		if err := validateRecordSelection(cmd, allowed); err != nil {
			return err
		}
		if !requirementUUIDPattern.MatchString(args[0]) {
			return fmt.Errorf("test case requires a UUID")
		}
		env, err := load()
		if err != nil {
			return err
		}
		route := testCaseDetailRoute(env.SystemID, args[0])
		body, err := nativeGetData(env, route, "test-case detail", true)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		entity, _ := data["entity"].(map[string]any)
		record := make(map[string]any, len(entity)+1)
		for key, value := range entity {
			record[key] = value
		}
		selected, err := selectRecordFields(cmd, record, []string{"id", "title", "revision"}, allowed, []string{"id"})
		if err != nil {
			return err
		}
		return writeRecord(cmd, selected)
	}
	update := &cobra.Command{Use: "update <uuid>", Short: "Update a TestCase title", Args: cobra.ExactArgs(1)}
	file := ""
	update.Flags().StringVar(&file, "file", "", "JSON object with title (required)")
	update.MarkFlagRequired("file")
	update.Flags().Bool("json", false, "emit JSON")
	update.Long = `Update a TestCase: {"title":"Login"}. A changed title advances its existing revision and invalidates earlier proof.`
	update.RunE = func(cmd *cobra.Command, args []string) error {
		payload, err := readObjectInput(cmd, file)
		if err != nil {
			return err
		}
		if err := validateTestCaseWrite(payload, false); err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		resolved, err := nativeGetData(env, testCaseDetailRoute(env.SystemID, args[0]), "test-case detail", true)
		if err != nil {
			return err
		}
		detail := resolved["data"].(map[string]any)
		entity := detail["entity"].(map[string]any)
		id, ok := entity["id"].(string)
		if !ok || strings.TrimSpace(id) == "" {
			return fmt.Errorf("test-case detail response is missing its ID")
		}
		id = url.PathEscape(id)
		status, body, err := env.write("PATCH", "/api/compliance/test-cases/"+id, payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("test-case update refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("test-case update response is missing its data object")
		}
		if sid, ok := numberAsInt(data["system_id"]); !ok || sid != int64(env.SystemID) {
			return fmt.Errorf("updated test case belongs to a different System or has no System identity")
		}
		return writeRecord(cmd, selectKeys(data, []string{"id", "title", "revision"}))
	}
	root.AddCommand(create, list, get, update)
	return root
}

func testCaseDetailRoute(systemID int, identity string) string {
	path := "/api/compliance/test-cases/"
	return path + url.PathEscape(identity) + "?system_id=" + fmt.Sprint(systemID)
}

func validateTestCaseWrite(payload map[string]any, creating bool) error {
	if len(payload) == 0 {
		return fmt.Errorf("input must include at least one editable field")
	}
	for k := range payload {
		if k != "title" {
			return fmt.Errorf("unsupported test-case field %q", k)
		}
	}
	if creating {
		if _, ok := payload["title"]; !ok {
			return fmt.Errorf("input must include title")
		}
	}
	return nil
}

func newEvidenceCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "evidence", Short: "Record and read evidence observations"}
	root.AddCommand(&cobra.Command{Use: "record", Short: "Record current outcomes for a criterion", Args: cobra.NoArgs, Long: evidenceRecordHelp, RunE: func(cmd *cobra.Command, _ []string) error {
		f, _ := cmd.Flags().GetString("file")
		payload, err := readObjectInput(cmd, f)
		if err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		if items, batch := payload["items"]; batch {
			if _, top := payload["proposal_id"]; top {
				return fmt.Errorf("batch proposal selectors belong on each item")
			}
			if _, top := payload["proposal_generation"]; top {
				return fmt.Errorf("batch proposal selectors belong on each item")
			}
			if rows, ok := items.([]any); ok {
				for _, raw := range rows {
					if item, ok := raw.(map[string]any); ok {
						if err := validateProposalSelection(item); err != nil {
							return err
						}
					}
				}
			}
		} else if err := validateProposalSelection(payload); err != nil {
			return err
		}
		payload["system_id"] = env.SystemID
		route := "/api/v1/sync/evidence"
		if _, batch := payload["items"]; batch {
			// A batch updates several criteria in one transaction.
			route += "/batch"
		}
		status, body, err := env.write("POST", route, payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("evidence record refused", status, body)
		}
		if _, ok := body["data"].(map[string]any); !ok {
			return fmt.Errorf("evidence response is missing its data object")
		}
		data, _ := body["data"].(map[string]any)
		if err := validateEvidenceProposalReceipt(payload, data); err != nil {
			return err
		}
		return writeRecord(cmd, data)
	}})
	root.Commands()[0].Flags().String("file", "", "evidence JSON file (required)")
	root.Commands()[0].MarkFlagRequired("file")
	root.Commands()[0].Flags().Bool("json", false, "emit JSON")
	c := &cobra.Command{Use: "latest", Short: "Read current criterion proof", Args: cobra.NoArgs}
	c.Flags().Bool("json", false, "emit JSON")
	c.Flags().Int("limit", 20, "page size (1–200)")
	c.Flags().String("cursor", "", "continue from a previous page")
	c.Flags().String("target-type", "", "filter criterion, requirement, or TestCase")
	c.Flags().String("target-id", "", "filter target ID")
	c.Flags().String("outcome", "", "filter outcome: pass, fail, error, inconclusive, skip")
	c.Flags().String("since", "", "include results recorded at or after RFC3339 time")
	c.Flags().String("until", "", "include results recorded before RFC3339 time")
	c.Flags().String("proposal-id", "", "select the current proposal UUID")
	c.Flags().Int64("proposal-generation", 0, "select the exact current proposal generation")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		env, err := load()
		if err != nil {
			return err
		}
		p := url.Values{"system_id": {fmt.Sprint(env.SystemID)}, "page": {"true"}}
		if cmd.Flags().Changed("proposal-id") || cmd.Flags().Changed("proposal-generation") {
			id, _ := cmd.Flags().GetString("proposal-id")
			generation, _ := cmd.Flags().GetInt64("proposal-generation")
			if err := validateProposalSelection(map[string]any{"proposal_id": id, "proposal_generation": generation}); err != nil {
				return err
			}
			p.Set("proposal_id", id)
			p.Set("proposal_generation", fmt.Sprint(generation))
		}
		limit, _ := cmd.Flags().GetInt("limit")
		if limit < 1 || limit > 200 {
			return fmt.Errorf("--limit must be between 1 and 200")
		}
		p.Set("limit", fmt.Sprint(limit))
		for flag, param := range map[string]string{"cursor": "cursor", "target-type": "target_type", "target-id": "target_id", "outcome": "outcome", "since": "since", "until": "until"} {
			value, _ := cmd.Flags().GetString(flag)
			if value != "" {
				p.Set(param, value)
			}
		}
		body, err := nativeGetData(env, "/api/v1/sync/evidence/latest?"+p.Encode(), "evidence latest", false)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		return writeNativePage(cmd, data, "targets", func(item map[string]any) (map[string]any, error) {
			return selectKeys(item, []string{"id", "criterion_id", "target_id", "result", "state", "updated_by_id", "updated_at", "proposal_id", "proposal_generation", "writable", "stored_outcomes"}), nil
		})
	}
	root.AddCommand(c)

	return root
}

const evidenceRecordHelp = `Record actual TestCase outcomes for one requirement criterion.

  {"criterion_id":"<criterion UUID>","tests":[{"test_case_id":"<TestCase UUID>","result":"pass"}]}

A batch uses {"items":[<criterion update>, ...]} with at most 50 distinct
criteria and 500 distinct tests per criterion. The write is atomic. Each
TestCase must verify the criterion and have a scoped source Trace. Outcomes are
pass, fail, error, skip or inconclusive. The latest committed outcome for each
criterion and TestCase is current, including failures.
For a standalone proposal, put proposal_id and proposal_generation on each
operation (each batch item). For each proposal generation, record fresh outcomes
for every required TestCase on all active criteria, including retained criteria.
Retained criteria keep their test coverage. In legacy proposals without an
Additional work entry, retained criteria have read-only accepted proof.
Pending Epic and proposal writes return results and traces: [] until publication.
Direct writes return stored Traces. Identical retries preserve stored identities.
Use evidence latest with --proposal-id and --proposal-generation to read proposal
proof. Ordinary reads show accepted proof.

`

func lenAny(value any) int { rows, _ := value.([]any); return len(rows) }

func selectKeys(source map[string]any, keys []string) map[string]any {
	selected := make(map[string]any, len(keys))
	for _, key := range keys {
		if value, ok := source[key]; ok {
			selected[key] = value
		}
	}
	return selected
}

func writeNativePage(cmd *cobra.Command, data map[string]any, key string, selectItem func(map[string]any) (map[string]any, error)) error {
	if data == nil {
		return fmt.Errorf("page response is missing its data object")
	}
	rawItems, ok := data[key].([]any)
	if !ok {
		return fmt.Errorf("page response is missing %s", key)
	}
	cursorRaw, exists := data["next_cursor"]
	if !exists {
		return fmt.Errorf("page response is missing next_cursor")
	}
	var cursor string
	if cursorRaw != nil {
		var valid bool
		cursor, valid = cursorRaw.(string)
		if !valid || cursor == "" {
			return fmt.Errorf("page next_cursor must be a string or null")
		}
	}
	items := make([]any, 0, len(rawItems))
	for i, raw := range rawItems {
		item, valid := raw.(map[string]any)
		if !valid {
			return fmt.Errorf("page item %d is not an object", i)
		}
		selected, err := selectItem(item)
		if err != nil {
			return err
		}
		items = append(items, selected)
	}
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		return writeCommandJSON(cmd, map[string]any{"items": items, "next_cursor": nullableCursor(cursor)})
	}
	for _, raw := range items {
		item := raw.(map[string]any)
		fields := make([]string, 0, len(item))
		for k := range item {
			fields = append(fields, k)
		}
		sort.Strings(fields)
		if item["display_ref"] != nil && item["title"] != nil {
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", item["display_ref"], strings.Join(strings.Fields(fmt.Sprint(item["title"])), " "))
			continue
		}
		parts := make([]string, 0, len(fields))
		for _, k := range fields {
			value := fmt.Sprint(item[k])
			if k == "source" || k == "target" {
				if endpoint, ok := item[k].(map[string]any); ok {
					// SR-1609: older servers and unresolved files only supply the ID.
					name := fmt.Sprint(endpoint["id"])
					if label, ok := endpoint["label"].(string); endpoint["type"] == "source_file" && ok && label != "" {
						name = terminalLine(label)
					}
					value = fmt.Sprint(endpoint["type"]) + ":" + name
				}
			}
			parts = append(parts, k+"="+value)
		}
		fmt.Fprintln(cmd.OutOrStdout(), strings.Join(parts, "  "))
	}
	if cursor != "" {
		_, err := fmt.Fprintf(cmd.ErrOrStderr(), "next_cursor: %s\n", cursor)
		return err
	}
	return nil
}

func nativeGetData(env *cliEnv, route, what string, requireEntity bool) (map[string]any, error) {
	status, body, err := env.get(route)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, serverRefusal(what+" refused", status, body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s response is missing its data object", what)
	}
	if requireEntity {
		entity, ok := data["entity"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s response is missing its entity", what)
		}
		if sid, ok := numberAsInt(entity["system_id"]); !ok || sid != int64(env.SystemID) {
			return nil, fmt.Errorf("%s belongs to a different System or has no System identity", what)
		}
	}
	if items, ok := data["items"].([]any); ok {
		for _, raw := range items {
			item, ok := raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s response contains an invalid item", what)
			}
			if rawSystem, exists := item["system_id"]; exists {
				if sid, ok := numberAsInt(rawSystem); !ok || sid != int64(env.SystemID) {
					return nil, fmt.Errorf("%s contains an item from a different System or without System identity", what)
				}
			}
		}
	}
	return body, nil
}
func numberAsInt(v any) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	case float64:
		return int64(n), float64(int64(n)) == n
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}
func readObject(path string) (map[string]any, error) {
	if path == "" {
		return nil, fmt.Errorf("--file is required")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return decodeObject(bytes.NewReader(b))
}

func readObjectInput(cmd *cobra.Command, path string) (map[string]any, error) {
	if path == "-" {
		return decodeObject(cmd.InOrStdin())
	}
	return readObject(path)
}

func decodeObject(input io.Reader) (map[string]any, error) {
	const maxBytes = 48_000_000
	b, err := io.ReadAll(io.LimitReader(input, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBytes {
		return nil, fmt.Errorf("JSON input exceeds 48 MB limit")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid JSON object: %w", err)
	}
	var trailing any
	if err := d.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("input must contain exactly one JSON object")
	}
	object, ok := v.(map[string]any)
	if !ok || object == nil {
		return nil, fmt.Errorf("input must be a JSON object")
	}
	return object, nil
}

func validateEvidenceProposalReceipt(input, data map[string]any) error {
	if rows, ok := input["items"].([]any); ok {
		receipts, _ := data["items"].([]any)
		for i, raw := range rows {
			item, ok := raw.(map[string]any)
			if !ok || item["proposal_id"] == nil {
				continue
			}
			if i >= len(receipts) {
				return fmt.Errorf("evidence response is missing selected proposal receipts")
			}
			receipt, ok := receipts[i].(map[string]any)
			if !ok {
				return fmt.Errorf("invalid evidence proposal receipt")
			}
			if err := validateEvidenceProposalReceipt(item, receipt); err != nil {
				return err
			}
		}
		return nil
	}
	if input["proposal_id"] != nil {
		expected, _ := numberAsInt(input["proposal_generation"])
		actual, valid := numberAsInt(data["proposal_generation"])
		if input["proposal_id"] != data["proposal_id"] || !valid || expected != actual {
			return fmt.Errorf("evidence response does not confirm selected proposal identity and generation")
		}
	}
	return nil
}
