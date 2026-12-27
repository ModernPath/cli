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

Install compares each file it writes, and each instruction file whose managed
block it merges or creates, with the bytes already there. The first line,
"Installed N process and adapter files", counts all of these files. The next
line is "Added A, changed C, unchanged U, removed R.", then one line for each
group with an added, changed or removed file, with its counts: skill <name>
(any copy of a kit skill), adapter (the managed blocks) or guide (the rest of
the kit and the CLI reference). --json also lists added, changed and
unchanged. --dry-run gives each file the same class: would be added, would
be changed or would be unchanged.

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
			"added": sortInstallStrings(res.Added), "changed": sortInstallStrings(res.Changed),
			"unchanged": sortInstallStrings(res.Unchanged),
		}
		return writeCommandJSON(cmd, receipt)
	}
	// SR-5407 (Epic 624): N counts the written files and the merged or
	// created adapter files, so the classes add up to it.
	printSuccess("Installed %d process and adapter files\n", len(res.Written)+len(res.Merged)+len(res.Created))
	fmt.Printf("Added %d, changed %d, unchanged %d, removed %d.\n", len(res.Added), len(res.Changed), len(res.Unchanged), len(res.Removed))
	for _, line := range installGroupLines(res) {
		fmt.Println(line)
	}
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

// installGroup is the group a kit path belongs to (SR-5407): skill <name> for
// any copy of a skill, adapter for a harness instruction file whose managed
// block install merges, guide for the rest of the kit.
func installGroup(target string) string {
	for _, tree := range []string{".modernpath/rdd/skills/", ".claude/skills/", ".agents/skills/"} {
		if rest, ok := strings.CutPrefix(target, tree); ok {
			if name, _, ok := strings.Cut(rest, "/"); ok && name != "" {
				return "skill " + name
			}
		}
	}
	if slices.Contains(kit.MergeTargets(), target) {
		return "adapter"
	}
	return "guide"
}

// installGroupLines is one line for each group with an added, changed or
// removed file, naming its counts only: skills by name, then adapter, then
// guide.
func installGroupLines(res kit.Result) []string {
	type counts struct{ added, changed, removed int }
	groups := map[string]*counts{}
	count := func(files []string, field func(*counts) *int) {
		for _, file := range files {
			group := installGroup(file)
			if groups[group] == nil {
				groups[group] = &counts{}
			}
			*field(groups[group])++
		}
	}
	count(res.Added, func(c *counts) *int { return &c.added })
	count(res.Changed, func(c *counts) *int { return &c.changed })
	count(res.Removed, func(c *counts) *int { return &c.removed })
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	rank := func(name string) int {
		switch name {
		case "adapter":
			return 1
		case "guide":
			return 2
		}
		return 0
	}
	sort.Slice(names, func(i, j int) bool {
		if rank(names[i]) != rank(names[j]) {
			return rank(names[i]) < rank(names[j])
		}
		return names[i] < names[j]
	})
	lines := make([]string, 0, len(names))
	for _, name := range names {
		c := groups[name]
		var parts []string
		for _, part := range []struct {
			word string
			n    int
		}{{"added", c.added}, {"changed", c.changed}, {"removed", c.removed}} {
			if part.n > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", part.word, part.n))
			}
		}
		lines = append(lines, name+": "+strings.Join(parts, ", "))
	}
	return lines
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
		"added":   sortInstallStrings(preview.Added), "changed": sortInstallStrings(preview.Changed),
		"unchanged": sortInstallStrings(preview.Unchanged),
	}, nil
}

// reportPlan lists the same actions as the JSON preview.
func reportPlan(root string, generated ...kit.Generated) error {
	preview, err := kit.Preview(root, generated...)
	if err != nil {
		return err
	}
	// SR-5407: each file's state uses the class an install would give it.
	class := map[string]string{}
	for name, files := range map[string][]string{"added": preview.Added, "changed": preview.Changed, "unchanged": preview.Unchanged} {
		for _, f := range files {
			class[f] = "would be " + name
		}
	}
	fmt.Println("Files you may own — merged, never replaced:")
	for _, t := range kit.MergeTargets() {
		if owner, ok := preview.Aliased[t]; ok {
			fmt.Printf("  %-32s is %s's file — carries that managed block, left as is\n", t, owner)
			continue
		}
		if slices.Contains(preview.Created, t) {
			fmt.Printf("  %-32s would be created (%s)\n", t, class[t])
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, t))
		if err != nil {
			return err
		}
		if kit.HasManagedBlock(string(body)) {
			fmt.Printf("  %-32s managed block refreshed; the rest of your file untouched (%s)\n", t, class[t])
		} else {
			fmt.Printf("  %-32s managed block added; your %d lines kept (%s)\n",
				t, strings.Count(string(body), "\n"), class[t])
		}
	}

	fmt.Println("\nKit-owned — replaced wholesale:")
	for _, t := range preview.Written {
		fmt.Printf("  %-40s %s\n", t, class[t])
	}
	for _, g := range generated {
		fmt.Printf("  %-40s %s (generated from this build)\n", g.Target, class[g.Target])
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
