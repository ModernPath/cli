package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const coveragePath = "GET /modernization/proof/coverage"

// coveredSet is a Proof Set whose step unit states what it covers.
func coveredSet(more string) string {
	set := strings.Replace(proofSetView, `"how_to_run":{"script":"build/test.ps1"`,
		`"covers":[{"requirements":["UR-4","SR-12"],"contexts":["billing","orders"],"tests":"Invoices.Totals."},{"requirements":["SR-13"],"contexts":[],"tests":null}],"how_to_run":{"script":"build/test.ps1"`, 1)
	return `{"data":{"dry_run":false,"changed":true,"proof_set":` + set + more + `}}`
}

func wantNoText(t *testing.T, got string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if strings.Contains(got, part) {
			t.Fatalf("%q in:\n%s", part, got)
		}
	}
}

// SR-5459 (criterion 214efaa4), TestCase 4a871ca5-8a81-49cc-903e-6d42aa01fe74:
// The CLI prints and explains what steps cover.
func TestProofSetPrintsAndExplainsWhatStepsCover(t *testing.T) {
	covers := []string{
		`Covers UR-4, SR-12 and the contexts billing, orders with the tests that start with "Invoices.Totals."`,
		"Covers SR-13 with the whole step",
	}
	file := proofSetFile(t, `{"steps":[{"key":"unit","covers":[{"requirements":["SR-12"]}]}]}`)
	s := newPSServer(t, map[string]psAnswer{
		"PUT /proof-set":       {200, coveredSet(`,"coverage_removed":["partner","other"],"not_kept":[{"step":"unit","requirements":["SR-13"],"requirements_total":3,"contexts":["orders"],"contexts_total":1}]`)},
		"POST /proof-set/copy": {200, coveredSet(`,"coverage_removed":[],"not_kept":[]`)},
		"GET /proof-set":       {200, coveredSet("")},
	})

	out, _, err := s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", file)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, covers...)
	wantText(t, out,
		"partner, other: covered something before and covers nothing now.",
		"unit names requirements that are not kept in this Release, so they count for nothing: SR-13 and 2 more",
		"unit names contexts without a kept requirement, so they count for nothing: orders\n")
	steps := objects(s.last(t).body["steps"])
	if len(steps) != 1 || steps[0]["covers"] == nil {
		t.Fatalf("sent %v", s.last(t).body)
	}

	for _, args := range [][]string{{"copy", "--from-release", "9"}, {"show"}} {
		out, _, err = s.run(t, "", append([]string{"proof-set", args[0], "--release-id", "12"}, args[1:]...)...)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, covers...)
		wantNoText(t, out, "nothing")
	}

	// An older server refuses the field, and an answer without it prints as before.
	s.answers["PUT /proof-set"] = psAnswer{422, `{"error":"invalid_proof_set","message":"This field is not known.","step":"unit","field":"covers"}`}
	_, _, err = s.run(t, "", "proof-set", "set", "--release-id", "12", "--file", file)
	wantError(t, err, "step unit, field covers", "This field is not known.")
	s.answers["GET /proof-set"] = psAnswer{200, `{"data":{"proof_set":` + proofSetView + `}}`}
	out, _, _ = s.run(t, "", "proof-set", "show", "--release-id", "12")
	wantText(t, out, "Script: build/test.ps1")
	wantNoText(t, out, "Cover", "cover")

	help, _, _ := s.run(t, "", "proof-set", "set", "--help")
	wantText(t, strings.Join(strings.Fields(help), " "),
		`"covers": [{"requirements": ["SR-12"], "contexts": ["billing"], "tests": "Invoices.Totals."}]`,
		"unit and name", "joined by a space or a dot, or the name alone",
		"Letter case counts", "End the text with a separator", "It is no proof")
}

// SR-5460 (criterion 4b7203eb), TestCase d456e326-4e4b-49d8-89bb-e7b092fe6110:
// a record names each text that no test fits, in its dry run too.
func TestModernizationRecordNamesTextsWithoutTests(t *testing.T) {
	data := func(texts string) map[string]any {
		var answer map[string]any
		body := `{"dry_run":true,"proof_set":{"number":1},"run":{"sha":"abc"},"steps":[{"step":"unit","counts":{"passed":1},"comparison":{"red":0}` + texts + `}]}`
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatal(err)
		}
		return answer
	}
	var out strings.Builder
	writeStepRecord(&out, data(`,"texts_without_tests":["Invoces.","Bee\u001b[1m"]`), 12, nil)
	wantText(t, out.String(), `  No test starts with "Invoces.", which the step names in covers.`, `"Bee`)
	wantNoText(t, out.String(), "\u001b")

	for _, texts := range []string{"", `,"texts_without_tests":[]`} {
		out.Reset()
		writeStepRecord(&out, data(texts), 12, nil)
		wantNoText(t, out.String(), "No test starts")
	}
}

