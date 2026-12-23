package cmd

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// Epic 476 (SR-5049): `epics briefing <id>` reads the Epic briefing, the
// stored records on an Epic's files and, apart from them, leads.

const (
	// The server accepts at most 50 paths in one read.
	epicBriefingMaxPaths = 50
	// The server refuses a request line over 10,000 bytes before any route
	// answers, so a longer request is refused here with a message that helps.
	epicBriefingMaxRequestBytes = 8000
)

func init() { epicsCmd.AddCommand(newEpicBriefingCommand(cliEnvLoad)) }

func newEpicBriefingCommand(load func() (*cliEnv, error)) *cobra.Command {
	command := &cobra.Command{
		Use:   "briefing <epic-id>",
		Short: "Read what the store already knows about an Epic and its files",
		Long:  epicBriefingHelp,
		Args:  cobra.ExactArgs(1),
	}
	command.Flags().StringArray("path", nil, "Also read the records of the source file with this path (repeatable, at most 50)")
	command.Flags().Bool("json", false, "Accepted for scripts; the output is always JSON")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil || id <= 0 {
			return fmt.Errorf("Epic ID must be a positive integer")
		}
		paths, _ := cmd.Flags().GetStringArray("path")
		if len(paths) > epicBriefingMaxPaths {
			return fmt.Errorf("epics briefing takes at most %d --path values, got %d; pass fewer paths and read the rest in another call", epicBriefingMaxPaths, len(paths))
		}
		env, err := load()
		if err != nil {
			return err
		}
		query := url.Values{}
		query.Set("system_id", strconv.Itoa(env.SystemID))
		for _, path := range paths {
			query.Add("path[]", path)
		}
		apiPath := fmt.Sprintf("/api/work/epics/%d/briefing?%s", id, query.Encode())
		if len(apiPath) > epicBriefingMaxRequestBytes {
			return fmt.Errorf("the request is %d bytes once encoded and the limit is 8,000 bytes; pass fewer paths and read the rest in another call", len(apiPath))
		}
		status, response, err := env.get(apiPath)
		if err != nil {
			return err
		}
		// SR-42b8c3af (Epic 618): a route-not-found 404 reads as an older
		// server through serverRefusal; any other 404 reads as before.
		if status == http.StatusNotFound && str(response, "error") != "Epic not found" && !isRouteNotFound(status, response) {
			return fmt.Errorf("Epic briefing (server 404): this server has no Epic briefing read; it needs a newer Core")
		}
		if isRouteNotFound(status, response) {
			refusal := serverRefusal("Epic briefing", status, response).(serverRefusalError)
			refusal.msg += "\n" + epicBriefingReplacingReads(id, paths)
			return refusal
		}
		if status < 200 || status >= 300 {
			return serverRefusal("Epic briefing", status, response)
		}
		data, ok := response["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("Epic briefing response is missing data")
		}
		return writeCommandJSON(cmd, data)
	}
	return command
}

// SR-5342 criterion af8608e0: on a server without the briefing route, name
// the supported reads that give its records, as runnable commands. No read
// lists traces by file path, so --path gets one sentence that says so.
func epicBriefingReplacingReads(id int64, paths []string) string {
	lines := []string{
		"Read the briefing's records with the reads this server has:",
		fmt.Sprintf("  modernpath epics get %d --fields shared_context,planning_contexts,impact_assessment,engineering_constraints --json", id),
		fmt.Sprintf("  modernpath epics gates review-bundle %d --phase plan-ready --json", id),
	}
	if len(paths) > 0 {
		lines = append(lines, "This server has no read of traces by file path; read them with epics briefing --path on a newer Core.")
	}
	return strings.Join(lines, "\n")
}

const epicBriefingHelp = `Read the Epic briefing: what the store already knows about an Epic of the
bound System and its files. Read it before planning the Epic.

The output is one JSON object. These keys are stored records:
  epic                     id, title, process_status, system_id
  files                    source file records {id, repository_key, path, origin};
                           origin lists epic (a file of the Epic), requested (a
                           file found from --path) or both
  unknown_paths            the --path values that match no source file record
  traces                   the active traces that have a listed file at one end
  epics                    other open Epics on the same files, with via
                           (build, plan, requirement) and file_ids
  impact_assessment        the Epic's stored impact assessment, or null
  planning_contexts        the planning contexts of the Epic's Release and Initiative
  engineering_constraints  the Active Engineering Constraints of the System

leads is a separate key: code files and analysis documents similar to the
Epic, found from stored embeddings without an AI call. A lead is a place to
read. It is not scope, not a trace and not a fact. An Epic with no stored
embedding gets {"available": false, "reason": "no_embedding"}.

--path <p> adds the source file records whose path equals <p> exactly, and
their traces. Repeat it for more files, at most 50 in one read. The request
must fit in 8,000 bytes once encoded; pass fewer paths when it does not.

One answer holds at most 500 files and 2,000 traces. files_truncated and
traces_truncated are true when more exist. When traces_truncated is true,
read again with fewer paths.

The output is always JSON. --json is accepted and changes nothing.

A server that does not have this read answers 404; the command then says that
the server is older than this CLI and needs a newer Core. When the server
names the missing route, the command also prints the reads that server has
for the same records, with the Epic id filled in: epics get <id> with
shared_context, planning_contexts, impact_assessment and
engineering_constraints, and epics gates review-bundle <id> --phase
plan-ready. With --path it also says, once, that the server has no read of
traces by file path.
`
