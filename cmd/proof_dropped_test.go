package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	droppedOne = `{"kind":"system_requirement","id":"a","requirement":"SR-12","title":"Fax","epic":{"id":640,"title":"Drop fax"}}`
	droppedTwo = `{"kind":"system_requirement","id":"b","requirement":"SR-13","title":"Telex","epic":{"id":641,"title":"Drop telex"}}`
)

// withDropped adds fields to the first step of an answer, which is unit.
func withDropped(answer, key, fields string) string {
	return strings.Replace(answer, `"`+key+`":"unit",`, `"`+key+`":"unit",`+fields+`,`, 1)
}

// SR-5459 (criterion d3e6225d), TestCase 589764c4-5a7b-4817-884b-6f3b33c5aaa9:
// The CLI prints the missing tests that a drop decision accepts.
func TestModernizationPrintsTestsAcceptedByTheDropDecision(t *testing.T) {
	groups := `"dropped":{"tests":3,"groups":[{"tests":1,"requirements":[` + droppedOne + `]},{"tests":2,"requirements":[` + droppedOne + `,` + droppedTwo + `]}]}`
	lines := "  1 missing test accepted by the drop decision: SR-12, Epic 640\n" +
		"  2 missing tests accepted by the drop decision: SR-12, Epic 640; SR-13, Epic 641\n"
	differences := `{"data":{"step":"unit","run":{"id":"r","commit":"abc"},"against":{"commit":"def"},"page":1,"page_size":200,"total":1,"differences":[{"unit":"Fax","name":"sends","group":"missing","red":false,"reason":"missing","accepted_by_drop":[` + droppedOne + `,` + droppedTwo + `],"baseline":{"outcome":"pass","cases":1,"skipped":0},"now":null}]}}`
	s := newPSServer(t, map[string]psAnswer{
		"GET /modernization/proof":                        {200, withDropped(proofAnswer, "key", groups)},
		"GET /modernization/proof/steps/unit/differences": {200, differences},
		"PUT /proof-set/baseline":                         {200, withDropped(baselineAnswer, "step", groups)},
	})
	run := func(args ...string) string {
		t.Helper()
		out, _, err := s.run(t, "", append(args, "--release-id", "12")...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	baseline := []string{"baseline", "--commit", rvFull, "--dry-run"}

	wantText(t, run("proof"), lines)
	wantText(t, run(baseline...), lines)
	wantText(t, run("proof", "--step", "unit"),
		"  missing: Fax sends: accepted by the drop decision: SR-12, Epic 640; SR-13, Epic 641\n")

	for _, dry := range []string{"true", "false"} {
		var data map[string]any
		body := `{"dry_run":` + dry + `,"proof_set":{"number":1},"run":{"sha":"abc"},"steps":[{"step":"unit",` + groups + `,"counts":{"passed":1},"comparison":{"against":"def","red":0,"missing":3}}]}`
		if err := json.Unmarshal([]byte(body), &data); err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		writeStepRecord(&out, data, 12, nil)
		wantText(t, out.String(), lines)
	}

	// --json gives the answer as it came.
	wantText(t, run("proof", "--json"), `"dropped"`, `"SR-13"`)

	// No such test, and an older server, which gives no field.
	s.answers["GET /modernization/proof"] = psAnswer{200, withDropped(proofAnswer, "key", `"dropped":{"tests":0,"groups":[]}`)}
	none := run("proof")
	s.answers["GET /modernization/proof"] = psAnswer{200, proofAnswer}
	if older := run("proof"); older != none || strings.Contains(older, "drop") {
		t.Fatalf("an answer without the field prints\n%s\nand one with no test\n%s", older, none)
	}
}

func TestModernizationBaselineSaysWhatADropWouldAccept(t *testing.T) {
	s := newPSServer(t, map[string]psAnswer{})
	dry := func(named string) string {
		t.Helper()
		answer := baselineAnswer
		if named != "" {
			answer = withDropped(baselineAnswer, "step", `"named_for_dropped":[`+named+`]`)
		}
		s.answers["PUT /proof-set/baseline"] = psAnswer{200, answer}
		out, _, err := s.run(t, "", "baseline", "--release-id", "12", "--commit", rvFull, "--dry-run")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	text := func(numbers, requirements, first string) string {
		return `{"text":"Fax ",` + numbers + `,"requirements":[` + requirements + `],"retired_first":[` + first + `]}`
	}

	wantText(t, dry(text(`"tests":3,"accepted":2,"asked":1`, droppedOne, droppedOne)),
		`  Tests that start with "Fax " and are named for SR-12, which is decided as drop: 3. `+
			`When an Epic that retires SR-12 is done and they are missing, nobody is asked for 2 of them. `+
			"A person is still asked for 1, because it is also named for something that stays.\n")

	// Another text names SR-13, so its Epic is needed too.
	wantText(t, dry(text(`"tests":5,"accepted":3,"asked":2`, droppedOne, droppedOne+","+droppedTwo)),
		"are named for SR-12, which is decided as drop: 5. ",
		"When the Epics that retire SR-12 and SR-13 are done and they are missing, nobody is asked for 3 of them. ",
		"A person is still asked for 2, because they are also named for something that stays.\n")

	all := dry(text(`"tests":2,"accepted":2,"asked":0`, droppedOne+","+droppedTwo, droppedOne+","+droppedTwo))
	wantText(t, all, "are named for SR-12 and SR-13, which are decided as drop: 2. ", "nobody is asked for 2 of them.\n")
	wantNoText(t, all, "still asked")

	none := dry(text(`"tests":2,"accepted":0,"asked":2`, droppedOne, ""))
	wantText(t, none, "decided as drop: 2. A person is still asked for 2,")
	wantNoText(t, none, "nobody is asked")

	wantText(t, dry(text(`"tests":0,"accepted":0,"asked":0`, droppedOne, "")), "which is decided as drop: 0.\n")
	wantNoText(t, dry(""), "decided as drop")
}

func TestProofSetHelpExplainsDroppedTests(t *testing.T) {
	s := newPSServer(t, map[string]psAnswer{})
	help := func(args ...string) string {
		out, _, _ := s.run(t, "", append(args, "--help")...)
		return strings.Join(strings.Fields(out), " ")
	}
	set := help("proof-set", "set")
	wantText(t, set, `{"requirements": ["SR-40"], "tests": "Fax "}`, "decided as drop", "it changes no level of proof")
	wantNoText(t, set, "it changes no status")
	wantText(t, help("proof"), "the drop decision")
	wantText(t, help("except"), "unless a drop decision accepts")
}
