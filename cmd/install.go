package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/modernpath/cli/internal/config"
	"github.com/modernpath/cli/internal/kit"
	"github.com/spf13/cobra"
)

var (
	installDryRun bool
	installCheck  bool
	installJSON   bool
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install the requirement-driven process and agent adapters",
	Long: `Install the requirement-driven process and agent adapters.

The CLI bundles the delivery process and agent instructions. This command
writes the process package and the adapter files each agent channel loads:

  .modernpath/rdd/AGENTS.md        universal delivery rules and workflow router
  .modernpath/rdd/skills/          self-contained workflow skills
  .modernpath/skill-references.json managed references and mp-knowledge-search paths
  .agents/skills/rdd-*             skill-discovery mirror (Codex, Pi, Cursor,
                                   Antigravity, and other harnesses)
  .agents/skills/mp-*              ModernPath tooling skills
  .claude/skills/rdd-*             skill-discovery mirror (Claude Code)
  .claude/skills/mp-*              ModernPath tooling skills (Claude Code)
  .modernpath/cli-reference.md     this binary's command reference, rendered
                                   from its own command tree
  .github/copilot-instructions.md  GitHub Copilot's channel

Install creates or updates the managed blocks in AGENTS.md, CLAUDE.md
and .github/copilot-instructions.md. A missing CLAUDE.md becomes a regular
file that imports @.modernpath/rdd/AGENTS.md and @AGENTS.md. If CLAUDE.md
and AGENTS.md already share a file, install keeps the link and writes only
the AGENTS.md block. Text outside managed blocks stays intact.

Use --dry-run to list the files first. If a custom skill conflicts with a
new copy in .agents/skills/, move the custom file before you try again.
After install and install --check succeed, Pi users should run
modernpath hooks install --pi. Removing hooks leaves installed skills and
instructions in the checkout.

The installed process and adapters are tool-owned and replaced on upgrade.
Update the CLI and rerun 'modernpath install' to refresh them.
Project instructions live in the rest of AGENTS.md and
.claude/rules/.

The process store is server-only. Connect the repository with 'modernpath init',
then install the process files. --check and --dry-run do not write files.`,
	RunE: runInstall,
}

func init() {
	installCmd.Flags().BoolVar(&installJSON, "json", false, "Emit the install result as JSON")
	installCmd.Flags().BoolVar(&installDryRun, "dry-run", false, "show what would change without writing")
	installCmd.Flags().BoolVar(&installCheck, "check", false,
		"report tool-owned files that were edited or are missing, and exit non-zero (for CI)")
	rootCmd.AddCommand(installCmd)
}

