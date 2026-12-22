// REQ-CROSS-029: install writes what the workspace must ignore.
package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddToGitignoreKeepsProcessPackageVersioned(t *testing.T) {
	root := t.TempDir()
	gitignore := filepath.Join(root, ".gitignore")
	before := "node_modules/\n\n# old ModernPath rule\n.modernpath/\n"
	if err := os.WriteFile(gitignore, []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := addToGitignore(root); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(gitignore)
	if err != nil {
		t.Fatal(err)
	}
	text := string(first)
	for _, want := range []string{
		"node_modules/",
		"/.modernpath/*",
		"!/.modernpath/rdd/",
		"!/.modernpath/rdd/**",
		"!/.modernpath/cli-reference.md",
		"!/.modernpath/skill-references.json",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("updated .gitignore is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "\n.modernpath/\n") {
		t.Fatalf("broad legacy rule still hides the process package:\n%s", text)
	}

	if err := addToGitignore(root); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(gitignore)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("normalizing .gitignore must be idempotent")
	}
}

func TestAddToGitignoreLeavesTheBlockWhereItIs(t *testing.T) {
	const airlock = "\n# Airlock\n/airlock.local.toml\n/.airlock/\n"
	for name, tc := range map[string]struct{ before, want string }{
		"current block stays": {
			before: "node_modules/\n\n" + modernpathGitignoreBlock + airlock,
			want:   "node_modules/\n\n" + modernpathGitignoreBlock + airlock,
		},
		"outdated block is replaced in place": {
			before: "node_modules/\n\n# ModernPath CLI local data (process package is versioned)\n/.modernpath/*\n!/.modernpath/rdd/\n!/.modernpath/rdd/**\n" + airlock,
			want:   "node_modules/\n\n" + modernpathGitignoreBlock + airlock,
		},
		"block missing skill-references.json is upgraded in place": {
			before: "node_modules/\n\n# ModernPath CLI local data (process package is versioned)\n/.modernpath/*\n!/.modernpath/rdd/\n!/.modernpath/rdd/**\n!/.modernpath/cli-reference.md\n" + airlock,
			want:   "node_modules/\n\n" + modernpathGitignoreBlock + airlock,
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			gitignore := filepath.Join(root, ".gitignore")
			if err := os.WriteFile(gitignore, []byte(tc.before), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := addToGitignore(root); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(gitignore)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("install moved the ModernPath block:\nwant %q\n got %q", tc.want, got)
			}
		})
	}
}

func TestUpgradeRecursiveGitignore(t *testing.T) {
	root := t.TempDir()
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, root, ".gitignore", modernpathGitignoreBlock+"**/.modernpath/\n**/.modernpath/last-sync-ok\n")
	for range 2 {
		if err := addToGitignore(root); err != nil {
			t.Fatal(err)
		}
		for name, ignored := range map[string]bool{
			".modernpath/skill-references.json": false, ".modernpath/rdd/AGENTS.md": false, ".modernpath/cli-reference.md": false,
			".modernpath/local.tmp": true, "sub/.modernpath/local.tmp": true, "a/b/.modernpath/skill-references.json": true,
		} {
			cmd := exec.Command("git", "-C", root, "check-ignore", "--no-index", "-q", name)
			err := cmd.Run()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() > 1 || (err == nil) != ignored {
				t.Errorf("%s ignored=%v want %v (%v)", name, err == nil, ignored, err)
			}
		}
	}
}

