package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

// Epic 527 (SR-5070): `epics impact list|add|update|remove` change and list
// single findings of an Epic's impact assessment. Each write reads the Epic
// and sends the whole assessment back through the Epic update route; the
// server validates it, assigns the id of a new finding and audits the edit.

func init() { epicsCmd.AddCommand(newEpicImpactCommand()) }

var (
	epicImpactAddKeys    = []string{"target_type", "target_id", "display_ref", "description", "proposed_action"}
	epicImpactUpdateKeys = []string{"description", "proposed_action"}
)

func newEpicImpactCommand() *cobra.Command {
	group := &cobra.Command{
		Use:   "impact",
		Short: "List and change the findings of an Epic's impact assessment",
		Long:  epicImpactHelp + epicDraftHelp,
	}

	list := &cobra.Command{
		Use:   "list <epic-id>",
		Short: "Print an Epic's impact assessment",
		Long: `Print the impact assessment of an Epic of the bound System as JSON:
{"version": 1, "items": [...]}. items is empty when the Epic has none.
The command writes nothing. The output is always JSON; --json is accepted and
changes nothing.`,
		Args: cobra.ExactArgs(1),
	}
	list.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		_, _, items, err := readEpicImpact(args[0])
		if err != nil {
			return err
		}
		return writeCommandJSON(cmd, epicImpactAssessment(items))
	}

	add := &cobra.Command{
		Use:   "add <epic-id> --file <file>",
		Short: "Add one or more findings to an Epic's impact assessment",
		Long:  epicImpactAddHelp,
		Args:  cobra.ExactArgs(1),
	}
	add.Flags().String("file", "", "One finding, or {\"items\": [...]}, as JSON, or - for standard input (required)")
	_ = add.MarkFlagRequired("file")
	add.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		file, _ := cmd.Flags().GetString("file")
		input, err := commandObject(cmd, file)
		if err != nil {
			return err
		}
		findings, err := epicImpactNewFindings(input)
		if err != nil {
			return err
		}
		env, id, stored, err := readEpicImpact(args[0])
		if err != nil {
			return err
		}
		held := map[any]bool{}
		for _, item := range stored {
			if finding, ok := item.(map[string]any); ok {
				held[finding["id"]] = true
			}
		}
		result, err := writeEpicImpact(env, id, append(append([]any{}, stored...), findings...))
		if err != nil {
			return err
		}
		added := []any{}
		for _, item := range result {
			if finding, ok := item.(map[string]any); ok && !held[finding["id"]] {
				added = append(added, finding)
			}
		}
		return writeCommandJSON(cmd, map[string]any{"items": added})
	}

	update := &cobra.Command{
		Use:   "update <epic-id> <finding-id> --file <file>",
		Short: "Change the description or the proposed action of one finding",
		Long: `Change one finding of an Epic's impact assessment. The file is a JSON object
with description, proposed_action or both, and no other key:

  {"proposed_action": "Replace it with the new criterion."}

The target of a finding cannot be changed: remove the finding and add a new
one. Every other finding stays as it was, with its id and in its place. The
command prints the resulting assessment as JSON, in the form
'epics impact list' prints. A finding id the stored assessment does not hold
is refused and nothing is written.

The Epic must be Draft, Proposed or In planning. The impact commands read and then write the whole
assessment, so of two writers at the same moment one change can be lost.
Pass --file=- to read standard input. The output is always JSON; --json is
accepted and changes nothing.`,
		Args: cobra.ExactArgs(2),
	}
	update.Flags().String("file", "", "The fields to change as JSON, or - for standard input (required)")
	_ = update.MarkFlagRequired("file")
	update.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		file, _ := cmd.Flags().GetString("file")
		changes, err := commandObject(cmd, file)
		if err != nil {
			return err
		}
		if err := epicImpactOnlyKeys(changes, epicImpactUpdateKeys, "epics impact update changes only description and proposed_action; to change the target, remove the finding and add a new one"); err != nil {
			return err
		}
		if len(changes) == 0 {
			return fmt.Errorf("the file must hold description, proposed_action or both")
		}
		env, id, stored, err := readEpicImpact(args[0])
		if err != nil {
			return err
		}
		index := epicImpactIndex(stored, args[1])
		if index < 0 {
			return epicImpactNotFound(id, args[1])
		}
		current, _ := stored[index].(map[string]any)
		changed := map[string]any{}
		for key, value := range current {
			changed[key] = value
		}
		for key, value := range changes {
			changed[key] = value
		}
		items := append([]any{}, stored...)
		items[index] = changed
		result, err := writeEpicImpact(env, id, items)
		if err != nil {
			return err
		}
		return writeCommandJSON(cmd, epicImpactAssessment(result))
	}

	remove := &cobra.Command{
		Use:   "remove <epic-id> <finding-id>",
		Short: "Remove one finding from an Epic's impact assessment",
		Long: `Remove one finding from an Epic's impact assessment. Every other finding
stays as it was, with its id and in its place; removing the only finding
clears the assessment. The command prints the resulting assessment as JSON, in
the form 'epics impact list' prints. A finding id the stored assessment does
not hold is refused and nothing is written.

The Epic must be Draft, Proposed or In planning. The impact commands read and then write the whole
assessment, so of two writers at the same moment one change can be lost.
The output is always JSON; --json is accepted and changes nothing.`,
		Args: cobra.ExactArgs(2),
	}
	remove.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		env, id, stored, err := readEpicImpact(args[0])
		if err != nil {
			return err
		}
		index := epicImpactIndex(stored, args[1])
		if index < 0 {
			return epicImpactNotFound(id, args[1])
		}
		items := append(append([]any{}, stored[:index]...), stored[index+1:]...)
		result, err := writeEpicImpact(env, id, items)
		if err != nil {
			return err
		}
		return writeCommandJSON(cmd, epicImpactAssessment(result))
	}

	for _, command := range []*cobra.Command{list, add, update, remove} {
		command.Flags().Bool("json", false, "Accepted for scripts; the output is always JSON")
		group.AddCommand(command)
	}
	return group
}

