// REQ-CROSS-029: `modernpath install --check`, so process drift is visible.
package cmd

// Dry-run promised "managed block added … your
// lines kept" on a repository whose markers were damaged — the exact upgrade
// its docstring says it exists to vet — and then the real install aborted.

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

func TestDryRunSurfacesDamagedMarkersAsTheComingAbort(t *testing.T) {
	root := t.TempDir()
	damaged := "# acme\n\n" + kit.BeginMarker + "\nhalf a block with no end marker\n"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(damaged), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := reportPlan(root); err == nil {
		t.Fatal("dry-run must fail on a repository the real install will refuse")
	}
}

func TestDryRunStaysQuietOnAHealthyRepository(t *testing.T) {
	root := t.TempDir()
	if _, err := kit.Install(root); err != nil {
		t.Fatal(err)
	}
	if err := reportPlan(root); err != nil {
		t.Fatalf("dry-run over a healthy install must succeed: %v", err)
	}
}

// SR-5254 (9618a483): install --help identifies the files each harness reads.
func TestInstallHelpDescribesSkillMirrorsAndClaudeImports(t *testing.T) {
	help := strings.Join(strings.Fields(installCmd.Long), " ")
	for _, want := range []string{
		".agents/skills/", ".claude/skills/rdd-* skill-discovery mirror (Claude Code)",
		"CLAUDE.md", "@.modernpath/rdd/AGENTS.md", "@AGENTS.md",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("install --help missing %q", want)
		}
	}
}

