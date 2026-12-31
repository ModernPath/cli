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
		"rdd-modernize", "rdd-proof-set", "rdd-constraint", "rdd-pr-review",
	} {
		wantLink := "[" + skill + "](rdd/skills/" + skill + "/SKILL.md)"
		if !strings.Contains(ref, wantLink) {
			t.Errorf("rendered CLI reference missing clickable link %s", wantLink)
		}
	}
}

// SR-5463 (criterion a90ffaf9): one row leads from the skill to every command of
// a Proof Set, and each command and flag it names exists.
// TestCase 8c9fa5a5-b988-41a6-9972-71a5fb4a6583
func TestReferenceProofSetRow(t *testing.T) {
	var rows []string
	for _, line := range strings.Split(renderCLIReference(rootCmd), "\n") {
		if strings.HasPrefix(line, "| Proof Set |") {
			rows = append(rows, line)
		}
	}
	if len(rows) != 1 {
		t.Fatalf("the reference has %d rows Proof Set, want 1", len(rows))
	}
	row := rows[0]
	if !strings.Contains(row, "[rdd-proof-set](rdd/skills/rdd-proof-set/SKILL.md)") {
		t.Error("the row Proof Set does not lead to the skill")
	}
	named := map[string]bool{}
	for _, match := range regexp.MustCompile("`modernization ([^`]+)`").FindAllStringSubmatch(row, -1) {
		words := strings.Fields(match[1])
		command, rest, err := rootCmd.Find(append([]string{"modernization"}, words...))
		if err != nil || command.Name() == "modernization" {
			t.Errorf("the row names %q, which this binary lacks", match[0])
			continue
		}
		name := strings.TrimPrefix(command.CommandPath(), "modernpath modernization ")
		named[name] = true
		for _, word := range rest {
			flag, isFlag := strings.CutPrefix(strings.TrimRight(word, ",.;"), "--")
			if !isFlag {
				continue
			}
			if command.Flags().Lookup(flag) == nil {
				t.Errorf("the row names --%s of %s, which it lacks", flag, name)
			}
			named[name+" --"+flag] = true
		}
	}
	for _, want := range []string{
		"proof-set set", "proof-set set --dry-run", "proof-set show", "proof-set copy", "proof-set copy --dry-run",
		"proof-set delete", "proof-set delete --dry-run", "record", "record --dry-run", "baseline", "baseline --dry-run",
		"baseline --words", "baseline --digest", "proof", "proof --step", "proof --save-to", "proof --all",
		"except", "except --dry-run", "golden", "golden --dry-run",
		"proof --files", "remove-files", "remove-files --dry-run",
	} {
		if !named[want] {
			t.Errorf("the row Proof Set does not name %q", want)
		}
	}
}
