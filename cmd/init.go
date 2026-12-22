package cmd

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/modernpath/cli/internal/api"
	"github.com/modernpath/cli/internal/config"
	"github.com/modernpath/cli/internal/kit"
	"github.com/spf13/cobra"
)

type initFinalizeOptions struct {
	command  *cobra.Command
	force    bool
	initMode string
	// previous is the binding the directory resolved to before this init
	// (nil when none): a different selected System is a rebind and the
	// receipt names what it replaced (Epic 288 B3).
	previous        *config.Config
	localRepos      []localGitRepo
	platformMembers []api.WorkspaceMember
}

var (
	systemIDFlag   int
	systemNameFlag string
	force          bool
	initLocal      bool
	initJSON       bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize ModernPath in the current directory",
	Long: `Initialize a ModernPath project in the current directory.

This command will:
1. Connect to the ModernPath platform (cloud production, api.modernpath.ai, by default)
2. Sign you in when no credential is stored, or stop naming the sign-in command
   (without a terminal, or when the stored credential has expired)
3. Let you select a system (--system-id or --system when there is no terminal)
4. Download the documentation and analysis data
5. Create a .modernpath directory with all the data

Example:
  modernpath init                    # Connect to cloud production
  modernpath init --local            # Connect to localhost:4000
  modernpath init --system-id=3      # Specify system ID
  modernpath init --system="my-app"  # Specify system by name`,
	RunE: runInit,
}

func init() {
	initCmd.PersistentFlags().IntVar(&systemIDFlag, "system-id", 0, "System ID to initialize")
	initCmd.PersistentFlags().StringVar(&systemNameFlag, "system", "", "System name to initialize")
	initCmd.PersistentFlags().BoolVarP(&force, "force", "f", false, "Replace the selected System's export folder and the binding in this directory, also below an already bound workspace or at a linked worktree root (a deliberate nested binding)")
	initCmd.PersistentFlags().BoolVar(&initLocal, "local", false, "Use local server (localhost:4000) instead of cloud production")
	initCmd.PersistentFlags().BoolVar(&initJSON, "json", false, "Emit the binding receipt as JSON")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Epic 288 (B5): below an already bound workspace, init without --force
	// is refused and names the root; --force is the deliberate nested binding.
	if !force {
		if err := refuseNestedBinding(false); err != nil {
			return err
		}
	}
	previous, handled, err := initEarlyReturn(cmd)
	if handled || err != nil {
		return err
	}

	if initJSON && systemIDFlag <= 0 && systemNameFlag == "" {
		return fmt.Errorf("--system-id or --system is required with --json")
	}
	client, baseURL, err := connectInitClient()
	if err != nil {
		return err
	}

	systems, err := client.ListSystems()
	if err != nil {
		err = initListingRefused(baseURL, err)
		printError("%v\n", err)
		return err
	}

	selectedSystem, err := resolveSingleRepoSystemSelection(client, systems, baseURL)
	if err != nil {
		return err
	}

	return finalizeSystemInit(client, baseURL, selectedSystem, initFinalizeOptions{command: cmd, force: force, initMode: "repo", previous: previous})
}

// initEarlyReturn is the S6 early return: a bound directory that is not told
// a different System answers `unchanged` and sends nothing. Epic 288 (B3):
// `--system-id` equal to the bound id, or `--system` equal to the bound name
// case-insensitively, is the same System; any other explicit selection goes
// on to rebind. `--force` always goes on. The binding returned is the one the
// directory resolved to (config.ReadConfig through BindingDir), nil when none.
func initEarlyReturn(cmd *cobra.Command) (*config.Config, bool, error) {
	if !config.IsInitialized() {
		return nil, false, nil
	}
	cfg, err := config.ReadConfig()
	if err != nil {
		return nil, false, err
	}
	if force {
		return cfg, false, nil
	}
	noFlag := systemIDFlag <= 0 && systemNameFlag == ""
	sameID := systemIDFlag > 0 && systemIDFlag == cfg.SystemID
	sameName := systemIDFlag <= 0 && systemNameFlag != "" && strings.EqualFold(systemNameFlag, cfg.SystemName)
	if noFlag || sameID || sameName {
		return cfg, true, writeUnchanged(cmd, cfg)
	}
	return cfg, false, nil
}

