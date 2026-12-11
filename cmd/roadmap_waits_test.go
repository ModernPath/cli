package cmd

// Epic 546, the requirement "roadmap show and roadmap proof print what an
// Initiative waits for and name its acceptance tester".
//
// Test case TC-YMA-S5 (cb16844c-0b17-4e28-a8d6-2164730a74bd), criterion
// 9fd0471d: roadmap show and roadmap proof print an Initiative's waits in one
// way: a line for each item of planning_waits, then one for each item of
// waiting_for, each step in the Initiative page's words, Plan being prepared
// and Defect: waits for a fix included; roadmap proof prints them after its
// Done when lines when the proof route answers with waiting_for, and only from
// an answer with no waiting_for does it print the waits it builds from
// done_when. Under a planned or active Release an acceptance item of turn
// person ends with "<name> (acceptance tester)" in place of "A person on the
// team" while acceptance_tester has a name.
//
// Test case TC-YMA-S6 (05f67506-bd1a-4c2c-a999-31d178209927), criterion
// 9fd0471d: the help of both commands and their sections of the CLI guide and
// its kit copy say so, the one way included: roadmap show's planning lines
// before the lines of its unfinished work, roadmap proof printing the same
// lines in the same way, after its Done when items (implementation review 1,
// finding M2).
//
// Before Epic 546 the commands print the codes plan_being_prepared and
// difference_defect, name no tester and roadmap proof rebuilds its waits from
// done_when, so these assertions fail on the printed lines.

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

const ymaInitiative = "99999999-9999-4999-8999-999999999999"

// The waits of one replacing Initiative, as the Initiative read gives them.
const ymaPlanningWaits = `[
  {"kind":"selection","id":"` + ymaInitiative + `","step":"selection_undecided","turn":"team","count":2},
  {"kind":"agreement","id":"` + ymaInitiative + `","step":"agreement_not_agreed","turn":"person","person":{"id":7,"name":"Bea Owner"},"all_decided":false}]`

const ymaWaitingFor = `[
  {"kind":"epic","id":61,"display_ref":null,"system_id":1,"title":"Invoice engine","step":"plan_being_prepared","turn":"team","member_epic":null},
  {"kind":"epic","id":62,"display_ref":null,"system_id":1,"title":"Invoice screens","step":"plan_approval","turn":"person","member_epic":null},
  {"kind":"acceptance","id":null,"display_ref":null,"system_id":1,"title":"Billing modernization","step":"acceptance_not_started","turn":"person","member_epic":null},
  {"kind":"difference","id":"e9e9e9e9-9999-4999-8999-999999999999","display_ref":"Gap 9","system_id":1,"title":"Archive writes a column","step":"difference_defect","turn":"team","member_epic":null},
  {"kind":"difference","id":"e7e7e7e7-7777-4777-8777-777777777777","display_ref":"Gap 7","system_id":1,"title":"Retries stop after three","step":"difference_open","turn":"team","member_epic":null}]`

// The waits both commands print for it, in this order, with the tester named.
var ymaWaitLines = []string{
	"Waits for 2 legacy requirements undecided: Decide them on the Selection tab, The team",
	"Waits for the agreement of Now: Not agreed yet, Bea Owner (business owner)",
	"Waits for Invoice engine: Plan being prepared, The team",
	"Waits for Invoice screens: Plan waiting for approval, A person on the team",
	"Waits for Acceptance for Billing modernization: Acceptance test not started, Tess Tester (acceptance tester)",
	"Waits for Gap 9 Archive writes a column: Defect: waits for a fix, The team",
	"Waits for Gap 7 Retries stop after three: Open difference: fix it or accept it by name, The team",
}

