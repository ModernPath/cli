package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

// SR-5447 and SR-5448 (Epic 630): the baseline a person confirms, and the
// status of each step of the Proof Set.

const modernizationBaselineHelp = `Confirm the newest run of each step at one commit as the baseline, which every
later run is compared with. The person makes this call: the agent shows them the
dry run and records their own words.

The commit is --commit, else the Release's reference revision, else the commit
checked out here. When the Release has no reference revision yet, the baseline's
commit becomes it. A red test that no person accepted (modernization except), or
a required step without a run at the commit, refuses the baseline
(baseline_not_green). The run that the newest baseline of a step already
confirmed is confirmed again as it is. A golden file that changed since the
earlier baseline and that no person confirmed (modernization golden) refuses it
too, and so does a name without a committed file at a step's first baseline
(golden_files_not_found).

--dry-run prints what the person would confirm and a digest of it. It also names
the kept requirements that no step covers; they refuse no baseline. For each text
that names tests of a requirement decided as drop it says for how many of them
nobody will be asked once they are gone. The write takes that digest and is
refused when anything it covers has changed since (dry_run_outdated).

Example: modernpath modernization baseline --release-id 12 --dry-run
Example: modernpath modernization baseline --release-id 12 --words "Yes, this is our baseline." --reason "USER:2026-12-22: Yes, this is our baseline." --agent claude-code --digest sha256:<the digest the dry run printed>`

const modernizationProofHelp = `Read each step of the Release's Proof Set: green, red or not up to date.

A step is up to date when its newest run holds the baseline's commit and the
merge commit of every done Epic of the Release. It is then green when no test is
red against the baseline. A test is red when it failed, is missing, was skipped,
lost a case, or is new and does not pass. A red test that a person accepted
(modernization except) does not make the step red: it is listed as an exception.
Nor does a missing test that the drop decision accepts: the step's covers names
it for a requirement decided as drop, for nothing that stays, and a done Epic
retired that requirement.
A golden file or compare script that changed since the baseline keeps the step
from green until a person confirmed it (modernization golden).
Whatever is missing or unclear is never green. A required step that is not green
holds the close of the Release. The last line, Next, says what to do next.

--step lists the tests of one step that differ from the baseline, the red ones
first, 200 on a page.

--coverage lists the kept requirements of the Release with what each step that
names them says (proof-set set explains covers): red when a test of its own
group is red, not up to date when the step is not, else green. A group without a
test that ran covers nothing and says why. --step limits the list to one step,
and --uncovered to the requirements that no step covers. Coverage is what the
team states about its steps, and it changes no level of proof. A kept requirement
is settled at the close when a required step is green for it and no required step
is red or not up to date for it.

--step with --files lists the files stored with one run of the step, each with
its role, test, path and size, and the kept runs to choose from. --run takes
baseline, newest, closing (the run noted at the last close) or the id of a run.
--test and --role narrow the list. --save-to saves the files below a folder at
their recorded paths, or in one new zip when the name ends in .zip. Each file is
checked against its SHA-256. A file that is there already is not overwritten.
What cannot be saved is named, the rest is saved, and the command ends in an
error. --all --save-to saves every file of every run of the Release, each run in
a folder of its own. Start it again when it broke off: it takes what is missing.

--all --files lists every run of the Release that has files, the newest first, 200
on a page, with one line for each step of a run: its full id, step, commit, time,
files and size. It also names runs of a step that was taken out, says for how many
runs the files were removed (modernization remove-files), and downloads nothing.

The files are what the project's tools wrote. Look before you open a page or run
anything in them.

Example: modernpath modernization proof --release-id 12
Example: modernpath modernization proof --release-id 12 --step unit
Example: modernpath modernization proof --release-id 12 --step invoice-output --files --run baseline
Example: modernpath modernization proof --release-id 12 --step invoice-output --run closing --save-to out/closing
Example: modernpath modernization proof --release-id 12 --all --save-to proof.zip
Example: modernpath modernization proof --release-id 12 --all --files
Example: modernpath modernization proof --release-id 12 --coverage --uncovered`

