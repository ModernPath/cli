package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Epic 630, SR-5445 (criterion 9ffc8ba4), TestCase
// e145e042-3c8e-4fe8-9a26-6e14e3287676: the CLI builds one line for each test
// of a step from its result files.

func stepFile(t *testing.T, format, name, content string) stepResultFile {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return stepResultFile{Format: format, Path: path}
}

func stepLines(t *testing.T, files ...stepResultFile) []string {
	t.Helper()
	tests, err := readStepResults(files)
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{}
	for _, l := range tests {
		lines = append(lines, fmt.Sprintf("%s | %s | %s | %d | %d", l.Unit, l.Name, l.Outcome, l.Cases, l.Skipped))
	}
	return lines
}

func wantLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func trxFile(summary, rows string) string {
	if summary != "" {
		summary = `<ResultSummary outcome="` + summary + `"/>`
	}
	return `<TestRun xmlns="http://microsoft.com/schemas/VisualStudio/TeamTest/2010"><Results>` + rows + `</Results>
<TestDefinitions><UnitTest id="1"><TestMethod className="N.C" name="N.C.Adds"/></UnitTest>
<UnitTest id="2"><TestMethod className="N.C" name="Divides"/></UnitTest></TestDefinitions>` + summary + `</TestRun>`
}

func trxRow(id, name, outcome string) string {
	return fmt.Sprintf(`<UnitTestResult testId="%s" testName="%s" outcome="%s"/>`, id, name, outcome)
}

