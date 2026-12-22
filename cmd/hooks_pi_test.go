package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

func selectPiOnly(t *testing.T) agentConfig {
	t.Helper()
	hooksPi = true
	t.Cleanup(func() { hooksPi = false })
	return hookAgents["pi"]
}

// REQ-CROSS-395: store-backed installation retires only Pi's file-sync family.
func TestPiInstallMergesSkillsWithoutClobberingSettings(t *testing.T) {
	chdirTemp(t)
	agent := hookAgents["pi"]
	if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"theme":"mono","skills":["./mine"]}`
	if err := os.WriteFile(agent.configPath, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installForAgent(agent); err != nil {
		t.Fatal(err)
	}
	got := settingsText(t, agent.configPath)
	if !strings.Contains(got, `"theme"`) || !strings.Contains(got, "./mine") || !strings.Contains(got, piSkillsPath) {
		t.Fatalf("Pi settings merge lost user keys or the skills pointer: %s", got)
	}
}

func TestPiInstallRefusesAMalformedSettingsFile(t *testing.T) {
	chdirTemp(t)
	agent := hookAgents["pi"]
	if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	const broken = `{"skills": [}`
	if err := os.WriteFile(agent.configPath, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installForAgent(agent); err == nil {
		t.Fatal("malformed .pi/settings.json must not be treated as empty")
	}
	if got := settingsText(t, agent.configPath); got != broken {
		t.Fatalf("installer rewrote a file it could not parse:\n%s", got)
	}
}

func TestDetectInstalledAgentsFindsPi(t *testing.T) {
	chdirTemp(t)
	if err := os.Mkdir(".pi", 0o755); err != nil {
		t.Fatal(err)
	}
	got := detectInstalledAgents()
	found := false
	for _, key := range got {
		if key == "pi" {
			found = true
		}
	}
	if !found {
		t.Fatalf("detectInstalledAgents missed .pi: %v", got)
	}
}

func TestPiSkillsMergeIsIdempotent(t *testing.T) {
	chdirTemp(t)
	agent := hookAgents["pi"]
	if err := installForAgent(agent); err != nil {
		t.Fatal(err)
	}
	if err := installForAgent(agent); err != nil {
		t.Fatal(err)
	}
	raw := settingsText(t, agent.configPath)
	var settings map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		t.Fatal(err)
	}
	skills, _ := settings["skills"].([]interface{})
	count := 0
	for _, entry := range skills {
		text, _ := entry.(string)
		if text == piSkillsPath {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("reinstall duplicated the skills pointer (%d): %s", count, raw)
	}
}

// SR-1598: execute the actual generated source; Pi and model services are not test dependencies.
func TestPiGeneratedExtension(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal("Node.js is required to verify the generated Pi extension (Pi itself is not required)")
	}
	extension := filepath.Join(t.TempDir(), "modernpath.mjs")
	if err := os.WriteFile(extension, []byte(piExtensionSource()), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"success", "empty", "malformed", "nonzero", "null-status", "spawn-error", "timeout", "throws", "custom"} {
		t.Run(scenario, func(t *testing.T) {
			out, err := exec.Command(node, "testdata/pi-extension-harness.mjs", extension, scenario).CombinedOutput()
			if err != nil {
				t.Fatalf("generated extension contract: %v\n%s", err, out)
			}
		})
	}
}

// SR-1599: all diagnostic surfaces must agree after real installation.
func TestPiInstalledContextDiagnostics(t *testing.T) {
	for _, settings := range []bool{true, false} {
		t.Run(fmt.Sprintf("settings=%t", settings), func(t *testing.T) {
			chdirTemp(t)
			agent := selectPiOnly(t)
			pathDir := t.TempDir()
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(executable, filepath.Join(pathDir, "modernpath")); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", pathDir)
			if err := installPi(agent); err != nil {
				t.Fatal(err)
			}
			if !settings {
				if err := os.Remove(agent.configPath); err != nil {
					t.Fatal(err)
				}
			}
			t.Run("state", func(t *testing.T) {
				if got := contextFamilyState(agent); got != hookStateConfigured {
					t.Fatalf("fresh Pi install state = %s, want configured", got)
				}
			})
			t.Run("status", func(t *testing.T) {
				stdout, stderr, err := runAskStreams(t, "hooks", "status")
				if err != nil {
					t.Fatalf("status: %v %s", err, stderr)
				}
				got := stdout + stderr
				if !strings.Contains(got, "Pi: configured") || !strings.Contains(got, "trusted") {
					t.Fatalf("status must recognize Pi and explain trust:\n%s", got)
				}
			})
			t.Run("doctor-text", func(t *testing.T) {
				output := captureCLIOutput(t)
				cmd := hooksTestCmd()
				cmd.Flags().Bool("json", false, "")
				addRecordReadFlags(cmd)
				if err := runHooksDoctor(cmd, nil); err != nil {
					t.Fatal(err)
				}
				got := output()
				if !strings.Contains(got, "Pi: context hook wired") || !strings.Contains(got, "Pi: project .pi/ loads only after the project is trusted") {
					t.Fatalf("doctor must recognize Pi independently of optional settings and explain trust:\n%s", got)
				}
			})
			t.Run("doctor-json", func(t *testing.T) {
				stdout, stderr, err := runAskStreams(t, "hooks", "doctor", "--json")
				if err != nil {
					t.Fatalf("doctor JSON: %v %s", err, stderr)
				}
				var report struct {
					Agents []struct {
						Agent   string `json:"agent"`
						Context string `json:"context_hook"`
					} `json:"agents"`
				}
				if err := json.Unmarshal([]byte(stdout), &report); err != nil {
					t.Fatal(err)
				}
				for _, row := range report.Agents {
					if row.Agent == "Pi" {
						if row.Context != string(hookStateConfigured) {
							t.Fatalf("Pi JSON context = %s, want configured", row.Context)
						}
						return
					}
				}
				t.Fatal("Pi missing from doctor JSON")
			})
		})
	}
}

func TestPiContextRecognitionPreservesUnmanagedExtensions(t *testing.T) {
	chdirTemp(t)
	agent := hookAgents["pi"]
	if got := contextFamilyState(agent); got != hookStateAbsent {
		t.Fatalf("missing extension = %s", got)
	}
	if err := os.MkdirAll(agent.hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"export default function () {}", piManagedHeader + "\nexport default function () {}", strings.Replace(piExtensionSource(), piManagedHeader, "// user-owned", 1)} {
		if err := os.WriteFile(piExtensionPath(agent), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := contextFamilyState(agent); got == hookStateConfigured {
			t.Fatalf("unrelated or unmanaged extension reported configured: %s", source)
		}
		if removed, err := uninstallPiContext(agent); err != nil || removed {
			t.Fatalf("uninstall removed unmanaged extension: %v %t", err, removed)
		}
		if got := settingsText(t, piExtensionPath(agent)); got != source {
			t.Fatal("uninstall changed unmanaged extension")
		}
	}
}

func TestPiUninstallRemovesGeneratedContextOnly(t *testing.T) {
	chdirTemp(t)
	agent := hookAgents["pi"]
	if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agent.configPath, []byte(`{"theme":"mono","skills":["./mine"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installPi(agent); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(agent.hooksDir, "custom.ts")
	if err := os.WriteFile(custom, []byte("// user extension"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := uninstallPi(agent); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(piExtensionPath(agent)); !os.IsNotExist(err) {
		t.Fatalf("generated context extension remains: %v", err)
	}
	if got := settingsText(t, custom); got != "// user extension" {
		t.Fatal("uninstall changed unrelated extension")
	}
	if got := settingsText(t, agent.configPath); !strings.Contains(got, "mono") || !strings.Contains(got, "./mine") || strings.Contains(got, piSkillsPath) {
		t.Fatalf("uninstall failed to preserve user settings: %s", got)
	}
}

// SR-5256 (6dea179d): Pi uses ../.agents/skills and migrates exact legacy ../.claude/skills without duplicating or touching user entries.
func TestPiInstallMigratesLegacyClaudeSkillsPointer(t *testing.T) {
	if piSkillsPath != "../.agents/skills" {
		t.Fatalf("Pi skills pointer must target ../.agents/skills, got path=%q", piSkillsPath)
	}
	chdirTemp(t)
	agent := hookAgents["pi"]
	if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"theme":"mono","skills":["./mine","../.claude/skills"]}`
	if err := os.WriteFile(agent.configPath, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := installForAgent(agent); err != nil {
		t.Fatal(err)
	}
	if err := installForAgent(agent); err != nil {
		t.Fatal(err)
	}
	raw := settingsText(t, agent.configPath)
	if !strings.Contains(raw, `"theme"`) || !strings.Contains(raw, "./mine") {
		t.Fatalf("migration lost user settings: %s", raw)
	}
	if strings.Contains(raw, `"../.claude/skills"`) {
		t.Fatalf("legacy ../.claude/skills pointer must be removed on upgrade: %s", raw)
	}
	var settings map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		t.Fatal(err)
	}
	skills, _ := settings["skills"].([]interface{})
	count := 0
	for _, entry := range skills {
		if text, _ := entry.(string); text == "../.agents/skills" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly one ../.agents/skills entry, got %d: %s", count, raw)
	}
}

// SR-5256 (0003a345): hooks uninstall removes legacy-only ../.claude/skills entries too.
func TestPiUninstallRemovesLegacyOnlyClaudeSkillsPointer(t *testing.T) {
	chdirTemp(t)
	agent := hookAgents["pi"]
	if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"theme":"mono","skills":["./mine","../.claude/skills"]}`
	if err := os.WriteFile(agent.configPath, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	removed, err := uninstallPi(agent)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("uninstallPi must report removing legacy Pi skills entry")
	}
	got := settingsText(t, agent.configPath)
	if !strings.Contains(got, "mono") || !strings.Contains(got, "./mine") || strings.Contains(got, `"../.claude/skills"`) {
		t.Fatalf("uninstall failed to remove legacy pointer while preserving user settings: %s", got)
	}
}

// SR-5256 (6dea179d, 0003a345): exact matching preserves user skill entries that
// happen to contain .claude/skills or .agents/skills substrings.
func TestPiExactMatchPreservesUserSkillPathsContainingSubstrings(t *testing.T) {
	t.Run("install preserves user substring entries and still adds managed entry", func(t *testing.T) {
		chdirTemp(t)
		agent := hookAgents["pi"]
		if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
			t.Fatal(err)
		}
		seed := `{"theme":"mono","skills":["~/.claude/skills","~/.agents/skills","~/extra/.agents/skills","../.claude/skills"]}`
		if err := os.WriteFile(agent.configPath, []byte(seed), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := installForAgent(agent); err != nil {
			t.Fatal(err)
		}
		var settings map[string]interface{}
		if err := json.Unmarshal([]byte(settingsText(t, agent.configPath)), &settings); err != nil {
			t.Fatal(err)
		}
		rawSkills, ok := settings["skills"].([]interface{})
		if !ok {
			t.Fatalf("skills key missing after uninstall: %v", settings)
		}
		got := make([]string, 0)
		for _, entry := range rawSkills {
			got = append(got, entry.(string))
		}
		want := []string{"~/.claude/skills", "~/.agents/skills", "~/extra/.agents/skills", "../.agents/skills"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("skills = %v, want %v", got, want)
		}
	})

	t.Run("uninstall removes only exact managed entries and preserves user substring entries", func(t *testing.T) {
		chdirTemp(t)
		agent := hookAgents["pi"]
		if err := os.MkdirAll(filepath.Dir(agent.configPath), 0o755); err != nil {
			t.Fatal(err)
		}
		seed := `{"theme":"mono","skills":["~/.claude/skills","~/.agents/skills","../.agents/skills","../.claude/skills"]}`
		if err := os.WriteFile(agent.configPath, []byte(seed), 0o644); err != nil {
			t.Fatal(err)
		}
		removed, err := uninstallPi(agent)
		if err != nil {
			t.Fatal(err)
		}
		if len(removed) == 0 {
			t.Fatal("uninstallPi must report removing managed Pi skills entries")
		}
		var settings map[string]interface{}
		if err := json.Unmarshal([]byte(settingsText(t, agent.configPath)), &settings); err != nil {
			t.Fatal(err)
		}
		rawSkills, ok := settings["skills"].([]interface{})
		if !ok {
			t.Fatalf("skills key missing after uninstall: %v", settings)
		}
		got := make([]string, 0)
		for _, entry := range rawSkills {
			got = append(got, entry.(string))
		}
		want := []string{"~/.claude/skills", "~/.agents/skills"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("skills after uninstall = %v, want %v", got, want)
		}

		// A second uninstall when only user entries remain must remove nothing.
		removedAgain, err := uninstallPi(agent)
		if err != nil {
			t.Fatal(err)
		}
		if len(removedAgain) != 0 {
			t.Fatalf("uninstallPi must not touch user-only substring entries, removed=%v", removedAgain)
		}
	})
}

// A working legacy checkout must stay usable until the new kit is ready.
func TestPiUpgradeOrder(t *testing.T) {
	for _, broken := range []string{"absent", "partial", "conflict", "bad-manifest", "edited-reference"} {
		t.Run(broken, func(t *testing.T) {
			root := chdirTemp(t)
			agent := hookAgents["pi"]
			const seed = `{"theme":"dark","skills":["../.claude/skills","./mine"]}`
			const extension = "// modernpath-managed\n// prior extension"
			writeTestFile(t, root, agent.configPath, seed)
			writeTestFile(t, root, piExtensionPath(agent), extension)
			writeTestFile(t, root, ".claude/skills/rdd-start/SKILL.md", "legacy")
			switch broken {
			case "partial":
				writeTestFile(t, root, ".agents/skills/company/SKILL.md", "mine")
			case "conflict":
				writeTestFile(t, root, ".agents/skills/rdd-start/SKILL.md", "mine")
				if _, err := kit.Install(root); err == nil {
					t.Fatal("expected kit conflict")
				}
			case "bad-manifest":
				writeTestFile(t, root, ".modernpath/skill-references.json", "[")
			case "edited-reference":
				if _, err := kit.Install(root); err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, root, ".agents/skills/rdd-epic-plan/references/retirement.md", "edited")
			}
			if err := installForAgent(agent); err == nil || !strings.Contains(err.Error(), "modernpath install and modernpath install --check before modernpath hooks install --pi") {
				t.Errorf("expected migration guidance: %v", err)
			}
			if settingsText(t, agent.configPath) != seed || settingsText(t, piExtensionPath(agent)) != extension {
				t.Error("changed working Pi setup before migration was possible")
			}
			if broken == "bad-manifest" {
				if err := os.Remove(".modernpath/skill-references.json"); err != nil {
					t.Fatal(err)
				}
			}
			if broken == "conflict" {
				if err := os.Remove(".agents/skills/rdd-start/SKILL.md"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := kit.Install(root); err != nil {
				t.Fatal(err)
			}
			if err := installForAgent(agent); err != nil {
				t.Fatal(err)
			}
			got := settingsText(t, agent.configPath)
			if strings.Contains(got, piLegacySkillsPath) || strings.Count(got, piSkillsPath) != 1 || !strings.Contains(got, "./mine") {
				t.Errorf("unexpected migration %s", got)
			}
			if _, err := uninstallPi(agent); err != nil {
				t.Fatal(err)
			}
			if drift, err := kit.Check(root); err != nil || len(drift) > 0 {
				t.Errorf("hook removal broke native skills %v %v", drift, err)
			}
		})
	}
}

func TestPiRejectsInvalidSkillListBeforeChangingExtension(t *testing.T) {
	root := chdirTemp(t)
	agent := hookAgents["pi"]
	const seed = `{"skills":"./mine"}`
	writeTestFile(t, root, agent.configPath, seed)
	if err := installPi(agent); err == nil {
		t.Error("replaced a non-array skills value")
	}
	if settingsText(t, agent.configPath) != seed {
		t.Error("overwrote settings")
	}
	if _, err := os.Stat(piExtensionPath(agent)); !os.IsNotExist(err) {
		t.Error("unexpected extension")
	}
}

func TestPiUsesWorkspaceCLI(t *testing.T) {
	root := chdirTemp(t)
	extension := filepath.Join(root, ".pi/extensions/modernpath.mjs")
	writeTestFile(t, root, ".pi/extensions/modernpath.mjs", piExtensionSource())
	// Consume the request before exiting, as the real CLI does. Otherwise
	// spawnSync can get EPIPE while writing the prompt to a fast stub.
	const stub = `#!/bin/sh
[ "$*" = "context --hook UserPromptSubmit" ] || exit 1
read -r request || [ -n "$request" ] || exit 1
echo '{"hookSpecificOutput":{"additionalContext":"%s"}}'
`
	for name, value := range map[string]string{hooksBinaryRel: "workspace", "bin/modernpath": "path"} {
		writeTestFile(t, root, name, fmt.Sprintf(stub, value))
		if err := os.Chmod(name, 0755); err != nil {
			t.Fatal(err)
		}
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	const probe = `import register from "./modernpath.mjs";
	let handler;
	register({on(_, cb) {handler = cb}});
	if (handler({prompt: "local test"})?.message.content !== process.argv[1]) process.exit(1);`
	for _, want := range []string{"workspace", "path"} {
		if want == "path" {
			if err := os.Remove(hooksBinaryRel); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command(node, "--input-type=module", "-e", probe, want)
		cmd.Dir = filepath.Dir(extension)
		cmd.Env = []string{"PATH=" + filepath.Join(root, "bin")}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Pi did not use %s CLI: %v %s", want, err, out)
		}
	}
}

func TestPiCommandKeepsOldSetupUntilInstallSucceeds(t *testing.T) {
	root := chdirTemp(t)
	initializeHooksRetirementWorkspace(t)
	pi := hookAgents["pi"]
	const seed = `{"skills":["../.claude/skills","./custom"]}`
	writeTestFile(t, root, pi.configPath, seed)
	writeTestFile(t, root, ".claude/skills/rdd-start/SKILL.md", "previous version")
	// Representative of the older managed extension that invokes the PATH copy.
	writeTestFile(t, root, piExtensionPath(pi), piManagedHeader+"\n"+`spawnSync("modernpath", ["context", "--hook", "UserPromptSubmit"])`)
	if _, warn, err := runAskStreams(t, "hooks", "doctor"); err != nil || !strings.Contains(warn, "Pi extension uses PATH") {
		t.Errorf("stale Pi extension was not diagnosed: %v", err)
	}
	if stdout, _, err := runAskStreams(t, "hooks", "install", "--pi", "--json"); err == nil || !strings.Contains(stdout, "modernpath install") {
		t.Errorf("premature hook migration: %v %s", err, stdout)
	}
	if settingsText(t, pi.configPath) != seed {
		t.Fatal("dropped working settings")
	}
	if _, _, err := runAskStreams(t, "install"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runAskStreams(t, "hooks", "install", "--pi", "--json"); err != nil {
		t.Fatal(err)
	}
	if got := settingsText(t, pi.configPath); strings.Contains(got, piLegacySkillsPath) || !strings.Contains(got, piSkillsPath) {
		t.Fatal(got)
	}
	if _, _, err := runAskStreams(t, "hooks", "uninstall", "--json"); err != nil {
		t.Fatal(err)
	}
	if got := settingsText(t, pi.configPath); strings.Contains(got, piSkillsPath) || !strings.Contains(got, "./custom") {
		t.Fatal(got)
	}
	if _, _, err := runAskStreams(t, "install", "--check"); err != nil {
		t.Fatal(err)
	}
}

func TestPiSettingsKeepUnownedFiles(t *testing.T) {
	root := chdirTemp(t)
	pi := hookAgents["pi"]
	const seed = `{"skills":["./team"]}`
	writeTestFile(t, root, pi.configPath, seed)
	if err := os.Link(pi.configPath, "saved-settings"); err != nil {
		t.Fatal(err)
	}
	if err := installPi(pi); err != nil {
		t.Fatal(err)
	}
	if got := settingsText(t, "saved-settings"); got != seed {
		t.Error("a hard-linked settings backup was changed")
	}
	writeTestFile(t, root, pi.configPath, "{")
	if _, err := uninstallPi(pi); err == nil {
		t.Fatal("expected invalid settings error")
	}
	if _, err := os.Stat(piExtensionPath(pi)); err != nil {
		t.Error("uninstall removed extension despite unreadable settings")
	}
}

func TestPiInstallRespectsCustomerExtension(t *testing.T) {
	root := chdirTemp(t)
	pi := hookAgents["pi"]
	const mine = "// project-owned"
	writeTestFile(t, root, piExtensionPath(pi), mine)
	if err := installPi(pi); err == nil {
		t.Error("overwrote a custom extension")
	}
	if err := writePiExtension(pi, false); err != nil {
		t.Fatal(err)
	}
	if got := settingsText(t, piExtensionPath(pi)); got != mine {
		t.Fatal("changed customer extension")
	}
}

func TestPiChecksOwnershipBeforeCleanup(t *testing.T) {
	root := chdirTemp(t)
	pi := hookAgents["pi"]
	for _, prefix := range []string{"// project-owned\n", "// modernpath-managed-custom\n"} {
		source := prefix + piExtensionSource()
		writeTestFile(t, root, piExtensionPath(pi), source)
		if err := installPi(pi); err == nil {
			t.Error("overwrote a custom extension")
		}
		if _, err := uninstallPi(pi); err != nil {
			t.Fatal(err)
		}
		if body, err := os.ReadFile(piExtensionPath(pi)); err != nil || string(body) != source {
			t.Error("changed a customer extension that mentions the managed header")
		}
	}
}

func TestPiWarnsAboutClaudeOnlySkills(t *testing.T) {
	root := chdirTemp(t)
	initializeHooksRetirementWorkspace(t)
	if _, err := kit.Install(root); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, root, ".claude/skills/team/SKILL.md", "team skill")
	writeTestFile(t, root, hookAgents["pi"].configPath, `{"skills":["../.claude/skills"]}`)
	out, warn, err := runAskStreams(t, "hooks", "install", "--pi", "--json")
	if err != nil || !json.Valid([]byte(out)) || !strings.Contains(warn, "../.claude/skills/team") {
		t.Errorf("missing Pi custom path guidance: %v %s", err, warn)
	}
	if got := settingsText(t, ".claude/skills/team/SKILL.md"); got != "team skill" {
		t.Fatal("changed customer skill")
	}
}

func TestLinkedHarnessSettings(t *testing.T) {
	for _, name := range []string{"pi", "codex", "claude", "cursor"} {
		t.Run(name, func(t *testing.T) {
			root := chdirTemp(t)
			initializeHooksRetirementWorkspace(t)
			agent := hookAgents[name]
			const real = "team/settings.json"
			writeTestFile(t, root, real, `{"theme":"custom"}`)
			if err := os.Chmod(real, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(agent.configPath), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("../"+real, agent.configPath); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"hooks", "install", "--" + name, "--json"}, {"hooks", "uninstall", "--json"}} {
				if out, stderr, err := runAskStreams(t, args...); err != nil {
					t.Fatalf("%v %v %s %s", args, err, out, stderr)
				}
				if dst, err := os.Readlink(agent.configPath); err != nil || dst != "../"+real {
					t.Fatalf("lost link %v %s", err, dst)
				}
				if info, err := os.Stat(real); err != nil || info.Mode().Perm() != 0600 {
					t.Fatal("lost file mode")
				}
				body := settingsText(t, real)
				if !strings.Contains(body, "custom") || strings.Contains(body, "modernpath") != (args[1] == "install" && name != "pi") || strings.Contains(body, piSkillsPath) != (args[1] == "install" && name == "pi") {
					t.Fatalf("%v: %s", args, body)
				}
			}
		})
	}
}
