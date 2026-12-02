package cmd

import (
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

// Epic 556 (SR-5171): the `rulebooks` group manages the Rulebooks of the bound
// System and of its Workspace through the Core engineering-rulebooks routes. A
// Rulebook is a customer-named, ordered list of Engineering Constraints for
// reading: a rule sits in at most one, every rule keeps its EC ref, and the
// review, the link, the gate and the bundle never read one. A Rulebook has a
// scope, `system` or `workspace`, derived from its System (null reads
// workspace); `--workspace` addresses the Workspace routes, as on the
// constraints writes, and the bound System still gives the auth and the API
// base.
//
// Names are the person's handle: every command resolves a name
// case-insensitively through the list read of the commanded route (a System
// command: the System's own Rulebooks first, then the Workspace's; with
// --workspace the Workspace's alone) and sends the id. A name that matches
// nothing is refused locally, `unknown rulebook "<name>"`, and nothing is
// sent; a Workspace Rulebook a System write resolved is sent, and the server
// answers scope_mismatch.

const workspaceRulebooksBase = "/api/v1/workspace/engineering-rulebooks"

const rulebookWorkspaceHelp = "address the Workspace's Rulebooks (/api/v1/workspace/engineering-rulebooks) and send no System; the bound System still gives the auth and the API base"

// rulebookNameHelp is the one resolution rule the reference prints with every
// command that takes a name.
const rulebookNameHelp = `A name is resolved case-insensitively through the list read of the commanded route: a
System command reads the System's own Rulebooks first, then the Workspace's; with
--workspace the Workspace's alone. A name that matches none is refused locally as
'unknown rulebook "<name>"' and nothing is sent. A Workspace Rulebook named by a System
command is sent as resolved, and the server refuses it with scope_mismatch: pass
--workspace.`

func init() { rootCmd.AddCommand(newRulebooksCommand(cliEnvLoad)) }

func newRulebooksCommand(load func() (*cliEnv, error)) *cobra.Command {
	parent := &cobra.Command{Use: "rulebooks", Short: "List, create, rename, reorder and delete the Rulebooks of the bound System and its Workspace",
		Long: `A Rulebook is a customer-named, ordered list of Engineering Constraints of the System
or of the Workspace, for reading: it groups the rules on the Constraints face and in
'constraints list', nothing more. A rule sits in at most one Rulebook, keeps its
EC-<number> ref, and the constraint review, the link state, the gate and the review
bundle never read a Rulebook. A rule filed in none is "Not in a Rulebook".
A System Rulebook holds the System's own rules; a Workspace Rulebook (--workspace,
system_id null, scope workspace) holds Workspace constraints and System rules alike,
and any Workspace member manages it. A rule is filed through the constraint file's
key "rulebook" ('constraints create' and 'update'), never here.
` + rulebookNameHelp + `
Every write takes --agent <slug> to name the agent that ran it; the signed-in person
stays the actor of record. A server refusal prints as one line
'<what> (server <status>): <reason>'.`}

	list := &cobra.Command{Use: "list", Short: "List the Rulebooks of the bound System and its Workspace", Args: cobra.NoArgs,
		Long: `List the Rulebooks, one row per Rulebook in the server's order as
name  scope  rules
where rules is the server's count of the constraints filed in it across the tenant.
Without --workspace the System's own Rulebooks come first, in their order, then the
Workspace's; --workspace lists the Workspace's alone. --json prints the list as served
(id, name, scope, system_id, position, count).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, base, err := loadRulebooksBase(load, constraintWorkspace(cmd))
			if err != nil {
				return err
			}
			rows, err := readRulebooks(env, base, "rulebooks list")
			if err != nil {
				return err
			}
			return writeRulebookRows(cmd, rows)
		}}
	list.Flags().Bool("workspace", false, "list the Workspace's Rulebooks alone; without it the System's own and the Workspace's together")
	list.Flags().Bool("json", false, "Emit JSON")
	parent.AddCommand(list)

	create := &cobra.Command{Use: "create <name>", Short: "Create a Rulebook of the bound System, or with --workspace of the Workspace", Args: cobra.ExactArgs(1),
		Long: `Create a Rulebook named <name> (1 to 80 characters, unique within its scope ignoring
case) at the end of the System's order, or with --workspace of the Workspace's. The
server refuses a blank name with rulebook_name_required and a name already used in the
scope with rulebook_name_taken. Prints "<name>  <scope>  <rules>", or the record with
--json.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, base, err := loadRulebooksBase(load, constraintWorkspace(cmd))
			if err != nil {
				return err
			}
			payload := map[string]any{"name": args[0]}
			rulebookSystem(cmd, env, payload)
			constraintActor(cmd, payload)
			record, err := rulebookRequest(env, "rulebooks create", "POST", base, payload)
			if err != nil {
				return err
			}
			return writeRulebookReceipt(cmd, record)
		}}
	addRulebookWriteFlags(create)
	parent.AddCommand(create)

	rename := &cobra.Command{Use: "rename <name> <new name>", Short: "Rename a Rulebook", Args: cobra.ExactArgs(2),
		Long: `Rename the Rulebook <name> to <new name>; the rules filed in it stay filed. ` + rulebookNameHelp + `
The server refuses a blank new name with rulebook_name_required and a taken one with
rulebook_name_taken. Prints "<new name>  <scope>  <rules>", or the record with --json.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, base, err := loadRulebooksBase(load, constraintWorkspace(cmd))
			if err != nil {
				return err
			}
			rulebook, err := resolveRulebook(env, base, args[0])
			if err != nil {
				return err
			}
			payload := map[string]any{"name": args[1]}
			rulebookSystem(cmd, env, payload)
			constraintActor(cmd, payload)
			record, err := rulebookRequest(env, "rulebooks rename", "PATCH", base+"/"+url.PathEscape(str(rulebook, "id")), payload)
			if err != nil {
				return err
			}
			return writeRulebookReceipt(cmd, record)
		}}
	addRulebookWriteFlags(rename)
	parent.AddCommand(rename)

	reorder := &cobra.Command{Use: "reorder <name>...", Short: "Put the Rulebooks of the scope in a new order", Args: cobra.MinimumNArgs(1),
		Long: `Order the Rulebooks of the bound System (or with --workspace of the Workspace) as the
names are given: every Rulebook of the scope, each once. ` + rulebookNameHelp + `
The server refuses an order that misses or repeats one with rulebook_ids_mismatch, and a
System order naming a Workspace Rulebook with scope_mismatch. Prints the list in its new
order as 'rulebooks list' does, or as served with --json.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, base, err := loadRulebooksBase(load, constraintWorkspace(cmd))
			if err != nil {
				return err
			}
			rows, err := readRulebooks(env, base, "rulebooks reorder")
			if err != nil {
				return err
			}
			ids := make([]any, 0, len(args))
			for _, name := range args {
				rulebook, err := matchRulebook(rows, name)
				if err != nil {
					return err
				}
				ids = append(ids, str(rulebook, "id"))
			}
			payload := map[string]any{"ids": ids}
			rulebookSystem(cmd, env, payload)
			constraintActor(cmd, payload)
			status, body, err := env.write("POST", base+"/reorder", payload)
			if err != nil {
				return err
			}
			if status < 200 || status >= 300 {
				return serverRefusal("rulebooks reorder", status, body)
			}
			ordered, err := rulebookRows(body)
			if err != nil {
				return err
			}
			return writeRulebookRows(cmd, ordered)
		}}
	addRulebookWriteFlags(reorder)
	parent.AddCommand(reorder)

	deleteCmd := &cobra.Command{Use: "delete <name>", Short: "Delete a Rulebook, unfiling the rules in it", Args: cobra.ExactArgs(1),
		Long: `Remove the Rulebook <name>. The rules filed in it are unfiled (Not in a Rulebook), each
with one 'filed' event in its history; no rule is deleted or changed otherwise.
` + rulebookNameHelp + `
Prints "<name>  <scope>  unfiled <n>", the server's count of the rules it unfiled across
the tenant, or the served {rulebook, unfiled} with --json.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, base, err := loadRulebooksBase(load, constraintWorkspace(cmd))
			if err != nil {
				return err
			}
			rulebook, err := resolveRulebook(env, base, args[0])
			if err != nil {
				return err
			}
			payload := map[string]any{}
			constraintActor(cmd, payload)
			var body any
			if len(payload) > 0 {
				body = payload
			}
			status, answer, err := env.write("DELETE", base+"/"+url.PathEscape(str(rulebook, "id")), body)
			if err != nil {
				return err
			}
			if status < 200 || status >= 300 {
				return serverRefusal("rulebooks delete", status, answer)
			}
			data, _ := answer["data"].(map[string]any)
			record, ok := data["rulebook"].(map[string]any)
			if !ok {
				return fmt.Errorf("rulebook response is missing its record")
			}
			if err := validateRulebookRecord(record, env.SystemID); err != nil {
				return err
			}
			if machine, _ := cmd.Flags().GetBool("json"); machine {
				return writeCommandJSON(cmd, data)
			}
			unfiled := "-"
			if n, ok := numberAsInt(data["unfiled"]); ok {
				unfiled = fmt.Sprint(n)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s  unfiled %s\n", str(record, "name"), orDash(str(record, "scope")), unfiled)
			return err
		}}
	addRulebookWriteFlags(deleteCmd)
	parent.AddCommand(deleteCmd)
	return parent
}

func addRulebookWriteFlags(c *cobra.Command) {
	c.Flags().Bool("workspace", false, rulebookWorkspaceHelp)
	c.Flags().String("agent", "", constraintAgentHelp)
	c.Flags().Bool("json", false, "Emit JSON")
}

// rulebookSystem adds the bound System to a System-route body, as the
// constraints writes do; a Workspace write carries none.
func rulebookSystem(cmd *cobra.Command, env *cliEnv, payload map[string]any) {
	if !constraintWorkspace(cmd) {
		payload["system_id"] = env.SystemID
	}
}

// loadRulebooksBase reads the workspace and returns the route the command
// addresses: the bound System's, or with --workspace the Workspace's.
func loadRulebooksBase(load func() (*cliEnv, error), workspace bool) (*cliEnv, string, error) {
	env, err := load()
	if err != nil {
		return nil, "", err
	}
	if env.SystemID <= 0 {
		return nil, "", fmt.Errorf("rulebooks commands require a bound System")
	}
	return env, rulebooksBase(env, workspace), nil
}

// rulebooksBase is the route of the Rulebooks the command addresses.
func rulebooksBase(env *cliEnv, workspace bool) string {
	if workspace {
		return workspaceRulebooksBase
	}
	return fmt.Sprintf("/api/v1/systems/%d/engineering-rulebooks", env.SystemID)
}

// readRulebooks is the one list read: the rows as served, the System's own
// first then the Workspace's on the System route.
func readRulebooks(env *cliEnv, base, what string) ([]map[string]any, error) {
	status, body, err := env.get(base)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, serverRefusal(what, status, body)
	}
	return rulebookRows(body)
}

func rulebookRows(body map[string]any) ([]map[string]any, error) {
	data, _ := body["data"].(map[string]any)
	raw, ok := data["rulebooks"].([]any)
	if !ok {
		return nil, fmt.Errorf("rulebook response is missing its list")
	}
	rows := make([]map[string]any, 0, len(raw))
	for _, value := range raw {
		row, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("rulebook response holds a row that is not an object")
		}
		if !requirementUUIDPattern.MatchString(str(row, "id")) {
			return nil, fmt.Errorf("rulebook response has an invalid identity")
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// resolveRulebook reads the list of the commanded route and matches the name.
func resolveRulebook(env *cliEnv, base, name string) (map[string]any, error) {
	rows, err := readRulebooks(env, base, "rulebooks list")
	if err != nil {
		return nil, err
	}
	return matchRulebook(rows, name)
}

// matchRulebook is the resolution rule: case-insensitive on the trimmed name,
// the System's own Rulebooks before the Workspace's whatever the served order,
// and `unknown rulebook "<name>"` when none matches.
func matchRulebook(rows []map[string]any, name string) (map[string]any, error) {
	want := strings.TrimSpace(name)
	for _, scope := range []string{"system", "workspace"} {
		for _, row := range rows {
			if str(row, "scope") == scope && strings.EqualFold(strings.TrimSpace(str(row, "name")), want) {
				return row, nil
			}
		}
	}
	// A row without a scope is matched last, so a server that omits it still resolves.
	for _, row := range rows {
		if str(row, "scope") == "" && strings.EqualFold(strings.TrimSpace(str(row, "name")), want) {
			return row, nil
		}
	}
	return nil, fmt.Errorf("unknown rulebook %q", name)
}

// rulebookRequest sends one write and returns the Rulebook record of a 2xx
// answer; a refusal reads `<what> (server <status>): <reason>`.
func rulebookRequest(env *cliEnv, what, method, path string, payload any) (map[string]any, error) {
	status, body, err := env.write(method, path, payload)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, serverRefusal(what, status, body)
	}
	data, _ := body["data"].(map[string]any)
	record, ok := data["rulebook"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("rulebook response is missing its record")
	}
	if err := validateRulebookRecord(record, env.SystemID); err != nil {
		return nil, err
	}
	return record, nil
}

// validateRulebookRecord accepts a record with a UUID id and a name whose
// System, when served, is the bound System's or null on a Workspace Rulebook.
func validateRulebookRecord(record map[string]any, system int) error {
	if !requirementUUIDPattern.MatchString(str(record, "id")) || strings.TrimSpace(str(record, "name")) == "" {
		return fmt.Errorf("rulebook response has an invalid identity")
	}
	if raw, present := record["system_id"]; present {
		if raw == nil {
			if str(record, "scope") != "workspace" {
				return fmt.Errorf("rulebook response has no System and is not a Workspace Rulebook")
			}
			return nil
		}
		if sid, ok := numberAsInt(raw); !ok || sid != int64(system) {
			return fmt.Errorf("rulebook response belongs to a different System")
		}
	}
	return nil
}

func writeRulebookReceipt(cmd *cobra.Command, record map[string]any) error {
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		return writeCommandJSON(cmd, record)
	}
	writeRulebookRow(cmd.OutOrStdout(), record)
	return nil
}

func writeRulebookRows(cmd *cobra.Command, rows []map[string]any) error {
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		return writeCommandJSON(cmd, rows)
	}
	for _, row := range rows {
		writeRulebookRow(cmd.OutOrStdout(), row)
	}
	return nil
}

// writeRulebookRow prints `name  scope  rules`, rules being the server's count.
func writeRulebookRow(w io.Writer, row map[string]any) {
	count := "-"
	if n, ok := numberAsInt(row["count"]); ok {
		count = fmt.Sprint(n)
	}
	fmt.Fprintf(w, "%s  %s  %s\n", orDash(str(row, "name")), orDash(str(row, "scope")), count)
}