func goEvents(events ...string) string {
	var b strings.Builder
	for _, e := range events {
		f := strings.Fields(e)
		event := map[string]string{"Action": f[0], "Package": f[1]}
		if len(f) > 2 {
			event["Test"] = f[2]
		}
		raw, _ := json.Marshal(event)
		b.Write(raw)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestStepResultsTRX(t *testing.T) {
	t.Run("rows of one method are its cases, without the parameters", func(t *testing.T) {
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Completed",
			trxRow("1", "N.C.Adds(a: 1.5)", "Passed")+trxRow("1", "N.C.Adds(a: 2)", "NotExecuted")+trxRow("2", "Divides", "Passed")))),
			"N.C | Adds | pass | 1 | 1", "N.C | Divides | pass | 1 | 0")
	})
	t.Run("a method name with a dot stays whole", func(t *testing.T) {
		content := strings.Replace(trxFile("Completed", trxRow("1", "rounds 1.5 up", "Passed")), "N.C.Adds", "rounds 1.5 up", 1)
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", content)), "N.C | rounds 1.5 up | pass | 1 | 0")
	})
	t.Run("a row without a definition takes both from its own name", func(t *testing.T) {
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Completed", trxRow("9", "N.D.Works(x: 1.5)", "Passed")))),
			"N.D | Works | pass | 1 | 0")
	})
	t.Run("nested rows are the cases and the parent is none", func(t *testing.T) {
		wantLines(t, stepLines(t, stepResultFile{"trx", "testdata/test_results/mstest_nested.trx"}),
			"Invoices.Tests.Totals | Imports | skip | 2 | 2",
			"Invoices.Tests.Totals | Rounds | pass | 2 | 1",
			"Invoices.Tests.Totals | Single | pass | 1 | 0")
	})
	t.Run("a failed parent decides over its cases, and its skip does not", func(t *testing.T) {
		nested := func(outcome string) string {
			return `<UnitTestResult testId="1" testName="Adds" outcome="` + outcome + `"><InnerResults>` + trxRow("1", "Adds (Data Row 0)", "Passed") + `</InnerResults></UnitTestResult>`
		}
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Failed", nested("Failed")))), "N.C | Adds | fail | 1 | 0")
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Completed", nested("NotExecuted")))), "N.C | Adds | pass | 1 | 0")
	})
	t.Run("error comes before fail before inconclusive", func(t *testing.T) {
		rows := trxRow("1", "Adds(1)", "Passed") + trxRow("1", "Adds(2)", "Inconclusive")
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Completed", rows))), "N.C | Adds | inconclusive | 2 | 0")
		rows += trxRow("1", "Adds(3)", "Failed")
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Failed", rows))), "N.C | Adds | fail | 3 | 0")
		rows += trxRow("1", "Adds(4)", "Timeout")
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Failed", rows))), "N.C | Adds | error | 4 | 0")
	})
	t.Run("a run that did not end well shows it when no test does", func(t *testing.T) {
		pass := trxRow("2", "Divides", "Passed")
		for _, summary := range []string{"", "Failed", "Aborted", "Error"} {
			wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile(summary, pass))),
				"N.C | Divides | pass | 1 | 0", "r.trx | (run) | error | 0 | 0")
		}
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Passed", pass))), "N.C | Divides | pass | 1 | 0")
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Failed", ""))), "r.trx | (run) | error | 0 | 0")
		wantLines(t, stepLines(t, stepFile(t, "trx", "r.trx", trxFile("Failed", trxRow("2", "Divides", "Failed")))),
			"N.C | Divides | fail | 1 | 0")
	})
	t.Run("an outcome that is not known is refused", func(t *testing.T) {
		if _, err := readStepResults([]stepResultFile{stepFile(t, "trx", "r.trx", trxFile("Completed", trxRow("1", "Adds", "Great")))}); err == nil || !strings.Contains(err.Error(), "Great") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestStepResultsJUnit(t *testing.T) {
	t.Run("pytest cases are grouped before the first bracket", func(t *testing.T) {
		content := `<testsuites><testsuite name="pytest" errors="0" failures="0" tests="3">
<testcase classname="tests.test_totals" name="test_rounds[1-2[x]]"/>
<testcase classname="tests.test_totals" name="test_rounds[3]"><skipped/></testcase>
<testcase classname="tests.test_totals" name="test_plain"/></testsuite></testsuites>`
		wantLines(t, stepLines(t, stepFile(t, "junit", "r.xml", content)),
			"tests.test_totals | test_plain | pass | 1 | 0", "tests.test_totals | test_rounds | pass | 1 | 1")
	})
	t.Run("other tools keep the name as written", func(t *testing.T) {
		content := `<testsuite name="jest" failures="0"><testcase classname="cart" name="adds [1]"/><testcase classname="cart" name="adds [2]"/></testsuite>`
		wantLines(t, stepLines(t, stepFile(t, "junit", "r.xml", content)),
			"cart | adds [1] | pass | 1 | 0", "cart | adds [2] | pass | 1 | 0")
	})
	t.Run("a case with an error and a failure is an error", func(t *testing.T) {
		content := `<testsuite name="s" errors="1"><testcase classname="c" name="a"><failure/><error/></testcase></testsuite>`
		wantLines(t, stepLines(t, stepFile(t, "junit", "r.xml", content)), "c | a | error | 1 | 0")
	})
	t.Run("a case without a class takes its suite as unit", func(t *testing.T) {
		content := `<testsuites><testsuite name="one"><testcase name="a"/></testsuite><testsuite name="two"><testcase name="a"/></testsuite></testsuites>`
		wantLines(t, stepLines(t, stepFile(t, "junit", "r.xml", content)), "one | a | pass | 1 | 0", "two | a | pass | 1 | 0")
	})
	t.Run("a suite that counts a failure shows it when no test does", func(t *testing.T) {
		for _, attr := range []string{`failures="1"`, `errors="2"`} {
			content := `<testsuites><testsuite name="s" ` + attr + `><testcase classname="c" name="a"/></testsuite></testsuites>`
			wantLines(t, stepLines(t, stepFile(t, "junit", "r.xml", content)), "c | a | pass | 1 | 0", "r.xml | (run) | error | 0 | 0")
		}
		wantLines(t, stepLines(t, stepFile(t, "junit", "r.xml", `<testsuites errors="1"/>`)), "r.xml | (run) | error | 0 | 0")
	})
}

func TestStepResultsGo(t *testing.T) {
	t.Run("the subtests without children are the cases", func(t *testing.T) {
		content := goEvents("start m/a", "run m/a TestX", "run m/a TestX/one", "run m/a TestX/two", "run m/a TestX/two/deep", "run m/a TestX/three",
			"pass m/a TestX/one", "pass m/a TestX/two/deep", "pass m/a TestX/two", "skip m/a TestX/three", "pass m/a TestX",
			"run m/a TestY", "pass m/a TestY", "run m/a TestZ", "run m/a TestZ/one", "skip m/a TestZ/one", "pass m/a TestZ", "pass m/a")
		wantLines(t, stepLines(t, stepFile(t, "go", "r.json", content)),
			"m/a | TestX | pass | 2 | 1", "m/a | TestY | pass | 1 | 0", "m/a | TestZ | skip | 1 | 1")
	})
	t.Run("the failure of a parent decides", func(t *testing.T) {
		content := goEvents("run m/a TestX", "run m/a TestX/one", "pass m/a TestX/one", "fail m/a TestX", "fail m/a")
		wantLines(t, stepLines(t, stepFile(t, "go", "r.json", content)), "m/a | TestX | fail | 1 | 0")
	})
	t.Run("a test that did not end is an error", func(t *testing.T) {
		content := goEvents("run m/a TestX", "fail m/a")
		wantLines(t, stepLines(t, stepFile(t, "go", "r.json", content)), "m/a | TestX | error | 1 | 0")
	})
	t.Run("a retry adds no case and the package stays failed", func(t *testing.T) {
		content := goEvents("run m/a TestX", "fail m/a TestX", "fail m/a", "run m/a TestX", "pass m/a TestX", "pass m/a")
		wantLines(t, stepLines(t, stepFile(t, "go", "r.json", content)), "m/a | (package) | error | 0 | 0", "m/a | TestX | pass | 1 | 0")
	})
	t.Run("a package that failed or never ended shows it", func(t *testing.T) {
		content := goEvents("start m/a", "fail m/a", "start m/b", "run m/b TestX", "pass m/b TestX", "start m/c", "skip m/c")
		wantLines(t, stepLines(t, stepFile(t, "go", "r.json", content)),
			"m/a | (package) | error | 0 | 0", "m/b | (package) | error | 0 | 0", "m/b | TestX | pass | 1 | 0")
	})
}

func TestStepResultsFiles(t *testing.T) {
	t.Run("the files of a step are read together", func(t *testing.T) {
		a := stepFile(t, "junit", "a.xml", `<testsuite name="s"><testcase classname="c" name="a"/></testsuite>`)
		b := stepFile(t, "junit", "b.xml", `<testsuite name="s"><testcase classname="c" name="a"><failure/></testcase><testcase classname="b" name="z"/></testsuite>`)
		wantLines(t, stepLines(t, a, b), "b | z | pass | 1 | 0", "c | a | fail | 2 | 0")
	})
	t.Run("a file that cannot be read is refused by name", func(t *testing.T) {
		for _, file := range []stepResultFile{stepFile(t, "go", "cut.json", "{\"Action\":"), stepFile(t, "junit", "cut.xml", "<testsuite><testcase"), stepFile(t, "trx", "cut.trx", "<html/>"), stepFile(t, "csv", "cut.csv", "a"), {"go", "absent.json"}} {
			if _, err := readStepResults([]stepResultFile{file}); err == nil || !strings.Contains(err.Error(), filepath.Base(file.Path)) {
				t.Fatalf("%s: got %v", file.Path, err)
			}
		}
	})
	t.Run("files without any test give no line", func(t *testing.T) {
		tests, err := readStepResults([]stepResultFile{stepFile(t, "junit", "a.xml", `<testsuites/>`)})
		if err != nil || len(tests) != 0 {
			t.Fatalf("got %v, %v", tests, err)
		}
	})
	// A result that is not read could be missing later and nobody would see it.
	t.Run("a TRX result of another kind is refused by name", func(t *testing.T) {
		for _, content := range []string{
			`<TestRun><Results><TestResultAggregation testName="Ordered" outcome="Passed"/></Results><ResultSummary outcome="Completed"/></TestRun>`,
			`<TestRun><Results><UnitTestResult testName="N.C.A" outcome="Passed"><InnerResults><TestResultAggregation testName="Ordered" outcome="Passed"/></InnerResults></UnitTestResult></Results><ResultSummary outcome="Completed"/></TestRun>`,
		} {
			_, err := readStepResults([]stepResultFile{stepFile(t, "trx", "a.trx", content)})
			if err == nil || !strings.Contains(err.Error(), "TestResultAggregation") {
				t.Fatalf("got %v", err)
			}
		}
	})
}