func newModernizationBaseline(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "baseline", Short: "Record a person's confirmation of the Proof Set's baseline (on their explicit word)", Long: modernizationBaselineHelp, Args: cobra.NoArgs}
	proofFlags(c)
	c.Flags().String("commit", "", "the commit whose runs are confirmed: its full id, or a short id, branch or tag that git resolves here")
	c.Flags().String("words", "", "the person's own words for this confirmation (required without --dry-run)")
	c.Flags().String("reason", "", "the USER: source with the person's words, such as USER:<date>: <their words> (required without --dry-run)")
	c.Flags().String("agent", "", "the coding agent recording the person's confirmation, beside the signed-in person (required without --dry-run)")
	c.Flags().String("digest", "", "the digest the dry run printed, once the person confirmed what it showed (required without --dry-run)")
	c.Flags().Bool("dry-run", false, "print what the person would confirm and its digest; write nothing")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		payload, err := personDecisionPayload(cmd, "modernization baseline", "confirmation")
		if err != nil {
			return err
		}
		if commit, _ := cmd.Flags().GetString("commit"); strings.TrimSpace(commit) != "" {
			commit = strings.TrimSpace(commit)
			full, ok := strings.ToLower(commit), fullGitSHA.MatchString(commit)
			if !ok {
				full, ok = referenceRevisionCommit(".", commit)
			}
			if !ok {
				return fmt.Errorf("%s is not a full commit id and cannot be resolved here: give the full 40- or 64-character commit id, or run the command in a checkout that holds the commit.", commit)
			}
			payload["commit"] = full
		} else if head, ok := referenceRevisionCommit(".", "HEAD"); ok {
			payload["checkout_commit"] = head
		}
		data, err := proofRequest(cmd, load, http.MethodPut, "/proof-set/baseline", "", payload)
		if err != nil {
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeBaseline(out, data) })
	}
	return c
}

func writeBaseline(out io.Writer, data map[string]any) {
	release, _ := data["release"].(map[string]any)
	if dry, _ := data["dry_run"].(bool); !dry {
		var steps []string
		for _, step := range objects(data["steps"]) {
			if confirms, _ := step["confirms"].(bool); confirms {
				steps = append(steps, str(step, "step"))
			}
		}
		fmt.Fprintf(out, "Baseline confirmed for %s at commit %s.\n", terminalLine(strings.Join(steps, ", ")), str(data, "commit"))
		writeReferenceSet(out, release, data, "The reference revision of Release %d is now %s.\n")
		return
	}

	fmt.Fprintln(out, "Dry run: nothing was written.")
	set, _ := data["proof_set"].(map[string]any)
	fmt.Fprintf(out, "Confirm the baseline for the Proof Set of %s, version %d, at commit %s\n", releaseTitle(release), number(set, "number"), str(data, "commit"))
	if details, ok := data["commit_details"].(map[string]any); ok {
		day, _, _ := strings.Cut(str(details, "committed_at"), "T")
		fmt.Fprintf(out, "  %s · %s\n", terminalLine(str(details, "subject")), day)
	}
	steps := objects(data["steps"])
	width := keyWidth(steps, "step")
	skipped, partly := 0, 0
	for _, step := range steps {
		key := terminalLine(str(step, "step"))
		run, _ := step["run"].(map[string]any)
		confirms, _ := step["confirms"].(bool)
		switch reason := str(step, "reason"); {
		case confirms:
			// A run confirmed before is confirmed again with the reds it holds.
			state, reds := "green", objects(step["red_tests"])
			if before, _ := step["confirmed_before"].(bool); before && len(reds) > 0 {
				state = "confirmed before, with " + pluralCount(len(reds), "red test", "red tests")
			}
			fmt.Fprintf(out, "%-*s  %s  %s\n", width, key, state, testCounts(run))
			writeRedTests(out, reds, len(reds))
			skipped += len(objects(step["skipped_tests"]))
			partly += len(objects(step["partly_skipped_tests"]))
		case reason != "":
			fmt.Fprintf(out, "%-*s  no baseline: %s\n", width, key, terminalLine(sentence(reason)+notRequired(step)))
		case len(objects(step["red_tests"])) == 0:
			// SR-5447: every test is green and a golden file changed.
			fmt.Fprintf(out, "%-*s  not green  %s\n", width, key, testCounts(run))
		default:
			fmt.Fprintf(out, "%-*s  red    %s\n", width, key, testCounts(run))
			writeRedTests(out, objects(step["red_tests"]), len(objects(step["red_tests"])))
		}
		if run != nil {
			fmt.Fprintf(out, "  Recorded %s%s\n", proofTime(str(run, "recorded_at")), proofBy(run["person"], str(run, "agent")))
			writeAgentNote(out, run)
			writeProofData(out, run)
		}
		golden, _ := step["golden"].(map[string]any)
		writeGoldenNumbers(out, golden, key, number(release, "id"))
		writeGoldenPreview(out, golden)
		writeStepCoverage(out, data, step)
		if warning := str(step, "warning"); warning != "" {
			fmt.Fprintf(out, "  %s\n", terminalLine(warning))
		}
		for _, test := range objects(step["accepted_tests"]) {
			fmt.Fprintf(out, "  %s\n", acceptedTest(test, test))
		}
		writeDropped(out, step)
		writeNamedForDropped(out, step)
		if stops, _ := step["stops_being_required"].(bool); stops {
			fmt.Fprintln(out, "  With this baseline the close no longer needs this step.")
		}
		if stays, _ := step["stays_required"].(bool); stays {
			fmt.Fprintln(out, "  The close still needs this step: it gets no new baseline.")
		}
	}
	if skipped > 0 {
		fmt.Fprintf(out, "Skipped, accepted with this baseline: %s (list them with --json)\n", pluralCount(skipped, "test", "tests"))
	}
	if partly > 0 {
		fmt.Fprintf(out, "With some cases skipped: %s (list them with --json)\n", pluralCount(partly, "test", "tests"))
	}
	writeUncovered(out, data)
	writeReferenceSet(out, release, data, "This sets the reference revision of Release %d to %s.\n")

	if refusals := objects(data["refusals"]); len(refusals) > 0 {
		fmt.Fprintln(out, "This baseline cannot be confirmed yet:")
		for _, refusal := range refusals {
			fmt.Fprintf(out, "  %s\n", terminalLine(str(refusal, "message")))
		}
		return
	}
	writeNextWord(out, data)
}

