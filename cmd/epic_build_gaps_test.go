package cmd

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Epic 428: build-record gaps.

// displayNameTests is the source of testdata/test_results/xunit_v3_displayname.trx,
// a real run: xunit.v3 3.0.0, xunit.runner.visualstudio 3.1.3,
// Microsoft.NET.Test.Sdk 17.14.1, .NET SDK 10.0.107, VSTest 18.0.2,
// `dotnet test --logger trx`. Machine name and paths in the file were
// replaced with neutral values; nothing else was edited.
const (
	tDisplayFact   = "11111111-1111-4111-8111-111111111111"
	tDisplayTheory = "22222222-2222-4222-8222-222222222222"
	tDisplayRefund = "33333333-3333-4333-8333-333333333333"
	tPlainFact     = "44444444-4444-4444-8444-444444444444"
	tPlainTheory   = "55555555-5555-4555-8555-555555555555"

	displayNameTests = `using Xunit;

namespace Sample.Tests;

public class InvoiceTests
{
    // ` + tDisplayFact + `
    [Fact(DisplayName = "Pays the invoice")]
    public void PaysTheInvoice()
    {
        Assert.True(true);
    }

    // ` + tDisplayTheory + `
    [Theory(DisplayName = "Adds two amounts")]
    [InlineData(1, 2, 3)]
    [InlineData(2, 3, 5)]
    public void AddsAmounts(int a, int b, int sum)
    {
        Assert.Equal(sum, a + b);
    }

    // ` + tDisplayRefund + `
    [Fact(DisplayName = "Refund after PaysTheInvoice")]
    public void RefundsTheInvoice()
    {
        Assert.True(true);
    }

    // ` + tPlainFact + `
    [Fact]
    public void Adds()
    {
        Assert.Equal(3, 1 + 2);
    }

    // ` + tPlainTheory + `
    [Theory]
    [InlineData(1, 2)]
    [InlineData(2, 3)]
    public void Increments(int a, int b)
    {
        Assert.Equal(b, a + 1);
    }
}
`
)

func runDisplayNameBuild(t *testing.T, trx string) (map[string]any, string) {
	t.Helper()
	testCases := []string{tDisplayFact, tDisplayTheory, tDisplayRefund, tPlainFact, tPlainTheory}
	var criteria [][2]string
	for i, tc := range testCases {
		criteria = append(criteria, [2]string{crit(i + 1), tc})
	}
	state, server := newBuildServer(t, buildPlan(nil, criteria))
	root, env, base, head := buildWorkspace(t, server, map[string]string{"README.md": "r\n"},
		map[string]string{"tests/Sample.Tests/InvoiceTests.cs": displayNameTests})
	buildWrite(t, root, "results/v3.trx", trx)
	handoff := map[string]any{"epic_id": 427, "head": head, "base": base,
		"results": []any{map[string]any{"format": "trx", "path": "results/v3.trx"}}}
	out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
	if err != nil {
		t.Fatalf("build record: %v\n%s", err, out)
	}
	return onlyPost(t, state), out
}

func resultsByCriterion(t *testing.T, body map[string]any) map[string]string {
	t.Helper()
	got := map[string]string{}
	results, _ := body["results"].([]any)
	for _, raw := range results {
		item := raw.(map[string]any)
		tests := item["tests"].([]any)
		if len(tests) != 1 {
			t.Fatalf("criterion %v has %d tests", item["criterion_id"], len(tests))
		}
		got[item["criterion_id"].(string)] = tests[0].(map[string]any)["result"].(string)
	}
	return got
}

// TestCase cefc1da3-8111-4b03-988b-196235f9713b
// TestCase 1404fef1-90f9-4ff7-af61-4710cdf7ab10 (SR-4875 criterion 2: the TRX method name)
func TestBuildRecordMatchesTRXResultsByMethodName(t *testing.T) {
	real := fixtureText(t, "xunit_v3_displayname.trx")

	t.Run("a real xUnit v3 run with DisplayNames", func(t *testing.T) {
		body, _ := runDisplayNameBuild(t, real)
		want := map[string]string{crit(1): "pass", crit(2): "pass", crit(3): "pass", crit(4): "pass", crit(5): "pass"}
		if got := resultsByCriterion(t, body); !reflect.DeepEqual(got, want) {
			t.Fatalf("results sent = %v\nwant %v", got, want)
		}
	})

	t.Run("a DisplayName ending in another method's name matches only its own method", func(t *testing.T) {
		// "Refund after PaysTheInvoice" is the DisplayName of RefundsTheInvoice.
		// Failing it must fail RefundsTheInvoice's criterion and leave
		// PaysTheInvoice's passing.
		const refund = `testName="Refund after PaysTheInvoice"`
		at := strings.Index(real, refund)
		if at < 0 {
			t.Fatal("the fixture has no Refund result")
		}
		start := strings.LastIndex(real[:at], "<UnitTestResult")
		end := at + strings.Index(real[at:], ">")
		element := real[start:end]
		if !strings.Contains(element, `outcome="Passed"`) {
			t.Fatalf("unexpected Refund element: %s", element)
		}
		failed := real[:start] + strings.Replace(element, `outcome="Passed"`, `outcome="Failed"`, 1) + real[end:]
		body, _ := runDisplayNameBuild(t, failed)
		want := map[string]string{crit(1): "pass", crit(2): "pass", crit(3): "fail", crit(4): "pass", crit(5): "pass"}
		if got := resultsByCriterion(t, body); !reflect.DeepEqual(got, want) {
			t.Fatalf("results sent = %v\nwant %v", got, want)
		}
	})

	t.Run("a qualified or parameter-typed method name is normalized like the testName", func(t *testing.T) {
		const trx = `<TestRun xmlns="http://microsoft.com/schemas/VisualStudio/TeamTest/2010">
  <Results>
    <UnitTestResult testId="t1" testName="Shown name one" outcome="Passed" />
    <UnitTestResult testId="t2" testName="Shown name two" outcome="Passed" />
    <UnitTestResult testId="t3" testName="Ns.Calc.Plain" outcome="Passed" />
  </Results>
  <TestDefinitions>
    <UnitTest id="t1" name="Shown name one"><TestMethod className="Ns.Calc" name="Ns.Calc.Adds" /></UnitTest>
    <UnitTest id="t2" name="Shown name two"><TestMethod className="Ns.Calc" name="Divides(System.Int32, System.Int32)" /></UnitTest>
    <UnitTest id="t3" name="Ns.Calc.Plain"><TestMethod className="Ns.Calc" /></UnitTest>
  </TestDefinitions>
</TestRun>`
		dir := t.TempDir()
		buildWrite(t, dir, "r.trx", trx)
		parsed, err := parseTestResults("trx", dir+"/r.trx", "")
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, r := range parsed.Results {
			got[r.Name] = r.Method
		}
		want := map[string]string{"Shown name one": "Adds", "Shown name two": "Divides", "Ns.Calc.Plain": ""}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("method names = %v\nwant %v", got, want)
		}
	})
}

// linkedWorktree binds a temporary main checkout to server, commits files
// there and adds a linked git worktree outside it with no .modernpath of its
// own. It changes into the worktree and returns the main checkout's and the
// worktree's roots.
func linkedWorktree(t *testing.T, server *httptest.Server, files map[string]string) (string, string) {
	t.Helper()
	cobraWorkspace(t, server, 4)
	main, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	buildGit(t, main, "init", "-q")
	buildWrite(t, main, ".gitignore", ".modernpath/\nresults/\nhandoff.json\n")
	for rel, body := range files {
		buildWrite(t, main, rel, body)
	}
	buildGit(t, main, "add", "-A")
	buildGit(t, main, "commit", "-q", "-m", "base")
	worktree := filepath.Join(t.TempDir(), "wt")
	buildGit(t, main, "worktree", "add", "-q", "-b", "build", worktree)
	t.Chdir(worktree)
	return main, worktree
}

