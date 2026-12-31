package cmd

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// SR-5445 (Epic 630): the steps of a Proof Set in a modernization record.

// modernizationSteps checks the steps of a run file and gives them as the
// server takes them, each with the tests of its result files. Their paths are
// relative to dir, the folder of the run file.
func modernizationSteps(raw any, dir string) ([]any, error) {
	list, ok := raw.([]any)
	if !ok || len(list) == 0 {
		return nil, fmt.Errorf("steps must be a nonempty array")
	}
	var steps []any
	for i, item := range list {
		step, _ := item.(map[string]any)
		key := str(step, "step")
		if key == "" {
			return nil, fmt.Errorf("steps[%d] names no step", i)
		}
		sent, err := modernizationStep(step, dir)
		if err != nil {
			return nil, fmt.Errorf("step %s: %w", terminalLine(key), err)
		}
		steps = append(steps, sent)
	}
	return steps, nil
}

func modernizationStep(step map[string]any, dir string) (map[string]any, error) {
	sent := map[string]any{}
	for key, value := range step {
		switch key {
		case "step", "tool", "script", "command", "environment", "note", "could_not_run":
			sent[key] = value
		// Epic 641: the files are sent apart (proof_files.go).
		case "results", "log", "files":
		default:
			return nil, fmt.Errorf("unsupported field %q", key)
		}
	}
	results, given := step["results"].([]any)
	reason := strings.TrimSpace(str(step, "could_not_run"))
	switch {
	case step["results"] != nil && !given:
		return nil, fmt.Errorf("results must be an array")
	case len(results) == 0 && reason == "":
		return nil, fmt.Errorf("give results, its result files, or could_not_run, the reason")
	case len(results) > 0 && reason != "":
		return nil, fmt.Errorf("it has results and also says that it could not run")
	case len(results) == 0:
		return sent, nil
	}
	var files []stepResultFile
	for i, item := range results {
		result, _ := item.(map[string]any)
		for key := range result {
			if key != "format" && key != "path" {
				return nil, fmt.Errorf("results[%d] has the unsupported field %q", i, key)
			}
		}
		path := str(result, "path")
		if path == "" {
			return nil, fmt.Errorf("results[%d] names no path", i)
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		files = append(files, stepResultFile{Format: str(result, "format"), Path: path})
	}
	tests, err := readStepResults(files)
	if err != nil {
		return nil, err
	}
	// SR-5445: said as could not run, so the other steps are still recorded.
	if len(tests) == 0 {
		sent["could_not_run"] = "The result files hold no tests."
		return sent, nil
	}
	sent["tests"] = tests
	return sent, nil
}

// writeStepRecord prints what a record with steps, or a dry run, answered. A
// red test is named and is no failure of the command: a red may be recorded.
// files says by step what was sent with it, or in a dry run what would be.
func writeStepRecord(out io.Writer, data map[string]any, releaseID int, files map[string]string) {
	dry, _ := data["dry_run"].(bool)
	if dry {
		fmt.Fprintln(out, "Dry run: nothing was written.")
	}
	run, _ := data["run"].(map[string]any)
	versionBaseline := false
	if set, ok := data["proof_set"].(map[string]any); ok {
		release, _ := data["release"].(map[string]any)
		baseline := "no baseline yet"
		if has, _ := set["has_baseline"].(bool); has {
			baseline = "compared with the baseline"
			versionBaseline = true
		}
		fmt.Fprintf(out, "%s · commit %s · Proof Set version %d, %s\n", releaseTitle(release), str(run, "sha"), number(set, "number"), baseline)
	}
	steps := objects(data["steps"])
	width := keyWidth(steps, "step")
	for _, step := range steps {
		key := terminalLine(str(step, "step"))
		stored := files[str(step, "step")]
		// SR-5543: the run is there already, and a person removed its files.
		if removed := filesRemoved(step["removed"]); removed != "" {
			stored = removed
		}
		if reason := str(step, "could_not_run"); reason != "" {
			fmt.Fprintf(out, "%-*s  could not run: %s\n", width, key, terminalLine(reason))
			writeStepFiles(out, stored)
			continue
		}
		comparison, compared := step["comparison"].(map[string]any)
		text := testCounts(step)
		switch {
		case str(comparison, "against") != "":
			text += againstBaseline(comparison)
		case !compared:
			text += " · not compared with the baseline"
		case versionBaseline:
			// The version has a baseline, and a step added since has none.
			text += " · this step has no baseline yet"
		}
		if excepted := number(step, "excepted"); excepted > 0 {
			text += fmt.Sprintf(" · %d accepted", excepted)
		}
		fmt.Fprintf(out, "%-*s  %s\n", width, key, text)
		writeStepFiles(out, stored)
		writeRedTests(out, objects(step["red_tests"]), number(comparison, "red"))
		writeDropped(out, step)
		writeTextsWithoutTests(out, step)
		golden, _ := step["golden"].(map[string]any)
		writeGoldenNumbers(out, golden, key, releaseID)
		for _, test := range objects(step["ended_exceptions"]) {
			if dry {
				fmt.Fprintf(out, "  This would end the exception of %s: the test is no longer as the person accepted it.\n", testTitle(test))
			} else {
				fmt.Fprintf(out, "  The exception of %s ended: the test is no longer as the person accepted it.\n", testTitle(test))
			}
		}
	}
	if results, _ := data["results"].([]any); len(results) > 0 {
		fmt.Fprintf(out, "Linked tests: %d\n", len(results))
	}
	if replaced := listedWords(data["replaced"]); replaced != "" {
		fmt.Fprintf(out, "Replaces the earlier candidate of %s.\n", replaced)
	}
	if missing := listedWords(data["not_in_record"]); missing != "" {
		fmt.Fprintf(out, "Not in this record: %s\n", missing)
	}
	if dry {
		return
	}
	if already, _ := data["already_recorded"].(bool); already {
		fmt.Fprintf(out, "This record was stored before as run %s. Nothing was written.\n", str(run, "id"))
		return
	}
	fmt.Fprintf(out, "Recorded run %s.\n", str(run, "id"))
}

func writeStepFiles(out io.Writer, text string) {
	if text != "" {
		fmt.Fprintf(out, "  %s\n", text)
	}
}

func listedWords(value any) string {
	list, _ := value.([]any)
	var words []string
	for _, item := range list {
		words = append(words, fmt.Sprint(item))
	}
	return terminalLine(strings.Join(words, ", "))
}