func ymaInitiativeJSON(id, text string, tester string) string {
	return `{"id":"` + id + `","text":"` + text + `","horizon":"now","context":"BILL","new_context":false,"work_kind":"replaces_legacy","release_id":21,"epic_ids":[61,62],
   "done":false,"acceptance_tester":` + tester + `,
   "done_when":[{"key":"work_complete","met":false,"counts":{"epic":{"done":0,"counting":2},"user_requirement":{"done":0,"counting":0},"system_requirement":{"done":0,"counting":0}}},
     {"key":"acceptance","met":false,"step":"acceptance_not_started","release":{"id":21,"name":"Billing modernization"},"report_id":null},
     {"key":"differences_resolved","met":false,"open":2}],
   "planning_waits":` + ymaPlanningWaits + `,
   "waiting_for":` + ymaWaitingFor + `}`
}

const ymaTess = `{"id":9,"name":"Tess Tester"}`

// A planned Release, a closed one and no Release, each with such an Initiative.
func ymaRoadmapReply() string {
	return `{"data":{"system_id":1,"plan_state":"never_agreed","contexts":[{"code":"BILL","name":"Billing"}],
"releases":[
 {"id":21,"name":"Billing modernization","status":"planned","deadline":"2027-03-31","initiatives":[` +
		ymaInitiativeJSON(ymaInitiative, "Replace invoicing", ymaTess) + `,` +
		ymaInitiativeJSON("aaaaaaaa-1111-4111-8111-111111111111", "Tester with no name", `{"id":9,"name":null}`) + `,` +
		ymaInitiativeJSON("aaaaaaaa-2222-4222-8222-222222222222", "No tester", `null`) + `]},
 {"id":22,"name":"Old billing","status":"released","deadline":"2026-06-30","initiatives":[` +
		ymaInitiativeJSON("aaaaaaaa-3333-4333-8333-333333333333", "Closed one", ymaTess) + `]}],
"no_release":{"now":[` + ymaInitiativeJSON("aaaaaaaa-4444-4444-8444-444444444444", "Loose one", ymaTess) + `],"next":[],"later":[]}}}`
}

var ymaTitles = []string{"Replace invoicing", "Tester with no name", "No tester", "Closed one", "Loose one"}

// The proof route's answer for the same Initiative, with or without the waits.
func ymaProofEntry(status string, waits bool) string {
	entry := strings.Replace(d3ProofEntry, `"release":{"id":21,"name":"Billing modernization","reference_revision":`,
		`"release":{"id":21,"name":"Billing modernization","status":"`+status+`","reference_revision":`, 1)
	if !waits {
		return entry
	}
	return strings.Replace(entry, `"open_differences":1,`, `"open_differences":1,
 "acceptance_tester":`+ymaTess+`,
 "planning_waits":`+ymaPlanningWaits+`,
 "waiting_for":`+ymaWaitingFor+`,`, 1)
}

// ymaWaits are the "Waits for" lines of text, trimmed, in their order.
func ymaWaits(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "Waits for ") {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func ymaSame(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s prints\n  %s\nwant\n  %s", what, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestYMA_S5_cb16844c_ShowPrintsTheWaitsAndNamesTheTesterUnderAPlannedOrActiveRelease(t *testing.T) {
	server, _ := roadmapServer(t, http.StatusOK, ymaRoadmapReply())
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "show")
	if err != nil {
		t.Fatalf("roadmap show: %v\n%s", err, out)
	}
	blocks := roadmapBlocks(out, ymaTitles)

	ymaSame(t, "roadmap show under a planned Release", ymaWaits(blocks["Replace invoicing"]), ymaWaitLines)

	// No name for the tester, no tester, a closed Release or none: the turn's words.
	team := strings.Replace(ymaWaitLines[4], "Tess Tester (acceptance tester)", "A person on the team", 1)
	for _, title := range []string{"Tester with no name", "No tester", "Closed one"} {
		want := append(append(append([]string{}, ymaWaitLines[:4]...), team), ymaWaitLines[5:]...)
		ymaSame(t, "roadmap show for "+title, ymaWaits(blocks[title]), want)
	}
	loose := ymaWaits(blocks["Loose one"])
	if len(loose) != len(ymaWaitLines) || loose[4] != "Waits for Acceptance for Billing modernization: Acceptance test not started, A person on the team" {
		t.Errorf("with no Release the tester is not named: %q", loose)
	}

	for _, code := range []string{"plan_being_prepared", "difference_defect"} {
		if strings.Contains(out, code) {
			t.Errorf("roadmap show prints the code %q instead of its words:\n%s", code, out)
		}
	}
}

