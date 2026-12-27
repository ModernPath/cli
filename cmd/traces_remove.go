package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"net/url"
	"strings"
)

// testCaseLinkOlderServer is printed when the server has no test-case route.
const testCaseLinkOlderServer = "The server does not support removing a test-file link; it is older than this CLI. Update Core; nothing was removed."

func newTraceRemoveCommand(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{
		Use:   "remove <trace-UUID>",
		Short: "Retire one named implementation Trace or one test-file link of a TestCase",
		Args:  cobra.ExactArgs(1),
		Long: `Retire one named Trace with an attributed reason; the link is soft-deleted and
an audit event records who removed it and why. A retry answers unchanged.

With --requirement and --kind: one implementation Trace from a DONE, unowned
requirement to code (a source file or file analysis). Another active
implementation Trace to code must remain.

While an Epic is IN_PROGRESS (SR-5437), the person who holds the work lock of
one of its requirements may remove a stale implementation Trace of that
requirement to code: its trace_status is stale, or its code file no longer
resolves. No replacement is needed. A Trace that is not stale, or that the
approved plan names in traces or remove_traces, is refused with
trace_removal_needs_planning: a Trace the plan removes is removed at
completion; for any other, return the Epic to planning.

With --test-case (SR-5403): one verifies link between that TestCase and a
source file that no longer exists or no longer tests it. The test-case form
keeps the TestCase, its other links, its criterion links and its test results.
It is refused unless another active verifies link of the TestCase points to a
source file that exists (test_source_trace_required): link the new test file
first, or retire the TestCase instead. Another person's work lock on a requirement whose
criterion the TestCase verifies refuses it (requirement_locked).

Example: modernpath traces remove TRACE-UUID --requirement REQUIREMENT-UUID --kind system --reason "Replacement implementation exists"
Example: modernpath traces remove TRACE-UUID --test-case TESTCASE-UUID --reason "The test file was deleted"`,
	}
	c.Flags().String("requirement", "", "native requirement UUID (the requirement form)")
	c.Flags().String("kind", "", "requirement kind: user or system (the requirement form)")
	c.Flags().String("test-case", "", "TestCase UUID (the test-case form; not with --requirement or --kind)")
	c.Flags().String("reason", "", "attributed reason, 1 to 2000 bytes (required)")
	_ = c.MarkFlagRequired("reason")
	c.Flags().Bool("json", false, "emit removal receipt")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("requirement")
		kind, _ := cmd.Flags().GetString("kind")
		kind = strings.TrimSuffix(kind, "_requirement")
		testCase, _ := cmd.Flags().GetString("test-case")
		reason, _ := cmd.Flags().GetString("reason")
		if cmd.Flags().Changed("test-case") {
			if cmd.Flags().Changed("requirement") || cmd.Flags().Changed("kind") {
				return fmt.Errorf("use --test-case alone, or --requirement with --kind; not both forms")
			}
			if !requirementUUIDPattern.MatchString(args[0]) || !requirementUUIDPattern.MatchString(testCase) || !validSmallChangeReason(reason) {
				return fmt.Errorf("select Trace and TestCase UUIDs and a nonblank reason of at most 2000 bytes")
			}
			return removeTestCaseLink(cmd, load, args[0], testCase, reason)
		}
		if !cmd.Flags().Changed("requirement") {
			return fmt.Errorf("name the link's owner: --requirement with --kind, or --test-case")
		}
		if !requirementUUIDPattern.MatchString(args[0]) || !requirementUUIDPattern.MatchString(id) || (kind != "user" && kind != "system") || !validSmallChangeReason(reason) {
			return fmt.Errorf("select Trace and requirement UUIDs, --kind user or system, and a nonblank reason of at most 2000 bytes")
		}
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("Trace removal requires a bound System")
		}
		route := fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s/traces/%s/remove", env.SystemID, kind, url.PathEscape(id), url.PathEscape(args[0]))
		status, body, err := env.write("POST", route, map[string]any{"reason": reason})
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("Trace removal refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("Trace removal response is missing its data object")
		}
		sid, _ := numberAsInt(data["system_id"])
		if sid != int64(env.SystemID) || data["requirement_kind"] != kind+"_requirement" || !strings.EqualFold(str(data, "requirement_id"), id) || !strings.EqualFold(str(data, "trace_id"), args[0]) || (data["result"] != "removed" && data["result"] != "unchanged") {
			return fmt.Errorf("Trace removal response does not confirm the selected Trace and requirement")
		}
		return writeRecord(cmd, data)
	}
	return c
}

// removeTestCaseLink sends the test-case form (SR-5403); Core decides the
// last-link and lock rules.
func removeTestCaseLink(cmd *cobra.Command, load func() (*cliEnv, error), trace, testCase, reason string) error {
	env, err := load()
	if err != nil {
		return err
	}
	if env.SystemID <= 0 {
		return fmt.Errorf("Trace removal requires a bound System")
	}
	route := fmt.Sprintf("/api/v1/systems/%d/test-cases/%s/traces/%s/remove", env.SystemID, url.PathEscape(testCase), url.PathEscape(trace))
	status, body, err := env.write("POST", route, map[string]any{"reason": reason})
	if err != nil {
		return err
	}
	if isRouteNotFound(status, body) {
		return fmt.Errorf("%s", testCaseLinkOlderServer)
	}
	if status < 200 || status >= 300 {
		return serverRefusal("Test-file link removal refused", status, body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return fmt.Errorf("Test-file link removal response is missing its data object")
	}
	sid, _ := numberAsInt(data["system_id"])
	if sid != int64(env.SystemID) || !strings.EqualFold(str(data, "test_case_id"), testCase) || !strings.EqualFold(str(data, "trace_id"), trace) || (data["result"] != "removed" && data["result"] != "unchanged") {
		return fmt.Errorf("Test-file link removal response does not confirm the selected Trace and TestCase")
	}
	return writeRecord(cmd, data)
}