func writeReferenceSet(out io.Writer, release, data map[string]any, format string) {
	reference, _ := data["reference_revision"].(map[string]any)
	sets := str(reference, "sets")
	if sets == "" {
		return
	}
	fmt.Fprintf(out, format, number(release, "id"), sets)
	for _, other := range objects(reference["also_sets"]) {
		fmt.Fprintf(out, "  Also of %s, which works on the same System.\n", releaseTitle(other))
	}
}

func newModernizationProof(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "proof", Short: "Read each step of the Proof Set: green, red or not up to date", Long: modernizationProofHelp, Args: cobra.NoArgs}
	proofFlags(c)
	c.Flags().String("step", "", "list the tests of this step that differ from the baseline")
	c.Flags().Int("page", 1, "the page of the list of --step or of --all --files, from 1")
	c.Flags().Bool("files", false, "list the stored files of --step's run, and the runs to choose from; with --all, every run that has files")
	c.Flags().String("run", "", "the run whose files are read: baseline, newest, closing or the id of a run (default: the run that the status shows)")
	c.Flags().String("test", "", "only the files of this test")
	c.Flags().String("role", "", "only the files of this role: "+strings.Join(proofRoles, ", "))
	c.Flags().String("save-to", "", "save the chosen files below this folder, or in this new file when the name ends in .zip")
	c.Flags().Bool("all", false, "every run of the Release: with --files a list of those that have files, with --save-to all their files")
	c.Flags().Bool("coverage", false, "list the kept requirements with the steps that cover them; --step or --uncovered limits the list")
	c.Flags().Bool("uncovered", false, "with --coverage: only the requirements that no step covers")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		read, err := readProofFlags(cmd)
		if err != nil {
			return err
		}
		if read != nil {
			return runProofRead(cmd, load, read)
		}
		step, _ := cmd.Flags().GetString("step")
		page, _ := cmd.Flags().GetInt("page")
		if handled, err := runCoverage(cmd, load, step); handled {
			return err
		}
		if step == "" {
			if cmd.Flags().Changed("page") {
				return fmt.Errorf("--page needs --step: it pages the tests of one step")
			}
			data, err := proofRequest(cmd, load, http.MethodGet, "/modernization/proof", "", nil)
			if err != nil {
				return err
			}
			return proofPrint(cmd, data, func(out io.Writer) { writeProof(out, data) })
		}
		path := "/modernization/proof/steps/" + url.PathEscape(step) + "/differences"
		data, err := proofRequest(cmd, load, http.MethodGet, path, fmt.Sprintf("&page=%d", page), nil)
		if err != nil {
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeDifferences(out, data) })
	}
	return c
}

