package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/modernpath/cli/internal/config"
	"github.com/spf13/cobra"
)

var hooksDoctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Report which modernpath the hooks will actually run",
	Long: `Reports every modernpath on PATH, which one wins, and whether the hooks
are wired to it.

Current hooks prefer the workspace link. If the link is unavailable, the
first modernpath on PATH wins. Reinstall older Pi hooks after upgrading the kit.`,
	RunE: runHooksDoctor,
}

func init() {
	hooksDoctorCmd.Flags().Bool("json", false, "Emit hook diagnostics as JSON")
	addRecordReadFlags(hooksDoctorCmd)
	hooksCmd.AddCommand(hooksDoctorCmd)
}

func hooksDoctorReport() map[string]any {
	root, _ := os.Getwd()
	linkedTarget, linked := hooksBinaryTarget(root)
	copies := pathCopies("modernpath", os.Getenv("PATH"), executableExists)
	if copies == nil {
		copies = []string{}
	}
	winner := ""
	if len(copies) > 0 {
		winner = copies[0]
	}
	runningIsWinner := winner != "" && runningIsPathWinner(winner)
	rows := make([]map[string]any, 0, len(hookAgents))
	for _, key := range []string{"claude", "cursor", "codex", "pi"} {
		agent := hookAgents[key]
		retiredHooks := false
		if agent.name == "Pi" {
			retiredHooks = hasRetiredPiHook(agent)
		} else {
			if raw, err := os.ReadFile(agent.configPath); err == nil {
				retiredHooks = hasRetiredHook(string(raw))
			}
		}
		rows = append(rows, map[string]any{
			"agent": agent.name, "config_path": agent.configPath,
			"context_hook": string(contextFamilyState(agent)), "retired_hooks": retiredHooks,
		})
	}
	var executable string
	if path, err := os.Executable(); err == nil {
		executable = path
	}
	return map[string]any{
		"workspace_linked": linked, "workspace_target": linkedTarget, "path_copies": copies,
		"path_winner": winner, "running_executable": executable, "running_is_path_winner": runningIsWinner,
		"initialized": config.IsInitialized(), "agents": rows,
	}
}

// pathCopies returns every executable named `name` on the given PATH, in the
// order the shell would consider them. The first is the one that runs; any
// others are shadowed.
func pathCopies(name, pathEnv string, exists func(string) bool) []string {
	var found []string
	seen := map[string]bool{}

	for _, dir := range strings.Split(pathEnv, string(os.PathListSeparator)) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if seen[candidate] || !exists(candidate) {
			continue
		}
		seen[candidate] = true
		found = append(found, candidate)
	}

	return found
}

// classifyCopies splits the shadowed copies into those that would run different
// code from the winner and those that cannot be read to find out.
//
// Being earlier on PATH and being out of date are different facts. Warning
// about the second on evidence of only the first is how a real staleness
// warning comes to be ignored.
func classifyCopies(winner string, others []string) (differing, unverifiable []string) {
	winnerSum, err := fileDigest(winner)
	if err != nil {
		// nothing can be compared against a winner we cannot read; saying so
		// beats reporting every other copy as fine or as broken
		return nil, append([]string(nil), others...)
	}

	for _, other := range others {
		sum, err := fileDigest(other)
		switch {
		case err != nil:
			unverifiable = append(unverifiable, other)
		case sum != winnerSum:
			differing = append(differing, other)
		}
	}
	return differing, unverifiable
}

func copyCount(n int) string {
	if n == 1 {
		return "1 other copy"
	}
	return fmt.Sprintf("%d other copies", n)
}

// Contents, not size or mtime: two builds minutes apart are routinely the same
// length, and that is exactly when a shadow is hardest to spot by eye.
func fileDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// runningIsPathWinner reports whether the process answering this command is the
// same file PATH resolves `modernpath` to.
//
// If either path cannot be resolved, compare the original paths instead.
func runningIsPathWinner(winner string) bool {
	exe, err := os.Executable()
	if err != nil {
		return true
	}
	a, errA := filepath.EvalSymlinks(exe)
	b, errB := filepath.EvalSymlinks(winner)
	if errA != nil || errB != nil {
		return exe == winner
	}
	return a == b
}

func executableExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// versionBelongsTo reports whether the running build's Version describes the
// file at path. Version is a fact about the running process; printing it
// beside another path asserts they are the same build, and that claim is
// earned two ways only: the path IS the running file, or its bytes are
// identical — the digest comparison the shadow report already pays for.
// Unreadable earns no claim; "cannot tell" is not "same".
func versionBelongsTo(path string) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if a, errA := filepath.EvalSymlinks(exe); errA == nil {
		if b, errB := filepath.EvalSymlinks(path); errB == nil && a == b {
			return true
		}
	}
	a, errA := fileDigest(exe)
	b, errB := fileDigest(path)
	return errA == nil && errB == nil && a == b
}

// versionSuffix is the version claim a path's report line may carry: the
// running Version when it belongs to that path, nothing otherwise — a line
// with no version makes no false one.
func versionSuffix(path string) string {
	if versionBelongsTo(path) {
		return fmt.Sprintf(" (version %s)", Version)
	}
	return ""
}

func runHooksDoctor(cmd *cobra.Command, args []string) error {
	allowed := []string{"workspace_linked", "workspace_target", "path_copies", "path_winner", "running_executable", "running_is_path_winner", "initialized", "agents"}
	if err := validateRecordSelection(cmd, allowed); err != nil {
		return err
	}
	warnLegacyPiPath()
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		selected, err := selectRecordFields(cmd, hooksDoctorReport(), allowed, allowed, []string{"initialized"})
		if err != nil {
			return err
		}
		return writeCommandJSON(cmd, selected)
	}
	full, _ := cmd.Flags().GetBool("full")
	if cmd.Flags().Changed("fields") || full {
		selected, err := selectRecordFields(cmd, hooksDoctorReport(), nil, allowed, nil)
		if err != nil {
			return err
		}
		return writeRecord(cmd, selected)
	}
	// The workspace link, when `hooks install` wrote one, is what the hooks in
	// this workspace run; PATH is the fallback for a workspace without it.
	linked := false
	if root, err := os.Getwd(); err == nil {
		if target, ok := hooksBinaryTarget(root); ok {
			linked = true
			printSuccess("%s → %s%s — this is the one the hooks in this workspace run\n", hooksBinaryRel, target, versionSuffix(target))
			if !versionBelongsTo(target) {
				printWarning("You are running a different build (version %s); 'modernpath hooks install' from the binary the hooks should run re-points the link\n", Version)
			}
		} else {
			printInfo("no %s link — the hooks resolve modernpath on the hook shell's PATH ('modernpath hooks install' writes the link)\n", hooksBinaryRel)
		}
	}

	copies := pathCopies("modernpath", os.Getenv("PATH"), executableExists)
	winnerRole := " — this is the one the hooks run"
	if linked {
		winnerRole = " — the fallback where the workspace link is absent"
	}

	switch len(copies) {
	case 0:
		if linked {
			printInfo("No modernpath on PATH — the hooks run the workspace link above.\n")
			break
		}
		printWarning("No modernpath found on PATH — the hooks are silent no-ops.\n")
		printInfo("Install with %s, then re-run 'modernpath hooks install'.\n", installAdvice(Version, runtime.GOOS))
		return nil
	case 1:
		printSuccess("modernpath: %s%s%s\n", copies[0], versionSuffix(copies[0]), winnerRole)
	default:
		printSuccess("modernpath: %s%s%s\n", copies[0], versionSuffix(copies[0]), winnerRole)

		differing, unverifiable := classifyCopies(copies[0], copies[1:])
		if len(differing) == 0 && len(unverifiable) == 0 {
			printSuccess("%s on PATH, all identical to it\n", copyCount(len(copies)-1))
			break
		}
		if len(differing) > 0 {
			printWarning("%s would run DIFFERENT code:\n", copyCount(len(differing)))
			for _, other := range differing {
				fmt.Printf("    %s\n", other)
			}
			advice := "scripts/install-local.sh writes all of them."
			if releasedBuild(Version) {
				advice = "Upgrade or remove the copies you do not use, each with the tool that installed it."
			}
			printInfo("Shadowed copies go stale silently. %s\n", advice)
		}
		if len(unverifiable) > 0 {
			printWarning("%s could not be read, so staleness cannot be ruled out:\n", copyCount(len(unverifiable)))
			for _, other := range unverifiable {
				fmt.Printf("    %s\n", other)
			}
		}
	}

	if len(copies) > 0 && !runningIsPathWinner(copies[0]) {
		if exe, err := os.Executable(); err == nil {
			printWarning("You are running %s (version %s). PATH resolves modernpath to %s.\n", exe, Version, copies[0])
		}
	}

	agents := detectInstalledAgents()
	if len(agents) == 0 {
		printWarning("No agent config directories found (.claude/.cursor/.codex/.pi).\n")
		return nil
	}

	for _, key := range agents {
		agent := hookAgents[key]
		if agent.name == "Pi" && hasRetiredPiHook(agent) {
			printWarning("Pi: retired managed check/your-move hooks remain in %s — re-run 'modernpath hooks install'.\n", piExtensionPath(agent))
		}
		// Pi loads project extensions even without its optional settings file.
		if agent.name == "Pi" {
			for _, f := range hookFamiliesFor(agent) {
				reportHookFamily(agent.name, f)
			}
			printInfo("Pi: project .pi/ loads only after the project is trusted.\n")
			continue
		}
		raw, err := os.ReadFile(agent.configPath)
		if err != nil {
			printWarning("%s: no hooks configured (%s)\n", agent.name, agent.configPath)
			continue
		}

		text := string(raw)
		if agent.name != "Pi" && hasRetiredHook(text) {
			printWarning("%s: retired ModernPath check/your-move or rdd-gate hooks remain configured — re-run 'modernpath hooks install' to remove them.\n", agent.name)
		}
		if agent.name == "Codex" {
			reportCodexDoctorFamily("context", contextFamilyState(agent))
			printInfo("Codex: review trusted/enabled state in /hooks; configuration alone does not prove execution.\n")
		} else {
			for _, f := range hookFamiliesFor(agent) {
				reportHookFamily(agent.name, f)
			}
		}

		if strings.Contains(text, agent.scriptName) {
			printWarning("%s: a hook still points at %s — a file this version does not write. Re-run 'modernpath hooks install'.\n",
				agent.name, agent.scriptName)
		}
	}

	reportRecentOutcomes()
	return nil
}