func runInstall(cmd *cobra.Command, args []string) error {
	// A drifted check is a report, not a misuse of the command — don't dump
	// usage after it.
	cmd.SilenceUsage = true
	root, err := os.Getwd()
	if err != nil {
		return err
	}

	generated := []kit.Generated{{Target: cliReferenceTarget, Body: []byte(renderCLIReference(rootCmd))}}
	warnNestedSkillNames(root)
	warnLegacyPiPath()
	if installCheck {
		if installJSON {
			drift, err := kit.Check(root, generated...)
			if err != nil {
				return err
			}
			sort.Strings(drift)
			if err := writeCommandJSON(cmd, map[string]any{"matches": len(drift) == 0, "differences": drift}); err != nil {
				return err
			}
			if len(drift) > 0 {
				return fmt.Errorf("%d tool-owned file(s) drifted", len(drift))
			}
			return nil
		}
		return reportDrift(root, generated...)
	}
	// REQ-CROSS-146: in the workspace that owns the kit, warn when the binary
	// predates the assets on disk. The assets are compiled in, so install would
	// otherwise write the previous build's bytes with nothing to show for it.
	if w := kit.StaleAssetWarning(root); w != "" {
		fmt.Fprintln(os.Stderr, w)
	}

	if installDryRun {
		if installJSON {
			preview, err := installPreview(root, generated...)
			if err != nil {
				return err
			}
			return writeCommandJSON(cmd, preview)
		}
		return reportPlan(root, generated...)
	}

	// Epic 288 (B5): after --check and --dry-run, which write nothing, and
	// before the preflight. A linked worktree's process files are its own.
	if err := refuseNestedBinding(true); err != nil {
		return err
	}
	if err := kit.ValidateInstall(root, generated...); err != nil {
		return fmt.Errorf("install preflight failed: %w", err)
	}
	// Epic 547 (71d90369): a first install into a git checkout names the
	// commit; a later one does not, since the team's copy is already committed.
	firstInstall := false
	if installed, err := kit.Installed(root, generated...); err == nil && !installed {
		if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
			firstInstall = true
		}
	}

	res, err := kit.Install(root, generated...)
	if err != nil {
		return fmt.Errorf("install failed: %w", err)
	}
	if err := addToGitignore(root); err != nil {
		printWarning("Could not update .gitignore: %v\n", err)
	}
	if hint := docsSyncHint(); hint != "" {
		printWarning("%s\n", hint)
	}

	sort.Strings(res.Written)
	if installJSON {
		receipt := map[string]any{
			"installed": true, "written": res.Written, "created": sortInstallStrings(res.Created),
			"merged": sortInstallStrings(res.Merged), "aliased": res.Aliased, "removed": sortInstallStrings(res.Removed),
		}
		return writeCommandJSON(cmd, receipt)
	}
	printSuccess("Installed %d process and adapter files\n", len(res.Written))
	if verbose {
		for _, f := range res.Written {
			fmt.Printf("  %s\n", f)
		}
		for _, f := range sortInstallStrings(res.Created) {
			fmt.Printf("  %s: managed block created\n", f)
		}
		for _, f := range sortInstallStrings(res.Merged) {
			fmt.Printf("  %s: managed block merged\n", f)
		}
		for f, owner := range res.Aliased {
			fmt.Printf("  %s: shared with %s\n", f, owner)
		}
		for _, f := range sortInstallStrings(res.Removed) {
			fmt.Printf("  %s: retired file removed\n", f)
		}
	}
	if firstInstall {
		printInfo("Next: commit the installed files on a branch and merge them through your team's review, so every checkout of this repository uses the same process.\n")
	}
	return nil
}

// A nested project skill can shadow a managed one even when the two
// directories are different. Leave the customer's files in place.
func warnNestedSkillNames(root string) {
	dir := filepath.Join(root, ".agents", "skills")
	assets, err := kit.ListAssets()
	if err != nil {
		return
	}
	names := map[string]bool{}
	for _, asset := range assets {
		if target, ok := kit.AgentSkillTargetForAsset(asset); ok && filepath.Base(target) == "SKILL.md" {
			names[filepath.Base(filepath.Dir(target))] = true
		}
	}
	_ = filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() != "SKILL.md" {
			return nil
		}
		parent := filepath.Dir(name)
		skill := filepath.Base(parent)
		if filepath.Dir(parent) != dir && names[skill] {
			rel, _ := filepath.Rel(root, name)
			printWarning("%s can hide the managed %s skill. Give the custom skill a unique name and folder.", filepath.ToSlash(rel), skill)
		}
		return nil
	})
}

// docsSyncHint names the sync a bound workspace still needs (Epic 288 B9):
// install is the moment a fresh checkout is set up, and without an export the
// context hook and the local knowledge search have nothing to read. The
// binding is read as every verb reads it (a worktree follows its main
// checkout); an unreadable config is no hint.
func docsSyncHint() string {
	cfg, err := config.ReadConfig()
	if err != nil || cfg == nil || cfg.SystemID <= 0 {
		return ""
	}
	dir, err := config.BindingDir()
	if err != nil || dir == "" {
		return ""
	}
	rep := buildStatusReport(dir, cfg)
	if rep.DocsSyncAt != "" && cfg.SystemSlug != "" {
		boundExport := filepath.Join(".modernpath", cfg.SystemSlug)
		legacyExport := filepath.Join(".modernpath", "docs", cfg.SystemSlug)
		for _, export := range rep.Exports {
			if export.Rel == boundExport || export.Rel == legacyExport {
				return ""
			}
		}
	}
	return "Docs Sync: Never — run 'modernpath docs sync'"
}