func writeProof(out io.Writer, data map[string]any) {
	defer writeNextStep(out, data)
	set, ok := data["proof_set"].(map[string]any)
	if !ok {
		fmt.Fprintln(out, terminalLine(str(data, "message")))
		return
	}
	release, _ := data["release"].(map[string]any)
	head := fmt.Sprintf("Proof Set of %s: version %d, ", releaseTitle(release), number(set, "number"))
	if baseline, ok := data["baseline"].(map[string]any); ok {
		day, _, _ := strings.Cut(str(baseline, "confirmed_at"), "T")
		head += fmt.Sprintf("baseline confirmed%s on %s at %s", proofBy(baseline["person"], ""), day, str(baseline, "commit"))
	} else {
		head += "no baseline yet"
	}
	fmt.Fprintln(out, head)
	steps := objects(data["steps"])
	width := keyWidth(steps, "key")
	for _, step := range steps {
		status := strings.ReplaceAll(str(step, "status"), "_", " ")
		run, _ := step["run"].(map[string]any)
		text := ""
		// The server may name the run that counts beside a reason: then its
		// stored comparison does not hold.
		if reason, ok := step["reason"].(map[string]any); ok {
			text = str(reason, "message")
			if run == nil {
				run, _ = step["newest_run"].(map[string]any)
			}
		} else if run != nil {
			text = testCounts(run) + againstBaseline(run["comparison"])
			if excepted := number(run, "excepted"); excepted > 0 {
				status += " with " + pluralCount(excepted, "exception", "exceptions")
			}
		}
		fmt.Fprintf(out, "%-*s  %-14s  %s\n", width, terminalLine(str(step, "key")), status, terminalLine(sentence(text)+notRequired(step)))
		if run != nil {
			fmt.Fprintf(out, "  Run %s at %s%s\n", proofTime(str(run, "recorded_at")), str(run, "commit"), proofBy(run["person"], str(run, "agent")))
			writeAgentNote(out, run)
			writeProofData(out, run)
		}
		exceptions := objects(step["exceptions"])
		for _, exception := range exceptions {
			fmt.Fprintf(out, "  Accepted: %s\n", exceptionLine(exception))
		}
		if more := number(step, "exceptions_total") - len(exceptions); more > 0 {
			fmt.Fprintf(out, "  and %s\n", pluralCount(more, "more exception", "more exceptions"))
		}
		writeDropped(out, step)
		golden, _ := step["golden"].(map[string]any)
		writeGoldenNumbers(out, golden, str(step, "key"), number(release, "id"))
		writeGoldenConfirmations(out, golden)
		writeStepCoverage(out, data, step)
	}
	writeCoverageTotal(out, data, number(release, "id"))
	if stored, ok := data["proof_storage"].(map[string]any); ok {
		fmt.Fprintf(out, "Proof files of this Release: %s in %s\n", byteCount(int64(number(stored, "bytes"))), pluralCount(number(stored, "runs"), "run", "runs"))
	}
	if held, ok := data["close"].(map[string]any); ok {
		if blocked, _ := held["blocked"].(bool); blocked {
			fmt.Fprintf(out, "The Release cannot close until these steps are green: %s\n", listedWords(held["steps"]))
		}
	}
}

// writeNextStep prints what comes next as the server words it (SR-5462). An
// older server gives no stage.
func writeNextStep(out io.Writer, data map[string]any) {
	stage, _ := data["stage"].(map[string]any)
	next, _ := stage["next"].(map[string]any)
	if message := str(next, "message"); message != "" {
		fmt.Fprintf(out, "Next: %s\n", terminalLine(message))
	}
}