// familyState is one row of the doctor's per-agent report: the family, whether
// this agent can run it at all, and the same tri-state `hooks status` derives.
type familyState struct {
	name    string
	applies bool
	state   hookFamilyState
}

// hookFamiliesFor lists retained hook families for the doctor.
func hookFamiliesFor(agent agentConfig) []familyState {
	return []familyState{{name: "context", applies: true, state: contextFamilyState(agent)}}
}

// Codex reports a tri-state: configuration alone does not prove execution.
func reportCodexDoctorFamily(family string, state hookFamilyState) {
	if state == hookStateConfigured {
		printSuccess("Codex: %s configured\n", family)
		return
	}
	printWarning("Codex: %s %s\n", family, state)
}

func reportHookFamily(agentName string, f familyState) {
	switch {
	case !f.applies:
		printInfo("%s: %s hook not applicable (Claude Code only)\n", agentName, f.name)
	case f.state == hookStateConfigured:
		printSuccess("%s: %s hook wired\n", agentName, f.name)
	case f.state == hookStatePartial:
		printWarning("%s: %s hook PARTIALLY wired — re-run 'modernpath hooks install'\n", agentName, f.name)
	case f.state == hookStateLegacy:
		printWarning("%s: %s hook in the LEGACY script form — re-run 'modernpath hooks install'\n", agentName, f.name)
	case f.state == hookStateInvalid:
		printWarning("%s: %s hook config could not be parsed\n", agentName, f.name)
	default:
		printWarning("%s: %s hook NOT wired\n", agentName, f.name)
	}
}

// The log is the only place a degraded hook shows up, so the doctor reads it
// rather than asking the user to.
func reportRecentOutcomes() {
	raw, err := os.ReadFile(contextHookLogPath())
	if err != nil {
		printInfo("No context-hook log yet — run a prompt, then check again.\n")
		return
	}

	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) > 10 {
		lines = lines[len(lines)-10:]
	}

	failures := 0
	for _, line := range lines {
		if strings.Contains(line, "· failed ·") {
			failures++
		}
	}

	if failures > 0 {
		printWarning("Context hook: %d of the last %d runs failed:\n", failures, len(lines))
		for _, line := range lines {
			if strings.Contains(line, "· failed ·") {
				fmt.Printf("    %s\n", line)
			}
		}
	} else {
		printSuccess("Context hook: last %d runs healthy\n", len(lines))
	}
}