func samePath(t *testing.T, a, b string) bool {
	t.Helper()
	ra, err := filepath.EvalSymlinks(a)
	if err != nil {
		t.Fatal(err)
	}
	rb, err := filepath.EvalSymlinks(b)
	if err != nil {
		t.Fatal(err)
	}
	return ra == rb
}

// TestCase 47ab81f4-5445-440c-a667-8429b56130c4
func TestStoreCommandsUseTheMainCheckoutBindingInALinkedWorktree(t *testing.T) {
	state, server := newBuildServer(t, buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{buildC1, buildT1}}))
	main, worktree := linkedWorktree(t, server, map[string]string{"README.md": "# shop\n"})

	env, err := cliBindingLoad()
	if err != nil {
		t.Fatalf("a store command in a linked worktree: %v", err)
	}
	if env.SystemID != 4 || env.APIURL != server.URL || !samePath(t, env.Root, main) {
		t.Fatalf("binding = system %d at %s, root %s; want system 4 at %s, root %s", env.SystemID, env.APIURL, env.Root, server.URL, main)
	}

	// docs sync, search, ask, read-doc and read-file keep their gate.
	if _, err := apiClientLoad(false); err == nil || !strings.Contains(err.Error(), "no system is bound here") {
		t.Fatalf("the api-client gate in a linked worktree: err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(worktree, ".modernpath")); !os.IsNotExist(err) {
		t.Fatalf("a .modernpath folder exists in the worktree: %v", err)
	}

	// epics build record compares the handoff's head with the worktree's HEAD.
	mainHead := buildGit(t, main, "rev-parse", "HEAD")
	buildWrite(t, worktree, "go.mod", "module example.com/shop\n\ngo 1.24\n")
	buildWrite(t, worktree, "cart/cart.go", "package cart\n")
	buildWrite(t, worktree, "cart/cart_test.go", minimalGoTest)
	buildGit(t, worktree, "add", "-A")
	buildGit(t, worktree, "commit", "-q", "-m", "build")
	head := buildGit(t, worktree, "rev-parse", "HEAD")
	buildWrite(t, worktree, "results/go.json", minimalGoResults)
	credentialed, err := cliCredentialLoad()
	if err != nil {
		t.Fatalf("credential load in a linked worktree: %v", err)
	}
	handoff := map[string]any{
		"epic_id": 427, "head": mainHead, "base": mainHead,
		"results":      []any{map[string]any{"format": "go-test-json", "path": "results/go.json"}},
		"requirements": []any{map[string]any{"requirement_id": buildR1, "paths": []any{"cart/cart.go"}}},
	}
	if _, err := runBuildRecord(t, credentialed, "--file", writeHandoff(t, worktree, handoff)); err == nil || !strings.Contains(err.Error(), "is not the checkout HEAD "+head) {
		t.Fatalf("a handoff with the main checkout's head: err = %v", err)
	}
	handoff["head"] = head
	if out, err := runBuildRecord(t, credentialed, "--file", writeHandoff(t, worktree, handoff)); err != nil {
		t.Fatalf("build record in the worktree: %v\n%s", err, out)
	}
	body := onlyPost(t, state)
	if got := resultsByCriterion(t, body); got[buildC1] != "pass" {
		t.Fatalf("results sent from the worktree = %v", got)
	}

	// Neither a .modernpath folder nor a linked worktree's main binding.
	t.Chdir(t.TempDir())
	if _, err := cliBindingLoad(); err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Fatalf("outside any binding: err = %v", err)
	}
}

const (
	gapT1 = "a2000000-0000-4000-8000-000000000001"
	gapT2 = "a2000000-0000-4000-8000-000000000002"
	gapT3 = "a2000000-0000-4000-8000-000000000003"
	gapR1 = "b2000000-0000-4000-8000-000000000001" // regression TestCases
	gapR2 = "b2000000-0000-4000-8000-000000000002"
	gapR3 = "b2000000-0000-4000-8000-000000000003"

	gapGoTests = `package cart

import "testing"

// TestCase ` + gapT1 + `
func TestAdd(t *testing.T) {}

// TestCase ` + gapT2 + `
func TestTotals(t *testing.T) {}
`
	gapRegressionTests = `package cart

import "testing"

// TestCase ` + gapR1 + `
func TestOld(t *testing.T) {}

// TestCase ` + gapR2 + `
func TestNeverRun(t *testing.T) {}
`
	gapGoResults = `{"Action":"pass","Package":"example.com/shop/cart","Test":"TestAdd"}
{"Action":"pass","Package":"example.com/shop/cart","Test":"TestTotals"}
{"Action":"fail","Package":"example.com/shop/cart","Test":"TestOld"}
{"Action":"fail","Package":"example.com/shop/cart"}
`
)

// regressionCriterion is a criterion of a published requirement outside the plan.
func regressionCriterion(n int) string { return fmt.Sprintf("d0000000-0000-4000-8000-%012d", n) }

// gapsBuild is a workspace whose plan has one requirement with criteria 1..3
// (1 and 2 verified by gapT1, 3 by gapT2) and whose head adds a Go package
// with those tests, two regression tests and results for them. lib/old.go is
// in the base commit, so the build did not change it.
func gapsBuild(t *testing.T) (*buildServer, string, *cliEnv, map[string]any) {
	t.Helper()
	plan := buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{crit(1), gapT1}, {crit(2), gapT1}, {crit(3), gapT2}})
	plan["requirements"].([]any)[0].(map[string]any)["criteria"] = []any{
		map[string]any{"id": crit(1)}, map[string]any{"id": crit(2)}, map[string]any{"id": crit(3)}, map[string]any{"id": crit(9)}}
	state, server := newBuildServer(t, plan)
	root, env, base, head := buildWorkspace(t, server,
		map[string]string{"README.md": "# shop\n", "lib/old.go": "package lib\n"},
		map[string]string{"go.mod": "module example.com/shop\n\ngo 1.24\n", "cart/cart.go": "package cart\n",
			"cart/cart_test.go": gapGoTests, "cart/regress_test.go": gapRegressionTests})
	buildWrite(t, root, "results/go.json", gapGoResults)
	handoff := map[string]any{
		"epic_id": 427, "head": head, "base": base,
		"results":      []any{map[string]any{"format": "go-test-json", "path": "results/go.json"}},
		"requirements": []any{map[string]any{"requirement_id": buildR1, "paths": []any{"cart/cart.go"}}},
	}
	return state, root, env, handoff
}

func tracePaths(body map[string]any, linkKind string) map[string][]string {
	out := map[string][]string{}
	traces, _ := body["traces"].([]any)
	for _, raw := range traces {
		trace := raw.(map[string]any)
		if trace["link_kind"] == linkKind {
			source := trace["source_id"].(string)
			out[source] = append(out[source], trace["path"].(string))
		}
	}
	return out
}

func gapsLocal(t *testing.T, out string) map[string]any {
	t.Helper()
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("--json output is not JSON: %v\n%s", err, out)
	}
	local, _ := printed["local"].(map[string]any)
	return local
}

// gapsRefused runs the handoff and wants a refusal that names every fragment
// and sends nothing.
func gapsRefused(t *testing.T, state *buildServer, root string, env *cliEnv, handoff map[string]any, fragments ...string) {
	t.Helper()
	out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
	if err == nil {
		t.Fatalf("want a refusal naming %v, got:\n%s", fragments, out)
	}
	for _, fragment := range append(fragments, "nothing was sent") {
		if !strings.Contains(err.Error(), fragment) {
			t.Fatalf("refusal %q does not name %q", err.Error(), fragment)
		}
	}
	if len(state.posts()) != 0 {
		t.Fatal("a refused handoff sent the write")
	}
}

