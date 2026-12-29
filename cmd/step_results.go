package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SR-5445 (Epic 630): the tests of one Proof Set step, one line for each unit
// and name, read from the step's result files. epics build record reads the
// same formats in test_results.go for another question, one result for each
// row, so the two readings stay apart.

// stepResultFile is one result file of a step.
type stepResultFile struct{ Format, Path string }

// stepTest is one test of a step. Cases counts the cases that ran, or the
// skipped ones when all were skipped; Skipped counts the skipped ones.
type stepTest struct {
	Unit    string `json:"unit"`
	Name    string `json:"name"`
	Outcome string `json:"outcome"`
	Cases   int    `json:"cases"`
	Skipped int    `json:"skipped"`
}

// stepRow is one row of a result file. A parent holds the outcome of rows
// below it: it can fail its test, and is no case of its own.
type stepRow struct {
	unit, name, outcome string
	parent              bool
}

// readStepResults reads the files of one step into its tests, sorted by unit
// and name; none when the files hold no test.
func readStepResults(files []stepResultFile) ([]stepTest, error) {
	var rows []stepRow
	for _, file := range files {
		raw, err := os.ReadFile(file.Path)
		if err != nil {
			return nil, err
		}
		var read []stepRow
		base := filepath.Base(file.Path)
		switch file.Format {
		case "trx":
			read, err = trxStepRows(raw, base)
		case "junit":
			read, err = junitStepRows(raw, base)
		case "go":
			read, err = goStepRows(raw)
		default:
			err = fmt.Errorf("unknown result format %q (use trx, junit or go)", file.Format)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.Path, err)
		}
		rows = append(rows, read...)
	}
	return groupStepRows(rows), nil
}

func groupStepRows(rows []stepRow) []stepTest {
	type key struct{ unit, name string }
	type group struct{ ran, skipped, severity int }
	severity := map[string]int{"inconclusive": 1, "fail": 2, "error": 3}
	groups := map[key]*group{}
	for _, row := range rows {
		k := key{row.unit, row.name}
		g := groups[k]
		if g == nil {
			g = &group{}
			groups[k] = g
		}
		g.severity = max(g.severity, severity[row.outcome])
		switch {
		case row.parent:
		case row.outcome == "skip":
			g.skipped++
		default:
			g.ran++
		}
	}
	tests := make([]stepTest, 0, len(groups))
	for k, g := range groups {
		test := stepTest{Unit: k.unit, Name: k.name, Cases: g.ran, Skipped: g.skipped}
		if g.ran == 0 {
			test.Cases = g.skipped
		}
		switch {
		case g.severity > 0:
			test.Outcome = []string{"", "inconclusive", "fail", "error"}[g.severity]
		case g.ran > 0:
			test.Outcome = "pass"
		default:
			test.Outcome = "skip"
		}
		tests = append(tests, test)
	}
	sort.Slice(tests, func(i, j int) bool {
		if tests[i].Unit != tests[j].Unit {
			return tests[i].Unit < tests[j].Unit
		}
		return tests[i].Name < tests[j].Name
	})
	return tests
}

// showsFailure says whether a row, a parent's too, is a failure or an error.
func showsFailure(rows []stepRow) bool {
	for _, row := range rows {
		if row.outcome == "fail" || row.outcome == "error" {
			return true
		}
	}
	return false
}

// failedOutside is the line for a failure that no test shows. It is no case.
func failedOutside(unit, name string) stepRow {
	return stepRow{unit: unit, name: name, outcome: "error", parent: true}
}

// ---------------------------------------------------------------- TRX

type trxStepRow struct {
	TestID   string     `xml:"testId,attr"`
	TestName string     `xml:"testName,attr"`
	Outcome  string     `xml:"outcome,attr"`
	Inner    trxResults `xml:"InnerResults"`
}

// trxResults are the results at one level. Other holds the kinds that are not
// read, such as an ordered test.
type trxResults struct {
	Unit  []trxStepRow `xml:"UnitTestResult"`
	Other []struct {
		XMLName xml.Name
	} `xml:",any"`
}

type trxStepRun struct {
	XMLName     xml.Name   `xml:"TestRun"`
	Results     trxResults `xml:"Results"`
	Definitions []struct {
		ID     string `xml:"id,attr"`
		Method struct {
			ClassName string `xml:"className,attr"`
			Name      string `xml:"name,attr"`
		} `xml:"TestMethod"`
	} `xml:"TestDefinitions>UnitTest"`
	Summary struct {
		Outcome string `xml:"outcome,attr"`
	} `xml:"ResultSummary"`
}

