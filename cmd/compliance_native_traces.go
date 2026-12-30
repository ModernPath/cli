package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"net/url"
)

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
