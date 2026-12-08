package kit

import (
	"strings"
	"testing"
)

// Epic 332 (B3), test case 2994750d (TC-B3-23): the delivery process text the
// CLI installs says what an Initiative's selection is, how an agent decides a
// selection at volume, and that the business owner's agreement of the Now
// plan is the human stop for a selection. Each sentence is asserted whole,
// with the whitespace folded and code marks (backticks) removed, so it may
// wrap or mark its command names in the Markdown source.
func TestSelectionProcessText(t *testing.T) {
	modernize := strings.ReplaceAll(speedRuleText(t, "assets/rdd/skills/rdd-modernize/SKILL.md"), "`", "")
	for _, sentence := range []struct{ name, text string }{
		{"B3 2994750d the selection",
			"An Initiative that replaces part of the legacy system has a selection: keep, change and drop rows, a reason on each drop, and one row per legacy requirement for each System."},
		{"B3 2994750d an agent decides a selection at volume",
			"An agent may propose a selection at volume, including a selection that has no Epic"},
		{"B3 2994750d the human stop for a selection",
			"Stop where the business owner agrees the selection: the agent never agrees it. The business owner agrees it with the Now plan on the Roadmap."},
	} {
		t.Run(sentence.name, func(t *testing.T) {
			if !strings.Contains(modernize, sentence.text) {
				t.Errorf("rdd-modernize is missing the sentence %q", sentence.text)
			}
		})
	}
	for _, action := range []string{"read the context's selection", "propose each keep/change/drop outcome with its reason", "summarize it for the human", "preview the proposed application", "apply only their decision with agent attribution and read back the result"} {
		if !strings.Contains(modernize, action) {
			t.Errorf("rdd-modernize is missing selection action %q", action)
		}
	}
}
