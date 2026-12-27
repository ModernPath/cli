package cmd

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/spf13/cobra"
)

// Epic 624 (SR-5405): the server publishes the phase-reviews body's schema
// (GET /api/work/epics/:id/review-schema, SR-5404). epics gates review checks
// the file against it before it sends it; epics gates schema review prints it.

// reviewSchemaPhases are the phases the schema read takes.
var reviewSchemaPhases = []string{"plan", "implementation"}

func validReviewSchemaPhase(phase string) bool {
	for _, p := range reviewSchemaPhases {
		if phase == p {
			return true
		}
	}
	return false
}

const reviewSchemaOlderServer = "The server has no review schema route; it is older than this CLI. The file is sent unchecked."

// newEpicGatesSchemaCommand is `epics gates schema review --phase <p> <id>`.
func newEpicGatesSchemaCommand(load func() (*cliEnv, error)) *cobra.Command {
	group := &cobra.Command{Use: "schema", Short: "Print the server's payload schema and an example for a gate operation", Long: epicGatesSchemaHelp}
	review := &cobra.Command{Use: "review <epic-id>", Short: "Print the review file schema and an example for this Epic", Long: epicGatesSchemaHelp, Args: cobra.ExactArgs(1)}
	review.Flags().String("phase", "", "plan or implementation")
	review.RunE = func(cmd *cobra.Command, args []string) error {
		phase, _ := cmd.Flags().GetString("phase")
		if !validReviewSchemaPhase(phase) {
			return fmt.Errorf("--phase must be plan or implementation")
		}
		data, err := epicGateCall(cmd, load, args[0], "GET", "/review-schema?phase="+phase, nil)
		if err != nil {
			return err
		}
		return writeCommandJSON(cmd, data)
	}
	group.AddCommand(review)
	return group
}

const epicGatesSchemaHelp = `Print the server's schema of a gate operation's file, and an example for this Epic.

  schema review --phase plan|implementation <id>

prints {"schema": ..., "example": ...} as JSON. schema is the JSON Schema of
the epics gates review file: phase, reviewer_context, criteria, obligations,
reason, findings and scope_implemented are required, resolutions is optional,
and no other top-level field is allowed. example holds every current criterion
and obligation id of the Epic's saved plan, findings [] and scope_implemented
false. Its reviewer_context and reason are placeholders the server refuses
(incomplete_review): fill them with the context the review ran in and the
review's conclusion, add findings, then send it with epics gates review.`

// checkReviewFile reads the server's schema for the file's phase and checks
// the file against it. It answers nil when the file may be sent: it passed, or
// the server is older and has no schema route (one notice, sent unchecked).
func checkReviewFile(cmd *cobra.Command, load func() (*cliEnv, error), address string, file map[string]any) error {
	phase, _ := file["phase"].(string)
	if !validReviewSchemaPhase(phase) {
		return fmt.Errorf("the review file needs phase plan or implementation; nothing was sent")
	}
	id, err := strconv.ParseInt(address, 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("Epic ID must be a positive integer")
	}
	env, err := load()
	if err != nil {
		return err
	}
	status, response, err := env.get(epicScopedPath(env, id, "/review-schema?phase="+phase))
	if err != nil {
		return fmt.Errorf("could not read the review schema: %w; nothing was sent", err)
	}
	if isRouteNotFound(status, response) {
		fmt.Fprintln(cmd.ErrOrStderr(), reviewSchemaOlderServer)
		return nil
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("%w; nothing was sent", serverRefusal("Review schema", status, response))
	}
	data, _ := response["data"].(map[string]any)
	schema, ok := data["schema"].(map[string]any)
	if !ok {
		return fmt.Errorf("the review schema answer has no schema object; nothing was sent")
	}
	faults := schemaFaults(schema, file, "")
	if len(faults) == 0 {
		return nil
	}
	writeSchemaFaults(cmd.ErrOrStderr(), faults)
	return fmt.Errorf("the review file does not match the server's schema (%d problem(s)); nothing was sent", len(faults))
}