func TestLinkedGitignoreAndMonorepoInstructions(t *testing.T) {
	root := chdirTemp(t)
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	resetInstallFlags(t)
	writeTestFile(t, root, "AGENTS.md", "# Team rules\n")
	writeTestFile(t, root, "services/api/team.ignore", "local.txt\n")
	t.Chdir(filepath.Join(root, "services/api"))
	for link, dest := range map[string]string{"AGENTS.md": "../../AGENTS.md", ".gitignore": "team.ignore"} {
		if err := os.Symlink(dest, link); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"install", "--dry-run"}, {"install"}, {"install", "--check"}} {
		_, warn, err := runAskStreams(t, args...)
		if err != nil || strings.Contains(warn, "Could not update") {
			t.Fatalf("%v %v %s", args, err, warn)
		}
		if len(args) == 1 && !strings.Contains(warn, "Git ignores a linked .gitignore") {
			t.Errorf("missing Git warning: %s", warn)
		}
	}
	if got := settingsText(t, "../../AGENTS.md"); !strings.Contains(got, "Team rules") || !strings.Contains(got, "BEGIN modernpath-rdd") {
		t.Fatal(got)
	}
	if got := settingsText(t, "team.ignore"); !strings.Contains(got, "local.txt") || !strings.Contains(got, "!/.modernpath/skill-references.json") {
		t.Fatal(got)
	}
	for _, name := range []string{"AGENTS.md", ".gitignore"} {
		if _, err := os.Readlink(name); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGitNestedClaudeOverride(t *testing.T) {
	root := chdirTemp(t)
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	resetInstallFlags(t)
	writeTestFile(t, root, ".gitignore", "vendor/\nCLAUDE.local.md\n")
	writeTestFile(t, root, "vendor/CLAUDE.md", "dependency")
	writeTestFile(t, root, "app/.claude/CLAUDE.md", "team")
	writeTestFile(t, root, "services/api/CLAUDE.local.md", "personal")
	if _, warn, err := runAskStreams(t, "install"); err != nil || strings.Contains(warn, "Claude Code may skip") {
		t.Fatalf("%v %s", err, warn)
	}
	for name, want := range map[string]string{"vendor/CLAUDE.md": "dependency", "app/.claude/CLAUDE.md": "team", "services/api/CLAUDE.local.md": "personal"} {
		if settingsText(t, name) != want {
			t.Errorf("changed %s", name)
		}
	}
}

// A subproject must not replace its repository's managed block with another
// harness's block, even through an intermediate link at the repository root.
func TestMonorepoInstructionOwners(t *testing.T) {
	for _, tc := range []struct {
		name, file, link, serviceAgents, serviceClaude string
		allowed                                        bool
	}{
		{"Claude over agents", "AGENTS.md", "", "", "AGENTS.md", false},
		{"Claude via root link", "AGENTS.md", "CLAUDE.md", "", "CLAUDE.md", false},
		{"Claude via reverse root link", "CLAUDE.md", "AGENTS.md", "", "CLAUDE.md", false},
		{"agents over Claude", "CLAUDE.md", "", "CLAUDE.md", "", false},
		{"broken path to agents", "AGENTS.md", "", "missing/../AGENTS.md", "", false},
		{"missing root Claude", "AGENTS.md", "", "CLAUDE.md", "", false},
		{"both share agents", "AGENTS.md", "CLAUDE.md", "AGENTS.md", "CLAUDE.md", true},
		{"both share reverse link", "CLAUDE.md", "AGENTS.md", "AGENTS.md", "CLAUDE.md", true},
		{"separate Claude", "CLAUDE.md", "", "", "CLAUDE.md", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := chdirTemp(t)
			if err := exec.Command("git", "init", "-q").Run(); err != nil {
				t.Fatal(err)
			}
			const original = "# Team rules\n"
			writeTestFile(t, root, tc.file, original)
			if tc.link != "" {
				if err := os.Symlink(tc.file, tc.link); err != nil {
					t.Fatal(err)
				}
			}
			writeTestFile(t, root, "services/api/README.md", "service")
			t.Chdir(filepath.Join(root, "services/api"))
			for name, target := range map[string]string{"AGENTS.md": tc.serviceAgents, "CLAUDE.md": tc.serviceClaude} {
				if target != "" {
					if err := os.Symlink("../../"+target, name); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, args := range [][]string{{"install", "--dry-run"}, {"install"}, {"install", "--check"}} {
				resetInstallFlags(t)
				_, _, err := runAskStreams(t, args...)
				if tc.allowed {
					if err != nil {
						t.Fatalf("%v: %v", args, err)
					}
				} else if err == nil || !strings.Contains(err.Error(), "AGENTS.md") && !strings.Contains(err.Error(), "CLAUDE.md") {
					t.Errorf("expected root instruction conflict for %v, got %v", args, err)
				}
			}
			got := settingsText(t, "../../"+tc.file)
			if !tc.allowed {
				if got != original {
					t.Error("modified the root instructions")
				}
				if _, err := os.Lstat("../../CLAUDE.md"); tc.file == "AGENTS.md" && tc.link == "" && !os.IsNotExist(err) {
					t.Error("created a root CLAUDE.md")
				}
				if _, err := os.Stat(".modernpath/rdd"); !os.IsNotExist(err) {
					t.Error("partial install")
				}
			} else if !strings.Contains(got, original) || !strings.Contains(got, "BEGIN modernpath-rdd") || strings.Contains(got, "\n@AGENTS.md") != (tc.serviceAgents == "") {
				t.Error("wrong managed block at Git root")
			}
		})
	}
}

func TestIgnoreRulesCannotReplaceHarnessFiles(t *testing.T) {
	for _, name := range []string{".pi/settings.json", ".cursor/hooks.json", ".claude/settings.json", ".codex/hooks.json", ".pi/extensions/modernpath.ts", "team/settings.json"} {
		t.Run(name, func(t *testing.T) {
			root := chdirTemp(t)
			const original = `{"theme":"user"}`
			writeTestFile(t, root, name, original)
			if name == "team/settings.json" {
				if err := os.Mkdir(".pi", 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("../"+name, ".pi/settings.json"); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(name, ".gitignore"); err != nil {
				t.Fatal(err)
			}
			if err := addToGitignore(root); err == nil {
				t.Error("allowed ignore rules in harness file")
			}
			if got := settingsText(t, name); got != original {
				t.Error("modified harness file")
			}
		})
	}
}

func TestLinkedIgnoreCannotCorruptAnotherProjectsSettings(t *testing.T) {
	for _, tc := range []struct{ project, settings, target string }{
		{".", "services/api/.pi/settings.json", ""},
		{"services/ui", "services/api/.codex/hooks.json", ""},
		{"services/ui", "services/api/.pi/extensions/modernpath.ts", ""},
		{"services/api", ".pi/settings.json", "services/api/team"},
		{"services/api", "services/.claude/settings.json", "services/api/team"},
		{".", "services/api/.cursor/hooks.json", "services/api/team"},
		{"services/ui", "services/api/.codex/hooks.json", "shared/team"},
		{"services/ui", "services/api/.pi/extensions/modernpath.ts", "shared/extension"},
	} {
		t.Run(tc.project+"-"+tc.settings, func(t *testing.T) {
			root := t.TempDir()
			if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
				t.Fatal(err)
			}
			location := tc.target
			if location == "" {
				location = tc.settings
			}
			body := `{"personal":"setting"}`
			if strings.HasSuffix(tc.settings, ".ts") {
				body = piManagedHeader + "\nexport default function team() {}\n"
			}
			writeTestFile(t, root, location, body)
			linkToFile := func(name string) {
				t.Helper()
				link := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(root, location), link); err != nil {
					t.Fatal(err)
				}
			}
			if tc.target != "" {
				linkToFile(tc.settings)
			}
			linkToFile(filepath.Join(tc.project, ".gitignore"))
			err := addToGitignore(filepath.Join(root, tc.project))
			if err == nil {
				t.Error("allowed cross-project settings collision")
			} else if !strings.HasPrefix(tc.target, "shared/") && !strings.Contains(err.Error(), "shares a destination") {
				t.Errorf("missed path collision: %v", err)
			}
			for _, name := range []string{filepath.Join(tc.project, ".gitignore"), tc.settings} {
				if name == location {
					continue
				}
				if got, err := os.Readlink(filepath.Join(root, name)); err != nil || got != filepath.Join(root, location) {
					t.Errorf("changed link %s", name)
				}
			}
			if got := settingsText(t, filepath.Join(root, tc.settings)); got != body {
				t.Error("modified service file")
			}
		})
	}
}