// withCoverage adds what the server says about coverage to an answer whose
// first step is unit.
func withCoverage(answer, key, step, total string) string {
	answer = strings.Replace(answer, `"`+key+`":"unit",`, `"`+key+`":"unit","coverage":`+step+`,`, 1)
	return strings.Replace(answer, `{"data":{`, `{"data":{"coverage":`+total+`,`, 1)
}

// SR-5461 (criterion 5b0eb778), TestCase fe4cdd34-161a-4665-9ae1-e455f5b95e69:
// The CLI shows coverage and the uncovered list.
func TestModernizationShowsCoverage(t *testing.T) {
	uncovered := func(count int) string {
		var rows []string
		for n := 1; n <= count; n++ {
			rows = append(rows, fmt.Sprintf(`{"requirement":"SR-%d","title":"Pays %d","context":"billing","reasons":[]}`, n, n))
		}
		rows[0] = `{"requirement":"SR-1","title":"Pays 1","context":null,"reasons":[{"step":"unit","code":"no_test_ran","message":"No test of this group ran."}]}`
		return strings.Join(rows, ",")
	}
	dry := func(count int) psAnswer {
		total := fmt.Sprintf(`{"kept":%d,"covered":4,"uncovered":%d,"message":null,"requirements":[%s]}`, count+4, count, uncovered(count))
		return psAnswer{200, withCoverage(baselineAnswer, "step", `{"covered":4,"red_in_no_group":1}`, total)}
	}
	s := newPSServer(t, map[string]psAnswer{"PUT /proof-set/baseline": dry(23)})
	args := []string{"baseline", "--release-id", "12", "--commit", rvFull, "--dry-run"}

	out, _, err := s.run(t, "", args...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Covers 4 kept requirements. 1 red test is in no group.",
		"4 of 27 kept requirements are covered, and 23 are covered by no step:",
		"  SR-1 Pays 1 (no context). unit: No test of this group ran.\n", "  SR-20 Pays 20 (billing)\n",
		"  and 3 more: the same dry run with --json lists all", "Digest: sha256:d1")
	wantNoText(t, out, "SR-21")

	s.answers["PUT /proof-set/baseline"] = dry(1)
	out, _, _ = s.run(t, "", args...)
	wantText(t, out, "4 of 5 kept requirements are covered, and 1 is covered by no step:")
	wantNoText(t, out, "lists all")

	total := `{"kept":5,"covered":4,"uncovered":1,"message":null}`
	s.answers["GET /modernization/proof"] = psAnswer{200, withCoverage(proofAnswer, "key", `{"covered":1,"red_in_no_group":0}`, total)}
	out, _, err = s.run(t, "", "proof", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "  Covers 1 kept requirement.\n",
		"4 of 5 kept requirements are covered, and 1 is covered by no step: modernization proof --release-id 12 --coverage --uncovered lists them.")
	wantNoText(t, out, "in no group")

	all := `{"kept":1,"covered":1,"uncovered":0,"message":null}`
	s.answers["GET /modernization/proof"] = psAnswer{200, withCoverage(proofAnswer, "key", `{"covered":1,"red_in_no_group":null}`, all)}
	out, _, _ = s.run(t, "", "proof", "--release-id", "12")
	wantText(t, out, "1 of 1 kept requirement is covered.\n")

	none := `{"kept":0,"covered":0,"uncovered":0,"message":"No requirement is decided as kept in this Release."}`
	s.answers["GET /modernization/proof"] = psAnswer{200, withCoverage(proofAnswer, "key", `{"covered":0,"red_in_no_group":null}`, none)}
	out, _, _ = s.run(t, "", "proof", "--release-id", "12")
	wantText(t, out, "No requirement is decided as kept in this Release.\n")
	wantNoText(t, out, "Covers", "covered")

	// An older server says nothing about coverage.
	s.answers["GET /modernization/proof"] = psAnswer{200, proofAnswer}
	s.answers["PUT /proof-set/baseline"] = psAnswer{200, baselineAnswer}
	for _, args := range [][]string{{"proof", "--release-id", "12"}, args} {
		out, _, err = s.run(t, "", args...)
		if err != nil {
			t.Fatal(err)
		}
		wantNoText(t, out, "Cover", "cover", "kept")
	}
}