func TestYMA_S5_cb16844c_ShowNamesNoTesterForATurnOfTheTeam(t *testing.T) {
	reply := strings.Replace(ymaRoadmapReply(),
		`"title":"Billing modernization","step":"acceptance_not_started","turn":"person"`,
		`"title":"Billing modernization","step":"acceptance_waits_for_requirements","turn":"team"`, -1)
	server, _ := roadmapServer(t, http.StatusOK, reply)
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "show")
	if err != nil {
		t.Fatalf("roadmap show: %v\n%s", err, out)
	}
	line := roadmapLineWith(roadmapBlocks(out, ymaTitles)["Replace invoicing"], "Acceptance for")
	requireRoadmapMatch(t, "the acceptance line while it waits for requirements", line,
		`Waits for Acceptance for Billing modernization: Waits for the requirements that modernize its kept and changed requirements, The team$`)
}

func TestYMA_S5_cb16844c_ProofPrintsTheSameWaitsAfterItsDoneWhenLines(t *testing.T) {
	for _, status := range []string{"active", "planned"} {
		server, _ := d2ProofServer(t, http.StatusOK, ymaProofEntry(status, true))
		cobraWorkspace(t, server, 1)
		out, err := runRoot(t, "roadmap", "proof", "--initiative", d2ProofInitiative)
		if err != nil {
			t.Fatalf("roadmap proof: %v\n%s", err, out)
		}
		ymaSame(t, "roadmap proof under a "+status+" Release", ymaWaits(out), ymaWaitLines)

		// After the Done when lines, before the acceptance block.
		lines := strings.Split(out, "\n")
		lastDone, firstWait, acceptance := -1, -1, -1
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "No open difference:") {
				lastDone = i
			}
			if firstWait < 0 && strings.HasPrefix(trimmed, "Waits for ") {
				firstWait = i
			}
			if strings.HasPrefix(line, "Acceptance for Billing modernization:") {
				acceptance = i
			}
		}
		if !(lastDone >= 0 && lastDone < firstWait && firstWait < acceptance) {
			t.Errorf("the waits do not follow the Done when lines (%d, %d, %d):\n%s", lastDone, firstWait, acceptance, out)
		}
		for _, code := range []string{"plan_being_prepared", "difference_defect"} {
			if strings.Contains(out, code) {
				t.Errorf("roadmap proof prints the code %q:\n%s", code, out)
			}
		}
	}

	// Under a closed Release the tester is not named.
	server, _ := d2ProofServer(t, http.StatusOK, ymaProofEntry("released", true))
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "proof", "--initiative", d2ProofInitiative)
	if err != nil {
		t.Fatalf("roadmap proof: %v\n%s", err, out)
	}
	if waits := ymaWaits(out); len(waits) != len(ymaWaitLines) || !strings.HasSuffix(waits[4], ": Acceptance test not started, A person on the team") {
		t.Errorf("under a closed Release roadmap proof names the tester: %q", waits)
	}
}

func TestYMA_S5_cb16844c_ProofOfAnOlderServerBuildsItsWaitsFromDoneWhen(t *testing.T) {
	// No waiting_for in the answer: the lines it printed before, the tester not named.
	server, _ := d2ProofServer(t, http.StatusOK, strings.Replace(ymaProofEntry("active", false), `"open_differences":1,`,
		`"open_differences":1,"acceptance_tester":`+ymaTess+`,`, 1))
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "proof", "--initiative", d2ProofInitiative)
	if err != nil {
		t.Fatalf("roadmap proof: %v\n%s", err, out)
	}
	ymaSame(t, "roadmap proof of an answer with no waiting_for", ymaWaits(out), []string{
		"Waits for Acceptance for Billing modernization: Acceptance test in progress, A person on the team",
		"Waits for Gap 7 Retries stop after three: Open difference: fix it or accept it by name, The team",
	})

	// An answer whose waiting_for is empty prints no waits, whatever done_when says.
	server, _ = d2ProofServer(t, http.StatusOK, strings.Replace(ymaProofEntry("active", false), `"open_differences":1,`,
		`"open_differences":1,"waiting_for":[],"planning_waits":[],`, 1))
	cobraWorkspace(t, server, 1)
	out, err = runRoot(t, "roadmap", "proof", "--initiative", d2ProofInitiative)
	if err != nil {
		t.Fatalf("roadmap proof: %v\n%s", err, out)
	}
	if waits := ymaWaits(out); len(waits) != 0 {
		t.Errorf("an answer with an empty waiting_for prints %q", waits)
	}
}