func trxStepRows(raw []byte, file string) ([]stepRow, error) {
	var run trxStepRun
	if err := xml.Unmarshal(raw, &run); err != nil {
		return nil, err
	}
	type method struct{ unit, name string }
	methods := map[string]method{}
	for _, d := range run.Definitions {
		class := trxClassName(d.Method.ClassName)
		name := strings.TrimPrefix(beforeFirst(d.Method.Name, "("), class+".")
		if class != "" && name != "" {
			methods[d.ID] = method{class, name}
		}
	}
	var rows []stepRow
	var walk func(results trxResults, above *method) error
	walk = func(results trxResults, above *method) error {
		// Left out, such a test could go missing later and nobody would see it.
		if len(results.Other) > 0 {
			return fmt.Errorf("it holds a result of the kind %s, which is not read; only UnitTestResult is", results.Other[0].XMLName.Local)
		}
		for _, r := range results.Unit {
			outcome, ok := trxOutcomes[r.Outcome]
			if !ok {
				return fmt.Errorf("test %q has unknown TRX outcome %q", r.TestName, r.Outcome)
			}
			m, ok := methods[r.TestID]
			switch {
			case ok:
			case above != nil:
				m = *above
			default:
				full := beforeFirst(r.TestName, "(")
				if i := strings.LastIndex(full, "."); i > 0 && i < len(full)-1 {
					m = method{full[:i], full[i+1:]}
				} else {
					m = method{file, full}
				}
			}
			if m.name == "" {
				return errors.New("a result has no test name")
			}
			rows = append(rows, stepRow{m.unit, m.name, outcome, len(r.Inner.Unit) > 0})
			if err := walk(r.Inner, &m); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(run.Results, nil); err != nil {
		return nil, err
	}
	if s := run.Summary.Outcome; s != "Completed" && s != "Passed" && !showsFailure(rows) {
		rows = append(rows, failedOutside(file, "(run)"))
	}
	return rows, nil
}

// trxClassName drops the assembly that older MSTest versions write after the
// class: it holds a version, which would make every test new after a build.
func trxClassName(name string) string {
	depth := 0
	for i, r := range name {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {
				name = name[:i]
				return strings.TrimSpace(name)
			}
		}
	}
	return strings.TrimSpace(name)
}

func beforeFirst(text, cut string) string {
	before, _, _ := strings.Cut(text, cut)
	return strings.TrimSpace(before)
}

// ---------------------------------------------------------------- JUnit

type junitStepSuite struct {
	Name     string           `xml:"name,attr"`
	Failures string           `xml:"failures,attr"`
	Errors   string           `xml:"errors,attr"`
	Suites   []junitStepSuite `xml:"testsuite"`
	Cases    []junitCase      `xml:"testcase"`
}

func junitStepRows(raw []byte, file string) ([]stepRow, error) {
	root, err := decodeJUnit[junitStepSuite](raw)
	if err != nil {
		return nil, err
	}
	var rows []stepRow
	counted := false
	var walk func(suite junitStepSuite, name string) error
	walk = func(suite junitStepSuite, above string) error {
		name := suite.Name
		if name == "" {
			name = above
		}
		for _, count := range []string{suite.Failures, suite.Errors} {
			if count = strings.TrimSpace(count); strings.Trim(count, "0") != "" {
				counted = true
			}
		}
		for _, c := range suite.Cases {
			row := stepRow{unit: c.ClassName, name: c.Name, outcome: "pass"}
			switch {
			case c.Error != nil:
				row.outcome = "error"
			case c.Failure != nil:
				row.outcome = "fail"
			case c.Skipped != nil:
				row.outcome = "skip"
			}
			if row.unit == "" {
				row.unit = name
			}
			// Only pytest writes the parameters of a case into its name.
			if suite.Name == "pytest" {
				if before := beforeFirst(row.name, "["); before != "" {
					row.name = before
				}
			}
			if row.name == "" {
				return errors.New("a testcase has no name")
			}
			rows = append(rows, row)
		}
		for _, nested := range suite.Suites {
			if err := walk(nested, name); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root, file); err != nil {
		return nil, err
	}
	if counted && !showsFailure(rows) {
		rows = append(rows, failedOutside(file, "(run)"))
	}
	return rows, nil
}

// ---------------------------------------------------------------- go test -json

func goStepRows(raw []byte) ([]stepRow, error) {
	type test struct{ pkg, name string }
	last := map[test]string{}
	parents := map[test]bool{}
	ended, failed := map[string]bool{}, map[string]bool{}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for line := 1; scanner.Scan(); line++ {
		text := bytes.TrimSpace(scanner.Bytes())
		if len(text) == 0 {
			continue
		}
		var event goTestEvent
		if err := json.Unmarshal(text, &event); err != nil || event.Action == "" {
			return nil, fmt.Errorf("line %d is not a go test -json event", line)
		}
		if event.Package == "" {
			continue
		}
		final := event.Action == "pass" || event.Action == "fail" || event.Action == "skip"
		if event.Test == "" {
			// A failure stays: a later attempt in the same file may pass only
			// the tests that failed.
			ended[event.Package] = ended[event.Package] || final
			failed[event.Package] = failed[event.Package] || event.Action == "fail"
			continue
		}
		key := test{event.Package, event.Test}
		if final {
			last[key] = event.Action
		} else if event.Action == "run" || last[key] == "" {
			// It has begun and has no result yet.
			last[key] = "error"
		}
		for i, r := range event.Test {
			if r == '/' {
				parents[test{event.Package, event.Test[:i]}] = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	var rows []stepRow
	packages := map[string][]stepRow{}
	for key, outcome := range last {
		row := stepRow{key.pkg, beforeFirst(key.name, "/"), outcome, parents[key]}
		packages[key.pkg] = append(packages[key.pkg], row)
		rows = append(rows, row)
		if _, seen := ended[key.pkg]; !seen {
			ended[key.pkg] = false
		}
	}
	for pkg, done := range ended {
		if !done || (failed[pkg] && !showsFailure(packages[pkg])) {
			rows = append(rows, failedOutside(pkg, "(package)"))
		}
	}
	return rows, nil
}

// decodeJUnit reads a JUnit file into root, whose first element is a
// testsuites or a testsuite.
func decodeJUnit[T any](raw []byte) (root T, err error) {
	decoder := xml.NewDecoder(bytes.NewReader(raw))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return root, errors.New("the file holds no XML element")
		}
		if err != nil {
			return root, err
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if start.Name.Local != "testsuites" && start.Name.Local != "testsuite" {
			return root, fmt.Errorf("root element is <%s>, not <testsuites> or <testsuite>", start.Name.Local)
		}
		err = decoder.DecodeElement(&root, &start)
		return root, err
	}
}