func writeUnchanged(cmd *cobra.Command, cfg *config.Config) error {
	return writeRecord(cmd, map[string]any{"operation": "unchanged", "system_id": cfg.SystemID, "name": cfg.SystemName, "api_url": cfg.APIURL})
}

// environmentsInDir carries `environments` (the per-environment bindings
// `env --set` stashes) from the config.json in dir and nothing else: the
// other per-System fields belong to the binding being replaced.
func environmentsInDir(dir string) map[string]config.EnvBinding {
	raw, err := os.ReadFile(filepath.Join(dir, config.ConfigDir, config.ConfigFile))
	if err != nil {
		return nil
	}
	var cfg struct {
		Environments map[string]config.EnvBinding `json:"environments"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil
	}
	return cfg.Environments
}

// sameDir reports two paths naming one directory, symlinks resolved.
func sameDir(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}

// previousExportRel is the workspace-relative export folder of the previous
// binding when one is on disk under cwd, else "".
func previousExportRel(cwd string, previous *config.Config) string {
	if previous == nil || strings.TrimSpace(previous.SystemSlug) == "" || validateSystemExportSlug(previous.SystemSlug) != nil {
		return ""
	}
	dir, ok := boundSystemRootDir(filepath.Join(cwd, config.ConfigDir), previous.SystemSlug)
	if !ok {
		return ""
	}
	rel, err := filepath.Rel(cwd, dir)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(rel)
}

func connectInitClient() (*api.Client, string, error) {
	baseURL := apiURL
	if baseURL == "" {
		if initLocal {
			baseURL = config.LocalAPIURL
		} else {
			cfg, _ := config.ReadConfig()
			if cfg != nil && cfg.APIURL != "" {
				baseURL = cfg.APIURL
			} else {
				baseURL = config.DefaultAPIURL
			}
		}
	}

	printInfo("Connecting to ModernPath at %s...\n", baseURL)

	client := api.NewClient(baseURL, "")

	// REQ-CROSS-405: the credential comes before the reachability check as well
	// as the listing. On the shared platform host the Gateway fails closed and
	// authenticates core's health route, so an unauthenticated probe is answered
	// 401 however healthy the server is — the health check carries the bearer,
	// and there is none until sign-in. With no stored credential init runs the
	// sign-in (or names the step); probing or listing with none is a 401 and an
	// unbound workspace.
	token, err := initCredential(baseURL, time.Now())
	if err != nil {
		printError("%v\n", err)
		return nil, "", err
	}
	client.Token = token

	if err := client.HealthCheck(); err != nil {
		// A 401 from the preflight is a reachable server rejecting the
		// credential, not an unreachable one — render it as the credential
		// statement (REQ-CROSS-405: never `HTTP 401` alone), not a bare status
		// line and a misleading "server is down" hint.
		if errors.Is(err, api.ErrUnauthorized) {
			err = (&cliEnv{APIURL: baseURL}).credentialRejected()
			printError("%v\n", err)
			return nil, "", err
		}
		printError("Cannot connect to ModernPath: %v\n", err)
		printInfo("Make sure the ModernPath server is running\n")
		return nil, "", err
	}

	printInfo("Connected to ModernPath\n")

	return client, baseURL, nil
}

func resolveSingleRepoSystemSelection(client *api.Client, systems []api.System, baseURL string) (*api.System, error) {
	if systemIDFlag > 0 {
		for i := range systems {
			if systems[i].ID == systemIDFlag {
				selected := systems[i]
				return &selected, nil
			}
		}
		printError("System with ID %d not found\n", systemIDFlag)
		return nil, fmt.Errorf("system not found")
	}

	if systemNameFlag != "" {
		for i := range systems {
			if strings.Contains(strings.ToLower(systems[i].Name), strings.ToLower(systemNameFlag)) {
				selected := systems[i]
				return &selected, nil
			}
		}
		printError("System matching '%s' not found\n", systemNameFlag)
		return nil, fmt.Errorf("system not found")
	}

	if !stdinIsTerminal() {
		return chooseCheckoutSystemWithoutTerminal(systems, baseURL)
	}
	return selectSystem(client, systems)
}

func finalizeSystemInit(client *api.Client, baseURL string, selectedSystem *api.System, opts initFinalizeOptions) error {
	// A selection that resolves to the bound System is the early return
	// again: no download, no rewrite (Epic 288 B3).
	if !opts.force && opts.previous != nil && opts.previous.SystemID == selectedSystem.ID {
		output := opts.command
		if output == nil {
			output = &cobra.Command{}
		}
		return writeUnchanged(output, opts.previous)
	}
	printInfo("Selected: %s", selectedSystem.Name)
	if verbose && selectedSystem.Description != "" {
		fmt.Fprintln(os.Stderr, selectedSystem.Description)
	}

	printInfo("Downloading documentation and analysis data...\n")

	zipData, err := downloadExportWithStatus(client, selectedSystem.ID)
	if err != nil {
		printError("Failed to download export: %v\n", err)
		return err
	}

	printInfo("Downloaded %d bytes\n", len(zipData))

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	// Captured before extraction: extractZip creates the local .modernpath, and
	// FindConfigDir matches the first such directory walking up, so afterwards
	// the "prior" binding would resolve to the one init is about to create.
	priorBindingDir, err := config.FindConfigDir()
	if err != nil {
		return err
	}
	// Captured before InitConfig writes: whether the directory being bound
	// already held a config.json of its own (a worktree's tracked .modernpath
	// has none; its binding is the main checkout's).
	_, statErr := os.Stat(filepath.Join(cwd, config.ConfigDir, config.ConfigFile))
	priorBindingHeldConfig := statErr == nil
	syncedAt, err := exportGeneratedAt(zipData, selectedSystem.Slug)
	if err != nil {
		return fmt.Errorf("read export timestamp: %w", err)
	}
	if syncedAt == "" {
		printWarning("The server export has no generated_at timestamp; local sync time will be unknown until the server provides one.\n")
	}
	if err := validateSystemExportSlug(selectedSystem.Slug); err != nil {
		return err
	}
	modernpathRoot := filepath.Join(cwd, config.ConfigDir)
	targetRoot := systemExportRootDir(modernpathRoot, selectedSystem.Slug)

	if opts.force {
		if err := cleanSystemExportAt(cwd, targetRoot); err != nil {
			printError("Failed to clean existing export: %v\n", err)
			return err
		}
	}

	printInfo("Extracting to .modernpath/...\n")

	if err := extractZipForSystemRoot(cwd, zipData, selectedSystem.Slug, targetRoot); err != nil {
		printError("Failed to extract: %v\n", err)
		return err
	}
	// A fresh binding: repository_id, current_release and the epic fields
	// belong to the System being replaced and are not carried. environments
	// is the one field that outlives a rebind, and only from a config.json in
	// this directory (Epic 288 B3).
	cfg := &config.Config{
		APIURL:       baseURL,
		SystemID:     selectedSystem.ID,
		SystemName:   selectedSystem.Name,
		SystemSlug:   selectedSystem.Slug,
		LastSyncAt:   syncedAt,
		InitMode:     opts.initMode,
		Environments: environmentsInDir(cwd),
		// The System whose export was just extracted (Epic 547, 1b82cf45).
		DocsExport: &config.DocsExport{SystemID: selectedSystem.ID, SystemSlug: selectedSystem.Slug},
	}

	if opts.initMode == "workspace" {
		cfg.WorkspaceMembers = buildWorkspaceConfigMembers(opts.localRepos, opts.platformMembers)
	}

	// InitConfig, not WriteConfig: `init` binds the directory the user is
	// standing in, which is the one case where a nested binding is intended.
	if err := config.InitConfig(cfg); err != nil {
		printError("Failed to save config: %v\n", err)
		return err
	}

	newBindingDir := filepath.Join(cwd, config.ConfigDir)
	// A rebind replaces the binding that lived in this directory. Below a
	// bound ancestor, or at a worktree root bound through its main checkout,
	// that binding stays where it is and this is a new one.
	replacedBinding := opts.previous != nil && priorBindingDir != "" && sameDir(priorBindingDir, newBindingDir) && opts.previous.SystemID > 0 &&
		opts.previous.SystemID != cfg.SystemID && priorBindingHeldConfig

	carried, err := carryCredentialFromShadowedBinding(priorBindingDir, newBindingDir)
	if err != nil {
		printWarning("Could not carry the existing credential: %v\n", err)
	} else if carried {
		printInfo("Carried your existing credential into this workspace's binding\n")
	}

	// A binding without a credential answers 401 on every call, and ReadAuth
	// reports a missing file as "not signed in" rather than as an error — so
	// without this the next command is the first sign anything is wrong.
	if auth, err := config.ReadAuth(); err == nil && auth.Token == "" {
		printWarning("No credential in this checkout — run '%s' before syncing\n", authRepairCommand(baseURL))
	}

	if err := addToGitignore(cwd); err != nil {
		printWarning("Could not update .gitignore: %v\n", err)
	} else {
		printInfo("Ignored local .modernpath state; kept .modernpath/rdd versioned\n")
	}

	receipt := map[string]any{"operation": "initialized", "system_id": cfg.SystemID, "name": cfg.SystemName, "api_url": cfg.APIURL, "path": cwd, "mode": opts.initMode}
	if replacedBinding {
		receipt["operation"] = "rebound"
		receipt["previous_system_id"] = opts.previous.SystemID
		if rel := previousExportRel(cwd, opts.previous); rel != "" {
			receipt["previous_export"] = rel
		}
	}
	output := opts.command
	if output == nil {
		output = &cobra.Command{}
	}
	if initJSON {
		err = writeCommandJSON(output, receipt)
	} else {
		err = writeRecord(output, receipt)
	}
	if err != nil {
		return err
	}
	// Until install runs there is no AGENTS.md telling an agent what to read.
	printInfo(installNextStep)
	return nil
}

// installNextStep is the line init and import end with once they have bound
// a checkout (SR-5068-1 C1; Epic 547, 5ebf344d).
const installNextStep = "Next: run 'modernpath install' to add the delivery process and agent instructions to this checkout.\n"

func downloadExportWithStatus(client *api.Client, systemID int) ([]byte, error) {
	return client.DownloadExportWithProgress(systemID, func(status, progress string) {
		if progress != "" {
			printInfo("Export %s: %s\n", status, progress)
			return
		}
		printInfo("Export %s...\n", status)
	})
}

// systemPickerItems is the picker's rows: "+ New project" first, then one per
// system. REQ-CROSS-405: the id rides every label, because two systems sharing a
// name — the common shape when a workspace is re-created — rendered as two
// identical rows, so the choice was a coin flip. The non-tty path has always
// printed the id (chooseSystemWithoutTerminal); this is the same fact, in the
// place the choice is actually made (BACKLOG-TOOL-74).
func systemPickerItems(systems []api.System) []string {
	items := []string{"+ New project"}
	for _, sys := range systems {
		desc := sys.Description
		if len(desc) > 50 {
			desc = desc[:47] + "..."
		}
		if desc == "" {
			desc = sys.SystemType
		}
		items = append(items, fmt.Sprintf("%s (id %d) - %s", sys.Name, sys.ID, desc))
	}
	return items
}

func selectSystem(client *api.Client, systems []api.System) (*api.System, error) {
	items := systemPickerItems(systems)

	prompt := promptui.Select{
		Label:    "Select a project",
		Items:    items,
		Size:     10,
		HideHelp: true,
	}

	index, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	if index == 0 {
		// Create new project
		return createNewProject(client)
	}

	return &systems[index-1], nil
}

func createNewProject(client *api.Client) (*api.System, error) {
	namePrompt := promptui.Prompt{
		Label: "Project name",
	}
	name, err := namePrompt.Run()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("project name cannot be empty")
	}

	descPrompt := promptui.Prompt{
		Label:   "Description (optional)",
		Default: "",
	}
	description, _ := descPrompt.Run()

	printInfo("Creating project '%s'...\n", name)

	arch, err := client.CreateSystem(name, description)
	if err != nil {
		printError("Failed to create project: %v\n", err)
		return nil, err
	}

	printSuccess("Project created (ID: %d)\n", arch.ID)
	return arch, nil
}

const modernpathGitignoreBlock = `# ModernPath CLI local data (process package is versioned)
/.modernpath/*
!/.modernpath/rdd/
!/.modernpath/rdd/**
!/.modernpath/cli-reference.md
!/.modernpath/skill-references.json
`

// addToGitignore ignores ModernPath credentials and machine state while
// leaving the installed process package versioned. It also upgrades the broad
// .modernpath/ rule written by older CLI releases. An existing block is
// rewritten where its first line sits, so the entries around it keep their
// order and a current file is left unchanged.
func addToGitignore(projectDir string) error {
	name := filepath.Join(projectDir, ".gitignore")
	protected := append(kit.MergeTargets(), kit.HarnessFiles()...)
	gitignorePath, err := kit.ProjectFileDestination(projectDir, name, protected...)
	if err != nil {
		return err
	}

	if info, err := os.Lstat(name); err == nil && info.Mode()&os.ModeSymlink != 0 {
		printWarning("Git ignores a linked .gitignore. Use a regular .gitignore so Git applies the rules before you commit.")
	}
	existingContent := ""
	if data, err := os.ReadFile(gitignorePath); err == nil {
		existingContent = string(data)
		// An unrelated sibling can also link to this file under a custom
		// name. Never append ignore rules to settings or managed content.
		if kit.LooksLikeHarnessConfig(data) || strings.Contains(existingContent, kit.BeginMarker) {
			return fmt.Errorf("%s contains settings or managed instructions: use a separate ignore file", name)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	controlled := map[string]bool{
		"# ModernPath CLI local data (process package is versioned)": true,
		".modernpath":                         true,
		"/.modernpath":                        true,
		".modernpath/":                        true,
		"/.modernpath/":                       true,
		".modernpath/*":                       true,
		"/.modernpath/*":                      true,
		"!.modernpath/rdd/":                   true,
		"!/.modernpath/rdd/":                  true,
		"!.modernpath/rdd/**":                 true,
		"!/.modernpath/rdd/**":                true,
		"!.modernpath/cli-reference.md":       true,
		"!/.modernpath/cli-reference.md":      true,
		"!.modernpath/skill-references.json":  true,
		"!/.modernpath/skill-references.json": true,
	}
	kept := make([]string, 0)
	at := -1
	for _, line := range strings.Split(existingContent, "\n") {
		// Git cannot re-include files beneath an ignored parent. Preserve
		// the recursive exclusion for nested workspaces only.
		if strings.TrimSpace(line) == "**/.modernpath/" {
			line = "/*/**/.modernpath/"
		}
		if !controlled[strings.TrimSpace(line)] {
			kept = append(kept, line)
		} else if at < 0 {
			at = len(kept)
		}
	}

	if at >= 0 {
		block := strings.Split(strings.TrimSuffix(modernpathGitignoreBlock, "\n"), "\n")
		lines := append(append(append([]string{}, kept[:at]...), block...), kept[at:]...)
		content := strings.Join(lines, "\n")
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		return kit.WriteProjectFile(gitignorePath, []byte(content))
	}

	content := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if content != "" {
		content += "\n\n"
	}
	content += modernpathGitignoreBlock
	return kit.WriteProjectFile(gitignorePath, []byte(content))
}

