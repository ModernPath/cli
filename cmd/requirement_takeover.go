package cmd

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	requirementsCmd.AddCommand(newRequirementTakeoverCommand(cliEnvLoad))
}

// SR-4972: require separate confirmation of both values shown in the scoped read.
func newRequirementTakeoverCommand(load func() (*cliEnv, error)) *cobra.Command {
	command := &cobra.Command{
		Use:   "take-over <uuid>",
		Short: "Confirm takeover of in-progress requirement work",
		Long: `Read the current holder and lock revision with requirements get
--fields work_lock. Confirm both values in a separate command. Use
--confirm-holder unassigned if the current read shows no holder.
If the holder or revision changed, read the requirement and confirm again.`,
		Args: cobra.ExactArgs(1),
	}
	kind, holder := "", ""
	var revision int64
	command.Flags().StringVar(&kind, "kind", "", "requirement kind: user or system")
	command.Flags().StringVar(&holder, "confirm-holder", "", "observed holder's user ID, or unassigned")
	command.Flags().Int64Var(&revision, "confirm-revision", 0, "observed lock revision")
	command.Flags().Bool("json", false, "emit the takeover receipt as JSON")
	for _, flag := range []string{"kind", "confirm-holder", "confirm-revision"} {
		_ = command.MarkFlagRequired(flag)
	}
	command.RunE = func(cmd *cobra.Command, args []string) error {
		id := strings.ToLower(args[0])
		if !requirementUUIDPattern.MatchString(id) || (kind != "user" && kind != "system") {
			return fmt.Errorf("takeover requires a requirement UUID and --kind user or system")
		}
		if revision < 0 {
			return fmt.Errorf("--confirm-revision must be nonnegative")
		}
		var holderID any
		if holder != "unassigned" {
			number, err := strconv.ParseInt(holder, 10, 64)
			if err != nil || number <= 0 || strconv.FormatInt(number, 10) != holder {
				return fmt.Errorf("--confirm-holder must be a positive user ID or unassigned")
			}
			holderID = number
		}
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("takeover requires a bound System")
		}
		route := fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s/take-over", env.SystemID, kind, url.PathEscape(id))
		status, body, err := env.write(http.MethodPost, route, map[string]any{
			"confirmed": true, "observed_holder_id": holderID, "observed_lock_revision": revision,
		})
		if err != nil {
			return err
		}
		if status != http.StatusOK {
			return serverRefusal("requirement takeover refused", status, body)
		}
		data, _ := body["data"].(map[string]any)
		system, _ := numberAsInt(data["system_id"])
		lock, _ := data["work_lock"].(map[string]any)
		got, ok := numberAsInt(lock["revision"])
		if data["id"] != id || system != int64(env.SystemID) || data["requirement_kind"] != kind+"_requirement" ||
			data["work_status"] != "IN_PROGRESS" || !ok || got < revision {
			return fmt.Errorf("takeover response does not confirm the requested requirement and lock")
		}
		return writeRecord(cmd, data)
	}
	return command
}