func writeDifferences(out io.Writer, data map[string]any) {
	run, _ := data["run"].(map[string]any)
	against, _ := data["against"].(map[string]any)
	switch {
	case run == nil:
		fmt.Fprintf(out, "%s has no run yet.\n", terminalLine(str(data, "step")))
		return
	case str(run, "could_not_run") != "":
		fmt.Fprintf(out, "%s at %s could not run: %s\n", terminalLine(str(data, "step")), str(run, "commit"), terminalLine(str(run, "could_not_run")))
		return
	case against == nil:
		fmt.Fprintf(out, "%s at %s, without a baseline yet: %s\n", terminalLine(str(data, "step")), str(run, "commit"), pluralCount(number(data, "total"), "failing test", "failing tests"))
	default:
		fmt.Fprintf(out, "%s at %s against the baseline at %s: %s\n", terminalLine(str(data, "step")), str(run, "commit"), str(against, "commit"), pluralCount(number(data, "total"), "test differs", "tests differ"))
	}
	for _, test := range objects(data["differences"]) {
		if red, _ := test["red"].(bool); red {
			fmt.Fprintf(out, "  %s\n", redTest(test))
		} else if accepted, ok := test["accepted"].(map[string]any); ok {
			fmt.Fprintf(out, "  %s\n", acceptedTest(test, accepted))
		} else if requirements := test["accepted_by_drop"]; requirements != nil {
			fmt.Fprintf(out, "  %s: %s: %s\n", str(test, "group"), testTitle(test), droppedFor(requirements))
		} else {
			fmt.Fprintf(out, "  %s: %s\n", str(test, "group"), testTitle(test))
		}
	}
	writePage(out, data)
}

// ---------------------------------------------------------------- text

func releaseTitle(release map[string]any) string {
	return terminalLine(fmt.Sprintf("Release %d %q", number(release, "id"), str(release, "name")))
}

func notRequired(step map[string]any) string {
	if required, ok := step["required"].(bool); ok && !required {
		return " Not required."
	}
	return ""
}

func sentence(text string) string {
	if text == "" || strings.HasSuffix(text, ".") {
		return text
	}
	return text + "."
}

func writeAgentNote(out io.Writer, run map[string]any) {
	if note := str(run, "agent_note"); note != "" {
		fmt.Fprintf(out, "  Agent's note: %s\n", terminalLine(note))
	}
}

// testCounts prints the counts of a run of a step, leaving out what is zero.
func testCounts(run map[string]any) string {
	counts, _ := run["counts"].(map[string]any)
	total := 0
	var parts []string
	for _, key := range []string{"passed", "failed", "errored", "skipped", "inconclusive"} {
		if n := number(counts, key); n > 0 {
			total += n
			parts = append(parts, fmt.Sprintf("%d %s", n, key))
		}
	}
	return pluralCount(total, "test", "tests") + ": " + strings.Join(parts, ", ")
}

func againstBaseline(comparison any) string {
	numbers, ok := comparison.(map[string]any)
	if !ok {
		return ""
	}
	var parts []string
	for _, count := range [][2]string{{"red", "red"}, {"changed", "changed"}, {"missing", "missing"}, {"new", "new"}, {"skipped_accepted", "skipped and accepted"}} {
		if n := number(numbers, count[0]); n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, count[1]))
		}
	}
	if len(parts) == 0 {
		return " · no difference to the baseline"
	}
	return " · against the baseline " + strings.Join(parts, ", ")
}

func testTitle(test map[string]any) string {
	return terminalLine(strings.TrimSpace(str(test, "unit") + " " + str(test, "name")))
}

// redTest names a red test and why it is red.
func redTest(test map[string]any) string {
	earlier, _ := test["baseline"].(map[string]any)
	now, _ := test["now"].(map[string]any)
	why := map[string]string{
		"error":        "ended with an error",
		"fail":         "failed",
		"inconclusive": "inconclusive",
		"missing":      "missing, and in the baseline",
		"skipped":      "skipped, and not at the baseline",
		"new_skipped":  "new, and skipped",
	}[str(test, "reason")]
	switch {
	case str(test, "reason") == "fewer_cases":
		why = fmt.Sprintf("%s ran, %d at the baseline", pluralCount(number(now, "cases"), "case", "cases"), number(earlier, "cases"))
	case why == "":
		why = str(test, "reason")
	}
	return "red: " + testTitle(test) + ": " + terminalLine(why)
}

// writeRedTests names the first red tests; red is how many there are.
func writeRedTests(out io.Writer, tests []map[string]any, red int) {
	const shown = 20
	for _, test := range tests[:min(len(tests), shown)] {
		fmt.Fprintf(out, "  %s\n", redTest(test))
	}
	if more := red - min(len(tests), shown); more > 0 {
		fmt.Fprintf(out, "  and %d more red\n", more)
	}
}
