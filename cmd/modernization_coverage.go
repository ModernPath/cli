package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

// SR-5459, SR-5460 and SR-5461 (Epic 633): what each step of a Proof Set states
// that it covers, and the kept requirements that no step covers. The server
// works all of it out; the CLI prints it, and nothing when an older server says
// nothing.

// writeCovers prints what a step states that it covers, one line for each entry.
func writeCovers(out io.Writer, step map[string]any) {
	for _, entry := range objects(step["covers"]) {
		var names []string
		if requirements := texts(entry["requirements"]); len(requirements) > 0 {
			names = append(names, strings.Join(requirements, ", "))
		}
		if contexts := texts(entry["contexts"]); len(contexts) > 0 {
			word := "the context "
			if len(contexts) > 1 {
				word = "the contexts "
			}
			names = append(names, word+strings.Join(contexts, ", "))
		}
		with := "with the whole step"
		if text := str(entry, "tests"); text != "" {
			with = fmt.Sprintf("with the tests that start with %q", text)
		}
		fmt.Fprintf(out, "  Covers %s %s\n", terminalLine(strings.Join(names, " and ")), terminalLine(with))
	}
}

// writeCoverageLoss names the steps that lost what they covered, as a file
// written before covers existed does, and what a step names for nothing.
func writeCoverageLoss(out io.Writer, data map[string]any) {
	if removed := listedWords(data["coverage_removed"]); removed != "" {
		fmt.Fprintf(out, "%s: covered something before and covers nothing now.\n", removed)
	}
	for _, step := range objects(data["not_kept"]) {
		for _, named := range [][2]string{{"requirements", "requirements that are not kept in this Release"}, {"contexts", "contexts without a kept requirement"}} {
			shown := texts(step[named[0]])
			if len(shown) == 0 {
				continue
			}
			list := strings.Join(shown, ", ")
			if more := number(step, named[0]+"_total") - len(shown); more > 0 {
				list += fmt.Sprintf(" and %d more", more)
			}
			fmt.Fprintf(out, "%s names %s, so they count for nothing: %s\n", terminalLine(str(step, "step")), named[1], terminalLine(list))
		}
	}
}

func writeTextsWithoutTests(out io.Writer, step map[string]any) {
	for _, text := range texts(step["texts_without_tests"]) {
		fmt.Fprintf(out, "  %s\n", terminalLine(fmt.Sprintf("No test starts with %q, which the step names in covers.", text)))
	}
}

// writeStepCoverage prints how many kept requirements a step covers.
func writeStepCoverage(out io.Writer, data, step map[string]any) {
	total, _ := data["coverage"].(map[string]any)
	coverage, ok := step["coverage"].(map[string]any)
	if !ok || number(total, "kept") == 0 {
		return
	}
	line := "Covers " + pluralCount(number(coverage, "covered"), "kept requirement", "kept requirements") + "."
	if red := number(coverage, "red_in_no_group"); red > 0 {
		line += " " + pluralCount(red, "red test is", "red tests are") + " in no group."
	}
	fmt.Fprintf(out, "  %s\n", line)
}

// coverageTotal is the one line on all steps, or "" without a word on coverage.
func coverageTotal(data map[string]any) string {
	coverage, ok := data["coverage"].(map[string]any)
	if !ok {
		return ""
	}
	if message := str(coverage, "message"); message != "" {
		return terminalLine(message)
	}
	kept, uncovered := number(coverage, "kept"), number(coverage, "uncovered")
	line := fmt.Sprintf("%d of %s covered", number(coverage, "covered"), pluralCount(kept, "kept requirement is", "kept requirements are"))
	if uncovered > 0 {
		line += fmt.Sprintf(", and %s covered by no step", pluralCount(uncovered, "is", "are"))
	}
	return line + "."
}

func writeCoverageTotal(out io.Writer, data map[string]any, releaseID int) {
	total := coverageTotal(data)
	if total == "" {
		return
	}
	if coverage, _ := data["coverage"].(map[string]any); number(coverage, "uncovered") > 0 {
		total = strings.TrimSuffix(total, ".") + fmt.Sprintf(": modernization proof --release-id %d --coverage --uncovered lists them.", releaseID)
	}
	fmt.Fprintln(out, total)
}