// extractZipIntoWorkspace extracts a system export into the BOUND workspace —
// the directory whose .modernpath the config was read from. Anchoring on the
// invocation directory instead forked the workspace when a sync ran from a
// subdirectory: the export landed under <cwd>/.modernpath, and the next
// WriteConfig resolved to that just-created nested binding.
func extractZipIntoWorkspace(zipData []byte) error {
	configDir, err := config.WorkspaceConfigDir()
	if err != nil {
		return err
	}
	return extractZip(filepath.Dir(configDir), zipData)
}

// extractZip extracts a system export under root/.modernpath. Only `modernpath
// init` passes the current directory: init binds HERE, and its extract runs
// before the binding is written.
func extractZip(root string, zipData []byte) error {
	return extractZipForSystem(root, zipData, "")
}

func extractZipForSystem(root string, zipData []byte, slug string) error {
	modernpathRoot := filepath.Join(root, config.ConfigDir)
	targetRoot := modernpathRoot
	if slug != "" {
		if err := validateSystemExportSlug(slug); err != nil {
			return err
		}
		targetRoot = systemExportRootDir(modernpathRoot, slug)
	}
	return extractZipForSystemRoot(root, zipData, slug, targetRoot)
}

func extractZipForSystemRoot(root string, zipData []byte, slug, targetRoot string) error {
	relTarget := ""
	if slug != "" {
		if err := validateSystemExportSlug(slug); err != nil {
			return err
		}
		var err error
		relTarget, err = filepath.Rel(filepath.Join(root, config.ConfigDir), targetRoot)
		if err != nil || relTarget == ".." || strings.HasPrefix(relTarget, ".."+string(filepath.Separator)) {
			return fmt.Errorf("invalid system export destination for %q", slug)
		}
	}
	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return fmt.Errorf("failed to open zip: %w", err)
	}

	filesExtracted := 0
	dirsCreated := 0
	docsFilesFound := 0

	for _, file := range reader.File {
		// Skip macOS metadata files
		if strings.HasPrefix(file.Name, "__MACOSX/") || strings.Contains(file.Name, ".DS_Store") {
			continue
		}

		if strings.Contains(file.Name, ".modernpath/") &&
			(strings.HasSuffix(strings.ToLower(file.Name), ".md") ||
				strings.Contains(file.Name, "docs_push_manifest.json") ||
				strings.Contains(file.Name, "/architecture/")) {
			docsFilesFound++
		}

		// Preserve server paths, moving reserved system names under docs/ so
		// extraction cannot overwrite CLI-owned roots.
		exportPath := remapExportPath(file.Name)
		if slug != "" {
			exportPath = remapSystemExportPath(file.Name, slug, relTarget)
		}

		// Security: ensure path doesn't escape
		destPath := filepath.Join(root, exportPath)
		if !strings.HasPrefix(destPath, root) {
			continue
		}

		if file.FileInfo().IsDir() {
			// We create parent directories lazily for files.
			continue
		}

		// Create parent directories under .modernpath as needed
		parentDir := filepath.Dir(destPath)
		if err := os.MkdirAll(parentDir, 0755); err != nil {
			return fmt.Errorf("failed to create parent directory %s: %w", parentDir, err)
		}

		// Extract file
		rc, err := file.Open()
		if err != nil {
			return fmt.Errorf("failed to open zip entry %s: %w", file.Name, err)
		}

		outFile, err := os.Create(destPath)
		if err != nil {
			rc.Close()
			return fmt.Errorf("failed to create file %s: %w", destPath, err)
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return fmt.Errorf("failed to write file %s: %w", destPath, err)
		}

		filesExtracted++
		if verbose && strings.Contains(exportPath, "docs") {
			fmt.Printf("  Extracted: %s\n", exportPath)
		}
	}

	if verbose {
		fmt.Printf("  Extracted %d files, created %d directories", filesExtracted, dirsCreated)
		if docsFilesFound > 0 {
			fmt.Printf(", %d docs files", docsFilesFound)
		}
		fmt.Println()
	} else if docsFilesFound == 0 {
		// Warn if no docs files found in zip
		printWarning("No documentation files found in export (only SQLite database)\n")
		printInfo("The export may not include markdown documentation files.\n")
	}

	return nil
}

