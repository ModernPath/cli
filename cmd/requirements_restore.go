package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	requirementsCmd.AddCommand(newRequirementRestoreCommand(cliEnvLoad))
}

// restoreOlderServer is printed when the server has no restore route.
const restoreOlderServer = "The server does not support requirements restore; it is older than this CLI. Update Core; nothing was restored."

// SR-5402 (Epic 623): preview and restore the criteria and traces one
// requirement edit retired or removed. Core derives what to restore from the
// edit's audit event; the CLI sends the event id, the digest and the reason.
func newRequirementRestoreCommand(load func() (*cliEnv, error)) *cobra.Command {
	command := &cobra.Command{
		Use:   "restore <uuid|display-ref>",
		Short: "Preview and restore the criteria and traces one edit retired or removed",
		Args:  cobra.ExactArgs(1),
		Long: `Restore the criteria and traces one requirement edit retired or removed by
mistake. Run --dry-run first: it names the edit it uses (the latest edit that
retired a criterion or removed a trace, or the one --event names), and prints
one line per criterion to reactivate, trace to revive, item already present,
item it cannot restore, criterion and test case whose results must run again,
and record the edit added (which stays), then "Restore with --digest <digest>."
It writes nothing. Then restore with that digest and a --reason. The restore
makes each criterion the edit retired active again and revives each trace it
removed, with their own ids, in one audited edit. Only what that edit retired
or removed is restored, even when a later edit retired or removed it again;
governed_by and modernizes links, content fields and cleared test results are
never restored. Without a digest the restore is refused as dry_run_required,
and after the records change as dry_run_outdated. When nothing is left to
restore it answers unchanged. An edit with no such history is refused as
no_relation_history. The requirement must be a draft the update command may
edit; a published requirement uses requirements proposal save.
UUIDs require --kind user or system; an exact display reference infers its kind.

Example: modernpath requirements restore SR-12-0 --dry-run
Example: modernpath requirements restore SR-12-0 --digest sha256:<the digest the dry run printed> --reason "Undo the edit that dropped criterion 2"`,
	}
	command.Flags().String("kind", "", "requirement kind for UUIDs: user or system")
	command.Flags().Bool("dry-run", false, "print what the restore would do and its digest; write nothing")
	command.Flags().String("event", "", "the audit event id of the edit to restore (default: the latest edit that retired or removed)")
	command.Flags().String("digest", "", "the digest the dry run printed")
	command.Flags().String("reason", "", "why, recorded in the Audit Trail (required to restore)")
	command.Flags().Bool("json", false, "emit the server's answer as JSON")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		kind, _ := cmd.Flags().GetString("kind")
		kind = strings.TrimSuffix(kind, "_requirement")
		id := strings.ToLower(args[0])
		if requirementUUIDPattern.MatchString(id) {
			if kind != "user" && kind != "system" {
				return fmt.Errorf("UUID requirement restores require --kind user or system")
			}
		} else {
			inferred, valid := requirementKindFromDisplayRef(args[0])
			if !valid {
				return fmt.Errorf("requirement must be a UUID or exact UR-<number>-<revision>/SR-<number>-<revision> reference")
			}
			if kind != "" && kind != inferred {
				return fmt.Errorf("--kind conflicts with requirement reference %q", args[0])
			}
			kind, id = inferred, args[0]
		}
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		event, _ := cmd.Flags().GetString("event")
		digest, _ := cmd.Flags().GetString("digest")
		reason, _ := cmd.Flags().GetString("reason")
		payload := map[string]any{}
		if cmd.Flags().Changed("event") {
			if !requirementUUIDPattern.MatchString(event) {
				return fmt.Errorf("--event must be an audit event UUID")
			}
			payload["event_id"] = event
		}
		if dryRun {
			if cmd.Flags().Changed("digest") || cmd.Flags().Changed("reason") {
				return fmt.Errorf("--digest and --reason are for the restore; leave them out with --dry-run")
			}
		} else {
			if strings.TrimSpace(reason) == "" || len(reason) > 2000 {
				return fmt.Errorf("a restore needs --reason with 1 to 2000 bytes of nonblank text; run --dry-run first for its digest")
			}
			if strings.TrimSpace(digest) != "" {
				payload["digest"] = strings.TrimSpace(digest)
			}
			payload["reason"] = strings.TrimSpace(reason)
		}
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("requirement restore requires a bound System")
		}
		route := fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s/restore", env.SystemID, kind, url.PathEscape(id))
		if dryRun {
			route += "/dry-run"
		}
		status, body, err := env.write("POST", route, payload)
		if err != nil {
			return err
		}
		if isRouteNotFound(status, body) {
			return fmt.Errorf("%s", restoreOlderServer)
		}
		if status < 200 || status >= 300 {
			return serverRefusal("requirement restore refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("requirement restore response is missing its data object")
		}
		if !dryRun {
			if result := str(data, "result"); result != "updated" && result != "unchanged" {
				return fmt.Errorf("requirement restore response does not confirm the restore")
			}
			return writeRecord(cmd, data)
		}
		if data["dry_run"] != true || !strings.HasPrefix(str(data, "digest"), "sha256:") {
			return fmt.Errorf("requirement restore dry run response does not confirm a dry run with a digest")
		}
		if machine, _ := cmd.Flags().GetBool("json"); machine {
			return writeCommandJSON(cmd, data)
		}
		printRestorePreview(cmd, data)
		return nil
	}
	return command
}

func printRestorePreview(cmd *cobra.Command, data map[string]any) {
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
	out := cmd.OutOrStdout()
	event, _ := data["event"].(map[string]any)
	reason := text(event, "reason")
	if reason == "" {
		reason = "(no reason recorded)"
	}
	fmt.Fprintf(out, "Restore from event %s (%s, by user %s): %s\n", text(event, "id"), text(event, "inserted_at"), text(event, "user_id"), reason)
	for _, c := range items("criteria_reactivated") {
		fmt.Fprintf(out, "reactivate criterion %s (position %s): %s\n", text(c, "id"), text(c, "position"), text(c, "statement"))
	}
	for _, t := range items("traces_revived") {
		fmt.Fprintf(out, "revive trace %s: %s %s %s %s %s\n", text(t, "id"), text(t, "source_type"), text(t, "source_id"), text(t, "link_kind"), text(t, "target_type"), text(t, "target_id"))
	}
	for _, i := range items("already_present") {
		fmt.Fprintf(out, "already present: %s %s\n", text(i, "type"), text(i, "id"))
	}
	for _, i := range items("cannot_restore") {
		fmt.Fprintf(out, "cannot restore %s %s: %s\n", text(i, "type"), text(i, "id"), text(i, "reason"))
	}
	for _, r := range items("results_to_rerun") {
		fmt.Fprintf(out, "run again: criterion %s and test case %s\n", text(r, "criterion_id"), text(r, "test_case_id"))
	}
	for _, i := range items("added_by_event") {
		fmt.Fprintf(out, "added by the edit, kept: %s %s\n", text(i, "type"), text(i, "id"))
	}
	fmt.Fprintf(out, "Restore with --digest %s.\n", terminalLine(str(data, "digest")))
}
