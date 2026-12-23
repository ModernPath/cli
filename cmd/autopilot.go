package cmd

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const autopilotGrantsPath = "/api/work/autopilot-grants"

func init() { rootCmd.AddCommand(newAutopilotCommand(cliEnvLoad)) }

func newAutopilotCommand(load func() (*cliEnv, error)) *cobra.Command {
	group := &cobra.Command{Use: "autopilot", Short: "Record, read and check explicit autopilot grants", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
	create := &cobra.Command{Use: "create", SilenceUsage: true, Short: "Record the human's explicit grant", Long: autopilotHelp, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("file")
			payload, err := readObjectInput(cmd, file)
			if err != nil {
				return err
			}
			if err = validateAutopilotTerms(payload); err != nil {
				return err
			}
			env, err := load()
			if err != nil {
				return err
			}
			if env.SystemID <= 0 {
				return fmt.Errorf("Grant creation requires a bound System")
			}
			// SR-6bd4f9d1 (Epic 618): a grant that cannot be read back is never
			// recorded; the first page of the list is read before the create.
			if err := readGrantsBack(env); err != nil {
				return err
			}
			payload["system_id"] = env.SystemID
			status, body, err := env.write("POST", autopilotGrantsPath, payload)
			if err != nil {
				return err
			}
			grant, err := autopilotData(status, body)
			if err != nil {
				return err
			}
			if err := validateGrantReceipt(grant, env.SystemID); err != nil {
				return err
			}
			return writeCommandJSON(cmd, grant)
		},
	}
	create.Flags().String("file", "", "Grant JSON object, or - for stdin (required)")
	_ = create.MarkFlagRequired("file")
	create.Flags().Bool("json", false, "Print the saved grant receipt as JSON")
	group.AddCommand(create, newAutopilotList(load), newAutopilotRead(load, false), newAutopilotRead(load, true))
	return group
}

// grantsUnreadableRefusal is autopilot create's refusal when the grant list
// cannot be read (SR-6bd4f9d1, criterion 15c2e2fe).
const grantsUnreadableRefusal = "This server cannot read autopilot grants back, so the grant could not be checked. Nothing was recorded. Update Core first."

// autopilotFirstPage is the query of the first page autopilot list reads;
// prepare's grant probe sends it too.
const autopilotFirstPageLimit = 50

func autopilotFirstPage(systemID int) string {
	return url.Values{"limit": {strconv.Itoa(autopilotFirstPageLimit)}, "offset": {"0"}, "system_id": {strconv.Itoa(systemID)}}.Encode()
}

// readGrantsBack reads the first page of the grant list. A route-not-found
// answer is the refusal alone; any other failure is the refusal and then
// what went wrong.
func readGrantsBack(env *cliEnv) error {
	status, body, err := env.get(autopilotGrantsPath + "?" + autopilotFirstPage(env.SystemID))
	if err == nil {
		if isRouteNotFound(status, body) {
			return fmt.Errorf("%s", grantsUnreadableRefusal)
		}
		var data map[string]any
		if data, err = autopilotData(status, body); err == nil {
			// SR-5333 bb19e4b8: the page autopilot list would refuse is refused here.
			err = validateGrantPage(data, env.SystemID, autopilotFirstPageLimit, 0)
		}
	}
	if err != nil {
		return fmt.Errorf("%s\n%w", grantsUnreadableRefusal, err)
	}
	return nil
}

func validateAutopilotTerms(p map[string]any) error {
	invalid := func() error {
		return fmt.Errorf("Provide only epic_ids (1–200 distinct positive IDs), expires_at (RFC3339), explicit exclusions ([] if none) and the human's nonblank USER: source")
	}
	if len(p) != 4 {
		return invalid()
	}
	for k := range p {
		if k != "epic_ids" && k != "expires_at" && k != "exclusions" && k != "source" {
			return invalid()
		}
	}
	if !validGrantEpicIDs(p["epic_ids"]) {
		return invalid()
	}
	ex, ok := p["exclusions"].([]any)
	if !ok || len(ex) > 200 {
		return invalid()
	}
	for _, v := range ex {
		s, ok := v.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return invalid()
		}
	}
	s, ok := p["source"].(string)
	if !ok || !strings.HasPrefix(s, "USER:") || strings.TrimSpace(strings.TrimPrefix(s, "USER:")) == "" {
		return invalid()
	}
	stamp, ok := p["expires_at"].(string)
	if !ok {
		return invalid()
	}
	if _, err := time.Parse(time.RFC3339Nano, stamp); err != nil {
		return invalid()
	}
	return nil
}