// TestCase 80b94cd9-e851-4743-988d-0930b144eeb1
// TestCase 1404fef1-90f9-4ff7-af61-4710cdf7ab10 (SR-4875 criterion 2: an excluded obligation is listed as excluded)
// TestCase f8be56d8-9a56-4a70-a8d9-622b7fdfc230 (SR-4875 criterion 3: no test file needed when every obligation is excluded)
func TestBuildRecordSendsExcludedCriteria(t *testing.T) {
	t.Run("an excluded obligation is not sent and is listed as excluded", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		handoff["excluded"] = []any{
			map[string]any{"criterion_id": crit(2), "reason": "The refund path is half built."},
			map[string]any{"criterion_id": strings.ToUpper(crit(3)), "reason": "No parser yet."},
		}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff), "--json")
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		body := onlyPost(t, state)
		if got, want := resultsByCriterion(t, body), map[string]string{crit(1): "pass"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("results sent = %v, want %v", got, want)
		}
		wantExcluded := asJSON(t, []any{
			map[string]any{"criterion_id": crit(2), "test_case_id": gapT1, "reason": "The refund path is half built."},
			map[string]any{"criterion_id": crit(3), "test_case_id": gapT2, "reason": "No parser yet."},
		})
		if !reflect.DeepEqual(body["excluded"], wantExcluded) {
			t.Fatalf("excluded sent = %v\nwant %v", body["excluded"], wantExcluded)
		}
		// gapT2's only obligation is excluded; it has a result and a test
		// file, so its verifies trace is still sent.
		wantVerifies := map[string][]string{gapT1: {"cart/cart_test.go"}, gapT2: {"cart/cart_test.go"}}
		if got := tracePaths(body, "verifies"); !reflect.DeepEqual(got, wantVerifies) {
			t.Fatalf("verifies traces = %v, want %v", got, wantVerifies)
		}
		local := gapsLocal(t, out)
		if listed := fmt.Sprint(local["excluded"]); !strings.Contains(listed, crit(2)) || !strings.Contains(listed, crit(3)) {
			t.Fatalf("local excluded = %v", local["excluded"])
		}
		if notRecorded, _ := local["not_recorded"].([]any); len(notRecorded) != 0 {
			t.Fatalf("an excluded obligation is listed as not recorded: %v", notRecorded)
		}
	})

	t.Run("the text output lists the obligation as excluded", func(t *testing.T) {
		_, root, env, handoff := gapsBuild(t)
		handoff["excluded"] = []any{map[string]any{"criterion_id": crit(3), "reason": "No parser yet."}}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if !strings.Contains(out, "Obligations excluded:") || !strings.Contains(out, crit(3)) || !strings.Contains(out, "No parser yet.") || strings.Contains(out, "not recorded") {
			t.Fatalf("text output:\n%s", out)
		}
	})

	t.Run("no excluded section without excluded entries", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		handoff["excluded"] = []any{}
		if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if _, present := onlyPost(t, state)["excluded"]; present {
			t.Fatal("the request carries an excluded section without excluded entries")
		}
	})

	t.Run("a TestCase whose obligations are all excluded needs no test file", func(t *testing.T) {
		// gapT3's result carries its id as a property and no file at HEAD
		// carries its UUID.
		const junit = `<testsuite><testcase classname="x" name="parses"><properties><property name="test_case_id" value="` + gapT3 + `"/></properties></testcase></testsuite>`
		for _, excluded := range []bool{false, true} {
			plan := buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{crit(1), gapT3}})
			state, server := newBuildServer(t, plan)
			root, env, base, head := buildWorkspace(t, server, map[string]string{"README.md": "r\n"}, map[string]string{"src/a.ts": "export {}\n"})
			buildWrite(t, root, "results/x.xml", junit)
			handoff := map[string]any{"epic_id": 427, "head": head, "base": base,
				"results": []any{map[string]any{"format": "junit", "path": "results/x.xml"}}}
			if !excluded {
				gapsRefused(t, state, root, env, handoff, gapT3, "has a result but no test file")
				continue
			}
			handoff["excluded"] = []any{map[string]any{"criterion_id": crit(1), "reason": "Half built."}}
			out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
			if err != nil {
				t.Fatalf("build record: %v\n%s", err, out)
			}
			body := onlyPost(t, state)
			if traces, _ := body["traces"].([]any); len(traces) != 0 {
				t.Fatalf("traces sent = %v", traces)
			}
			if !strings.Contains(out, gapT3) || !strings.Contains(out, "no test file") {
				t.Fatalf("the output must name the untraced TestCase:\n%s", out)
			}
		}
	})

	t.Run("a UUID in several files is still refused when every obligation is excluded", func(t *testing.T) {
		const junit = `<testsuite><testcase classname="x" name="parses"><properties><property name="test_case_id" value="` + gapT3 + `"/></properties></testcase></testsuite>`
		state, server := newBuildServer(t, buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{crit(1), gapT3}}))
		root, env, base, head := buildWorkspace(t, server, map[string]string{"README.md": "r\n"},
			map[string]string{"notes/a.md": "TestCase " + gapT3 + "\n", "notes/b.md": "TestCase " + gapT3 + "\n"})
		buildWrite(t, root, "results/x.xml", junit)
		handoff := map[string]any{"epic_id": 427, "head": head, "base": base,
			"results":  []any{map[string]any{"format": "junit", "path": "results/x.xml"}},
			"excluded": []any{map[string]any{"criterion_id": crit(1), "reason": "Half built."}}}
		gapsRefused(t, state, root, env, handoff, gapT3, "more than one file", "notes/a.md", "notes/b.md")
	})

	t.Run("refusals", func(t *testing.T) {
		many := []any{}
		for i := 0; i < 51; i++ {
			many = append(many, map[string]any{"criterion_id": crit(100 + i), "reason": "r"})
		}
		for name, c := range map[string]struct {
			excluded  []any
			fragments []string
		}{
			"a criterion that is not an obligation": {[]any{map[string]any{"criterion_id": crit(9), "reason": "r"}}, []string{"excluded entry 1", crit(9), "not a verification obligation"}},
			"a criterion listed twice": {[]any{map[string]any{"criterion_id": crit(2), "reason": "r"}, map[string]any{"criterion_id": crit(2), "reason": "again"}},
				[]string{"excluded entry 2", crit(2), "twice"}},
			"an empty reason":      {[]any{map[string]any{"criterion_id": crit(2), "reason": "  "}}, []string{"excluded entry 1", crit(2), "reason"}},
			"more than 50 entries": {many, []string{"51 excluded entries", "50"}},
		} {
			t.Run(name, func(t *testing.T) {
				state, root, env, handoff := gapsBuild(t)
				handoff["excluded"] = c.excluded
				gapsRefused(t, state, root, env, handoff, c.fragments...)
			})
		}
	})
}