// carryCredentialFromShadowedBinding copies the credential from a binding that
// `init` is about to shadow into the new nested one.
//
// `init` is the one command that means "here" (see config.WriteConfig), so it
// can create a .modernpath nested under an existing one. The nested binding
// then shadows the parent for every later command — and the credential lives
// beside the binding, so a user who authenticated moments earlier becomes
// silently unauthenticated. config.ReadAuth returns an empty Auth for a missing
// file rather than an error, so nothing complains until the next API call
// answers 401.
//
// RUN:2026-08-23 (nextpath-ai): auth succeeded and wrote auth.json to the bound
// parent workspace; `init --force` in the subdirectory then created a
// credential-less nested binding, and an entire reverse-engineering pass ran
// against a store it could never reach.
//
// Same user, same machine, same API URL, and init gitignores auth.json in the
// new directory — so carrying it is the behaviour the user already expects.
// An existing credential in the target is never overwritten.
func carryCredentialFromShadowedBinding(priorDir, newDir string) (bool, error) {
	if priorDir == "" || priorDir == newDir {
		return false, nil
	}

	dst := filepath.Join(newDir, config.AuthFile)
	if _, err := os.Stat(dst); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}

	data, err := os.ReadFile(filepath.Join(priorDir, config.AuthFile))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return false, err
	}

	return true, nil
}

func cleanSystemExport(cwd, slug string) error {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil
	}

	if err := validateSystemExportSlug(slug); err != nil {
		return err
	}
	modernpathRoot := filepath.Join(cwd, config.ConfigDir)
	target := systemExportRootDir(modernpathRoot, slug)
	return cleanSystemExportAt(cwd, target)
}

func cleanSystemExportAt(cwd, target string) error {
	modernpathRoot := filepath.Join(cwd, config.ConfigDir)
	rel, err := filepath.Rel(modernpathRoot, target)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("system export path escapes %s", modernpathRoot)
	}
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return nil
	}

	return os.RemoveAll(target)
}

func remapExportPath(path string) string {
	return filepath.ToSlash(path)
}
