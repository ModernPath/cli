package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Installed guidance records requirements directly and keeps coverage descriptive.
func TestReverseEngineerSkillCarriesCurrentCoverageAndAuthorityRules(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	skill := installedReverseEngineeringInstructions(t, root)
	for _, marker := range []string{
		"Record requirements, source-file references",
		"New requirements start PROPOSED",
		"Do not hash files, capture source snapshots",
		"source changes do not invalidate recorded requirements or Traces",
		"Missing tests do not block recording",
		"Local working-set files may hold store projections and development inputs",
		"Read the System's list of contexts before recording",
		"add a new context only when none fits",
		"Regroup an existing requirement through its supported update",
		"PROPOSED for new requirements",
	} {
		if !strings.Contains(skill, marker) {
			t.Errorf("installed reverse-engineering guidance is missing actionable rule %q", marker)
		}
	}
}

func TestInstalledCoverageReferenceDefinesInventoryAndCompletionChecks(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".claude", "skills", "rdd-reverse-engineer", "references", "coverage.md")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	coverage := strings.Join(strings.Fields(string(body)), " ")
	for _, marker := range []string{
		"Counts need an explicit denominator",
		"Coverage is descriptive.",
		"do not block recording grounded requirements and traces.",
		"Do not create a run, frozen inventory, hash, source-capture requirement or passing coverage threshold.",
	} {
		if !strings.Contains(coverage, marker) {
			t.Errorf("installed coverage reference is missing actionable check %q", marker)
		}
	}
}

// Epic 340 (G1), test case e1a8ea3a: the installed reverse-engineering
// procedure, with the references it links, tells the agent to read the
// System's list of contexts before recording and to record every requirement
// in a context from it. The check runs this test by its name.
func TestG1FlowSkillRecordsInTheListOfContexts(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	skill := installedReverseEngineeringInstructions(t, root)
	for _, phrase := range []string{
		"Read the System's list of contexts before recording",
		"add a new context only when none fits",
	} {
		if !strings.Contains(skill, phrase) {
			t.Errorf("installed reverse-engineering procedure is missing %q", phrase)
		}
	}
}

// Epic 340 (G1), test case b71f8e62: the installed reverse-engineering
// procedure regroups a recorded requirement with a requirement update. The
// check runs this test by its name.
func TestG1RegroupSkillRegroupsWithARequirementUpdate(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	skill := installedReverseEngineeringInstructions(t, root)
	if phrase := "Regroup an existing requirement through its supported update"; !strings.Contains(skill, phrase) {
		t.Errorf("installed reverse-engineering procedure is missing %q", phrase)
	}
}

// Epic 341 (G3), test case 150d7fb9 (TC-G3-13): the installed
// reverse-engineering procedure, with the references it links, tells the agent
// to record what each requirement has, decided from the code it read, says what
// each value means and that a requirement recorded earlier gets it from a
// reference entry. The text and the phrases are compared with g3Plain.
func TestG3_150d7fb9_InstalledSkillRecordsWhatEachRequirementHas(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	skill := g3Plain(installedReverseEngineeringInstructions(t, root))
	for _, phrase := range []string{
		"Decide from the code you read (not file names alone)",
		"an interface when behavior is seen in requests/responses, messages, or jobs at the system boundary",
		"stored data when it creates, changes, or deletes data the system keeps",
		"a screen when a person sees or uses it on a screen",
		"none of these, an empty list",
		"reference entry (kind, id, what_it_has)",
		"Leave what_it_has out only when the read code does not say",
	} {
		if !strings.Contains(skill, g3Plain(phrase)) {
			t.Errorf("installed reverse-engineering procedure is missing %q", phrase)
		}
	}
}