func writeSchemaFaults(out io.Writer, faults []string) {
	for _, fault := range faults {
		fmt.Fprintln(out, fault)
	}
}

// onceLoad loads the CLI environment once for a command that reads twice.
func onceLoad(load func() (*cliEnv, error)) func() (*cliEnv, error) {
	return sync.OnceValues(load)
}

// schemaFaults checks value against a small fixed subset of JSON Schema:
// required, type (object, array, string, boolean), enum, const, minLength,
// minItems, maxItems, items and additionalProperties false. Numeric keywords
// are read with numberAsInt, because the HTTP transport decodes numbers as
// json.Number. Other keywords are ignored, so a
// newer server's schema does not break this CLI; the server stays the
// authority. Each fault is "<path>: <rule>". Missing required fields come
// first, in the schema's order, then the object's fields by name.
func schemaFaults(schema map[string]any, value any, path string) []string {
	at := func(rule string) []string {
		name := path
		if name == "" {
			name = "(file)"
		}
		return []string{name + ": " + rule}
	}
	if want, ok := schema["type"].(string); ok && !schemaTypeMatches(want, value) {
		return at("must be " + schemaTypeName(want))
	}
	if want, ok := schema["const"]; ok && !schemaEqual(want, value) {
		return at("must be " + fmt.Sprint(want))
	}
	if options, ok := schema["enum"].([]any); ok {
		found := false
		names := make([]string, 0, len(options))
		for _, option := range options {
			names = append(names, fmt.Sprint(option))
			found = found || schemaEqual(option, value)
		}
		if !found {
			return at("must be one of " + strings.Join(names, ", "))
		}
	}
	var faults []string
	switch v := value.(type) {
	case string:
		if limit, ok := numberAsInt(schema["minLength"]); ok && int64(len([]rune(v))) < limit {
			if limit == 1 {
				faults = append(faults, at("must not be empty")...)
			} else {
				faults = append(faults, at(fmt.Sprintf("must have at least %d characters", limit))...)
			}
		}
	case []any:
		if limit, ok := numberAsInt(schema["minItems"]); ok && int64(len(v)) < limit {
			faults = append(faults, at(fmt.Sprintf("must have at least %d items", limit))...)
		}
		if limit, ok := numberAsInt(schema["maxItems"]); ok && int64(len(v)) > limit {
			faults = append(faults, at(fmt.Sprintf("must have at most %d items", limit))...)
		}
		if items, ok := schema["items"].(map[string]any); ok {
			for i, item := range v {
				faults = append(faults, schemaFaults(items, item, fmt.Sprintf("%s[%d]", path, i))...)
			}
		}
	case map[string]any:
		child := func(key string) string {
			if path == "" {
				return key
			}
			return path + "." + key
		}
		required, _ := schema["required"].([]any)
		for _, name := range required {
			key, _ := name.(string)
			if _, present := v[key]; key != "" && !present {
				faults = append(faults, child(key)+": required")
			}
		}
		properties, _ := schema["properties"].(map[string]any)
		closed := schema["additionalProperties"] == false
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			property, known := properties[key].(map[string]any)
			switch {
			case known:
				faults = append(faults, schemaFaults(property, v[key], child(key))...)
			case closed:
				faults = append(faults, child(key)+": not allowed")
			}
		}
	}
	return faults
}

func schemaTypeMatches(want string, value any) bool {
	switch want {
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	}
	return true // a type this CLI does not check
}

func schemaTypeName(want string) string {
	switch want {
	case "object":
		return "an object"
	case "array":
		return "an array"
	case "string":
		return "a string"
	case "boolean":
		return "true or false"
	}
	return want
}

func schemaEqual(a, b any) bool { return fmt.Sprintf("%#v", a) == fmt.Sprintf("%#v", b) }