// ymaSentences are what the help of both commands and their guide sections say.
var ymaSentences = []*regexp.Regexp{
	regexp.MustCompile(`Plan\s+being\s+prepared`),
	regexp.MustCompile(`Defect:\s+waits\s+for\s+a\s+fix`),
	regexp.MustCompile(`\(acceptance\s+tester\)`),
	regexp.MustCompile(`planned\s+or\s+active\s+Release`),
}

// ymaShowOneWay is what roadmap show's help and its guide section say of the
// one way the waits print: the planning lines come before the lines of the
// unfinished work, and roadmap proof prints the same lines in the same way.
var ymaShowOneWay = []string{
	"before those lines, an initiative that replaces part of the legacy system and is not done has a line for the agreement of now",
	"roadmap proof prints the same lines in the same way",
}

// roadmap proof's help and its guide section say it prints the waits after its
// Done when items, as roadmap show prints them: the planning lines, then the
// items it waits for.
const (
	ymaProofDoneWhen = "done when items with where each stands"
	ymaProofOneWay   = "and what it waits for, printed as roadmap show prints it: a line for each of its planning steps, then one for each item it waits for"
)

// ymaSaysOneWay checks text, matched by h5bPlain, against what the help and the
// guide section of command say of the one way the waits print.
func ymaSaysOneWay(t *testing.T, what, command, text string) {
	t.Helper()
	plain := h5bPlain(text)
	if command == "show" {
		for _, phrase := range ymaShowOneWay {
			if !strings.Contains(plain, phrase) {
				t.Errorf("%s does not say %q", what, phrase)
			}
		}
		return
	}
	doneWhen, oneWay := strings.Index(plain, ymaProofDoneWhen), strings.Index(plain, ymaProofOneWay)
	switch {
	case oneWay < 0:
		t.Errorf("%s does not say %q", what, ymaProofOneWay)
	case doneWhen < 0 || doneWhen > oneWay:
		t.Errorf("%s does not say the waits print after the %q", what, ymaProofDoneWhen)
	}
}

func ymaGuideSection(t *testing.T, guide, heading string) string {
	t.Helper()
	start := strings.Index(guide, "\n### "+heading+"\n")
	if start < 0 {
		t.Fatalf("the guide has no section %q", heading)
	}
	rest := guide[start+1:]
	if end := strings.Index(rest[4:], "\n### "); end >= 0 {
		return rest[:end+4]
	}
	return rest
}

