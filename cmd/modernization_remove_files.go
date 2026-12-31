package cmd

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/spf13/cobra"
)

// SR-5543 (Epic 644): a person removes the proof files of named runs for good.

const modernizationRemoveFilesHelp = `Remove the proof files of one or more runs of one step for good, in a person's
own words, such as files that were sent by mistake. The person makes this call:
the agent shows them the dry run and records what they said. Any reason will do.

A removal takes all files of the step in each named run. One file alone cannot be
removed. It works for every run of the Release, also a baseline's, one of a step
that was taken out, and after the close. Nothing brings the files back.

The results of the run, its baseline and the status of the step stay, and every
read says that the files were removed, by whom, when and why.

Name each run with --run and its full id, 1 to 50 runs. modernization proof --all
--files lists every run of the Release that has files. The files of all named
runs are removed, or none.

--dry-run prints each run and a digest. The write takes that digest and is
refused when a run changed since, such as one that became the baseline
(dry_run_outdated).

Files that someone downloaded before and backups of the storage are not touched.
The same results recorded again with modernization record are a new run and store
their files again, once another run, a new version or a baseline was recorded
since.

Example: modernpath modernization remove-files --release-id 12 --step unit --run <run id> --dry-run
Example: modernpath modernization remove-files --release-id 12 --step unit --run <run id> --words "Those files were not meant for the platform." --reason "USER:2026-12-31: Those files were not meant for the platform." --agent claude-code --digest sha256:<the digest the dry run printed>`

func newModernizationRemoveFiles(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "remove-files", Short: "Remove the proof files of runs for good (on a person's explicit word)", Long: modernizationRemoveFilesHelp, Args: cobra.NoArgs}
	proofFlags(c)
	c.Flags().String("step", "", "the step of the Proof Set (required)")
	c.MarkFlagRequired("step")
	c.Flags().StringArray("run", nil, "the full id of a run (required; repeat for more)")
	c.MarkFlagRequired("run")
	personWordFlags(c, "this removal", "the dry run printed", " (required without --dry-run)")
	c.Flags().String("agent", "", "the coding agent recording the person's decision, beside the signed-in person (required without --dry-run)")
	c.Flags().Bool("dry-run", false, "print the runs and a digest; remove nothing")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		runs, _ := cmd.Flags().GetStringArray("run")
		for _, run := range runs {
			if strings.TrimSpace(run) == "" {
				return fmt.Errorf("--run is empty: give the full id of a run")
			}
		}
		payload, err := personDecisionPayload(cmd, "modernization remove-files", "removal")
		if err != nil {
			return err
		}
		payload["step"], _ = cmd.Flags().GetString("step")
		payload["runs"] = runs
		data, err := proofRequest(cmd, load, http.MethodPost, "/proof-set/file-removals", "", payload)
		if err != nil {
			if strings.Contains(err.Error(), "it is older than this CLI") {
				return fmt.Errorf("This server cannot remove proof files yet. Nothing was removed.\n%w", err)
			}
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeRemoveFiles(out, data) })
	}
	return c
}

func writeRemoveFiles(out io.Writer, data map[string]any) {
	release, _ := data["release"].(map[string]any)
	runs := objects(data["runs"])
	of := fmt.Sprintf("%s of the step %s", pluralCount(len(runs), "run", "runs"), terminalLine(str(data, "step")))
	if dry, _ := data["dry_run"].(bool); !dry {
		files := 0
		for _, run := range runs {
			files += number(run, "files")
		}
		fmt.Fprintf(out, "Removed %s of %s.\n", pluralCount(files, "file", "files"), of)
		fmt.Fprintln(out, "The files are no longer listed or served.")
		return
	}
	fmt.Fprintln(out, "Dry run: nothing was written.")
	fmt.Fprintf(out, "Remove the files of %s in %s:\n", of, releaseTitle(release))
	for _, run := range runs {
		fmt.Fprintf(out, "  %s\n", runWithFiles(run, ""))
	}
	fmt.Fprintln(out, "This removes all files of these runs for good. The test results stay. Files that someone downloaded before and backups of the storage are not touched.")
	writeNextWord(out, data)
}

// runWithFiles is the line of a run in a list: its id, step when given, time,
// commit, files and whether it is a baseline or the closing run.
func runWithFiles(run map[string]any, step string) string {
	stored := pluralCount(number(run, "files"), "file", "files") + ", " + byteCount(int64(number(run, "bytes")))
	if _, gone := run["removed"].(map[string]any); gone {
		stored = "files removed"
	}
	line := fmt.Sprintf("%s  %s%s  %.12s  %s", str(run, "id"), step, proofTime(str(run, "recorded_at")), str(run, "commit"), stored)
	for _, mark := range []string{"baseline", "closing"} {
		if marked, _ := run[mark].(bool); marked {
			line += "  " + mark
		}
	}
	return line
}

// filesRemoved says who removed the files, when and why; "" when nobody did, or
// the server is older.
func filesRemoved(value any) string {
	removed, ok := value.(map[string]any)
	if !ok {
		return ""
	}
	day, _, _ := strings.Cut(str(removed, "at"), "T")
	return terminalLine(fmt.Sprintf("Files removed%s on %s: %s", proofBy(removed["person"], ""), day, str(removed, "words")))
}

func runsRemoved(count int) string {
	return fmt.Sprintf("The files of %s removed.", pluralCount(count, "run were", "runs were"))
}

// writeRunsWithFiles prints every run of the Release that has files.
func writeRunsWithFiles(out io.Writer, data map[string]any) {
	runs := objects(data["runs"])
	if len(runs) == 0 && number(data, "total") == 0 {
		fmt.Fprintln(out, "No run of this Release has files.")
	} else {
		fmt.Fprintln(out, "Runs of this Release that have files, the newest first, one line for each step:")
	}
	width := keyWidth(runs, "step")
	for _, run := range runs {
		fmt.Fprintf(out, "  %s\n", runWithFiles(run, fmt.Sprintf("%-*s  ", width, terminalLine(str(run, "step")))))
	}
	writePage(out, data)
	if _, told := data["runs_removed"]; told {
		fmt.Fprintln(out, runsRemoved(number(data, "runs_removed")))
	}
}