// TestCase 7aa4e546-a627-491e-a639-ba194238e646
// TestCase 1404fef1-90f9-4ff7-af61-4710cdf7ab10 (SR-4875 criterion 2: a regression entry's TestCase is matched)
// TestCase f8be56d8-9a56-4a70-a8d9-622b7fdfc230 (SR-4875 criterion 3: a regression TestCase gets no verifies trace)
func TestBuildRecordSendsRegressionResults(t *testing.T) {
	t.Run("a regression TestCase's outcome is sent apart, without a trace", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		handoff["regression"] = []any{
			map[string]any{"criterion_id": regressionCriterion(1), "test_case_id": strings.ToUpper(gapR1)},
			map[string]any{"criterion_id": regressionCriterion(2), "test_case_id": gapR2},
		}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff), "--json")
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		body := onlyPost(t, state)
		want := asJSON(t, []any{map[string]any{"criterion_id": regressionCriterion(1), "tests": []any{map[string]any{"test_case_id": gapR1, "result": "fail"}}}})
		if !reflect.DeepEqual(body["regression_results"], want) {
			t.Fatalf("regression_results sent = %v\nwant %v", body["regression_results"], want)
		}
		if got, want := resultsByCriterion(t, body), map[string]string{crit(1): "pass", crit(2): "pass", crit(3): "pass"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("results sent = %v, want %v", got, want)
		}
		verifies := tracePaths(body, "verifies")
		if _, traced := verifies[gapR1]; traced || len(verifies) != 2 {
			t.Fatalf("verifies traces = %v; a regression TestCase gets none", verifies)
		}
		local := gapsLocal(t, out)
		if notRecorded := fmt.Sprint(local["not_recorded"]); !strings.Contains(notRecorded, regressionCriterion(2)) || !strings.Contains(notRecorded, gapR2) {
			t.Fatalf("not_recorded = %v must name the regression entry without a result", local["not_recorded"])
		}
		if ignored := fmt.Sprint(local["ignored_results"]); strings.Contains(ignored, gapR1) {
			t.Fatalf("a regression result is listed as ignored: %v", ignored)
		}
	})

	t.Run("without regression, a result outside the plan is still not sent", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff), "--json")
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if _, present := onlyPost(t, state)["regression_results"]; present {
			t.Fatal("the request carries regression_results without regression entries")
		}
	})

	t.Run("a regression TestCase with no file is named, not checked", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		buildWrite(t, root, "results/named.xml", `<testsuite><testcase classname="x" name="old flow `+gapR3+`"/></testsuite>`)
		handoff["results"] = append(handoff["results"].([]any), map[string]any{"format": "junit", "path": "results/named.xml"})
		handoff["regression"] = []any{map[string]any{"criterion_id": regressionCriterion(3), "test_case_id": gapR3}}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		want := asJSON(t, []any{map[string]any{"criterion_id": regressionCriterion(3), "tests": []any{map[string]any{"test_case_id": gapR3, "result": "pass"}}}})
		if body := onlyPost(t, state); !reflect.DeepEqual(body["regression_results"], want) {
			t.Fatalf("regression_results sent = %v", body["regression_results"])
		}
		if !strings.Contains(out, gapR3) || !strings.Contains(out, "not checked for uncommitted changes") {
			t.Fatalf("the output must name the unchecked regression TestCase:\n%s", out)
		}
	})

	t.Run("a regression test file with uncommitted changes is refused", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		handoff["regression"] = []any{map[string]any{"criterion_id": regressionCriterion(1), "test_case_id": gapR1}}
		buildWrite(t, root, "cart/regress_test.go", gapRegressionTests+"\n// edited locally\n")
		gapsRefused(t, state, root, env, handoff, "cart/regress_test.go", "uncommitted changes")
	})

	t.Run("refusals", func(t *testing.T) {
		many := []any{}
		for i := 0; i < 51; i++ {
			many = append(many, map[string]any{"criterion_id": regressionCriterion(100 + i), "test_case_id": gapR1})
		}
		for name, c := range map[string]struct {
			regression []any
			fragments  []string
		}{
			"a criterion of a plan requirement": {[]any{map[string]any{"criterion_id": crit(9), "test_case_id": gapR1}}, []string{"regression entry 1", crit(9), "requirement of the plan"}},
			"the same criterion and TestCase twice": {[]any{map[string]any{"criterion_id": regressionCriterion(1), "test_case_id": gapR1}, map[string]any{"criterion_id": regressionCriterion(1), "test_case_id": gapR1}},
				[]string{"regression entry 2", regressionCriterion(1), "twice"}},
			"an entry without a TestCase":      {[]any{map[string]any{"criterion_id": regressionCriterion(1), "test_case_id": ""}}, []string{"regression entry 1", "test_case_id"}},
			"more than 50 regression criteria": {many, []string{"51 regression criteria", "50"}},
		} {
			t.Run(name, func(t *testing.T) {
				state, root, env, handoff := gapsBuild(t)
				handoff["regression"] = c.regression
				gapsRefused(t, state, root, env, handoff, c.fragments...)
			})
		}
	})
}

// TestCase 4d8809df-3205-48d2-9da2-b96b8f7a8fcb
// TestCase f8be56d8-9a56-4a70-a8d9-622b7fdfc230 (SR-4875 criterion 3: only a path in paths is named outside the diff)
func TestBuildRecordTracesUnchangedPaths(t *testing.T) {
	withUnchanged := func(handoff map[string]any, paths, unchanged []any) {
		handoff["requirements"] = []any{map[string]any{"requirement_id": buildR1, "paths": paths, "unchanged_paths": unchanged}}
	}

	t.Run("an unchanged path is traced and not named among the paths outside the diff", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		withUnchanged(handoff, []any{"cart/cart.go", "README.md"}, []any{"lib/old.go"})
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff), "--json")
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		implements := tracePaths(onlyPost(t, state), "implements")
		if got, want := implements[buildR1], []string{"cart/cart.go", "README.md", "lib/old.go"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("implements traces = %v, want %v", got, want)
		}
		// README.md is in paths and outside the diff: it keeps its warning.
		if got, want := fmt.Sprint(gapsLocal(t, out)["paths_not_in_diff"]), "[README.md]"; got != want {
			t.Fatalf("paths_not_in_diff = %s, want %s", got, want)
		}
	})

	t.Run("an entry with only unchanged paths", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		handoff["requirements"] = []any{map[string]any{"requirement_id": buildR1, "unchanged_paths": []any{"lib/old.go"}}}
		if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil || strings.Contains(out, "Warning") {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if got := tracePaths(onlyPost(t, state), "implements")[buildR1]; !reflect.DeepEqual(got, []string{"lib/old.go"}) {
			t.Fatalf("implements traces = %v", got)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		for name, c := range map[string]struct {
			paths, unchanged []any
			dirty            string
			fragments        []string
		}{
			"an unchanged path the build changed": {[]any{}, []any{"cart/cart.go"}, "", []string{"unchanged path cart/cart.go", "git diff"}},
			"a path listed in both":               {[]any{"lib/old.go"}, []any{"lib/old.go"}, "", []string{"unchanged path lib/old.go", "paths"}},
			"an untracked unchanged path":         {[]any{}, []any{"lib/missing.go"}, "", []string{"lib/missing.go", "not a tracked file"}},
			"an unchanged path with local edits":  {[]any{}, []any{"lib/old.go"}, "lib/old.go", []string{"lib/old.go", "uncommitted changes"}},
		} {
			t.Run(name, func(t *testing.T) {
				state, root, env, handoff := gapsBuild(t)
				withUnchanged(handoff, c.paths, c.unchanged)
				if c.dirty != "" {
					buildWrite(t, root, c.dirty, "package lib\n\n// edited\n")
				}
				gapsRefused(t, state, root, env, handoff, c.fragments...)
			})
		}
	})
}