// SR-5254 (9618a483): check the upgrade guidance itself, independent
// of the drift check that compares installed files to the same sources.
func TestHarnessGuidanceInInstalledKitAndChangelog(t *testing.T) {
	changelog, err := os.ReadFile(filepath.Join("..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	// A release cut renames Unreleased, then starts a new section.
	_, after, released := strings.Cut(string(changelog), "\n## v0.33.0 ")
	if !released {
		_, after, _ = strings.Cut(string(changelog), "\n## Unreleased")
	}
	section, _, _ := strings.Cut(after, "\n## ")
	var harnessNote string
	for _, item := range strings.Split(section, "\n- ") {
		if strings.Contains(item, "Epic 576") {
			harnessNote = strings.Join(strings.Fields(strings.ReplaceAll(item, "`", "")), " ")
		}
	}
	for _, want := range []string{
		"CLAUDE.md", "@.modernpath/rdd/AGENTS.md", "@AGENTS.md",
		"hooks install --pi", "../.agents/skills", "migrating exact legacy ../.claude/skills",
	} {
		if !strings.Contains(harnessNote, want) {
			t.Errorf("Epic 576 harness note missing %q", want)
		}
	}
	for _, obsolete := range []string{"warns about Claude Code instruction overrides", "reports the Claude Code version", "checks ancestor instructions"} {
		if strings.Contains(harnessNote, obsolete) {
			t.Errorf("Epic 576 still promises removed behavior %q", obsolete)
		}
	}
	root := t.TempDir()
	if _, err := kit.Install(root); err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{"AGENTS.md", "README.md"} {
		body, err := os.ReadFile(filepath.Join(root, ".modernpath", "rdd", doc))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"discovery copies", ".agents/skills/", ".claude/skills/", "@.modernpath/rdd/AGENTS.md", "@AGENTS.md"} {
			if !strings.Contains(string(body), want) {
				t.Errorf("kit %s missing %q", doc, want)
			}
		}
	}
}

// UR-1010 (65506c1e, 84e68212): integrated install + Pi hooks + gitignore workflow.
func TestHarnessSetupEndToEndInstallPiAndGitignore(t *testing.T) {
	t.Run("fresh repository", func(t *testing.T) {
		root := chdirTemp(t)
		repoSkill := filepath.Join(root, ".agents/skills/documentation-writer/SKILL.md")
		if err := os.MkdirAll(filepath.Dir(repoSkill), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(repoSkill, []byte("# Repo skill\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := kit.Install(root); err != nil {
			t.Fatal(err)
		}
		if err := addToGitignore(root); err != nil {
			t.Fatal(err)
		}
		if err := installForAgent(hookAgents["pi"]); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); err != nil {
			t.Fatalf("missing CLAUDE.md: %v", err)
		}
		if got, err := os.ReadFile(repoSkill); err != nil || string(got) != "# Repo skill\n" {
			t.Fatalf("repo skill changed: %q, %v", got, err)
		}
		piSettings := settingsText(t, hookAgents["pi"].configPath)
		if !strings.Contains(piSettings, "../.agents/skills") || strings.Contains(piSettings, "../.claude/skills") {
			t.Fatalf("Pi settings must point at ../.agents/skills only: %s", piSettings)
		}
		gi, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
		if !strings.Contains(string(gi), "!/.modernpath/skill-references.json") {
			t.Fatalf(".gitignore missing !/.modernpath/skill-references.json:\n%s", gi)
		}
	})

	t.Run("existing repository upgrade", func(t *testing.T) {
		root := chdirTemp(t)
		if err := os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("# Custom Claude\n\nKeep me.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		retiredClaude := filepath.Join(root, ".claude/skills/rdd-plan/SKILL.md")
		customerAgents := filepath.Join(root, ".agents/skills/rdd-plan/SKILL.md")
		repoSkill := filepath.Join(root, ".agents/skills/pr-description-writer/SKILL.md")
		for p, body := range map[string]string{
			retiredClaude:  "old claude skill",
			customerAgents: "# Customer skill\n",
			repoSkill:      "# Repo skill\n",
		} {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(".pi", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(hookAgents["pi"].configPath, []byte(`{"theme":"mono","skills":["./mine","~/.claude/skills","~/.agents/skills","../.claude/skills"]}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := kit.Install(root); err != nil {
			t.Fatal(err)
		}
		if drift, err := kit.Check(root); err != nil || len(drift) != 0 {
			t.Fatalf("post-upgrade check reported drift: %v, %v", drift, err)
		}
		claude, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
		if !strings.Contains(string(claude), "Keep me.") || !kit.HasManagedBlock(string(claude)) {
			t.Fatalf("existing CLAUDE.md lost user text or managed block:\n%s", claude)
		}
		if _, err := os.Stat(retiredClaude); !os.IsNotExist(err) {
			t.Fatalf("retired .claude/skills/rdd-plan/SKILL.md not removed: %v", err)
		}
		if got, err := os.ReadFile(customerAgents); err != nil || string(got) != "# Customer skill\n" {
			t.Fatalf("customer .agents/skills/rdd-plan/SKILL.md must be preserved during upgrade: %q, %v", got, err)
		}
		if got, err := os.ReadFile(repoSkill); err != nil || string(got) != "# Repo skill\n" {
			t.Fatalf("repo skill lost during upgrade: %q, %v", got, err)
		}
		if err := installForAgent(hookAgents["pi"]); err != nil {
			t.Fatal(err)
		}
		piSettings := settingsText(t, hookAgents["pi"].configPath)
		for _, want := range []string{`"../.agents/skills"`, `"./mine"`, `"~/.claude/skills"`, `"~/.agents/skills"`} {
			if !strings.Contains(piSettings, want) {
				t.Fatalf("Pi upgrade missing expected entry %s: %s", want, piSettings)
			}
		}
		if strings.Contains(piSettings, `"../.claude/skills"`) {
			t.Fatalf("Pi upgrade left legacy ../.claude/skills pointer behind: %s", piSettings)
		}
	})
}

func TestInstallPreviewMatchesWrites(t *testing.T) {
	type actions struct {
		Created, Merged []string
		Aliased         map[string]string
	}
	all := []string{".github/copilot-instructions.md", "AGENTS.md", "CLAUDE.md"}
	for _, tc := range []struct {
		name, text string
		want       actions
	}{
		{"fresh", "would be created", actions{all, []string{}, map[string]string{}}},
		{"existing", "managed block added", actions{[]string{}, all, map[string]string{}}},
		{"alias", "is AGENTS.md's file", actions{all[:2], []string{}, map[string]string{"CLAUDE.md": "AGENTS.md"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := chdirTemp(t)
			resetInstallFlags(t)
			const custom = "# Team\r\n\r\n\r\nKeep me.\r\n"
			switch tc.name {
			case "existing":
				for _, path := range all {
					writeTestFile(t, root, path, custom)
				}
			case "alias":
				if err := os.Symlink("AGENTS.md", "CLAUDE.md"); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			}
			for _, args := range [][]string{{"install", "--dry-run"}, {"install", "--dry-run", "--verbose"}} {
				out, err := runRoot(t, args...)
				if err != nil || !strings.Contains(strings.Join(strings.Fields(out), " "), "CLAUDE.md "+tc.text) {
					t.Fatalf("%v missing Claude action %q: %v", args, tc.text, err)
				}
			}
			for _, args := range [][]string{{"install", "--dry-run", "--json"}, {"install", "--json"}} {
				out, err := runRoot(t, args...)
				if err != nil {
					t.Fatal(err)
				}
				var got struct {
					actions
					Managed []string `json:"managed_targets"`
				}
				if err := json.Unmarshal([]byte(out), &got); err != nil {
					t.Fatal(err)
				}
				if got.Created == nil || got.Merged == nil || got.Aliased == nil || !slices.Equal(got.Created, tc.want.Created) || !slices.Equal(got.Merged, tc.want.Merged) || !maps.Equal(got.Aliased, tc.want.Aliased) {
					t.Errorf("%v actions = %+v, want %+v", args, got.actions, tc.want)
				}
				if args[1] == "--dry-run" {
					if !slices.Equal(got.Managed, all) {
						t.Errorf("managed_targets = %v", got.Managed)
					}
					if _, err := os.Stat(".modernpath"); !os.IsNotExist(err) {
						t.Fatal("preview wrote the kit")
					}
					if tc.name == "existing" {
						if settingsText(t, "CLAUDE.md") != custom {
							t.Fatal("preview edited CLAUDE.md")
						}
					} else if _, err := os.Stat("AGENTS.md"); !os.IsNotExist(err) {
						t.Fatal("preview created instructions")
					}
				}
			}
			if tc.name == "existing" {
				got := settingsText(t, "CLAUDE.md")
				if !strings.HasPrefix(got, "# Team\r\n\r\n\r\n"+kit.BeginMarker) || !strings.HasSuffix(got, "Keep me.\r\n") {
					t.Fatalf("lost user content: %q", got)
				}
			}
		})
	}
}

func TestInstallRefusesBrokenClaudeLinksBeforeWriting(t *testing.T) {
	for _, target := range []string{"missing.md", "AGENTS.md/", "AGENTS.md/.", "other.md", "CLAUDE.md", "missing/../AGENTS.md"} {
		t.Run(target, func(t *testing.T) {
			chdirTemp(t)
			resetInstallFlags(t)
			if err := os.Symlink(target, "CLAUDE.md"); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if target == "other.md" {
				if err := os.Symlink("AGENTS.md/", target); err != nil {
					t.Fatal(err)
				}
			}
			for _, args := range [][]string{{"install", "--dry-run"}, {"install", "--check"}, {"install"}} {
				for _, mode := range [][]string{args, append(args, "--json")} {
					if _, err := runRoot(t, mode...); err == nil || !strings.Contains(err.Error(), "CLAUDE.md") || !strings.Contains(err.Error(), "repair") {
						t.Errorf("%v must explain link repair: %v", mode, err)
					}
					for _, path := range []string{"AGENTS.md", ".modernpath", ".agents", "missing.md", ".gitignore"} {
						if _, err := os.Lstat(path); !os.IsNotExist(err) {
							t.Fatalf("%v wrote %s", mode, path)
						}
					}
				}
			}
		})
	}
}

func TestInstallPreviewRefusesSkillConflicts(t *testing.T) {
	root := chdirTemp(t)
	resetInstallFlags(t)
	writeTestFile(t, root, ".agents/skills/rdd-start/SKILL.md", "mine")
	for _, args := range [][]string{{"install", "--dry-run"}, {"install", "--dry-run", "--json"}} {
		if _, err := runRoot(t, args...); err == nil || !strings.Contains(err.Error(), "rdd-start") {
			t.Errorf("preview missed conflict: %v", err)
		}
	}
}

func TestInstallPreviewIncludesRetiredReferences(t *testing.T) {
	root := chdirTemp(t)
	resetInstallFlags(t)
	const old = ".agents/skills/rdd-epic-plan/references/old.md"
	const local = ".agents/skills/rdd-epic-plan/references/local.md"
	writeTestFile(t, root, old, "old")
	writeTestFile(t, root, local, "local")
	writeTestFile(t, root, ".modernpath/skill-references.json", `["`+old+`"]`)
	for _, args := range [][]string{{"install", "--dry-run"}, {"install", "--dry-run", "--json"}} {
		out, err := runRoot(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(out, old) != 1 || strings.Contains(out, local) {
			t.Errorf("%v must list just the managed retired reference", args)
		}
		if b, err := os.ReadFile(old); err != nil || string(b) != "old" {
			t.Fatal("preview modified reference")
		}
	}
}

func TestInstallRefusesDanglingAgentsLink(t *testing.T) {
	chdirTemp(t)
	resetInstallFlags(t)
	if err := os.Symlink("CLAUDE.md", "AGENTS.md"); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"--check", "--dry-run"} {
		for _, json := range []bool{false, true} {
			args := []string{"install", flag}
			if json {
				args = append(args, "--json")
			}
			if _, err := runRoot(t, args...); err == nil || !strings.Contains(err.Error(), "AGENTS.md") {
				t.Errorf("%v missed broken AGENTS.md link: %v", args, err)
			}
		}
	}
}

func TestInstallListsEveryMirrorAndReference(t *testing.T) {
	root := chdirTemp(t)
	resetInstallFlags(t)
	text, err := runRoot(t, "install", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := runRoot(t, "install", "--dry-run", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var preview struct {
		Kit []string `json:"kit_targets"`
	}
	if err := json.Unmarshal([]byte(raw), &preview); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(preview.Kit, ".modernpath/skill-references.json") || !strings.Contains(text, ".modernpath/skill-references.json") {
		t.Error("preview missed the managed reference inventory")
	}
	writeTestFile(t, root, "CLAUDE.md", "# Team rules\n")
	if _, err := kit.Install(root); err != nil {
		t.Fatal(err)
	}
	paths, err := kit.ListAssets()
	if err != nil {
		t.Fatal(err)
	}
	var references []string
	for _, asset := range paths {
		rel, ok := strings.CutPrefix(asset, "assets/rdd/skills/")
		prefixes := []string{".agents/skills/", ".claude/skills/", ".modernpath/rdd/skills/"}
		if !ok {
			rel, ok = strings.CutPrefix(asset, "assets/skills/")
			if !ok {
				continue
			}
			prefixes = prefixes[:2]
		}
		want, err := fs.ReadFile(kit.Assets(), asset)
		if err != nil {
			t.Fatal(err)
		}
		for _, prefix := range prefixes {
			name := prefix + rel
			got, err := os.ReadFile(name)
			if err != nil || string(got) != string(want) {
				t.Errorf("wrong copy of %s: %v", name, err)
			}
			if !slices.Contains(preview.Kit, name) || !strings.Contains(text, name) {
				t.Errorf("preview missed %s", name)
			}
			if strings.Contains(rel, "/references/") || rel == "mp-knowledge-search/SKILL.md" {
				references = append(references, name)
			}
		}
	}
	slices.Sort(references)
	manifest, err := os.ReadFile(".modernpath/skill-references.json")
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	if err := json.Unmarshal(manifest, &listed); err != nil || !slices.Equal(listed, references) {
		t.Fatalf("wrong reference inventory %v: %s", err, manifest)
	}
	claude, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, root, "CLAUDE.md", strings.Replace(string(claude), kit.BeginMarker, kit.BeginMarker+"\nedit", 1))
	if drift, err := kit.Check(root); err != nil || !slices.Equal(drift, []string{"CLAUDE.md (managed block)"}) {
		t.Fatalf("Claude drift: %v %v", drift, err)
	}
}

func TestInstallDiagnosesPiUpgrade(t *testing.T) {
	root := chdirTemp(t)
	path := hookAgents["pi"].configPath
	const seed = `{"skills":["../.claude/skills","./mine"]}`
	writeTestFile(t, root, path, seed)
	for _, args := range [][]string{{"install", "--json"}, {"install", "--check", "--json"}, {"hooks", "doctor"}} {
		_, warn, err := runAskStreams(t, args...)
		if err != nil || !strings.Contains(warn, "modernpath hooks install --pi") {
			t.Errorf("%v missing migration guidance: %v %s", args, err, warn)
		}
	}
	if settingsText(t, path) != seed {
		t.Error("kit install changed Pi configuration")
	}
	if err := installPi(hookAgents["pi"]); err != nil {
		t.Fatal(err)
	}
	if _, warn, err := runAskStreams(t, "install", "--check"); err != nil || strings.Contains(warn, "modernpath hooks install --pi") {
		t.Errorf("stale diagnostic: %v %s", err, warn)
	}
}

func TestPreviewRejectsInstructionSkillAlias(t *testing.T) {
	chdirTemp(t)
	if err := os.Symlink(".agents/skills/rdd-start/SKILL.md", "AGENTS.md"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"install", "--dry-run"}, {"install", "--dry-run", "--json"}} {
		if _, err := runRoot(t, args...); err == nil || !strings.Contains(err.Error(), "AGENTS.md") {
			t.Errorf("missed collision %v: %v", args, err)
		}
	}
}

func TestInstallFlagsNestedSkillNameCollision(t *testing.T) {
	root := chdirTemp(t)
	const name = ".agents/skills/team/rdd-start/SKILL.md"
	const content = "---\nname: rdd-start\ndescription: Customer skill\n---\n"
	writeTestFile(t, root, name, content)
	for _, args := range [][]string{{"install", "--dry-run", "--json"}, {"install", "--json"}, {"install", "--check", "--json"}} {
		out, warn, err := runAskStreams(t, args...)
		if err != nil || !json.Valid([]byte(out)) || !strings.Contains(warn, name) || !strings.Contains(warn, "rdd-start") {
			t.Errorf("no duplicate name diagnostic for %v: %v %s", args, err, warn)
		}
	}
	if settingsText(t, name) != content {
		t.Fatal("changed customer skill")
	}
}

func TestInstallProtectsClaudeRules(t *testing.T) {
	for _, entry := range []string{"AGENTS.md", "CLAUDE.md", ".github/copilot-instructions.md"} {
		t.Run(entry, func(t *testing.T) {
			root := chdirTemp(t)
			const rule = ".claude/rules/team.md"
			const content = "# Team rules\n"
			writeTestFile(t, root, rule, content)
			if err := os.MkdirAll(filepath.Dir(entry), 0755); err != nil {
				t.Fatal(err)
			}
			target, err := filepath.Rel(filepath.Dir(entry), rule)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, entry); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"install", "--check"}, {"install", "--dry-run"}, {"install", "--dry-run", "--json"}, {"install"}} {
				if _, err := runRoot(t, args...); err == nil || !strings.Contains(err.Error(), rule) {
					t.Errorf("%v missed rule collision: %v", args, err)
				}
				if got := settingsText(t, rule); got != content {
					t.Fatal("changed customer rules")
				}
				if _, err := os.Stat(".agents/skills"); !os.IsNotExist(err) {
					t.Fatal("wrote part of the kit")
				}
			}
		})
	}
}

func TestProtectedHarnessFilesMatchHookWriters(t *testing.T) {
	files := kit.HarnessFiles()
	for _, agent := range hookAgents {
		if !slices.Contains(files, filepath.ToSlash(agent.configPath)) {
			t.Errorf("missing protection for %s", agent.configPath)
		}
	}
	if !slices.Contains(files, filepath.ToSlash(piExtensionPath(hookAgents["pi"]))) {
		t.Error("missing protection for Pi extension")
	}
}

func TestInstructionLinksPreserveHarnessFiles(t *testing.T) {
	for _, tc := range []struct{ file, via string }{
		{".pi/settings.json", ""},
		{".cursor/hooks.json", ""},
		{"services/api/.claude/rules/team.md", ""},
		{"services/api/.claude/skills/team/SKILL.md", ""},
		{"services/api/.modernpath/rdd/AGENTS.md", ""},
		{"services/api/.git/config", ""},
		{"services/api/.codex/hooks.json", ""},
		{"services/api/.pi/extensions/modernpath.ts", ""},
		{"team/settings", ".claude/settings.json"},
		{"team/extension", ".pi/extensions/modernpath.ts"},
		{"services/api/team/config", "services/api/.pi/settings.json"},
		{"shared/config", "services/api/.codex/hooks.json"},
		{"shared/extension", "services/api/.pi/extensions/modernpath.ts"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			root := chdirTemp(t)
			resetInstallFlags(t)
			original := "# User file\n"
			if strings.HasSuffix(tc.file, ".json") || tc.file == "shared/config" {
				original = "{\"theme\":\"custom\"}"
			} else if tc.file == "shared/extension" {
				original = piManagedHeader + "\nexport default function team() {}\n"
			}
			writeTestFile(t, root, tc.file, original)
			if tc.via != "" {
				if err := os.MkdirAll(filepath.Dir(tc.via), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(root, tc.file), tc.via); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(tc.file, "CLAUDE.md"); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"install", "--check"}, {"install", "--dry-run"}, {"install", "--dry-run", "--json"}, {"install", "--json"}} {
				if _, err := runRoot(t, args...); err == nil || !strings.Contains(err.Error(), "CLAUDE.md") {
					t.Errorf("%v missed protected destination: %v", args, err)
				}
				if got := settingsText(t, tc.file); got != original {
					t.Fatal("rewrote a protected file")
				}
				if _, err := os.Stat(".modernpath"); !os.IsNotExist(err) {
					t.Fatal("partial install")
				}
			}
		})
	}
}

func TestInstallPreservesOtherClaudeInstructions(t *testing.T) {
	for _, linked := range []bool{false, true} {
		name := "regular"
		if linked {
			name = "linked"
		}
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			if linked {
				link := filepath.Join(t.TempDir(), "alias")
				if err := os.Symlink(home, link); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
				home = link
			}
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			files := []string{".claude/CLAUDE.md", "work/CLAUDE.md", "work/repo/CLAUDE.local.md", "work/repo/.claude/CLAUDE.md", "work/repo/api/CLAUDE.md"}
			for _, file := range files {
				writeTestFile(t, home, file, "# Keep "+file)
			}
			t.Chdir(filepath.Join(home, "work/repo"))
			for _, args := range [][]string{{"install", "--dry-run"}, {"install", "--dry-run", "--json"}, {"install", "--json"}, {"install"}, {"install", "--check"}, {"install", "--check", "--json"}} {
				out, warn, err := runAskStreams(t, args...)
				if err != nil || slices.Contains(args, "--json") && !json.Valid([]byte(out)) {
					t.Fatalf("%v: %v", args, err)
				}
				if strings.Contains(out, "claude_code_note") || strings.Contains(warn, "Claude Code may skip") || strings.Contains(warn, "2.1.281") {
					t.Errorf("%v unexpected Claude fallback guidance %q", args, warn)
				}
			}
			for _, file := range files {
				if settingsText(t, filepath.Join(home, file)) != "# Keep "+file {
					t.Errorf("changed %s", file)
				}
			}
		})
	}
}