func validGrantEpicIDs(raw any) bool {
	ids, ok := raw.([]any)
	if !ok || len(ids) < 1 || len(ids) > 200 {
		return false
	}
	seen := map[int64]bool{}
	for _, v := range ids {
		n, ok := numberAsInt(v)
		if !ok || n <= 0 || seen[n] {
			return false
		}
		seen[n] = true
	}
	return true
}

const autopilotHelp = `Record a human's explicit grant in the bound System:

modernpath autopilot create --file grant.json --json

Input requires epic_ids, expires_at (RFC3339 with timezone), exclusions ([] if
none), and source (the human's own words prefixed USER:). The server returns
the saved grant with its identity, signed-in grantor and recording time.
Before it sends the grant, create reads the first page of the grant list. When
that read fails, create records nothing and exits non-zero: a grant the server
cannot read back can never be checked.
A grant does not approve implementation, completion, merge, deployment or release.`

// SR-4971: resume with recorded grant terms and a server-clock Epic check.
func newAutopilotList(load func() (*cliEnv, error)) *cobra.Command {
	var limit int
	var offset int64
	cmd := &cobra.Command{
		Use: "list", SilenceUsage: true, Short: "List recorded grants in the bound System", Args: cobra.NoArgs,
		Long: "List grant IDs, Epic scope, attribution and server expiry, newest first. Continue with next_offset until it is null. Read full terms with autopilot get.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if limit < 1 || limit > 200 || offset < 0 || offset > math.MaxInt64-200 {
				return fmt.Errorf("use --limit 1–200 and a non-negative --offset")
			}
			data, systemID, err := readAutopilotGrant(load, autopilotGrantsPath, url.Values{
				"limit": {strconv.Itoa(limit)}, "offset": {strconv.FormatInt(offset, 10)},
			})
			if err != nil {
				return err
			}
			if err := validateGrantPage(data, systemID, limit, offset); err != nil {
				return err
			}
			return writeCommandJSON(cmd, data)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "Grants per page (1–200)")
	cmd.Flags().Int64Var(&offset, "offset", 0, "Continue with next_offset")
	cmd.Flags().Bool("json", false, "Print grants and next_offset as JSON (default)")
	return cmd
}

// validateGrantPage checks one page of the grant list read with limit and
// offset. autopilot list and autopilot create's read-back share it, so create
// accepts exactly the pages list accepts (SR-5333 bb19e4b8).
func validateGrantPage(data map[string]any, systemID, limit int, offset int64) error {
	items, ok := data["items"].([]any)
	if !ok || len(items) > limit {
		return fmt.Errorf("autopilot response has an invalid grant page")
	}
	next, present := data["next_offset"]
	nextOffset, numeric := numberAsInt(next)
	if !present || (next != nil && (!numeric || len(items) != limit || nextOffset != offset+int64(limit))) {
		return fmt.Errorf("autopilot response has an invalid next_offset")
	}
	for _, item := range items {
		grant, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("autopilot list contains an invalid grant")
		}
		if err := validateGrantSummary(grant, systemID); err != nil {
			return err
		}
	}
	return nil
}

func newAutopilotRead(load func() (*cliEnv, error), check bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "get <grant-uuid>", SilenceUsage: true, Short: "Read a recorded grant in the bound System", Args: cobra.ExactArgs(1),
		Long: "Read the saved grant terms, attribution and server-computed expired status.",
	}
	var epicArg string
	if check {
		cmd.Use = "check <grant-uuid>"
		cmd.Short = "Check a recorded grant's expiry and Epic scope"
		cmd.Long = "Check a grant using the server clock and return its terms and exclusions. A missing grant, an expired grant or an Epic outside the grant scope exits nonzero. A passing check still requires the agent to honor the exclusions and verify Epic approval."
		cmd.Flags().StringVar(&epicArg, "epic", "", "Decimal Epic ID to check (required)")
		_ = cmd.MarkFlagRequired("epic")
	}
	cmd.Flags().Bool("json", false, "Print the recorded terms as JSON (default)")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if !requirementUUIDPattern.MatchString(id) {
			return fmt.Errorf("grant ID must be a UUID")
		}
		params := url.Values{}
		path := autopilotGrantsPath + "/" + id
		var epicID int64
		if check {
			var err error
			epicID, err = strconv.ParseInt(epicArg, 10, 64)
			if err != nil || epicID <= 0 {
				return fmt.Errorf("--epic must be a positive Epic ID")
			}
			params.Set("epic_id", strconv.FormatInt(epicID, 10))
			path += "/check"
		}
		data, systemID, err := readAutopilotGrant(load, path, params)
		if err != nil {
			return err
		}
		if err := validateReadGrant(data, systemID); err != nil {
			return err
		}
		if !strings.EqualFold(data["id"].(string), id) {
			return fmt.Errorf("autopilot response belongs to a different grant")
		}
		if check {
			inScope := false
			for _, rawID := range data["epic_ids"].([]any) {
				if id, _ := numberAsInt(rawID); id == epicID {
					inScope = true
					break
				}
			}
			if data["expired"].(bool) || !inScope {
				return fmt.Errorf("autopilot response did not confirm the requested Epic and expiry")
			}
		}
		return writeCommandJSON(cmd, data)
	}
	return cmd
}