// Tooling 1587, SR-4875 criteria 2 and 3: the plan's further verifiers beside
// the handoff's other sections.
// TestCase f5f2850b-77bb-4dc2-b142-8d2dc817d3fc
func TestBuildRecordFurtherVerifiersKeepWhatWasRecorded(t *testing.T) {
	const declared = "a3000000-0000-4000-8000-000000000001"

	t.Run("a tests entry still gives its result to the declared TestCase when the comment above the test names a further one", func(t *testing.T) {
		state, root, env, handoff := minimalBuild(t)
		plan := buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{buildC1, declared}})
		plan["traces"] = []any{verifiesLink(buildT1, buildC1)}
		state.plan = plan
		handoff["tests"] = []any{map[string]any{"test_case_id": declared, "file": "cart/cart_test.go", "names": []any{"TestAdd"}}}
		if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		want := []any{map[string]any{"criterion_id": buildC1, "tests": []any{
			map[string]any{"test_case_id": declared, "result": "pass"},
			map[string]any{"test_case_id": buildT1, "result": "pass"},
		}}}
		if got := onlyPost(t, state)["results"]; !reflect.DeepEqual(got, asJSON(t, want)) {
			t.Fatalf("results sent = %v\nwant %v", got, want)
		}
	})

	t.Run("a tests entry does not add a TestCase to a result whose comment names a declared one", func(t *testing.T) {
		state, root, env, handoff := minimalBuild(t)
		state.plan["traces"] = []any{verifiesLink(declared, buildC1)}
		handoff["tests"] = []any{map[string]any{"test_case_id": declared, "file": "cart/cart_test.go", "names": []any{"TestAdd"}}}
		if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if got := fmt.Sprint(onlyPost(t, state)["results"]); strings.Contains(got, declared) {
			t.Fatalf("results sent = %v", got)
		}
	})

	t.Run("the text output gives the reason for a TestCase it leaves out", func(t *testing.T) {
		state, root, env, handoff := minimalBuild(t)
		plan := buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{buildC1, declared}})
		relates := verifiesLink(gapT2, buildC1)
		relates["link_kind"] = "relates"
		plan["traces"] = []any{relates}
		state.plan = plan
		buildWrite(t, root, "results/named.xml", `<testsuites><testsuite name="s"><testcase classname="s" name="x `+gapT2+`"/></testsuite></testsuites>`)
		handoff["results"] = []any{map[string]any{"format": "junit", "path": "results/named.xml"}}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if strings.Contains(out, "is not in the plan") || !strings.Contains(out, gapT2) || !strings.Contains(out, "no verifies trace") {
			t.Fatalf("the output must say that no verifies trace links %s:\n%s", gapT2, out)
		}
	})

	t.Run("an excluded criterion takes no further result while the TestCase's other criterion does", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		// gapT2 is declared for the excluded criterion 3 and a further
		// verifier of criterion 1; gapT1 is the reverse.
		state.plan["traces"] = []any{verifiesLink(gapT2, crit(1)), verifiesLink(gapT1, crit(3))}
		handoff["excluded"] = []any{map[string]any{"criterion_id": crit(3), "reason": "No parser yet."}}
		if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		body := onlyPost(t, state)
		want := []any{
			map[string]any{"criterion_id": crit(1), "tests": []any{
				map[string]any{"test_case_id": gapT1, "result": "pass"}, map[string]any{"test_case_id": gapT2, "result": "pass"}}},
			map[string]any{"criterion_id": crit(2), "tests": []any{map[string]any{"test_case_id": gapT1, "result": "pass"}}},
		}
		if !reflect.DeepEqual(body["results"], asJSON(t, want)) {
			t.Fatalf("results sent = %v\nwant %v", body["results"], want)
		}
		if paths := tracePaths(body, "verifies"); len(paths[gapT1]) != 1 || len(paths[gapT2]) != 1 {
			t.Fatalf("verifies traces = %v", paths)
		}
	})

	// Two packages each have a TestAdd whose comment names its own further
	// TestCase; the handoff's tests list names both by the same short name.
	sameName := func(t *testing.T, goResults string, excludeFirst bool) (map[string]any, string) {
		t.Helper()
		const second = "a3000000-0000-4000-8000-000000000002"
		plan := buildPlan([][2]string{{"system_requirement", buildR1}}, [][2]string{{crit(1), gapT1}, {crit(2), gapT2}})
		first := crit(1)
		if excludeFirst {
			first = crit(2)
		}
		plan["traces"] = []any{verifiesLink(declared, first), verifiesLink(second, crit(1))}
		state, server := newBuildServer(t, plan)
		source := func(pkg, testCase string) string {
			return "package " + pkg + "\n\nimport \"testing\"\n\n// TestCase " + testCase + "\nfunc TestAdd(t *testing.T) {}\n"
		}
		root, env, base, head := buildWorkspace(t, server, map[string]string{"README.md": "# shop\n"},
			map[string]string{"go.mod": "module example.com/shop\n\ngo 1.24\n", "a/a_test.go": source("a", declared), "b/b_test.go": source("b", second)})
		buildWrite(t, root, "results/go.json", goResults)
		handoff := map[string]any{"epic_id": 427, "head": head, "base": base,
			"results": []any{map[string]any{"format": "go-test-json", "path": "results/go.json"}},
			"tests": []any{
				map[string]any{"test_case_id": declared, "file": "a/a_test.go", "names": []any{"TestAdd"}},
				map[string]any{"test_case_id": second, "file": "b/b_test.go", "names": []any{"TestAdd"}},
			}}
		if excludeFirst {
			handoff["excluded"] = []any{map[string]any{"criterion_id": crit(2), "reason": "Partly built."}}
		}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		got := map[string]any{}
		for _, raw := range onlyPost(t, state)["results"].([]any) {
			for _, test := range raw.(map[string]any)["tests"].([]any) {
				got[test.(map[string]any)["test_case_id"].(string)] = test.(map[string]any)["result"]
			}
		}
		return got, out
	}

	t.Run("same-named tests of two packages keep their own outcomes", func(t *testing.T) {
		got, _ := sameName(t, `{"Action":"fail","Package":"example.com/shop/a","Test":"TestAdd"}
{"Action":"pass","Package":"example.com/shop/b","Test":"TestAdd"}
`, false)
		want := map[string]any{declared: "fail", "a3000000-0000-4000-8000-000000000002": "pass"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("outcomes sent = %v\nwant %v", got, want)
		}
	})

	t.Run("a further verifier that did not run takes no outcome from a same-named test", func(t *testing.T) {
		got, _ := sameName(t, `{"Action":"pass","Package":"example.com/shop/a","Test":"TestAdd"}
`, false)
		if want := map[string]any{declared: "pass"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("outcomes sent = %v\nwant %v", got, want)
		}
	})

	t.Run("a test whose further verifier is left out gives its outcome to no same-named one", func(t *testing.T) {
		got, out := sameName(t, `{"Action":"pass","Package":"example.com/shop/a","Test":"TestAdd"}
`, true)
		if len(got) != 0 {
			t.Fatalf("outcomes sent = %v, want none", got)
		}
		if !strings.Contains(out, "TestCase "+declared+": every criterion it verifies in the plan is excluded; nothing was sent for it") {
			t.Fatalf("the output must name the TestCase it left out:\n%s", out)
		}
	})

	t.Run("an ambiguous comment stops the build only for a further verifier with something to send", func(t *testing.T) {
		for _, exclude := range []bool{false, true} {
			state, root, env, handoff := gapsBuild(t)
			state.plan["traces"] = []any{verifiesLink(declared, crit(3))}
			buildWrite(t, root, "src/x.test.ts", "// "+declared+"\nit(\"adds\", () => {})\n")
			buildGit(t, root, "add", "-A")
			buildGit(t, root, "commit", "-q", "-m", "ambiguous")
			handoff["head"] = buildGit(t, root, "rev-parse", "HEAD")
			buildWrite(t, root, "results/js.xml", `<testsuites><testsuite name="s"><testcase classname="src/x.test.ts" name="one > adds"/><testcase classname="src/x.test.ts" name="two > adds"/></testsuite></testsuites>`)
			handoff["results"] = append(handoff["results"].([]any), map[string]any{"format": "junit", "path": "results/js.xml"})
			if !exclude {
				gapsRefused(t, state, root, env, handoff, declared, "matches more than one result unit or name")
				continue
			}
			handoff["excluded"] = []any{map[string]any{"criterion_id": crit(3), "reason": "No parser yet."}}
			if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
				t.Fatalf("build record: %v\n%s", err, out)
			}
		}
	})

	t.Run("a further verifier whose criteria are all excluded sends no trace and cannot stop the build", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		state.plan["traces"] = []any{verifiesLink(declared, crit(3))}
		buildWrite(t, root, "a/one.txt", declared+"\n")
		buildWrite(t, root, "a/two.txt", declared+"\n")
		buildGit(t, root, "add", "-A")
		buildGit(t, root, "commit", "-q", "-m", "two files")
		handoff["head"] = buildGit(t, root, "rev-parse", "HEAD")
		handoff["excluded"] = []any{map[string]any{"criterion_id": crit(3), "reason": "No parser yet."}}
		buildWrite(t, root, "results/named.xml", `<testsuites><testsuite name="s"><testcase classname="s" name="x `+declared+`"/></testsuite></testsuites>`)
		handoff["results"] = append(handoff["results"].([]any), map[string]any{"format": "junit", "path": "results/named.xml"})
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		body := onlyPost(t, state)
		if _, traced := tracePaths(body, "verifies")[declared]; traced || strings.Contains(fmt.Sprint(body["results"]), declared) {
			t.Fatalf("sent for an excluded criterion's further verifier: %v", body)
		}
		if !strings.Contains(out, "TestCase "+declared+": every criterion it verifies in the plan is excluded; nothing was sent for it") {
			t.Fatalf("the output must name the TestCase it left out:\n%s", out)
		}
	})

	t.Run("a regression TestCase that is also a further verifier is sent in both sections with its trace", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		state.plan["traces"] = []any{verifiesLink(gapR1, crit(1))}
		handoff["regression"] = []any{map[string]any{"criterion_id": regressionCriterion(1), "test_case_id": gapR1}}
		if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		body := onlyPost(t, state)
		if !strings.Contains(fmt.Sprint(body["results"]), gapR1) || !strings.Contains(fmt.Sprint(body["regression_results"]), gapR1) || len(tracePaths(body, "verifies")[gapR1]) != 1 {
			t.Fatalf("request = %v", body)
		}
	})

	t.Run("a further verifier in several files with nothing to choose one is refused", func(t *testing.T) {
		state, root, env, handoff := gapsBuild(t)
		state.plan["traces"] = []any{verifiesLink(declared, crit(1))}
		buildWrite(t, root, "a/one.txt", declared+"\n")
		buildWrite(t, root, "a/two.txt", declared+"\n")
		buildGit(t, root, "add", "-A")
		buildGit(t, root, "commit", "-q", "-m", "two files")
		handoff["head"] = buildGit(t, root, "rev-parse", "HEAD")
		buildWrite(t, root, "results/named.xml", `<testsuites><testsuite name="s"><testcase classname="s" name="x `+declared+`"/></testsuite></testsuites>`)
		handoff["results"] = append(handoff["results"].([]any), map[string]any{"format": "junit", "path": "results/named.xml"})
		gapsRefused(t, state, root, env, handoff, declared, "a/one.txt", "a/two.txt")
	})
}

