package cmd

// TC-H5B-S10, SR-3 criterion 1 (adfad808)

import (
	"strings"
	"testing"
)

var h5bPlanningPhrases = []string{
	"planning_waits",
	"before those lines, an Initiative that replaces part of the legacy system and is not done has a line for the agreement of Now",
	"with a proposed Epic, under any Release, while the approval gate would refuse that Epic for the agreement",
	"with no Epic yet, in Now under a planned or active Modernization Release, while it is not in the latest agreement or, since it, its context, kind of work or decisions changed or its own or its Release's planning context changed or was opened",
	"a line for its undecided legacy requirements, with a context under a planned or active Modernization Release, while it has no Epic yet or the agreement line shows",
	"its acceptance line appears only once a linked item's own status is in progress, in review or done",
}

// h5bPlain is the text in lower case, with no backticks or line breaks.
func h5bPlain(text string) string {
	text = strings.ReplaceAll(text, "`", "")
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// 25177583-3139-4915-b726-c05181e4e07b
func TestH5B_RoadmapShowReferenceDescribesPlanningAndAcceptance(t *testing.T) {
	plain := h5bPlain(referenceSection(t, renderCLIReference(rootCmd), "modernpath roadmap show"))
	for _, phrase := range h5bPlanningPhrases {
		if !strings.Contains(plain, strings.ToLower(phrase)) {
			t.Errorf("roadmap show reference does not say %q", phrase)
		}
	}
}