// readEpicImpact reads the Epic of the bound System and returns the findings
// of its stored impact assessment, none when the Epic has no assessment.
func readEpicImpact(rawID string) (*cliEnv, int64, []any, error) {
	env, id, err := explicitEpic(rawID)
	if err != nil {
		return nil, 0, nil, err
	}
	epic, err := readBoundEpic(env, id)
	if err != nil {
		return nil, 0, nil, err
	}
	items, err := epicImpactItems(epic)
	return env, id, items, err
}

func epicImpactItems(epic map[string]any) ([]any, error) {
	if epic["impact_assessment"] == nil {
		return []any{}, nil
	}
	assessment, ok := epic["impact_assessment"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the Epic's impact_assessment is not an object")
	}
	items, ok := assessment["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("the Epic's impact_assessment has no items list")
	}
	return items, nil
}

// writeEpicImpact sends the whole assessment, null when no finding is left,
// and returns the findings the server stored.
func writeEpicImpact(env *cliEnv, id int64, items []any) ([]any, error) {
	var assessment any
	if len(items) > 0 {
		assessment = epicImpactAssessment(items)
	}
	data, err := epicWrite(env, "PUT", fmt.Sprintf("/api/work/epics/%d", id), map[string]any{"epic": map[string]any{"impact_assessment": assessment}})
	if err != nil {
		return nil, err
	}
	row, ok := data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Epic update response must be an object")
	}
	if err := validateBoundEpic(row, env.SystemID, id); err != nil {
		return nil, err
	}
	return epicImpactItems(row)
}

func epicImpactAssessment(items []any) map[string]any {
	return map[string]any{"version": 1, "items": items}
}

func epicImpactIndex(items []any, findingID string) int {
	for index, item := range items {
		if finding, ok := item.(map[string]any); ok && finding["id"] == findingID {
			return index
		}
	}
	return -1
}

