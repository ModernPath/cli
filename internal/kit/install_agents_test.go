package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The kit ships a flat set of skills without .claude/agents or .codex/agents
// files; the read-only cold review checklist lives inside the skills, and
// install retires any earlier agent definitions on upgrade.

const (
	planSkillAsset     = "assets/rdd/skills/rdd-epic-plan/SKILL.md"
	planSkillTarget    = ".modernpath/rdd/skills/rdd-epic-plan/SKILL.md"
	completeSkillAsset = "assets/rdd/skills/rdd-epic-complete/SKILL.md"
)

// S1 — install writes skills without creating .claude/agents or .codex/agents,
// and retires legacy agent definitions in both normal and store-backed repos.
func TestInstallSkipsAgentsAndRetiresLegacyAgentDefinitions(t *testing.T) {
	legacyPaths := []string{
		".claude/agents/rdd-cold-reviewer.md",
		".claude/agents/rdd-pr-reviewer.md",
		".codex/agents/rdd-cold-reviewer.toml",
		".codex/agents/rdd-pr-reviewer.toml",
		".modernpath/rdd/skills/rdd-epic-build/references/delegated-build.md",
		".claude/skills/rdd-epic-build/references/delegated-build.md",
	}

	root := t.TempDir()
	for _, rel := range legacyPaths {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("legacy\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, rel := range legacyPaths {
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("install must retire legacy file %s", rel)
		}
	}
	for _, dir := range []string{".claude/agents", ".codex/agents"} {
		if _, err := os.Stat(filepath.Join(root, dir)); !os.IsNotExist(err) {
			t.Fatalf("install must not create %s", dir)
		}
	}
	planText := string(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md"))
	if !strings.Contains(planText, "### Plan review checklist") {
		t.Fatalf("%s missing folded Plan review checklist", planSkillTarget)
	}
	completeText := string(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-complete", "SKILL.md"))
	if !strings.Contains(completeText, "### Implementation review checklist") {
		t.Fatal("rdd-epic-complete/SKILL.md missing folded Implementation review checklist")
	}

	// Store-backed too: the skills and checklists install in both modes.
	storeBacked := t.TempDir()
	if err := os.MkdirAll(filepath.Join(storeBacked, "process"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(storeBacked, "process", "store-backed.md"), []byte("# Store-backed declaration\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(storeBacked); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(storeBacked, planSkillTarget)); err != nil {
		t.Fatalf("a store-backed workspace gets the skills too: %v", err)
	}
}

// S2 — an edited legacy or retired agent copy is reported as drift before install removes it.
func TestCheckReportsLegacyReviewerAgentAsDrift(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("a fresh install must be clean: drift=%v err=%v", drift, err)
	}
	legacy := filepath.Join(root, ".claude", "agents", "rdd-cold-reviewer.md")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(drift) != 1 || drift[0] != ".claude/agents/rdd-cold-reviewer.md (retired managed target)" {
		t.Fatalf("a legacy agent definition must be reported as drift, got %v", drift)
	}
}
