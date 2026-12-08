package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func monorepoRootForTest(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "knowledge-base", "pages")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// SR-5189 (1ac77f6e, 6268444e) & SR-4653 (d3c8893a): CLI reference, changelog,
// canonical docs, exported skills, READMEs, and customer KB pages align with
// the lane-based kit and workspace-member retirement confirmation.
func TestLaneKitDocsAndReference(t *testing.T) {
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
	if !strings.Contains(ref, "never an assumption") {
		t.Error("rendered CLI reference Completion row must state closing records never closes an assumption")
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

	// N2: CHANGELOG.md has an Unreleased heading above v0.32.0 (always available inside CLI module).
	changelog, err := os.ReadFile(filepath.Join("..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	unreleasedIdx := strings.Index(string(changelog), "## Unreleased")
	v032Idx := strings.Index(string(changelog), "## v0.32.0")
	if unreleasedIdx < 0 || v032Idx < 0 || unreleasedIdx > v032Idx {
		t.Errorf("CHANGELOG.md must place ## Unreleased above ## v0.32.0 (unreleased=%d, v0.32.0=%d)", unreleasedIdx, v032Idx)
	}

	// CLI-local README and embedded CLI guide.
	cliReadme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if m := retired.FindString(string(cliReadme)); m != "" {
		t.Errorf("tools/modernpath/README.md still cites retired %q", m)
	}
	cliGuide, err := os.ReadFile(filepath.Join("..", "internal", "kit", "assets", "cli-guide", "cli.md"))
	if err != nil {
		t.Fatal(err)
	}
	cliGuideText := string(cliGuide)
	if strings.Contains(cliGuideText, "domain\nowner's confirmation") ||
		strings.Contains(cliGuideText, "domain owner's confirmation") ||
		strings.Contains(cliGuideText, "domain owner has not confirmed") ||
		strings.Contains(cliGuideText, "confirmed by its domain owner") {
		t.Error("internal/kit/assets/cli-guide/cli.md still contains stale domain-owner retirement confirmation wording")
	}

	t.Run("monorepo_docs_and_kb", func(t *testing.T) {
		root := monorepoRootForTest(t)
		if root == "" {
			t.Skip("monorepo root not present in isolated CLI build context")
		}

		// M1: canonical docs use workspace-member confirmation, not domain owner.
		for _, rel := range []string{
			"docs/data/40-data-model.md",
			"docs/features/what-needs-you-next.md",
			"modernpath-core/docs/cli.md",
		} {
			raw, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if strings.Contains(text, "domain\nowner's confirmation") ||
				strings.Contains(text, "domain owner's confirmation") ||
				strings.Contains(text, "domain owner has not confirmed") ||
				strings.Contains(text, "confirmed by its domain owner") {
				t.Errorf("%s still contains stale domain-owner retirement confirmation wording", rel)
			}
		}

		// Exported skills & root README point to AGENTS.md, not PROCESS.md.
		for _, rel := range []string{
			"README.md",
			"modernpath-core/priv/export/skills/modernpath-cli/SKILL.md",
			"modernpath-core/priv/export/skills/modernpath-mcp/SKILL.md",
			"modernpath-core/templates/skills/modernpath-cli/SKILL.md",
			"modernpath-core/templates/skills/modernpath-mcp/SKILL.md",
		} {
			raw, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				t.Fatal(err)
			}
			if m := retired.FindString(string(raw)); m != "" {
				t.Errorf("%s still cites retired %q", rel, m)
			}
		}

		// SR-5189 (6268444e): reviewed customer KB pages cite no PROCESS.md or retired skills,
		// and cli-commands.md has no stale domain-owner confirmation wording.
		err := filepath.WalkDir(filepath.Join(root, "knowledge-base/pages"), func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := string(raw)
			if m := retired.FindString(text); m != "" {
				t.Errorf("%s still cites retired %q", path, m)
			}
			if strings.HasSuffix(path, "cli-commands.md") && strings.Contains(text, "confirmed by its domain owner") {
				t.Errorf("%s still says 'confirmed by its domain owner'", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}
