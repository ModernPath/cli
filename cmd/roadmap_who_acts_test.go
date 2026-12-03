package cmd

// Small change of 2 Dec 2026 (who acts next knows the constraint review and
// the requirement lock), on Epic 546's requirement "roadmap show and roadmap
// proof print what an Initiative waits for": roadmap show, with and without
// --readiness, prints the two constraint review steps in the Initiative
// page's words, names the person a waiting item carries in place of its
// turn's words, and its help and both guide copies say so. A guard checks that
// with --readiness the count of blockers counts the lines it prints, one per
// blocker of the read, as the Release page and the close page count them.
//
// Before the change the command prints the codes constraint_review_not_recorded
// and link_states_waiting, and "A person on the team" or "The team" where a
// holder is named, so these assertions fail on the printed lines.

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const waWaitingFor = `[
  {"kind":"epic","id":71,"display_ref":null,"system_id":1,"title":"Quote command","step":"constraint_review_not_recorded","turn":"team","member_epic":null},
  {"kind":"epic","id":72,"display_ref":null,"system_id":1,"title":"Rounding","step":"link_states_waiting","turn":"person","member_epic":null},
  {"kind":"epic","id":73,"display_ref":null,"system_id":1,"title":"VAT rate","step":"plan_approval","turn":"person","member_epic":null,"person":{"id":4,"name":"Lea Holder"}},
  {"kind":"user_requirement","id":"u-9","display_ref":"UR-9","system_id":1,"title":"Customers see quotes","step":"plan_approval","turn":"person","member_epic":{"id":73,"title":"VAT rate"},"person":{"id":4,"name":"Lea Holder"}},
  {"kind":"epic","id":74,"display_ref":null,"system_id":1,"title":"Quote screens","step":"building","turn":"team","member_epic":null,"person":{"id":5,"name":"Ola Builder"}},
  {"kind":"epic","id":75,"display_ref":null,"system_id":1,"title":"Quote export","step":"building","turn":"team","member_epic":null},
  {"kind":"epic","id":76,"display_ref":null,"system_id":1,"title":"Quote history","step":"plan_approval","turn":"person","member_epic":null},
  {"kind":"epic","id":77,"display_ref":null,"system_id":1,"title":"Quote audit","step":"plan_approval","turn":"person","member_epic":null,"person":{"id":6,"name":null}}]`

var waWaitLines = []string{
	"Waits for Quote command: Constraint review not recorded yet, The team",
	"Waits for Rounding: Link states waiting for approval, A person on the team",
	"Waits for VAT rate: Plan waiting for approval, Lea Holder",
	"Waits for UR-9 Customers see quotes: Plan waiting for approval (Epic VAT rate), Lea Holder",
	"Waits for Quote screens: Being built, Ola Builder",
	"Waits for Quote export: Being built, The team",
	"Waits for Quote history: Plan waiting for approval, A person on the team",
	"Waits for Quote audit: Plan waiting for approval, A person on the team",
}

const waInitiative = `{"id":"88888888-8888-4888-8888-888888888888","text":"Price quotes","horizon":"now","context":"ORD","new_context":false,"work_kind":"new_work","release_id":31,"epic_ids":[71,72,73,74,75,76,77],
   "done":false,
   "done_when":[{"key":"work_complete","met":false,"counts":{"epic":{"done":0,"counting":7},"user_requirement":{"done":0,"counting":1},"system_requirement":{"done":0,"counting":0}}}],
   "planning_waits":[],
   "waiting_for":` + waWaitingFor + `}`

func waRoadmapReply() string {
	spring := strings.Replace(rbReleaseJSON(31, "Spring", "active", "modernization", 41),
		`"initiatives":[]`, `"initiatives":[`+waInitiative+`]`, 1)
	return `{"data":{"system_id":1,"plan_state":"agreed","contexts":[{"code":"ORD","name":"Orders"}],"releases":[` +
		spring + `],"no_release":{"now":[],"next":[],"later":[]}}}`
}