func epicImpactNotFound(epicID int64, findingID string) error {
	return fmt.Errorf("the impact assessment of Epic %d has no finding %q; list the findings with 'modernpath epics impact list %d'", epicID, findingID, epicID)
}

// epicImpactNewFindings returns the findings of an add file: the object
// itself, or each object of its "items".
func epicImpactNewFindings(input map[string]any) ([]any, error) {
	raw, wrapped := input["items"]
	if !wrapped {
		if err := epicImpactNewFinding(input); err != nil {
			return nil, err
		}
		return []any{input}, nil
	}
	if err := epicImpactOnlyKeys(input, []string{"items"}, "a file with items holds only items"); err != nil {
		return nil, err
	}
	items, ok := raw.([]any)
	if !ok || len(items) == 0 {
		return nil, fmt.Errorf("items must be a list of one or more findings")
	}
	for index, item := range items {
		finding, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("items[%d] must be a JSON object", index)
		}
		if err := epicImpactNewFinding(finding); err != nil {
			return nil, fmt.Errorf("items[%d]: %w", index, err)
		}
	}
	return items, nil
}

func epicImpactNewFinding(finding map[string]any) error {
	if _, ok := finding["id"]; ok {
		return fmt.Errorf("a new finding must not have the key \"id\": the server assigns it")
	}
	return epicImpactOnlyKeys(finding, epicImpactAddKeys, "a finding is written with target_type, target_id, display_ref, description and proposed_action")
}

// epicImpactOnlyKeys refuses the first key, in sorted order, that is not allowed.
func epicImpactOnlyKeys(object map[string]any, allowed []string, hint string) error {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		known := false
		for _, name := range allowed {
			known = known || key == name
		}
		if !known {
			return fmt.Errorf("unsupported key %q; %s", key, hint)
		}
	}
	return nil
}

const epicImpactHelp = `List and change the findings of an Epic's impact assessment: what the
planned change does to what already exists. Record it while the Epic is
Draft, Proposed or In planning, one finding for each published requirement, test case or code file
that the change alters, replaces or removes, with what the plan proposes to
do with it. The Epic briefing and the review bundle show the assessment as
stored. A missing impact assessment blocks nothing.

  modernpath epics impact list <epic-id>
  modernpath epics impact add <epic-id> --file finding.json
  modernpath epics impact update <epic-id> <finding-id> --file changes.json
  modernpath epics impact remove <epic-id> <finding-id>

'modernpath epics impact add --help' gives the shape of a finding.
`

const epicImpactAddHelp = `Add one finding, or several, to the impact assessment of an Epic of the bound
System. The file is one finding as a JSON object, or {"items": [...]} with one
or more findings. A finding is written with five fields:

  target_type      user_requirement, system_requirement, test_case or code
  target_id        the id of the record the finding is about, when it has one
  display_ref      how a person names it: UR-12, SR-40, a test title or a file path
  description      what the change does to it
  proposed_action  what the plan proposes to do with it

One or both of target_id and display_ref are required. The server assigns the
id of each new finding; a finding in the file that has an id, or a key other
than the five, is refused before anything is sent.

  {
    "target_type": "system_requirement",
    "target_id": "8f3e4432-3623-4f4f-aebc-55626db66faa",
    "display_ref": "SR-5070",
    "description": "The export gains a header row, so criterion 2 no longer holds.",
    "proposed_action": "Replace criterion 2 in this Epic's plan."
  }

The stored findings stay as they are, with their ids and in their order, and
the new findings follow them. The command prints {"items": [...]} with the new
findings as the server stored them, each with its id.

The Epic must be Draft, Proposed or In planning. The server refuses the write for an Epic in another
state (409) and for a value it does not accept (422); the command prints the
server's status and reason and exits non-zero.

The impact commands read and then write the whole assessment, so of two
writers at the same moment one change can be lost. Read the result with
'modernpath epics impact list <epic-id>'.

Pass --file=- to read standard input. The output is always JSON; --json is
accepted and changes nothing.
`