// writeUncovered prints the total and the first uncovered requirements of a
// baseline's dry run.
func writeUncovered(out io.Writer, data map[string]any) {
	const shown = 20
	total := coverageTotal(data)
	if total == "" {
		return
	}
	coverage, _ := data["coverage"].(map[string]any)
	rows := objects(coverage["requirements"])
	if len(rows) > 0 {
		total = strings.TrimSuffix(total, ".") + ":"
	}
	fmt.Fprintln(out, total)
	for _, row := range rows[:min(len(rows), shown)] {
		line := coveredTitle(row)
		for _, reason := range objects(row["reasons"]) {
			line += ". " + str(reason, "step") + ": " + strings.TrimSuffix(str(reason, "message"), ".")
		}
		if len(objects(row["reasons"])) > 0 {
			line += "."
		}
		fmt.Fprintf(out, "  %s\n", terminalLine(line))
	}
	if more := len(rows) - shown; more > 0 {
		fmt.Fprintf(out, "  and %d more: the same dry run with --json lists all\n", more)
	}
}

func coveredTitle(row map[string]any) string {
	context := str(row, "context")
	if context == "" {
		context = "no context"
	}
	return fmt.Sprintf("%s %s (%s)", str(row, "requirement"), str(row, "title"), context)
}

// readCoverage gives every page of the kept requirements as one answer.
func readCoverage(cmd *cobra.Command, load func() (*cliEnv, error), step string, uncovered bool) (map[string]any, error) {
	limit := ""
	if step != "" {
		limit = "&step=" + url.QueryEscape(step)
	}
	if uncovered {
		limit = "&uncovered=true"
	}
	var all map[string]any
	var rows []any
	for page := 1; ; page++ {
		data, err := proofRequest(cmd, load, http.MethodGet, "/modernization/proof/coverage", fmt.Sprintf("&page=%d%s", page, limit), nil)
		if err != nil {
			if strings.Contains(err.Error(), "it is older than this CLI") {
				return nil, fmt.Errorf("The server does not support coverage yet.\n%w", err)
			}
			return nil, err
		}
		list, _ := data["requirements"].([]any)
		rows = append(rows, list...)
		if all == nil {
			all = data
		}
		if page*max(number(data, "page_size"), 1) >= number(data, "total") {
			break
		}
	}
	delete(all, "page")
	delete(all, "page_size")
	all["requirements"] = rows
	return all, nil
}

// runCoverage runs --coverage, and says whether the command was about it.
func runCoverage(cmd *cobra.Command, load func() (*cliEnv, error), step string) (bool, error) {
	uncovered, _ := cmd.Flags().GetBool("uncovered")
	if coverage, _ := cmd.Flags().GetBool("coverage"); !coverage {
		if uncovered {
			return true, fmt.Errorf("--uncovered needs --coverage: it limits that list")
		}
		return false, nil
	}
	if (uncovered && step != "") || cmd.Flags().Changed("page") {
		return true, fmt.Errorf("--coverage prints every page, and takes --step or --uncovered, not both")
	}
	data, err := readCoverage(cmd, load, step, uncovered)
	if err != nil {
		return true, err
	}
	return true, proofPrint(cmd, data, func(out io.Writer) { writeCoverage(out, data) })
}

func writeCoverage(out io.Writer, data map[string]any) {
	if message := str(data, "message"); message != "" {
		fmt.Fprintln(out, terminalLine(message))
		return
	}
	release, _ := data["release"].(map[string]any)
	fmt.Fprintf(out, "%s: %s\n", releaseTitle(release), coverageTotal(data))
	rows := objects(data["requirements"])
	if len(rows) == 0 {
		fmt.Fprintln(out, "No requirement to list.")
	}
	for _, row := range rows {
		fmt.Fprintln(out, terminalLine(coveredTitle(row)))
		if covered, _ := row["covered"].(bool); !covered {
			fmt.Fprintln(out, "  Covered by no step.")
		}
		steps := objects(row["steps"])
		width := keyWidth(steps, "step")
		for _, step := range steps {
			fmt.Fprintf(out, "  %-*s  %s\n", width, terminalLine(str(step, "step")), terminalLine(coveredBy(step)+notRequired(step)))
		}
	}
}

// coveredBy is what one step says about a requirement it names.
func coveredBy(step map[string]any) string {
	if reason, ok := step["reason"].(map[string]any); ok {
		return "does not cover it: " + sentence(str(reason, "message"))
	}
	state := strings.ReplaceAll(str(step, "state"), "_", " ")
	tests, red := number(step, "tests"), number(step, "red")
	if red > 0 {
		return fmt.Sprintf("%s, %d of %s red.", state, red, pluralCount(tests, "test is", "tests are"))
	}
	return state + ", " + pluralCount(tests, "test", "tests") + "."
}