func sortInstallStrings(values []string) []string {
	out := append([]string{}, values...)
	sort.Strings(out)
	return out
}

func installPreview(root string, generated ...kit.Generated) (map[string]any, error) {
	preview, err := kit.Preview(root, generated...)
	if err != nil {
		return nil, err
	}
	generatedTargets := make([]string, 0, len(generated))
	for _, item := range generated {
		generatedTargets = append(generatedTargets, item.Target)
	}
	return map[string]any{
		"dry_run": true, "managed_targets": kit.MergeTargets(), "kit_targets": preview.Written,
		"generated_targets": generatedTargets, "retired_targets": preview.Removed,
		"created": sortInstallStrings(preview.Created), "merged": sortInstallStrings(preview.Merged),
		"aliased": preview.Aliased,
	}, nil
}

// reportPlan lists the same actions as the JSON preview.
func reportPlan(root string, generated ...kit.Generated) error {
	preview, err := kit.Preview(root, generated...)
	if err != nil {
		return err
	}
	fmt.Println("Files you may own — merged, never replaced:")
	for _, t := range kit.MergeTargets() {
		if owner, ok := preview.Aliased[t]; ok {
			fmt.Printf("  %-32s is %s's file — carries that managed block, left as is\n", t, owner)
			continue
		}
		if slices.Contains(preview.Created, t) {
			fmt.Printf("  %-32s would be created\n", t)
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, t))
		if err != nil {
			return err
		}
		if kit.HasManagedBlock(string(body)) {
			fmt.Printf("  %-32s managed block refreshed; the rest of your file untouched\n", t)
		} else {
			fmt.Printf("  %-32s managed block added; your %d lines kept\n",
				t, strings.Count(string(body), "\n"))
		}
	}

	fmt.Println("\nKit-owned — replaced wholesale:")
	for _, t := range preview.Written {
		state := "would be created"
		if _, err := os.Stat(filepath.Join(root, t)); err == nil {
			state = "would be replaced"
		}
		fmt.Printf("  %-40s %s\n", t, state)
	}
	for _, g := range generated {
		state := "would be created"
		if _, err := os.Stat(filepath.Join(root, g.Target)); err == nil {
			state = "would be replaced"
		}
		fmt.Printf("  %-40s %s (generated from this build)\n", g.Target, state)
	}

	retiredPresent := []string{}
	for _, t := range preview.Removed {
		if _, err := os.Stat(filepath.Join(root, t)); err == nil {
			retiredPresent = append(retiredPresent, t)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if len(retiredPresent) > 0 {
		fmt.Println("\nRetired process files — removed after replacement:")
		for _, t := range retiredPresent {
			fmt.Printf("  %s\n", t)
		}
	}
	fmt.Println("\nRepository ignore rules:")
	fmt.Println("  .gitignore                    local .modernpath state ignored; .modernpath/rdd versioned")
	return nil
}

// reportDrift surfaces edits to generated files. The installed process is
// readable, so it is also tempting to edit — and an install would revert such
// an edit silently. Exits non-zero so CI or a hook can catch it.
func reportDrift(root string, generated ...kit.Generated) error {
	drift, err := kit.Check(root, generated...)
	if err != nil {
		return err
	}
	if len(drift) == 0 {
		printSuccess("Installed process matches this CLI\n")
		return nil
	}
	if verbose {
		fmt.Println("Tool-owned files differ from this CLI's process:")
		for _, f := range drift {
			fmt.Printf("  %s\n", f)
		}
	}
	return fmt.Errorf("%d tool-owned file(s) drifted", len(drift))
}
