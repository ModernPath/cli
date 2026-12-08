package kit

import (
	"strings"
	"testing"
)

// Epic 390 (D5), test case TC-D5-4: PROCESS.md, which the kit embeds, says what
// a historical result carries once a capture test case's entry names no
// criterion. The sentence is read with the whitespace folded and the code marks
// stripped, so it may wrap or mark its words.
func TestProcessHistoryResultSentence(t *testing.T) {
	modernize := strings.Join(strings.Fields(strings.ReplaceAll(speedRuleText(t, "assets/rdd/skills/rdd-modernize/SKILL.md"), "`", "")), " ")
	build := strings.Join(strings.Fields(strings.ReplaceAll(speedRuleText(t, "assets/rdd/skills/rdd-epic-build/SKILL.md"), "`", "")), " ")

	for _, sentence := range []struct{ where, text, want string }{
		{"rdd-modernize", modernize,
			"Each historical result has a TestCase Trace and the criterion Traces its entry names; a capture test case's result names none."},
		{"rdd-modernize", modernize,
			"Runs have no pre-registration or finalization lifecycle."},
		{"rdd-modernize", modernize,
			"Historical capture runs and modernization captures (modernization record) are separate history and never replace current criterion proof"},
		{"rdd-epic-build", build,
			"evidence record, or epics build record <id> --file <handoff>"},
	} {
		t.Run(sentence.where+": "+sentence.want, func(t *testing.T) {
			if !strings.Contains(sentence.text, sentence.want) {
				t.Errorf("%s is missing the sentence %q", sentence.where, sentence.want)
			}
		})
	}
}