// Tooling 1878, SR-4875 criterion 2: a result proves only the test it comes
// from. Each case runs one of two tests that share a name.
// TestCase f5f2850b-77bb-4dc2-b142-8d2dc817d3fc
func TestBuildRecordResultProvesOnlyItsOwnTest(t *testing.T) {
	const second = "a3000000-0000-4000-8000-000000000002"
	junit := func(cases string) string {
		return `<testsuites><testsuite name="s">` + cases + `</testsuite></testsuites>`
	}
	type entry struct {
		testCase, file string
		names          []any
	}
	// run records one build: gapT1 is declared for criterion 1, second is
	// declared for criterion 2 or a further verifier of criterion 1.
	run := func(t *testing.T, declared bool, files map[string]string, format, results string, entries ...entry) (map[string]any, string, error) {
		t.Helper()
		obligations := [][2]string{{crit(1), gapT1}}
		if declared {
			obligations = append(obligations, [2]string{crit(2), second})
		}
		plan := buildPlan([][2]string{{"system_requirement", buildR1}}, obligations)
		if !declared {
			plan["traces"] = []any{verifiesLink(second, crit(1))}
		}
		state, server := newBuildServer(t, plan)
		root, env, base, head := buildWorkspace(t, server, map[string]string{"README.md": "# shop\n"}, files)
		buildWrite(t, root, "results/r", results)
		handoff := map[string]any{"epic_id": 427, "head": head, "base": base,
			"results": []any{map[string]any{"format": format, "path": "results/r"}}}
		var tests []any
		for _, e := range entries {
			tests = append(tests, map[string]any{"test_case_id": e.testCase, "file": e.file, "names": e.names})
		}
		if tests != nil {
			handoff["tests"] = tests
		}
		out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff))
		if err != nil {
			if len(state.posts()) != 0 {
				t.Fatalf("a refused build was sent: %v", state.posts())
			}
			return nil, out, err
		}
		got := map[string]any{}
		sent, _ := onlyPost(t, state)["results"].([]any)
		for _, raw := range sent {
			for _, test := range raw.(map[string]any)["tests"].([]any) {
				got[test.(map[string]any)["test_case_id"].(string)] = test.(map[string]any)["result"]
			}
		}
		return got, out, nil
	}
	wantOutcomes := func(t *testing.T, want map[string]any, got map[string]any, out string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("build record: %v\n%s", err, out)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("outcomes sent = %v\nwant %v\n%s", got, want, out)
		}
	}
	onlyFirst := map[string]any{gapT1: "pass"}
	goMod := "module example.com/shop\n\ngo 1.24\n"
	goTest := func(pkg string) string {
		return "package " + pkg + "\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	}

	for _, declared := range []bool{true, false} {
		role := map[bool]string{true: "declared", false: "further"}[declared]

		t.Run("a Go result goes only to the tests entry of its own package: "+role, func(t *testing.T) {
			got, out, err := run(t, declared, map[string]string{"go.mod": goMod, "a/a_test.go": goTest("a"), "b/b_test.go": goTest("b")},
				"go-test-json", `{"Action":"pass","Package":"example.com/shop/a","Test":"TestAdd"}`+"\n",
				entry{gapT1, "a/a_test.go", []any{"TestAdd"}}, entry{second, "b/b_test.go", []any{"TestAdd"}})
			wantOutcomes(t, onlyFirst, got, out, err)
			if !strings.Contains(out, second+": the tests list names it for b/b_test.go, but it comes from example.com/shop/a") {
				t.Fatalf("the output must say why the result does not count for %s:\n%s", second, out)
			}
		})

		t.Run("two same-named tests of one file with their own comments are refused: "+role, func(t *testing.T) {
			_, out, err := run(t, declared, map[string]string{"src/a.test.ts": "describe(\"cart\", () => {\n  // " + gapT1 + "\n  it(\"loads\", () => {});\n});\ndescribe(\"order\", () => {\n  // " + second + "\n  it(\"loads\", () => {});\n});\n"},
				"junit", junit(`<testcase classname="src/a.test.ts" name="cart &gt; loads"/>`))
			if err == nil {
				t.Fatalf("one result passed two tests:\n%s", out)
			}
			for _, part := range []string{"cart > loads", "src/a.test.ts:3", "src/a.test.ts:7", "nothing was sent"} {
				if !strings.Contains(err.Error(), part) {
					t.Fatalf("the refusal must name %q: %v", part, err)
				}
			}
		})
	}

	t.Run("a same-named test of the file without a comment makes the match ambiguous too", func(t *testing.T) {
		for name, other := range map[string]string{"double quotes": `it("loads", () => {});`, "single quotes": `it('loads', () => {});`, "test.only": "test.only(`loads`, () => {});"} {
			_, out, err := run(t, true, map[string]string{"src/a.test.ts": "describe(\"cart\", () => {\n  // " + gapT1 + "\n  it(\"loads\", () => {});\n});\ndescribe(\"order\", () => {\n  " + other + "\n});\n"},
				"junit", junit(`<testcase classname="src/a.test.ts" name="order &gt; loads"/>`))
			if err == nil || !strings.Contains(err.Error(), "src/a.test.ts:6") {
				t.Fatalf("%s: want a refusal naming the other test, got %v\n%s", name, err, out)
			}
		}
	})

	t.Run("same-named ExUnit tests and C# methods of two types are refused; overloads are not", func(t *testing.T) {
		exunit := "defmodule Shop.CartTest do\n  describe \"a\" do\n    # " + gapT1 + "\n    test \"loads\" do\n    end\n  end\n\n  describe \"b\" do\n    test \"loads\" do\n    end\n  end\nend\n"
		if _, out, err := run(t, true, map[string]string{"test/cart_test.exs": exunit}, "junit", junit(`<testcase classname="Elixir.Shop.CartTest" name="test b loads"/>`)); err == nil {
			t.Fatalf("ExUnit: want a refusal\n%s", out)
		}
		trx := func(class string) string {
			return `<TestRun xmlns="http://microsoft.com/schemas/VisualStudio/TeamTest/2010"><Results><UnitTestResult testId="1" testName="Shop.` + class + `.Works" outcome="Passed"/></Results><TestDefinitions><UnitTest id="1" name="Works"><TestMethod className="Shop.` + class + `" name="Works"/></UnitTest></TestDefinitions></TestRun>`
		}
		twoTypes := "namespace Shop;\npublic class A\n{\n    // " + gapT1 + "\n    [Fact]\n    public void Works() {}\n}\npublic class B\n{\n    [Fact]\n    public void Works() {}\n}\n"
		if _, out, err := run(t, true, map[string]string{"tests/A.cs": twoTypes}, "trx", trx("B")); err == nil {
			t.Fatalf("C#: want a refusal\n%s", out)
		}
		overloads := "namespace Shop;\npublic class A\n{\n    // " + gapT1 + "\n    [Theory]\n    public void Works(int a) {}\n    [Theory]\n    public void Works(string a) {}\n}\n"
		got, out, err := run(t, true, map[string]string{"tests/A.cs": overloads}, "trx", trx("A"))
		wantOutcomes(t, onlyFirst, got, out, err)
	})

	t.Run("one test may carry several TestCases and one TestCase several tests", func(t *testing.T) {
		got, out, err := run(t, true, map[string]string{"src/a.test.ts": "// " + gapT1 + "\n// " + second + "\nit(\"loads\", () => {});\n"},
			"junit", junit(`<testcase classname="src/a.test.ts" name="cart &gt; loads"/>`))
		wantOutcomes(t, map[string]any{gapT1: "pass", second: "pass"}, got, out, err)
		got, out, err = run(t, true, map[string]string{"src/a.test.ts": "// " + gapT1 + "\nit(\"loads\", () => {});\n// " + gapT1 + "\nit(\"saves\", () => {});\n"},
			"junit", junit(`<testcase classname="src/a.test.ts" name="cart &gt; loads"/>`))
		wantOutcomes(t, onlyFirst, got, out, err)
	})

	t.Run("a result that names another file or module is not the tests entry's", func(t *testing.T) {
		files := map[string]string{"a/test_x.py": "def test_loads(): pass\n", "b/test_x.py": "def test_loads(): pass\n",
			"a/one_test.exs": "defmodule Shop.OneTest do\nend\n", "b/two_test.exs": "defmodule Shop.TwoTest do\nend\n"}
		for name, c := range map[string]struct{ result, first, second string }{
			"file attribute": {`<testcase classname="x" file="a/test_x.py" name="loads"/>`, "a/test_x.py", "b/test_x.py"},
			"classname path": {`<testcase classname="a/test_x.py" name="loads"/>`, "a/test_x.py", "b/test_x.py"},
			"pytest module":  {`<testcase classname="a.test_x" name="loads"/>`, "a/test_x.py", "b/test_x.py"},
			"pytest class":   {`<testcase classname="a.test_x.TestCart" name="loads"/>`, "a/test_x.py", "b/test_x.py"},
			"ExUnit module":  {`<testcase classname="Elixir.Shop.OneTest" name="loads"/>`, "a/one_test.exs", "b/two_test.exs"},
		} {
			t.Run(name, func(t *testing.T) {
				got, out, err := run(t, true, files, "junit", junit(c.result), entry{gapT1, c.first, []any{"loads"}}, entry{second, c.second, []any{"loads"}})
				wantOutcomes(t, onlyFirst, got, out, err)
				// The wrong file alone takes nothing either.
				got, out, err = run(t, true, files, "junit", junit(c.result), entry{second, c.second, []any{"loads"}})
				wantOutcomes(t, map[string]any{}, got, out, err)
			})
		}
	})

	t.Run("a result that names no file counts for the only entry with its name, and the output says so", func(t *testing.T) {
		files := map[string]string{"src/cart.ts": "export class Cart {}\n", "src/a.test.ts": "it('loads', () => {});\n", "src/b.test.ts": "it('loads', () => {});\n"}
		one := junit(`<testcase classname="Cart" name="loads"/>`)
		got, out, err := run(t, true, files, "junit", one, entry{gapT1, "src/a.test.ts", []any{"loads"}})
		wantOutcomes(t, onlyFirst, got, out, err)
		if !strings.Contains(out, "Matched by name only") || !strings.Contains(out, gapT1) {
			t.Fatalf("the output must name the match nothing confirms:\n%s", out)
		}
		got, out, err = run(t, true, files, "junit", one, entry{gapT1, "src/a.test.ts", []any{"loads"}}, entry{second, "src/b.test.ts", []any{"loads"}})
		wantOutcomes(t, map[string]any{}, got, out, err)
		got, out, err = run(t, true, files, "junit", junit(`<testcase classname="Cart" name="loads"/><testcase classname="Order" name="loads"/>`), entry{gapT1, "src/a.test.ts", []any{"loads"}})
		wantOutcomes(t, map[string]any{}, got, out, err)
	})

	t.Run("a failure that may be the TestCase's own is never dropped for a pass", func(t *testing.T) {
		java := "package pkg;\nclass CartTest {\n  @Nested class A {\n    @Test void loads() {}\n    @Test void saves() {}\n  }\n  @Nested class B {\n    @Test\n    void loads() {}\n  }\n}\n"
		got, out, err := run(t, true, map[string]string{"src/CartTest.java": java}, "junit",
			junit(`<testcase classname="pkg.CartTest$A" name="loads()"/><testcase classname="pkg.CartTest$B" name="loads()"><failure/></testcase><testcase classname="pkg.CartTest$A" name="saves()"/>`),
			entry{gapT1, "src/CartTest.java", []any{"loads()", "saves()"}})
		wantOutcomes(t, map[string]any{gapT1: "fail"}, got, out, err)

		// Suite titles do not tell the file: the failure still counts.
		files := map[string]string{"src/a.test.ts": "it('loads', () => {});\nit('saves', () => {});\n"}
		got, out, err = run(t, true, files, "junit",
			junit(`<testcase classname="Cart" name="loads"/><testcase classname="Order" name="loads"><failure/></testcase><testcase classname="Cart" name="saves"/>`),
			entry{gapT1, "src/a.test.ts", []any{"loads", "saves"}})
		wantOutcomes(t, map[string]any{gapT1: "fail"}, got, out, err)
	})

	t.Run("a listed failure counts beside a confirmed pass and on another TestCase's test", func(t *testing.T) {
		files := map[string]string{"src/a.test.ts": "it('loads', () => {});\nit('saves', () => {});\n"}
		e := entry{gapT1, "src/a.test.ts", []any{"loads"}}
		got, out, err := run(t, true, files, "junit",
			junit(`<testcase classname="src/a.test.ts" name="loads"/><testcase classname="Cart" name="loads"><failure/></testcase>`), e)
		wantOutcomes(t, map[string]any{gapT1: "fail"}, got, out, err)
		got, out, err = run(t, true, files, "junit",
			junit(`<testcase classname="src/a.test.ts" name="loads"/><testcase classname="Cart" name="loads"/>`), e)
		wantOutcomes(t, onlyFirst, got, out, err)

		// loads carries the UUID of second; the entry lists it for gapT1 too.
		files = map[string]string{"src/a.test.ts": "// " + second + "\nit(\"loads\", () => {});\nit(\"saves\", () => {});\n"}
		got, out, err = run(t, true, files, "junit",
			junit(`<testcase classname="src/a.test.ts" name="loads"><failure/></testcase><testcase classname="src/a.test.ts" name="saves"/>`),
			entry{gapT1, "src/a.test.ts", []any{"loads", "saves"}})
		wantOutcomes(t, map[string]any{gapT1: "fail", second: "fail"}, got, out, err)
	})

	t.Run("a failure of the listed name in another file is named in the output", func(t *testing.T) {
		files := map[string]string{"src/CartTest.java": "package pkg;\nclass CartTest {\n  @Test void loads() {}\n}\n", "src/SubCartTest.java": "package pkg;\nclass SubCartTest extends CartTest {}\n"}
		got, out, err := run(t, true, files, "junit",
			junit(`<testcase classname="pkg.CartTest" name="loads"/><testcase classname="pkg.SubCartTest" name="loads"><failure/></testcase>`),
			entry{gapT1, "src/CartTest.java", []any{"loads"}})
		wantOutcomes(t, onlyFirst, got, out, err)
		if !strings.Contains(out, "it comes from pkg.SubCartTest") {
			t.Fatalf("the output must name the failure it does not count:\n%s", out)
		}
	})

	t.Run("two results of one file and name in one result file are its two tests", func(t *testing.T) {
		files := map[string]string{"src/a.test.ts": "describe('A', () => {\n  it('loads', () => {});\n});\ndescribe('B', () => {\n  it('loads', () => {});\n});\n"}
		one := `<testcase classname="src/a.test.ts" name="loads"/>`
		e := entry{gapT1, "src/a.test.ts", []any{"loads"}}
		got, out, err := run(t, true, files, "junit", junit(one+one), e)
		wantOutcomes(t, onlyFirst, got, out, err)
		got, out, err = run(t, true, files, "junit", junit(one), e)
		wantOutcomes(t, map[string]any{}, got, out, err)
	})

	t.Run("a TestCase with a result that cannot be counted is not a pass by its other results", func(t *testing.T) {
		files := map[string]string{"go.mod": goMod, "a/a_test.go": goTest("a"), "b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n\nfunc TestSub(t *testing.T) {}\n"}
		pass := func(pkg, name string) string {
			return `{"Action":"pass","Package":"example.com/shop/` + pkg + `","Test":"` + name + `"}` + "\n"
		}
		e := entry{gapT1, "b/b_test.go", []any{"TestAdd", "TestSub"}}
		got, out, err := run(t, true, files, "go-test-json", pass("a", "TestAdd")+pass("b", "TestSub"), e)
		wantOutcomes(t, map[string]any{}, got, out, err)
		if !strings.Contains(out, gapT1+": the tests list names it for b/b_test.go, but it comes from example.com/shop/a") {
			t.Fatalf("the output must give the reason:\n%s", out)
		}
		got, out, err = run(t, true, files, "go-test-json", pass("a", "TestAdd")+pass("b", "TestAdd")+pass("b", "TestSub"), e)
		wantOutcomes(t, onlyFirst, got, out, err)
	})

	t.Run("one of two same-named tests of the entry's file proves neither; both together do", func(t *testing.T) {
		for name, c := range map[string]struct{ file, source, one, two, test string }{
			"pytest": {"a/test_x.py", "class TestA:\n    def test_loads(self): pass\nclass TestB:\n    async def test_loads(self): pass\n", "a.test_x.TestA", "a.test_x.TestB", "test_loads"},
			"Java":   {"src/CartTest.java", "package pkg;\nclass CartTest {\n  @Nested class A {\n    @Test void loads() {}\n  }\n  @Nested class B {\n    @Test\n    void loads() {}\n  }\n}\n", "pkg.CartTest$A", "pkg.CartTest$B", "loads()"},
			"suites": {"src/a.test.ts", "describe('A', () => {\n  it('loads', () => {});\n});\ndescribe('B', () => {\n  it('loads', () => {});\n});\n", "A", "B", "loads"},
		} {
			t.Run(name, func(t *testing.T) {
				files := map[string]string{c.file: c.source}
				result := func(unit string) string { return `<testcase classname="` + unit + `" name="` + c.test + `"/>` }
				first, other := entry{gapT1, c.file, []any{c.test}}, entry{second, c.file, []any{c.test}}
				got, out, err := run(t, true, files, "junit", junit(result(c.one)), first, other)
				wantOutcomes(t, map[string]any{}, got, out, err)
				got, out, err = run(t, true, files, "junit", junit(result(c.one)+result(c.two)), first, other)
				wantOutcomes(t, map[string]any{gapT1: "pass", second: "pass"}, got, out, err)
			})
		}
	})

	t.Run("a comment takes no result of a longer-named test", func(t *testing.T) {
		files := map[string]string{"src/a.test.ts": "// " + gapT1 + "\nit(\"adds\", () => {});\nit(\"really adds\", () => {});\n"}
		if _, out, err := run(t, true, files, "junit", junit(`<testcase classname="src/a.test.ts" name="cart &gt; really adds"/>`)); err == nil {
			t.Fatalf("want a refusal\n%s", out)
		}
		got, out, err := run(t, true, files, "junit", junit(`<testcase classname="src/a.test.ts" name="cart &gt; adds"/>`))
		wantOutcomes(t, onlyFirst, got, out, err)
	})

	t.Run("a result matched by its comment counts whatever file the tests entry names", func(t *testing.T) {
		for _, declared := range []bool{true, false} {
			files := map[string]string{"go.mod": goMod, "a/a_test.go": "package a\n\nimport \"testing\"\n\n// " + second + "\nfunc TestAdd(t *testing.T) {}\n", "b/b_test.go": goTest("b")}
			got, out, err := run(t, declared, files, "go-test-json", `{"Action":"pass","Package":"example.com/shop/a","Test":"TestAdd"}`+"\n", entry{second, "b/b_test.go", []any{"TestAdd"}})
			wantOutcomes(t, map[string]any{second: "pass"}, got, out, err)
		}
	})

	t.Run("a C# result of the commented method's own type is not ambiguous", func(t *testing.T) {
		source := "namespace Shop;\npublic class A\n{\n    // " + gapT1 + "\n    [Fact]\n    public void Works() {}\n}\npublic class B\n{\n    [Fact]\n    public void Works() {}\n}\n"
		got, out, err := run(t, true, map[string]string{"tests/A.cs": source}, "trx", `<TestRun xmlns="http://microsoft.com/schemas/VisualStudio/TeamTest/2010"><Results><UnitTestResult testId="1" testName="Shop.A.Works" outcome="Passed"/></Results><TestDefinitions><UnitTest id="1" name="Works"><TestMethod className="Shop.A" name="Works"/></UnitTest></TestDefinitions></TestRun>`)
		wantOutcomes(t, onlyFirst, got, out, err)
	})
}