func TestModernizationProofCoverageList(t *testing.T) {
	page := func(rows string, total int) psAnswer {
		return psAnswer{200, fmt.Sprintf(`{"data":{"contract_version":1,"release":{"id":12,"name":"Move"},"coverage":{"kept":201,"covered":200,"uncovered":1,"message":null},"message":null,"page":1,"page_size":200,"total":%d,"requirements":[%s]}}`, total, rows)}
	}
	rows := `{"requirement":"SR-1","title":"Pays","context":"billing","covered":true,"steps":[{"step":"unit","required":true,"state":"red","reason":null,"tests":12,"red":2},{"step":"out","required":false,"state":"not_up_to_date","reason":null,"tests":1,"red":0},{"step":"ui","required":true,"state":null,"reason":{"code":"no_run","message":"The step has no run."},"tests":null,"red":null}]},
{"requirement":"UR-2","title":"Asks","context":null,"covered":false,"steps":[]}`
	s := newPSServer(t, map[string]psAnswer{coveragePath: page(rows, 2)})
	out, _, err := s.run(t, "", "proof", "--release-id", "12", "--coverage")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, `Release 12 "Move": 200 of 201 kept requirements are covered, and 1 is covered by no step.`,
		"SR-1 Pays (billing)\n", "  unit  red, 2 of 12 tests are red.\n", "  out   not up to date, 1 test. Not required.\n",
		"  ui    does not cover it: The step has no run.\n",
		"UR-2 Asks (no context)\n  Covered by no step.\n")

	// Every page is read, each with the limit, and --json gives them in one list.
	s.answers[coveragePath] = page(rows, 401)
	for _, limit := range [][]string{{"--step", "unit"}, {"--uncovered"}} {
		out, _, err = s.run(t, "", append([]string{"proof", "--release-id", "12", "--coverage", "--json"}, limit...)...)
		if err != nil {
			t.Fatal(err)
		}
		var data map[string]any
		if err := json.Unmarshal([]byte(out), &data); err != nil {
			t.Fatal(err)
		}
		if got := len(objects(data["requirements"])); got != 6 {
			t.Fatalf("%d requirements of three pages", got)
		}
		want := "step=unit"
		if limit[0] == "--uncovered" {
			want = "uncovered=true"
		}
		if got := s.last(t).query; !strings.Contains(got, "page=3") || !strings.Contains(got, want) {
			t.Fatalf("query %s", got)
		}
	}

	s.answers[coveragePath] = page("", 0)
	out, _, _ = s.run(t, "", "proof", "--release-id", "12", "--coverage", "--uncovered")
	wantText(t, out, "No requirement to list.")
	s.answers[coveragePath] = psAnswer{200, `{"data":{"release":{"id":12,"name":"Move"},"coverage":null,"message":"No Proof Set is defined for this Release.","page":1,"page_size":200,"total":0,"requirements":[]}}`}
	out, _, _ = s.run(t, "", "proof", "--release-id", "12", "--coverage")
	wantText(t, out, "No Proof Set is defined for this Release.\n")

	for _, refused := range [][]string{
		{"--uncovered"}, {"--coverage", "--uncovered", "--step", "unit"}, {"--coverage", "--page", "2"},
	} {
		_, _, err = s.run(t, "", append([]string{"proof", "--release-id", "12"}, refused...)...)
		wantError(t, err, "coverage")
	}

	s.answers[coveragePath] = psAnswer{404, `{"error":{"code":"route_not_found","message":"Not Found"},"errors":{"detail":"Not Found"}}`}
	_, _, err = s.run(t, "", "proof", "--release-id", "12", "--coverage")
	wantError(t, err, "The server does not support coverage yet.")
	s.answers[coveragePath] = psAnswer{404, `{"error":"not_found"}`}
	_, _, err = s.run(t, "", "proof", "--release-id", "12", "--coverage", "--step", "nope")
	wantError(t, err, "404")
	wantNoText(t, err.Error(), "support coverage")
}

// SR-5461 (criterion becc2cf7), TestCase 299fa805-0ee5-4d24-82f8-12f0a3115587:
// the line beside the level, with the level's own words unchanged.
func TestRoadmapProofPrintsWhatCoversARequirement(t *testing.T) {
	row := map[string]any{"display_ref": "SR-12-0", "title": "Export", "outcome": "keep", "expected_level": "compared",
		"expected_level_basis": "person", "reached_level": "compared", "proof_state": "as_agreed"}
	before := roadmapProofRowLine(row)
	row["covered_by"] = nil
	if got := roadmapProofRowLine(row); got != before {
		t.Fatalf("%q, not %q", got, before)
	}
	row["covered_by"] = map[string]any{"steps": 2.0, "text": "Covered by 2 steps, all green"}
	if got := roadmapProofRowLine(row); got != before+" · Covered by 2 steps, all green" {
		t.Fatalf("%q", got)
	}
	// Epic 650: the server's sentence on what settles is printed as it comes.
	const enough = "Covered by 2 steps, all green. Enough proof for this requirement, unless an unfinished Epic still needs it."
	row["covered_by"] = map[string]any{"steps": 2.0, "settles": true, "text": enough}
	if got := roadmapProofRowLine(row); got != before+" · "+enough {
		t.Fatalf("%q", got)
	}
}
