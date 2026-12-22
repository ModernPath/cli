package cmd

// Pi (https://pi.dev) has no Claude-style hooks JSON. Context hooks land
// as one generated TypeScript extension that calls the installed CLI — the
// same "no tracked script" rule as the other agents. Skills are a settings
// pointer at the copies `modernpath install` writes under `.agents/skills/`
// (SR-5256, leaving `.claude/skills/` solely for Claude Code).

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/modernpath/cli/internal/kit"
)

const (
	piExtensionName    = "modernpath.ts"
	piManagedHeader    = kit.PiManagedHeader
	piSkillsPath       = "../.agents/skills"
	piLegacySkillsPath = "../.claude/skills"
	piContextEventName = "UserPromptSubmit"
)

func piExtensionPath(agent agentConfig) string {
	return filepath.Join(agent.hooksDir, piExtensionName)
}

func installPi(agent agentConfig) error {
	// Validate the migration before touching a working extension or its
	// settings. Updating the binary alone does not update a checkout.
	settings, err := mergePiSkills(agent)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(agent.hooksDir, 0o755); err != nil {
		return fmt.Errorf("failed to create %s: %w", agent.hooksDir, err)
	}
	if err := writePiExtension(agent, !hooksNoContext); err != nil {
		return err
	}
	return writeSettingsFile(agent.configPath, settings)
}

func writePiExtension(agent agentConfig, enabled bool) error {
	path := piExtensionPath(agent)
	if !enabled {
		_, err := uninstallPiContext(agent)
		return err
	}
	if body, err := os.ReadFile(path); err == nil && !kit.ManagedPiExtension(string(body)) {
		return fmt.Errorf("cannot replace %s: move the custom extension first", path)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	return kit.WriteProjectFile(path, []byte(piExtensionSource()))
}

func hasLegacyPiPath(skills []interface{}) bool {
	for _, entry := range skills {
		if entry == piLegacySkillsPath {
			return true
		}
	}
	return false
}

// install and hooks doctor must not report a healthy migration just because
// a context extension exists. Keep settings changes in hooks install.
func warnLegacyPiPath() {
	agent := hookAgents["pi"]
	if ext, err := os.ReadFile(piExtensionPath(agent)); err == nil && kit.ManagedPiExtension(string(ext)) && strings.Contains(string(ext), `spawnSync("modernpath",`) {
		printWarning("The older Pi extension uses PATH. After checking the installed kit, run modernpath hooks install --pi to use the workspace CLI.")
	}
	settings, err := readSettingsForMerge(agent.configPath)
	if err != nil {
		return
	}
	skills, _ := settings["skills"].([]interface{})
	if hasLegacyPiPath(skills) {
		printWarning("Pi still loads ../.claude/skills. After modernpath install and modernpath install --check succeed, run modernpath hooks install --pi to avoid duplicate skills.")
	}
}

// The legacy directory can exist without a current mirror, or the mirror
// may contain only a user's own skills after install refused a collision.
func checkPiMigration() error {
	if _, err := os.Stat(".claude/skills"); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	drift, err := kit.Check(root)
	if err != nil {
		return fmt.Errorf("cannot check Pi skills: %w. Fix the reported problem, then run modernpath install and modernpath install --check before modernpath hooks install --pi", err)
	}
	for _, file := range drift {
		if strings.HasPrefix(file, ".agents/skills/") {
			return fmt.Errorf("Pi still needs ../.claude/skills because %s is missing or changed. Run modernpath install and modernpath install --check before modernpath hooks install --pi", file)
		}
	}
	return nil
}

// Removing the old project pointer also changes discovery of Claude-only
// skills. Name the paths the user can retain without adding the whole tree.
func warnPiCustomSkills(skills []interface{}) {
	entries, err := os.ReadDir(".claude/skills")
	if err != nil {
		return
	}
	for _, entry := range entries {
		rel := filepath.Join(entry.Name(), "SKILL.md")
		if _, err := os.Stat(filepath.Join(".claude/skills", rel)); err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(".agents/skills", rel)); !os.IsNotExist(err) {
			continue
		}
		dir := piLegacySkillsPath + "/" + entry.Name()
		if !slices.Contains(skills, any(dir)) {
			printWarning("To keep using %s in Pi, list that folder separately in .pi/settings.json.", dir)
		}
	}
}

// SR-5256: only the two exact project pointers belong to this adapter.
func mergePiSkills(agent agentConfig) (map[string]interface{}, error) {
	if _, err := settingsDestination(agent.configPath); err != nil {
		return nil, err
	}
	settings, err := readSettingsForMerge(agent.configPath)
	if err != nil {
		return nil, err
	}
	skills, ok := settings["skills"].([]interface{})
	if !ok && settings["skills"] != nil {
		return nil, fmt.Errorf("%s: skills must be a JSON array", agent.configPath)
	}
	if hasLegacyPiPath(skills) {
		if err := checkPiMigration(); err != nil {
			return nil, err
		}
		warnPiCustomSkills(skills)
	}
	filtered := make([]interface{}, 0, len(skills)+1)
	hasCurrent := false
	for _, entry := range skills {
		text, _ := entry.(string)
		if text == piLegacySkillsPath {
			continue
		}
		if text == piSkillsPath {
			if hasCurrent {
				continue
			}
			hasCurrent = true
		}
		filtered = append(filtered, entry)
	}
	if !hasCurrent {
		filtered = append(filtered, piSkillsPath)
	}
	settings["skills"] = filtered
	return settings, nil
}

func piSkillsListed(skills []interface{}) bool {
	for _, entry := range skills {
		text, _ := entry.(string)
		if text == piSkillsPath {
			return true
		}
	}
	return false
}

