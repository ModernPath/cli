package cmd

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

// Epic 599. The server checks the current state and assigns the signed-in person.
const epicDraftHelp = `

New Epics and requirements start in Draft. Propose (epics propose <id>)
moves a Draft Epic and its Draft plan requirements to Proposed.
Planning commands accept Draft, Proposed or In planning. Saving a Draft
keeps it Draft. Saving a Proposed Epic moves it to In planning.
A small change can start from Draft or Proposed.`

const epicEntryHelp = `Entry approval makes an In planning Epic Ready for implementation
(READY_FOR_IMPLEMENTATION) with nobody assigned. Start building with
epics start-building <id> to take the work and enter IN_PROGRESS.
Hand back with epics hand-back <id> to release the assignment and return
the Epic to Ready for implementation.`

func init() {
	for action, help := range map[string]string{
		"propose":        "Propose a Draft Epic and move its Draft plan requirements to Proposed with it.",
		"start-planning": "Start planning a Draft or Proposed Epic and assign it to yourself.",
		"start-building": "Start building an Epic that is Ready for implementation. You become its assignee and watch it.",
		"hand-back":      "Hand back planning to Proposed or building to Ready for implementation. Keep the saved plan and release the assignment.",
		"block":          "Block an Epic and remember the state to restore with epics resume.",
		"defer":          "Defer an Epic and remember the state to restore with epics resume.",
		"resume":         "Resume a Blocked or Deferred Epic in its previous state. If the previous review holder is unavailable, inspect the refusal and confirm the holder, lock revision and complete scope explicitly.",
	} {
		c := &cobra.Command{Use: action + " <epic-id>", Short: help, Args: cobra.ExactArgs(1), RunE: runEpicPickUp}
		c.Flags().Bool("json", false, "Emit the Epic state and assignment as JSON")
		if action == "block" || action == "defer" {
			c.Flags().String("reason", "", "Optional reason recorded in the Epic audit trail")
		}
		if action == "resume" {
			c.Flags().String("confirm-holder", "", "Observed holder's user ID, or unassigned")
			c.Flags().Int64("confirm-revision", 0, "Observed lock revision")
			c.Flags().String("observed-scope", "", "Complete JSON scope array from the refusal")
			c.MarkFlagsRequiredTogether("confirm-holder", "confirm-revision", "observed-scope")
		}
		epicsCmd.AddCommand(c)
	}
}

func runEpicPickUp(cmd *cobra.Command, args []string) error {
	env, id, err := explicitEpic(args[0])
	if err != nil {
		return err
	}
	if env.SystemID <= 0 {
		return fmt.Errorf("Epic lifecycle changes require a bound System")
	}
	input := map[string]any{}
	switch cmd.Name() {
	case "block", "defer":
		if reason, _ := cmd.Flags().GetString("reason"); reason != "" {
			input["reason"] = reason
		}
	case "start-building":
		input["focus_source"] = "cli"
	case "resume":
		if cmd.Flags().Changed("confirm-holder") {
			holder, _ := cmd.Flags().GetString("confirm-holder")
			revision, _ := cmd.Flags().GetInt64("confirm-revision")
			scope, _ := cmd.Flags().GetString("observed-scope")
			input, err = takeoverConfirmation(holder, revision, scope)
			if err != nil {
				return err
			}
		}
	}
	status, reply, err := env.write(http.MethodPost, epicScopedPath(env, id, "/"+cmd.Name()), input)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		if problem, ok := reply["error"].(map[string]any); ok && problem["code"] == "takeover_confirmation_required" {
			if err := writeCommandJSON(cmd, problem); err != nil {
				return err
			}
		}
		return serverRefusal("epics "+cmd.Name(), status, reply)
	}
	got, _ := numberAsInt(reply["id"])
	if got != id || str(reply, "process_status") == "" {
		return fmt.Errorf("Epic response did not confirm the requested Epic and state")
	}
	return writeRecord(cmd, map[string]any{"id": id, "process_status": reply["process_status"], "assignee_id": reply["assignee_id"]})
}
