package cmd

import (
	"os"
	"strings"
	"testing"
)

// Epic 637 (SR-5465, criterion b9013075): the refusal glossary names the
// open-proposal gate blocker and the in-lock refusal at approval, and the
// changelog says approval with an open proposal now answers epic_gate_blocked.
func TestEpic637GlossaryAndChangelogNameTheOpenProposalRefusals_b9013075(t *testing.T) {
	row := func(code string) string {
		for _, line := range strings.Split(referenceLoop, "\n") {
			if strings.HasPrefix(line, "| `"+code+"`") {
				return line
			}
		}
		return ""
	}

	blocker := row("open_standalone_proposal")
	if blocker == "" || !strings.Contains(blocker, "requirements proposal cancel") || !strings.Contains(blocker, "requirements update") {
		t.Fatalf("glossary row for open_standalone_proposal missing or without its resolution: %q", blocker)
	}

	conflict := row("proposal_conflict")
	if conflict == "" || !strings.Contains(conflict, "approve-implementation") {
		t.Fatalf("glossary row for proposal_conflict at approval missing: %q", conflict)
	}

	changelog, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	// The entry is looked up in the whole changelog: a release cut renames
	// "## Unreleased", and the entry then lives under its version heading.
	found := false
	for _, entry := range strings.Split(string(changelog), "\n- ") {
		if strings.Contains(entry, "open_standalone_proposal") && strings.Contains(entry, "epic_gate_blocked") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("changelog has no entry naming the approval refusal change (open_standalone_proposal, epic_gate_blocked)")
	}
}
