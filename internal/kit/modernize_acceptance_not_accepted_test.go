package kit

import (
	"strings"
	"testing"
)

// Epic 540, test case TC-540-5 (5abb5c39-b62d-43e9-bca6-6012685781e9), the
// requirement "The modernize procedure says when a sign-off leaves an
// Initiative not accepted", criterion 38c5bdf9: the Accept step of
// rdd-modernize says that a sign-off with a Fail, Blocked or Not run on a
// requirement's spec leaves the Initiative not accepted, that it becomes
// accepted only once a new report, opened with a new test, is signed off with
// every requirement passed, and that a Fail raises no second difference while
// one an earlier test raised is open.
//
// The embedded SKILL.md is read as TestModernizeDifferencesAndAcceptanceText
// reads it, the whitespace folded and the code marks stripped, and each
// assertion is a whole sentence of the Accept step. Before the change the step
// holds none of them, so each subtest fails on its assertion.
//
// 5abb5c39-b62d-43e9-bca6-6012685781e9
func TestModernizeAcceptStepSaysWhenASignOffLeavesTheInitiativeNotAccepted(t *testing.T) {
	skill := strings.Join(strings.Fields(strings.ReplaceAll(speedRuleText(t, "assets/rdd/skills/rdd-modernize/SKILL.md"), "`", "")), " ")
	start := strings.Index(skill, "### Accept")
	if start < 0 {
		t.Fatalf("rdd-modernize/SKILL.md has no Accept step")
	}
	accept := skill[start:]
	if end := strings.Index(accept[len("### Accept"):], "### "); end >= 0 {
		accept = accept[:len("### Accept")+end]
	}
	for _, sentence := range []struct{ name, text string }{
		{"TC-540-5 a sign-off with a Fail, Blocked or Not run on a requirement's spec leaves the Initiative not accepted",
			"A sign-off with a Fail, Blocked or Not run on a requirement's spec leaves the Initiative not accepted."},
		{"TC-540-5 it becomes accepted only once a new report, opened with a new test, is signed off with every requirement passed",
			"It becomes accepted only once a new report, opened with a new test, is signed off with every requirement passed."},
		{"TC-540-5 a Fail raises no second difference while one an earlier test raised is open",
			"A Fail raises no second difference while one an earlier test of the same Initiative and Release raised for it is open, deferred or routed."},
	} {
		t.Run(sentence.name, func(t *testing.T) {
			if !strings.Contains(accept, sentence.text) {
				t.Errorf("the Accept step of rdd-modernize/SKILL.md is missing the sentence %q", sentence.text)
			}
		})
	}
}