func TestWhoActs_ShowPrintsTheConstraintReviewStepsAndNamesTheHolder(t *testing.T) {
	for _, args := range [][]string{{}, {"--readiness"}} {
		server, _ := rbReadinessServer(t, waRoadmapReply(), nil)
		cobraWorkspace(t, server, 1)
		out, err := runRoot(t, append([]string{"roadmap", "show"}, args...)...)
		if err != nil {
			t.Fatalf("roadmap show %v: %v\n%s", args, err, out)
		}
		ymaSame(t, "roadmap show "+strings.Join(args, " "), ymaWaits(out), waWaitLines)
		for _, code := range []string{"constraint_review_not_recorded", "link_states_waiting"} {
			if strings.Contains(out, code) {
				t.Errorf("roadmap show %v prints the code %q instead of its words:\n%s", args, code, out)
			}
		}
	}
}

// TestWhoActs_Guard_ReadinessCountsTheLinesItPrints is a guard: it passes before the change too.
// The count is the number of blockers the read gives, one line each; the server's read merges
// two Epics refused with the same sentence (release_close_readiness_api_test.exs).
func TestWhoActs_Guard_ReadinessCountsTheLinesItPrints(t *testing.T) {
	held := `{"code":"selection_row_held","message":"The initiative Price quotes has a held decision.","remedy":"Create the next Modernization Release, then Check again.","section":"work","epic_ids":[71,72],"initiative_id":"88888888-8888-4888-8888-888888888888"}`
	locked := `{"code":"requirement_locked","message":"Lea Holder is already working on requirement SR-7-0.","remedy":"Take over the requirement on its page, or ask Lea Holder to finish it.","section":"work","epic_ids":[73],"initiative_id":null}`
	server, _ := rbReadinessServer(t, waRoadmapReply(), map[int]rbAnswer{
		31: {200, `{"data":{"can_close":false,"carries":0,"blockers":[` + held + `,` + locked + `],"initiatives":[]}}`},
	})
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "show", "--readiness")
	if err != nil {
		t.Fatalf("roadmap show --readiness: %v\n%s", err, out)
	}
	block := rbBlock(t, out, "Spring")
	for _, line := range []string{
		"Can close: no · 2 blockers stop the close.",
		"The initiative Price quotes has a held decision. Create the next Modernization Release, then Check again.",
		"Lea Holder is already working on requirement SR-7-0. Take over the requirement on its page, or ask Lea Holder to finish it.",
	} {
		if !strings.Contains(block, line) {
			t.Errorf("the Spring block lacks %q:\n%s", line, block)
		}
	}
	if strings.Count(block, "has a held decision") != 1 {
		t.Errorf("the held decision prints more than once:\n%s", block)
	}
}

// waSentences are what roadmap show's help and its guide section say of the
// two steps and of the person named.
var waSentences = []*regexp.Regexp{
	regexp.MustCompile(`Constraint\s+review\s+not\s+recorded\s+yet`),
	regexp.MustCompile(`Link\s+states\s+waiting\s+for\s+approval`),
	regexp.MustCompile(`names\s+that\s+person\s+in\s+place\s+of\s+the\s+turn`),
	// Review note N6: any member may approve after taking the requirement over.
	regexp.MustCompile(`a\s+member\s+who\s+first\s+takes\s+the\s+requirement\s+over`),
	regexp.MustCompile(`Being\s+built` + "`?" + `,\s+with\s+the\s+name\s+of\s+the\s+one\s+person`),
}

func TestWhoActs_TheHelpAndTheGuideSayTheStepsAndThePerson(t *testing.T) {
	out, err := runRoot(t, "roadmap", "show", "--help")
	if err != nil {
		t.Fatalf("roadmap show --help: %v", err)
	}
	for _, sentence := range waSentences {
		if !sentence.MatchString(out) {
			t.Errorf("roadmap show --help does not say %s", sentence)
		}
	}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		raw, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		section := ymaGuideSection(t, string(raw), "Read the Roadmap and apply a Roadmap plan")
		for _, sentence := range waSentences {
			if !sentence.MatchString(section) {
				t.Errorf("%s does not say %s", path, sentence)
			}
		}
	}
}
