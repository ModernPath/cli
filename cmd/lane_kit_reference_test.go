package cmd

import (
	"regexp"
	"strings"
	"testing"
)

// SR-5189 (1ac77f6e)
func TestLaneKitReference(t *testing.T) {
	ref := renderCLIReference(rootCmd)
	retired := regexp.MustCompile(`PROCESS\.md|\brdd-(discover|plan|cold-review|entry-review|build|verify|completion-review|deliver|triage|audit)\b`)
	if m := retired.FindString(ref); m != "" {
		t.Errorf("rendered CLI reference still cites retired %q", m)
	}
	if !strings.Contains(ref, ".modernpath/rdd/AGENTS.md") {
		t.Error("rendered CLI reference must point to .modernpath/rdd/AGENTS.md")
	}
	if !strings.Contains(ref, "roadmap open-for-change") {
		t.Error("rendered CLI reference must document roadmap open-for-change")
	}
	for _, skill := range []string{
		"rdd-start", "rdd-small-change", "rdd-epic-plan", "rdd-epic-build",
		"rdd-epic-complete", "rdd-autopilot", "rdd-reverse-engineer",
		"rdd-reverse-engineer-verify", "rdd-reverse-engineer-accept",
		"rdd-modernize", "rdd-constraint", "rdd-pr-review",
	} {
		wantLink := "[" + skill + "](rdd/skills/" + skill + "/SKILL.md)"
		if !strings.Contains(ref, wantLink) {
			t.Errorf("rendered CLI reference missing clickable link %s", wantLink)
		}
	}
}