func TestYMA_S6_05f67506_TheHelpAndTheGuideSayHowTheWaitsPrint(t *testing.T) {
	for _, command := range []string{"show", "proof"} {
		out, err := runRoot(t, "roadmap", command, "--help")
		if err != nil {
			t.Fatalf("roadmap %s --help: %v", command, err)
		}
		for _, sentence := range ymaSentences {
			if !sentence.MatchString(out) {
				t.Errorf("roadmap %s --help does not say %s", command, sentence)
			}
		}
		ymaSaysOneWay(t, "roadmap "+command+" --help", command, out)
	}
	proofHelp, _ := runRoot(t, "roadmap", "proof", "--help")
	if !regexp.MustCompile(`only\s+from\s+an\s+answer\s+with\s+no\s+waiting_for`).MatchString(proofHelp) {
		t.Errorf("roadmap proof --help does not say it builds its waits only from an answer with no waiting_for")
	}

	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		raw, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; the core image tests the module
		// alone. Its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		guide := string(raw)
		for _, s := range []struct{ heading, command string }{
			{"Read the Roadmap and apply a Roadmap plan", "show"},
			{"Read the proof of an Initiative", "proof"},
		} {
			section := ymaGuideSection(t, guide, s.heading)
			for _, sentence := range ymaSentences {
				if !sentence.MatchString(section) {
					t.Errorf("%s, %q, does not say %s", path, s.heading, sentence)
				}
			}
			ymaSaysOneWay(t, path+", "+s.heading, s.command, section)
		}
		proof := ymaGuideSection(t, guide, "Read the proof of an Initiative")
		if !regexp.MustCompile(`only\s+from\s+an\s+answer\s+with\s+no\s+` + "`?" + `waiting_for`).MatchString(proof) {
			t.Errorf("%s does not say roadmap proof builds its waits only from an answer with no waiting_for", path)
		}
	}
}

// Epic 580, the requirement "roadmap show's help and the CLI guide put the
// reference revision lines before the work on Epics".
//
// Test case TC-RO-K1 (17937cf3-705a-4955-9d04-503915e704e9), criterion
// 5d7309e2: roadmap show's help, the CLI reference that modernpath install
// renders (as rendered, and the workspace's .modernpath/cli-reference.md where
// the module is checked out in it), and the roadmap show section of
// modernpath-core/docs/cli.md and of the kit's copy say that, under an
// Initiative that is not done, its Reference revision lines come after the
// lines of its planning steps and before the lines of its linked work. The
// sentence states the product owner's full rule (his decision of 8 Dec 2026:
// before every other line, the acceptance and open-difference lines included)
// and keeps the rest of the proof lines after the acceptance and the open
// differences. The guide no longer says the proof items all come after the
// acceptance and the open differences. Before Epic 580 none of them says it,
// so the test fails on the sentence.

// roReferenceRevisionOrder is the sentence each of them says.
const roReferenceRevisionOrder = "Under an Initiative that is not done, its Reference revision lines " +
	"(Record the legacy test results, then Set the Release's reference revision) come after the lines " +
	"of its planning steps and before every other line of what it waits for, the lines of its linked " +
	"work and its acceptance and open-difference lines included; its other proof lines come after its " +
	"acceptance and open-difference lines."

// roOldOrder is what the guide said before Epic 580 of every proof item.
const roOldOrder = "waiting_for adds the proof items after the acceptance and the open differences"

// 17937cf3-705a-4955-9d04-503915e704e9
func TestRO_K1_17937cf3_RoadmapShowHelpReferenceAndGuidePutTheReferenceRevisionLinesBeforeTheWork(t *testing.T) {
	help, err := runRoot(t, "roadmap", "show", "--help")
	if err != nil {
		t.Fatalf("roadmap show --help: %v", err)
	}
	ref := renderCLIReference(rootCmd)
	docs := map[string]string{
		"roadmap show --help":                      help,
		"the CLI reference's roadmap show section": referenceSection(t, ref, "modernpath roadmap show"),
	}
	// The reference install wrote: the workspace's copy, where the module is checked out in it.
	if installed, err := os.ReadFile("../../../../.modernpath/cli-reference.md"); err == nil {
		docs["the roadmap show section of .modernpath/cli-reference.md"] = referenceSection(t, string(installed), "modernpath roadmap show")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		raw, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; the core image tests the module
		// alone. Its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		section := d2GuideSection(string(raw), "roadmap show")
		if section == "" {
			t.Fatalf("%s has no section that documents roadmap show", path)
		}
		docs["the roadmap show section of "+path] = section
		if strings.Contains(h5bPlain(section), roOldOrder) {
			t.Errorf("the roadmap show section of %s still says %q", path, roOldOrder)
		}
	}
	want := h5bPlain(roReferenceRevisionOrder)
	for name, text := range docs {
		if !strings.Contains(h5bPlain(text), want) {
			t.Errorf("%s does not say %q", name, roReferenceRevisionOrder)
		}
	}
}