func piAnyManagedSkillsListed(skills []interface{}) bool {
	for _, entry := range skills {
		text, _ := entry.(string)
		if text == piSkillsPath || text == piLegacySkillsPath {
			return true
		}
	}
	return false
}

func uninstallPi(agent agentConfig) (removed []string, err error) {
	// Leave a working extension in place if settings cannot be updated.
	if ok, err := uninstallPiSkills(agent); err != nil {
		return removed, err
	} else if ok {
		removed = append(removed, agent.name+" (skills)")
	}
	if ok, err := uninstallPiRetiredHooks(agent); err != nil {
		return removed, err
	} else if ok {
		removed = append(removed, agent.name+" (retired hooks)")
	}
	if ok, err := uninstallPiContext(agent); err != nil {
		return removed, err
	} else if ok {
		removed = append(removed, agent.name+" (context)")
	}
	return removed, nil
}

func uninstallPiRetiredHooks(agent agentConfig) (bool, error) {
	if !hasRetiredPiHook(agent) {
		return false, nil
	}
	if err := os.Remove(piExtensionPath(agent)); err != nil && !os.IsNotExist(err) {
		return false, err
	}
	return true, nil
}

func hasRetiredPiHook(agent agentConfig) bool {
	raw, err := os.ReadFile(piExtensionPath(agent))
	if err != nil {
		return false
	}
	text := string(raw)
	if !kit.ManagedPiExtension(text) {
		return false
	}
	return strings.Contains(text, "check --hook") ||
		strings.Contains(text, "your-move --hook") ||
		strings.Contains(text, `["check", "--hook"`) ||
		strings.Contains(text, `["your-move", "--hook"`)
}

func uninstallPiContext(agent agentConfig) (bool, error) {
	if piExtensionState(agent, contextHookMarker) != hookStateConfigured {
		return false, nil
	}
	if err := os.Remove(piExtensionPath(agent)); err != nil && !os.IsNotExist(err) {
		return false, err
	}
	return true, nil
}

// SR-5256 (0003a345): remove only exact current ../.agents/skills and legacy
// ../.claude/skills entries while preserving user settings and skills.
func uninstallPiSkills(agent agentConfig) (bool, error) {
	settings, err := readSettingsForMerge(agent.configPath)
	if err != nil {
		return false, err
	}
	skills, _ := settings["skills"].([]interface{})
	if !piAnyManagedSkillsListed(skills) {
		return false, nil
	}
	kept := make([]interface{}, 0, len(skills))
	for _, entry := range skills {
		text, _ := entry.(string)
		if text == piSkillsPath || text == piLegacySkillsPath {
			continue
		}
		kept = append(kept, entry)
	}
	if len(kept) == 0 {
		delete(settings, "skills")
	} else {
		settings["skills"] = kept
	}
	if err := writeSettingsFile(agent.configPath, settings); err != nil {
		return false, fmt.Errorf("cannot write %s: %w", agent.configPath, err)
	}
	return true, nil
}

func piExtensionState(agent agentConfig, marker string) hookFamilyState {
	raw, err := os.ReadFile(piExtensionPath(agent))
	if os.IsNotExist(err) {
		return hookStateAbsent
	}
	if err != nil {
		return hookStateInvalid
	}
	text := string(raw)
	matches := strings.Contains(text, marker) ||
		(marker == contextHookMarker && strings.Contains(text, `["context", "--hook", "UserPromptSubmit"]`))
	if !kit.ManagedPiExtension(text) {
		if matches {
			return hookStateLegacy
		}
		return hookStateAbsent
	}
	if matches {
		return hookStateConfigured
	}
	return hookStateAbsent
}

func reportPiStatus(agent agentConfig) {
	if contextFamilyInstalled(agent) {
		printSuccess("  Context hook: installed (%s)\n", piExtensionPath(agent))
	} else {
		printWarning("  Context hook: not installed\n")
	}
	if piSkillsInstalled(agent) {
		printSuccess("  Skills: pointed at %s\n", piSkillsPath)
	} else {
		printWarning("  Skills: not pointed at %s\n", piSkillsPath)
	}
	printInfo("  Trust/execution: Pi loads project .pi/ only after the project is trusted.\n")
}

func piSkillsInstalled(agent agentConfig) bool {
	settings, err := readSettingsForMerge(agent.configPath)
	if err != nil {
		return false
	}
	skills, _ := settings["skills"].([]interface{})
	return piSkillsListed(skills)
}

func piExtensionSource() string {
	return piManagedHeader + ` — rewritten by modernpath hooks install. Do not edit.
import { spawnSync } from "node:child_process";
import { accessSync, constants, statSync } from "node:fs";
import { fileURLToPath } from "node:url";

function modernpathBinary() {
  try {
    const binary = fileURLToPath(new URL("../../.modernpath/hooks/modernpath", import.meta.url));
    accessSync(binary, constants.X_OK);
    if (statSync(binary).isFile()) return binary;
  } catch {
    // The workspace link is optional, including on Windows.
  }
  return "modernpath";
}

export default function (pi) {
  pi.on("before_agent_start", (event) => {
    if (typeof event.prompt !== "string" || !event.prompt) return;
    try {
      const result = spawnSync(modernpathBinary(), ["context", "--hook", "UserPromptSubmit"], {
        input: JSON.stringify({ prompt: event.prompt }),
        encoding: "utf8", stdio: ["pipe", "pipe", "ignore"], timeout: 30000,
      });
      if (result.status !== 0 || result.error) return;
      const context = JSON.parse(result.stdout || "{}")?.hookSpecificOutput?.additionalContext || "";
      if (!context) return;
      return { message: { customType: "modernpath", content: context, display: false } };
    } catch { return; }
  });
}
`
}
