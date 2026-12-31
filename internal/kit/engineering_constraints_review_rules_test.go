package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// Epic 437 (SR-4923, criteria 2f0c9c14, a6fde1cd, 00d05306, 7cda81bb; UR-908
// criteria b05600d3, 8b7d8ac1, 5ce76cef): the cold review reads the Active
// Engineering Constraints from the review bundle's `engineering_constraints`
// beside the planning contexts; a finding about one cites it as `EC-<number>`
// with the revision read and says what the change does against it; a finding
// whose only ground is a constraint is recorded with severity `note`, so it is
// information, not a verdict, and blocks no gate (decisions D4 and bffb8deb).
// The skill names the PR-review read as outside this skill, belonging to the
// kit skill rdd-pr-review (Epic 350, SR-4923 revision 2). The rule stands in the rdd-cold-review
// skill, in the reviewer agent definition and in its generated Codex copy,
// in the assets and the installed copies. Phrases are compared on folded text
// with backticks removed, as the plan review method rules are.

// The phrases the plan review checklist in rdd-epic-plan carries.
var engineeringConstraintsReviewPhrases = []string{
	"engineering_constraints",
	"beside the planning contexts",
	"Cite a constraint finding as EC-<number> with the revision read and say what the plan does against it",
	"a finding whose only ground is a constraint is recorded with severity note",
	"information, not a verdict",
	"blocks no gate",
	"belongs to rdd-pr-review and is outside this review",
}

// TestCase a42dbf75-4288-489a-b8bc-ffebeb2563c3
func TestColdReviewSkillReadsAndCitesTheEngineeringConstraints(t *testing.T) {
	phrases := []string{
		"Active Engineering Constraints",
		"constraints review record <id> --file run.json",
		"constraints link approve <id> --file approve.json",
		"link states never block independent review or implementation approval",
	}
	const asset = "assets/rdd/skills/rdd-epic-plan/SKILL.md"
	requireBuildRecordPhrases(t, asset, buildRecordText(t, asset), phrases)

	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md")
	claude := installedKitFile(t, root, ".claude", "skills", "rdd-epic-plan", "SKILL.md")
	if string(canonical) != string(claude) {
		t.Error("rdd-epic-plan: the .claude/skills copy differs from the .modernpath/rdd copy")
	}
	requireBuildRecordPhrases(t, "installed .modernpath/rdd/skills/rdd-epic-plan/SKILL.md", foldBuildRecordText(string(canonical)), phrases)
}

// TestCase a42dbf75-4288-489a-b8bc-ffebeb2563c3
func TestColdReviewerReadsAndCitesTheEngineeringConstraints(t *testing.T) {
	phrases := append([]string{
		"engineering_constraints (the System's and Workspace's Active Engineering Constraints: ref, revision, title, statement, rationale, and verification method) beside the planning contexts",
		"Cite a constraint finding as EC-<number> with the revision read and say what the plan does against it",
	}, engineeringConstraintsReviewPhrases...)
	requireBuildRecordPhrases(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md", buildRecordText(t, "assets/rdd/skills/rdd-epic-plan/SKILL.md"), phrases)

	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".modernpath/rdd/skills/rdd-epic-plan/SKILL.md", ".claude/skills/rdd-epic-plan/SKILL.md"} {
		body, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Errorf("install must write %s: %v", path, err)
			continue
		}
		requireBuildRecordPhrases(t, "installed "+path, foldBuildRecordText(string(body)), phrases)
	}
}

// Epic 554 (SR-5141 criterion eb600a06): the plan review checklist reads the
// bundle's link_states beside engineering_constraints in rdd-epic-plan and its
// installed copies.
// TestCase d1deda34-3e7c-4c1d-9608-caba170b00bb
func TestColdReviewerReadsTheLinkStatesBesideTheConstraints(t *testing.T) {
	phrases := []string{
		"Read link_states beside engineering_constraints",
		"one row per requirement with its link state",
		"each requirement's link state",
	}
	const skill = "assets/rdd/skills/rdd-epic-plan/SKILL.md"
	requireBuildRecordPhrases(t, skill, buildRecordText(t, skill), phrases)

	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".modernpath/rdd/skills/rdd-epic-plan/SKILL.md", ".claude/skills/rdd-epic-plan/SKILL.md"} {
		body, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Errorf("install must write %s: %v", path, err)
			continue
		}
		requireBuildRecordPhrases(t, "installed "+path, foldBuildRecordText(string(body)), phrases)
	}
}
