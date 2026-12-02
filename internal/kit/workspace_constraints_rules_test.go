package kit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Epic 555 (SR-5167 criterion c6e566a8): a Workspace constraint is a rule
// written once at the Workspace that binds every System in it. The kit's
// rdd-constraint asks with the shape whether the rule binds one System or
// every System of the Workspace and passes --workspace on the person's word;
// the PR review pass, its reviewer (Claude and Codex) and PROCESS.md name the
// two scopes. Phrases are compared on folded text with backticks removed
// (buildRecordText).

// TestCase 3546595c-8dd5-4b74-a231-4f025f7abe4c
func TestRddConstraintSkillOffersTheWorkspaceScope(t *testing.T) {
	requireBuildRecordPhrases(t, rddConstraintAsset, buildRecordText(t, rddConstraintAsset), []string{
		"whether the rule binds one System or every System of the Workspace",
		"a rule of every System is a Workspace constraint",
		"adding --workspace when the person said the rule binds every System of the Workspace",
		"Acceptance and deactivation of a Workspace constraint are a Workspace admin's act, on the Workspace's Constraints page or with",
		`modernpath constraints accept <ref> --workspace --reason "USER:<date>: ..."`,
		`modernpath constraints deactivate <ref> --workspace --reason "USER:<date>: ..."`,
	})
	// The eight steps and the one-write rule of Epic 436 stay as they were.
	requireBuildRecordPhrases(t, rddConstraintAsset, buildRecordText(t, rddConstraintAsset), []string{
		"Pick the shape with the person",
		"on the person's word, run modernpath constraints create --file <file>",
		"modernpath constraints create --file <file> is the skill's only store write",
	})
}

// TestCase 3546595c-8dd5-4b74-a231-4f025f7abe4c
func TestPrReviewAssetsNameBothConstraintScopes(t *testing.T) {
	both := "the Active list carries the System's rules and the Workspace's, each tagged by scope"
	departs := "a System rule that departs from a Workspace rule says so in its own text"
	for _, asset := range []string{rddPrReviewAsset, rddPrReviewerAsset, rddPrReviewerCodex} {
		text := strings.ToLower(buildRecordText(t, asset))
		for _, phrase := range []string{both, departs} {
			if !strings.Contains(text, strings.ToLower(phrase)) {
				t.Errorf("%s is missing %q", asset, phrase)
			}
		}
	}
	// The repository skill lives outside the CLI module; the Docker build that
	// runs `go test ./...` carries only the CLI tree, so this part checks it in
	// the kit-owning workspace alone, as TestInstalledFilesMatchTheirSource does.
	root := repoRoot(t)
	if root == "" {
		t.Skip("not the kit-owning workspace: the repository skill is checked there")
	}
	repoSkill, err := os.ReadFile(filepath.Join(root, ".agents", "skills", "pr-review-engineering-constraints", "SKILL.md"))
	if err != nil {
		t.Fatalf("the repository skill is missing: %v", err)
	}
	text := strings.ToLower(foldBuildRecordText(string(repoSkill)))
	for _, phrase := range []string{both, departs} {
		if !strings.Contains(text, strings.ToLower(phrase)) {
			t.Errorf(".agents/skills/pr-review-engineering-constraints/SKILL.md is missing %q", phrase)
		}
	}
}

// TestCase 3546595c-8dd5-4b74-a231-4f025f7abe4c
func TestProcessAndAgentsBlockNameTheTwoConstraintScopes(t *testing.T) {
	process, err := assets.ReadFile("assets/rdd/PROCESS.md")
	if err != nil {
		t.Fatal(err)
	}
	var row string
	for _, line := range strings.Split(string(process), "\n") {
		if strings.HasPrefix(line, "| `EC`") {
			row = line
		}
	}
	for _, phrase := range []string{"of the System or of every System of the Workspace", "Workspace constraint", "Workspace admin"} {
		if !strings.Contains(row, phrase) {
			t.Errorf("the PROCESS.md EC row lacks %q: %s", phrase, row)
		}
	}
	section := planningContextText(process)
	for _, phrase := range []string{
		"the list carries two scopes: the system's own constraints and the workspace's, each tagged scope system or workspace",
		"a workspace constraint binds every system of the workspace",
		"accepted and deactivated by a workspace admin",
		"a system's own rule that departs from a workspace rule says so in its own text",
		"while the system or its workspace has at least one",
	} {
		if !strings.Contains(section, phrase) {
			t.Errorf("PROCESS.md is missing %q", phrase)
		}
	}
	block, err := assets.ReadFile("assets/agents-block.md")
	if err != nil {
		t.Fatal(err)
	}
	folded := foldBuildRecordText(string(block))
	for _, phrase := range []string{
		"rdd-constraint — turn a rule in a person's words into a Proposed Engineering Constraint of the System or of every System of the Workspace; acceptance stays the person's",
		"the Active Engineering Constraints of the System and its Workspace",
	} {
		if !strings.Contains(folded, phrase) {
			t.Errorf("agents-block.md is missing %q", phrase)
		}
	}

	// The installed copies are byte-identical to the assets.
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, pair := range []struct{ asset, installed string }{
		{rddConstraintAsset, ".claude/skills/rdd-constraint/SKILL.md"},
		{rddPrReviewAsset, ".claude/skills/rdd-pr-review/SKILL.md"},
		{rddPrReviewerAsset, rddPrReviewerTarget},
		{rddPrReviewerCodex, rddPrReviewerCodexAt},
		{"assets/rdd/PROCESS.md", ".modernpath/rdd/PROCESS.md"},
	} {
		want, _ := assets.ReadFile(pair.asset)
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pair.installed)))
		if err != nil || !bytes.Equal(want, got) {
			t.Errorf("%s differs from %s (%v)", pair.installed, pair.asset, err)
		}
	}
}