// TestCase f5f2850b-77bb-4dc2-b142-8d2dc817d3fc
func TestBuildRecordLeftOutVerifierDoesNotRefuseALongerNamedTest(t *testing.T) {
	const further = "a3000000-0000-4000-8000-000000000001"
	state, root, env, handoff := gapsBuild(t)
	state.plan["traces"] = []any{verifiesLink(further, crit(3))}
	buildWrite(t, root, "src/a.test.ts", "// "+further+"\nit(\"adds\", () => {});\n// "+gapT1+"\nit(\"really adds\", () => {});\n")
	buildGit(t, root, "add", "-A")
	buildGit(t, root, "commit", "-q", "-m", "ts")
	handoff["head"] = buildGit(t, root, "rev-parse", "HEAD")
	handoff["excluded"] = []any{map[string]any{"criterion_id": crit(3), "reason": "No parser yet."}}
	buildWrite(t, root, "results/js.xml", `<testsuites><testsuite name="s"><testcase classname="src/a.test.ts" name="cart &gt; adds"/><testcase classname="src/a.test.ts" name="cart &gt; really adds"/></testsuite></testsuites>`)
	handoff["results"] = []any{map[string]any{"format": "junit", "path": "results/js.xml"}}
	if out, err := runBuildRecord(t, env, "--file", writeHandoff(t, root, handoff)); err != nil {
		t.Fatalf("build record: %v\n%s", err, out)
	}
	if got := fmt.Sprint(onlyPost(t, state)["results"]); !strings.Contains(got, gapT1) || strings.Contains(got, further) {
		t.Fatalf("results sent = %v", got)
	}
}