func readAutopilotGrant(load func() (*cliEnv, error), path string, params url.Values) (map[string]any, int, error) {
	env, err := load()
	if err != nil {
		return nil, 0, err
	}
	if env.SystemID <= 0 {
		return nil, 0, fmt.Errorf("autopilot grant reads require a bound System")
	}
	params.Set("system_id", strconv.Itoa(env.SystemID))
	status, body, err := env.get(path + "?" + params.Encode())
	if err != nil {
		return nil, 0, err
	}
	data, err := autopilotData(status, body)
	// SR-42b8c3af (Epic 618): a route-not-found 404 already says so.
	if status == http.StatusNotFound && err != nil && !isRouteNotFound(status, body) {
		problem, _ := body["error"].(map[string]any)
		if code, _ := problem["code"].(string); code == "" {
			// SR-4971-1: a real line break before the Core-version hint.
			err = fmt.Errorf("%w\nVerify that the Core version supports autopilot grant reads.", err)
		}
	}
	return data, env.SystemID, err
}

func autopilotData(status int, body map[string]any) (map[string]any, error) {
	if status < 200 || status >= 300 {
		refusal := serverRefusal("Autopilot grant refused", status, body)
		if problem, ok := body["error"].(map[string]any); ok {
			if code, ok := problem["code"].(string); ok {
				return nil, fmt.Errorf("%s: %w", code, refusal)
			}
		}
		return nil, refusal
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Autopilot response is missing its data")
	}
	return data, nil
}

func validateGrantReceipt(grant map[string]any, systemID int) error {
	if id, ok := grant["id"].(string); !ok || !requirementUUIDPattern.MatchString(id) {
		return fmt.Errorf("Autopilot response has an invalid grant identity")
	}
	if sid, ok := numberAsInt(grant["system_id"]); !ok || sid != int64(systemID) {
		return fmt.Errorf("Autopilot response belongs to a different System")
	}
	if actor, ok := numberAsInt(grant["granted_by_id"]); !ok || actor <= 0 {
		return fmt.Errorf("Autopilot response is missing its grantor")
	}
	if stamp, ok := grant["inserted_at"].(string); !ok || stamp == "" {
		return fmt.Errorf("Autopilot response is missing its recording time")
	}
	return nil
}

func validateGrantSummary(grant map[string]any, systemID int) error {
	if err := validateGrantReceipt(grant, systemID); err != nil {
		return err
	}
	if _, err := time.Parse(time.RFC3339Nano, grant["inserted_at"].(string)); err != nil {
		return fmt.Errorf("autopilot response has an invalid recording time")
	}
	if expiresAt, ok := grant["expires_at"].(string); !ok {
		return fmt.Errorf("autopilot response is missing its deadline")
	} else if _, err := time.Parse(time.RFC3339Nano, expiresAt); err != nil {
		return fmt.Errorf("autopilot response has an invalid deadline")
	}
	if _, ok := grant["expired"].(bool); !ok {
		return fmt.Errorf("autopilot response is missing server expiry status")
	}
	if !validGrantEpicIDs(grant["epic_ids"]) {
		return fmt.Errorf("autopilot response has invalid Epic scope")
	}
	return nil
}

func validateReadGrant(grant map[string]any, systemID int) error {
	if err := validateGrantSummary(grant, systemID); err != nil {
		return err
	}
	return validateAutopilotTerms(map[string]any{
		"epic_ids": grant["epic_ids"], "expires_at": grant["expires_at"],
		"exclusions": grant["exclusions"], "source": grant["source"],
	})
}
