package kit

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const managedSkillReferencesFile = ".modernpath/skill-references.json"

// The kit ships the process maintained in this repository and the agent-channel
// adapters that load it. Installation never fetches instructions at runtime.
//
//go:embed assets
var assets embed.FS

// installTargets maps non-process assets onto their paths in the client's
// repository. The process snapshot under assets/rdd is mapped recursively by
// TargetForAsset so adding a source document cannot be omitted from install.
var installTargets = map[string]string{
	// The consolidated package's skills replaced the workspace-authored
	// rdd-build-loop/rdd-planning/rdd-ledger/rdd-discovery/rdd-reverse-engineer/
	// rdd-verify set; those live under assets/rdd/skills and reach
	// .claude/skills via ClaudeSkillTargetForAsset. rdd-reverse-engineer and
	// rdd-audit were promoted into the package, so the
	// package claims their .claude/skills paths too. The ModernPath
	// tooling skill below is not process and remains current.
	"assets/skills/mp-knowledge-search/SKILL.md": ".claude/skills/mp-knowledge-search/SKILL.md",
}

// retiredInstallTargets are tool-owned files from released package layouts
// that cannot be derived from the current embedded tree. Keep this list
// explicit so an upgrade removes stale manuals without deleting unknown client
// files from either namespace.
var retiredInstallTargets = []string{
	".modernpath/rdd/.source",
	".claude/rdd/.source",
	".claude/agents/rdd-context-deriver.md",
	".codex/agents/rdd-context-deriver.toml",
	".claude/agents/rdd-cold-reviewer.md",
	".codex/agents/rdd-cold-reviewer.toml",
	".claude/agents/rdd-pr-reviewer.md",
	".codex/agents/rdd-pr-reviewer.toml",
	".modernpath/rdd/skills/rdd-epic-build/references/delegated-build.md",
	".claude/skills/rdd-epic-build/references/delegated-build.md",
	".modernpath/rdd/skills/rdd-reverse-engineer/references/recovered-documents.md",
	".claude/skills/rdd-reverse-engineer/references/recovered-documents.md",
	".modernpath/rdd/file-state/BACKLOG.md",
	".modernpath/rdd/file-state/EPICS.md",
	".modernpath/rdd/file-state/GATES.md",
	".modernpath/rdd/file-state/REQUIREMENTS.md",
	".modernpath/rdd/file-state/WORK-SELECTION.md",
	".claude/rdd/file-state/BACKLOG.md",
	".claude/rdd/file-state/EPICS.md",
	".claude/rdd/file-state/GATES.md",
	".claude/rdd/file-state/REQUIREMENTS.md",
	".claude/rdd/file-state/WORK-SELECTION.md",
	".claude/skills/mp-process-cli/SKILL.md",
	".claude/hooks/rdd-gate.sh",
	".claude/skills/rdd-ledger/SKILL.md",
	// Retired provider adapter and agent metadata.
	".modernpath/rdd/CLAUDE.md",
	".modernpath/rdd/skills/rdd-audit/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-build/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-cold-review/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-completion-review/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-deliver/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-discover/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-entry-review/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-plan/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-reverse-engineer/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-start/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-triage/agents/openai.yaml",
	".modernpath/rdd/skills/rdd-verify/agents/openai.yaml",
	".claude/rdd/CLAUDE.md",
	".claude/rdd/skills/rdd-audit/agents/openai.yaml",
	".claude/rdd/skills/rdd-build/agents/openai.yaml",
	".claude/rdd/skills/rdd-cold-review/agents/openai.yaml",
	".claude/rdd/skills/rdd-completion-review/agents/openai.yaml",
	".claude/rdd/skills/rdd-deliver/agents/openai.yaml",
	".claude/rdd/skills/rdd-discover/agents/openai.yaml",
	".claude/rdd/skills/rdd-entry-review/agents/openai.yaml",
	".claude/rdd/skills/rdd-plan/agents/openai.yaml",
	".claude/rdd/skills/rdd-reverse-engineer/agents/openai.yaml",
	".claude/rdd/skills/rdd-start/agents/openai.yaml",
	".claude/rdd/skills/rdd-triage/agents/openai.yaml",
	".claude/rdd/skills/rdd-verify/agents/openai.yaml",
	// The consolidated package replaced the process/ manuals and the work
	// templates with PROCESS.md and skills/. These paths are no
	// longer derivable from the embedded tree, so without listing them an
	// upgrade leaves the superseded manuals installed beside the new ones and
	// every agent reads two contradictory process definitions.
	".modernpath/rdd/process/V-model-loop.md",
	".modernpath/rdd/process/state-tracking.md",
	".modernpath/rdd/process/prompts.md",
	".modernpath/rdd/templates/work/BACKLOG.md",
	".modernpath/rdd/templates/work/EPIC.md",
	".modernpath/rdd/templates/work/PROGRESS.md",
	".modernpath/rdd/templates/work/REQUIREMENTS.md",
	".modernpath/rdd/templates/work/TASK.md",
	".modernpath/rdd/templates/work/TECHNICAL-RECONNAISSANCE.md",
	".modernpath/rdd/templates/work/WORKLIST.md",
	// The workspace-authored skills the consolidated package supersedes. Their
	// SKILL.md files are retired; rdd-reverse-engineer's path is re-claimed by
	// the package skill of the same name — the live-target subtraction below
	// keeps it. Retired checker paths remain here only so upgrades remove old
	// installations.
	".claude/skills/rdd-build-loop/SKILL.md",
	".claude/skills/rdd-planning/SKILL.md",
	".claude/skills/rdd-discovery/SKILL.md",
	".claude/skills/rdd-reverse-engineer/SKILL.md",
	// UR-977 / SR-5188 (3c14d26c): retired phase skills replaced by the
	// lane-based kit across canonical, Claude discovery, and legacy paths.
	".modernpath/rdd/skills/rdd-audit/SKILL.md",
	".modernpath/rdd/skills/rdd-build/SKILL.md",
	".modernpath/rdd/skills/rdd-cold-review/SKILL.md",
	".modernpath/rdd/skills/rdd-completion-review/SKILL.md",
	".modernpath/rdd/skills/rdd-deliver/SKILL.md",
	".modernpath/rdd/skills/rdd-discover/SKILL.md",
	".modernpath/rdd/skills/rdd-entry-review/SKILL.md",
	".modernpath/rdd/skills/rdd-plan/SKILL.md",
	".modernpath/rdd/skills/rdd-triage/SKILL.md",
	".modernpath/rdd/skills/rdd-verify/SKILL.md",
	".claude/skills/rdd-audit/SKILL.md",
	".claude/skills/rdd-build/SKILL.md",
	".claude/skills/rdd-cold-review/SKILL.md",
	".claude/skills/rdd-completion-review/SKILL.md",
	".claude/skills/rdd-deliver/SKILL.md",
	".claude/skills/rdd-discover/SKILL.md",
	".claude/skills/rdd-entry-review/SKILL.md",
	".claude/skills/rdd-plan/SKILL.md",
	".claude/skills/rdd-triage/SKILL.md",
	".claude/skills/rdd-verify/SKILL.md",
	".claude/rdd/skills/rdd-audit/SKILL.md",
	".claude/rdd/skills/rdd-build/SKILL.md",
	".claude/rdd/skills/rdd-cold-review/SKILL.md",
	".claude/rdd/skills/rdd-completion-review/SKILL.md",
	".claude/rdd/skills/rdd-deliver/SKILL.md",
	".claude/rdd/skills/rdd-discover/SKILL.md",
	".claude/rdd/skills/rdd-entry-review/SKILL.md",
	".claude/rdd/skills/rdd-plan/SKILL.md",
	".claude/rdd/skills/rdd-triage/SKILL.md",
	".claude/rdd/skills/rdd-verify/SKILL.md",
	".claude/skills/rdd-reverse-engineer/audit-citations.mjs",
	".modernpath/rdd/skills/rdd-audit/audit-citations.mjs",
	".modernpath/rdd/skills/rdd-audit/audit-citations.test.mjs",
	".modernpath/rdd/compat/PROCESS.md",
	".modernpath/rdd/compat/platform.md",
	".modernpath/rdd/process/interview-flows.md",
	".modernpath/rdd/templates/agents/CLAUDE.md",
	".modernpath/rdd/templates/agents/CONTEXT_AGENTS.md",
	".modernpath/rdd/templates/agents/PROJECT_AGENTS.md",
	".modernpath/rdd/templates/docs/00-overview.md",
	".modernpath/rdd/templates/docs/01-bounded-contexts.md",
	".modernpath/rdd/templates/docs/DOMAIN_DOC.md",
	".modernpath/rdd/templates/docs/data/40-data-model.md",
	".modernpath/rdd/templates/docs/data/41-event-catalog.md",
	".modernpath/rdd/templates/docs/gap-register.md",
	".modernpath/rdd/templates/docs/open-questions.md",
	".modernpath/rdd/PROCESS.md",
	".modernpath/rdd/V-model-loop.md",
	".modernpath/rdd/interview-flows.md",
	".modernpath/rdd/platform.md",
	".modernpath/rdd/prompts.md",
	".modernpath/rdd/state-tracking.md",
	".modernpath/rdd/templates/BACKLOG.md",
	".modernpath/rdd/templates/CLAUDE.md",
	".modernpath/rdd/templates/CONTEXT_AGENTS.md",
	".modernpath/rdd/templates/DOMAIN_DOC.md",
	".modernpath/rdd/templates/EPIC.md",
	".modernpath/rdd/templates/PROGRESS.md",
	".modernpath/rdd/templates/PROJECT_AGENTS.md",
	".modernpath/rdd/templates/REQUIREMENTS.md",
	".modernpath/rdd/templates/TASK.md",
	".modernpath/rdd/templates/WORKLIST.md",
	".claude/rdd/PROCESS.md",
	".claude/rdd/V-model-loop.md",
	".claude/rdd/interview-flows.md",
	".claude/rdd/platform.md",
	".claude/rdd/prompts.md",
	".claude/rdd/state-tracking.md",
	".claude/rdd/templates/BACKLOG.md",
	".claude/rdd/templates/CLAUDE.md",
	".claude/rdd/templates/CONTEXT_AGENTS.md",
	".claude/rdd/templates/DOMAIN_DOC.md",
	".claude/rdd/templates/EPIC.md",
	".claude/rdd/templates/PROGRESS.md",
	".claude/rdd/templates/PROJECT_AGENTS.md",
	".claude/rdd/templates/REQUIREMENTS.md",
	".claude/rdd/templates/TASK.md",
	".claude/rdd/templates/WORKLIST.md",
}

// mergeTargets are files a client may already own. A real repository turned up
// with a 403-line CLAUDE.md of its own — its process manual, carrying
// project-specific non-negotiables this kit does not contain — and the
// installer would have deleted it. These are merged into a marked block
// instead: the kit owns what is between its markers and nothing else.
//
// The order is precedence for when two targets are one file (see MergeAliases):
// AGENTS.md comes first because its block is plain-text pointers every agent
// follows, while the CLAUDE.md block is @-imports only Claude Code resolves.
var mergeTargets = []struct {
	asset, target string
}{
	{"assets/agents-block.md", "AGENTS.md"},
	{"assets/CLAUDE.md", "CLAUDE.md"},
	{"assets/copilot-instructions.md", ".github/copilot-instructions.md"},
}

// MergeAliases maps each merge target that resolves to the same file as a
// higher-precedence one onto that target. RUN:2026-09-11: with CLAUDE.md
// symlinked to AGENTS.md, install merged both blocks into the one file under the
// same markers, in map order — whichever landed last replaced the other, and
// `install --check` reported the loser's block as drift on every run. An
// aliased target carries its owner's block and is neither written nor checked.
func MergeAliases(root string) (map[string]string, error) {
	aliases := map[string]string{}
	owners := map[string]string{}
	for _, m := range mergeTargets {
		real, err := resolveTarget(root, m.target)
		if err != nil {
			return nil, err
		}
		owner := owners[real]
		if m.target == "CLAUDE.md" {
			// A link to a new AGENTS.md will work after install. A reverse
			// link or two links to a missing third file must be repaired.
			if _, err := os.Stat(real); os.IsNotExist(err) {
				name := m.target
				if owner == "AGENTS.md" {
					name = owner
				}
				if _, err := os.Lstat(filepath.Join(root, name)); err == nil {
					return nil, fmt.Errorf("%s points to a missing file: repair the link before installing", name)
				} else if !os.IsNotExist(err) {
					return nil, err
				}
			} else if err != nil {
				return nil, err
			}
		}
		if owner != "" {
			if owner == "CLAUDE.md" {
				if _, err := os.Stat(real); os.IsNotExist(err) {
					return nil, fmt.Errorf("%s shares a missing CLAUDE.md destination: repair the link before installing", m.target)
				} else if err != nil {
					return nil, err
				}
			}
			aliases[m.target] = owner
			continue
		}
		owners[real] = m.target
	}
	return aliases, nil
}

// A shared file must have the same managed block in both installations.
// When the two instructions alias each other AGENTS.md owns the block,
// whichever filename physically holds it.
func validateSharedInstruction(base, top, target, dest string) error {
	if info, err := os.Stat(dest); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%s must link to an existing instruction file at the Git root", target)
	}
	serviceAgents, err := resolveTarget(base, "AGENTS.md")
	if err != nil {
		return err
	}
	rootAgents, err := resolveTarget(top, "AGENTS.md")
	if err != nil {
		return err
	}
	if (serviceAgents == dest) != (rootAgents == dest) {
		return fmt.Errorf("%s conflicts with the managed instructions in %s at the Git root: link AGENTS.md to AGENTS.md or keep the files separate", target, filepath.Base(dest))
	}
	return nil
}

// resolveTarget returns the file a target's writes land in. A symlink whose
// destination does not exist yet still resolves to that destination, because
// WriteFile will create it there.
func resolveTarget(root, target string) (string, error) {
	dest, err := resolvePath(root, target, false)
	if err != nil {
		return "", fmt.Errorf("repair the instruction link for %s: %w", target, err)
	}
	return dest, nil
}

func resolvePath(root, target string, directory bool) (string, error) {
	p := filepath.Join(root, target)
	for range 40 {
		real, err := filepath.EvalSymlinks(p)
		if err == nil {
			return real, nil
		}
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("resolve %s: %w", target, err)
		}
		info, err := os.Lstat(p)
		if os.IsNotExist(err) {
			// A missing tail may still be reached through a linked parent.
			// Resolve that parent before comparing future destinations.
			for parent := filepath.Dir(p); ; parent = filepath.Dir(parent) {
				dir, err := filepath.EvalSymlinks(parent)
				if err == nil {
					tail, err := filepath.Rel(parent, p)
					if err != nil {
						return "", err
					}
					return filepath.Join(dir, tail), nil
				}
				if !os.IsNotExist(err) || filepath.Dir(parent) == parent {
					return "", fmt.Errorf("resolve %s: %w", target, err)
				}
				if info, err := os.Lstat(parent); err == nil && info.Mode()&os.ModeSymlink != 0 {
					return "", fmt.Errorf("resolve %s: repair the broken link at %s", target, parent)
				}
			}
		}
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", target, err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return "", fmt.Errorf("resolve %s: a directory on its path is missing", target)
		}
		link, err := os.Readlink(p)
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", target, err)
		}
		// Join would collapse missing/.. and could turn an unreadable link
		// into a write to an unrelated existing file. Resolve the traversal
		// first. Only the tail after the last .. may be created by install.
		if !filepath.IsAbs(link) {
			link = filepath.Dir(p) + string(filepath.Separator) + link
		}
		// Cleaning AGENTS.md/ or AGENTS.md/. would hide a broken file
		// link. Directory aliases between the skill trees allow both.
		raw := filepath.ToSlash(link)
		if !directory && (strings.HasSuffix(raw, "/") || strings.HasSuffix(raw, "/.") || strings.HasSuffix(raw, "/..")) {
			return "", fmt.Errorf("%s requires a directory at %s", target, link)
		}
		raw += "/"
		if i := strings.LastIndex(raw, "/../"); i >= 0 {
			parent, err := filepath.EvalSymlinks(filepath.FromSlash(raw[:i+3]))
			if err != nil {
				return "", fmt.Errorf("resolve %s: repair the broken link at %s: %w", target, p, err)
			}
			link = filepath.Join(parent, filepath.FromSlash(raw[i+4:]))
		}
		p = filepath.Clean(link)
	}
	return "", fmt.Errorf("resolve %s: too many levels of symbolic links", target)
}

// titleFor gives a created file its heading, so a fresh repository still gets a
// readable document rather than a bare marker block.
var titleFor = map[string]string{
	"CLAUDE.md":                       "# Agent instructions\n",
	"AGENTS.md":                       "# AGENTS.md — this project\n",
	".github/copilot-instructions.md": "# Copilot instructions\n",
}

// Result describes what an install did, so the command can report honestly
// rather than claiming more than it changed.
// Generated is a tool-owned file the caller renders at install time from
// something the kit cannot see — the CLI reference is rendered from the
// binary's own command tree in package cmd. Install writes it beside the
// embedded assets and Check compares it the same way, so a stale copy is
// drift exactly like an edited process file.
type Generated struct {
	Target string // repository-relative path
	Body   []byte
}

type Result struct {
	Written []string // tool-owned files written or refreshed
	Merged  []string // pre-existing client files whose managed block was refreshed
	Created []string // client-ownable files that did not exist and were created
	Removed []string // retired tool-owned files removed from legacy locations
	// SR-5407 (Epic 624): each written, merged or created file by the bytes
	// on disk before the write: no file, other bytes, or the same bytes.
	Added         []string
	Changed       []string
	Unchanged     []string
	Aliased       map[string]string // merge targets that are another target's file, onto that target
	AgentsCreated bool              // true when AGENTS.md did not exist and was created
	AgentsMerged  bool              // true when an existing AGENTS.md had its block refreshed
}

// The classes of an installed file (SR-5407, Epic 624).
const (
	ClassAdded     = "added"
	ClassChanged   = "changed"
	ClassUnchanged = "unchanged"
)

// classify puts target in the class its old bytes give.
func (r *Result) classify(class, target string) {
	switch class {
	case ClassAdded:
		r.Added = append(r.Added, target)
	case ClassChanged:
		r.Changed = append(r.Changed, target)
	default:
		r.Unchanged = append(r.Unchanged, target)
	}
}

// fileClass compares the bytes at path with body: added when there is no
// file, unchanged when they are the same, changed otherwise.
func fileClass(path string, body []byte) (string, error) {
	existing, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err):
		return ClassAdded, nil
	case err != nil:
		return "", err
	case bytes.Equal(existing, body):
		return ClassUnchanged, nil
	}
	return ClassChanged, nil
}

type installPlan struct {
	result Result
	files  fileInventory
	merged map[string][]byte
}

// ValidateInstall checks the reference manifest and all instruction merges
// without writing files. Call it before external setup such as store activation.
// Install repeats these checks before writing in case the local files changed.
func ValidateInstall(root string, generated ...Generated) error {
	_, err := prepareInstall(root, generated...)
	return err
}

func prepareInstall(root string, generated ...Generated) (installPlan, error) {
	var plan installPlan
	files, err := inventory(root)
	if err != nil {
		return plan, err
	}
	if err := files.validate(root, generated, true); err != nil {
		return plan, err
	}
	plan.files = files

	// Plan every merge BEFORE writing anything. A half-installed repository
	// whose instructions were mangled is far worse than one never touched, and
	// damaged markers are exactly the case where the installer cannot tell
	// which bytes belong to the client.
	aliases, err := MergeAliases(root)
	if err != nil {
		return plan, err
	}
	plan.result.Aliased = aliases
	plan.merged = map[string][]byte{}
	for _, m := range mergeTargets {
		asset, target := m.asset, m.target
		if _, aliased := aliases[target]; aliased {
			continue
		}
		block, err := assets.ReadFile(asset)
		if err != nil {
			return plan, fmt.Errorf("read embedded %s: %w", asset, err)
		}
		path := filepath.Join(root, target)
		existing, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return plan, fmt.Errorf("read %s: %w", target, err)
		}
		created := os.IsNotExist(err)
		doc := string(existing)
		if created {
			doc = titleFor[target]
		}
		merged, err := MergeManagedBlock(doc, string(block))
		if err != nil {
			return plan, fmt.Errorf("%s: %w", target, err)
		}
		plan.merged[target] = []byte(merged)
		if created {
			plan.result.Created = append(plan.result.Created, target)
			plan.result.classify(ClassAdded, target)
		} else {
			plan.result.Merged = append(plan.result.Merged, target)
			class := ClassChanged
			if bytes.Equal(existing, plan.merged[target]) {
				class = ClassUnchanged
			}
			plan.result.classify(class, target)
		}
		if target == "AGENTS.md" {
			plan.result.AgentsCreated, plan.result.AgentsMerged = created, !created
		}
	}

	return plan, nil
}

// Install writes the kit into root after validating the reference manifest and
// planning every managed instruction merge. A local validation error leaves
// the repository untouched.
func Install(root string, generated ...Generated) (Result, error) {
	plan, err := prepareInstall(root, generated...)
	if err != nil {
		return plan.result, err
	}
	res := plan.result
	assetPaths := plan.files.assets
	currentReferences := managedSkillReferenceTargets(assetPaths)
	// SR-5407: each destination is read once, before its first write; every
	// target that shares it gets the same class.
	classes := map[string]string{}
	for _, asset := range assetPaths {
		targets := TargetsForAsset(asset)
		if len(targets) == 0 {
			continue
		}
		body, err := assets.ReadFile(asset)
		if err != nil {
			return res, fmt.Errorf("read embedded %s: %w", asset, err)
		}
		written := map[string]bool{}
		for _, target := range targets {
			dest := filepath.Join(root, plan.files.destinations[target])
			if written[dest] {
				res.Written = append(res.Written, target)
				res.classify(classes[dest], target)
				continue
			}
			class, err := fileClass(dest, body)
			if err != nil {
				return res, fmt.Errorf("read %s: %w", target, err)
			}
			classes[dest] = class
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return res, fmt.Errorf("create %s: %w", filepath.Dir(target), err)
			}
			mode := os.FileMode(0o644)
			if strings.HasSuffix(target, ".sh") || strings.HasSuffix(target, ".mjs") {
				mode = 0o755
			}
			if err := replaceFile(dest, body, mode); err != nil {
				return res, fmt.Errorf("write %s: %w", target, err)
			}
			written[dest] = true
			res.Written = append(res.Written, target)
			res.classify(class, target)
		}
	}

	for _, g := range generated {
		dest := filepath.Join(root, g.Target)
		class, err := fileClass(dest, g.Body)
		if err != nil {
			return res, fmt.Errorf("read %s: %w", g.Target, err)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return res, fmt.Errorf("create %s: %w", filepath.Dir(g.Target), err)
		}
		if err := replaceFile(dest, g.Body, 0o644); err != nil {
			return res, fmt.Errorf("write %s: %w", g.Target, err)
		}
		res.Written = append(res.Written, g.Target)
		res.classify(class, g.Target)
	}

	for target, body := range plan.merged {
		// Keep the project's instruction symlink intact.
		dest, err := resolveTarget(root, target)
		if err != nil {
			return res, err
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return res, fmt.Errorf("create %s: %w", filepath.Dir(target), err)
		}
		if err := WriteProjectFile(dest, body); err != nil {
			return res, fmt.Errorf("write %s: %w", target, err)
		}
	}

	// Retire only known tool-owned files after their replacements and all
	// managed entry points have been written. Unknown client files are left
	// alone in both .claude/rdd and .modernpath/rdd.
	for _, target := range plan.files.retired {
		dest := plan.files.destinations[target]
		err := os.Remove(filepath.Join(root, dest))
		switch {
		case err == nil:
			res.Removed = append(res.Removed, target)
		case os.IsNotExist(err):
		default:
			return res, fmt.Errorf("remove retired %s: %w", target, err)
		}
		if err := pruneEmptyParents(root, dest); err != nil {
			return res, fmt.Errorf("remove empty directories for retired %s: %w", target, err)
		}
	}
	manifest, err := referencesManifest(currentReferences)
	if err != nil {
		return res, err
	}
	manifestPath := filepath.Join(root, managedSkillReferencesFile)
	manifestClass, err := fileClass(manifestPath, manifest)
	if err != nil {
		return res, fmt.Errorf("read %s: %w", managedSkillReferencesFile, err)
	}
	if err := os.MkdirAll(filepath.Dir(manifestPath), 0o755); err != nil {
		return res, fmt.Errorf("create %s: %w", filepath.Dir(managedSkillReferencesFile), err)
	}
	if err := replaceFile(manifestPath, manifest, 0o644); err != nil {
		return res, fmt.Errorf("write %s: %w", managedSkillReferencesFile, err)
	}
	res.Written = append(res.Written, managedSkillReferencesFile)
	res.classify(manifestClass, managedSkillReferencesFile)

	return res, nil
}

// referencesManifest is the bytes of .modernpath/skill-references.json.
func referencesManifest(references []string) ([]byte, error) {
	manifest, err := json.MarshalIndent(references, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode managed skill references: %w", err)
	}
	return append(manifest, '\n'), nil
}

// WriteProjectFile preserves the permissions of a file shared with the
// project. Callers that support symlinks pass the validated destination.
func WriteProjectFile(dest string, body []byte) error {
	mode := os.FileMode(0644)
	if info, err := os.Lstat(dest); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular file at %s", dest)
		}
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	return replaceFile(dest, body, mode)
}

// Write and set the mode on a new inode. Truncating or chmodding the old
// file would also change any hard-linked customer copy.
func replaceFile(dest string, body []byte, mode os.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(dest), ".modernpath-write-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(body)
	if err == nil {
		err = temp.Chmod(mode)
	}
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), dest)
}

func pruneEmptyParents(root, target string) error {
	for rel := path.Dir(target); rel != "."; rel = path.Dir(rel) {
		dir := filepath.Join(root, rel)
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if len(entries) != 0 {
			return nil
		}
		// The kit owns the retired file. Leave the directory in place
		// when pruning it would break the project's link in the other tree.
		if peer, ok := mirrorPeer(rel); ok {
			if info, err := os.Lstat(filepath.Join(root, peer)); err == nil && info.Mode()&os.ModeSymlink != 0 {
				return nil
			}
		}
		if err := os.Remove(dir); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Assets exposes the embedded tree so callers can diff what is installed
// against what would be installed, without re-running a write.
func Assets() fs.FS { return assets }

// TargetForAsset returns the repository-relative destination of an embedded
// asset, and whether it is one the kit owns outright.
func TargetForAsset(asset string) (string, bool) {
	clean := strings.TrimPrefix(asset, "./")
	if relative, ok := strings.CutPrefix(clean, "assets/rdd/"); ok && relative != "" {
		return path.Join(".modernpath/rdd", relative), true
	}
	target, ok := installTargets[clean]
	return target, ok
}

// ClaudeSkillTargetForAsset returns the .claude/skills destination for a
// process-package skill. Check compares all mirrors with the embedded asset.
func ClaudeSkillTargetForAsset(asset string) (string, bool) {
	clean := strings.TrimPrefix(asset, "./")
	relative, ok := strings.CutPrefix(clean, "assets/rdd/skills/")
	if !ok {
		return "", false
	}
	name, file, ok := strings.Cut(relative, "/")
	if !ok || name == "" {
		return "", false
	}
	if file != "SKILL.md" && !(strings.HasPrefix(file, "references/") && strings.HasSuffix(file, ".md")) {
		return "", false
	}
	return path.Join(".claude/skills", name, file), true
}

// AgentSkillTargetForAsset returns the .agents/skills destination for any
// CLI-managed skill (RDD skills with references/*.md and tooling skills under
// assets/skills/). SR-5254 (bc7f8dfb): standard Agent Skills harnesses (Codex,
// Pi, Cursor, Antigravity) discover skills under .agents/skills/.
func AgentSkillTargetForAsset(asset string) (string, bool) {
	clean := strings.TrimPrefix(asset, "./")
	if relative, ok := strings.CutPrefix(clean, "assets/rdd/skills/"); ok {
		name, file, ok := strings.Cut(relative, "/")
		if !ok || name == "" {
			return "", false
		}
		if file != "SKILL.md" && !(strings.HasPrefix(file, "references/") && strings.HasSuffix(file, ".md")) {
			return "", false
		}
		return path.Join(".agents/skills", name, file), true
	}
	if relative, ok := strings.CutPrefix(clean, "assets/skills/"); ok {
		name, file, ok := strings.Cut(relative, "/")
		if !ok || name == "" {
			return "", false
		}
		if file != "SKILL.md" && !(strings.HasPrefix(file, "references/") && strings.HasSuffix(file, ".md")) {
			return "", false
		}
		return path.Join(".agents/skills", name, file), true
	}
	return "", false
}

// TargetsForAsset returns every kit-owned destination path for an embedded
// asset across canonical .modernpath/rdd/, .agents/skills/, and .claude/skills/.
func TargetsForAsset(asset string) []string {
	targets := make([]string, 0, 3)
	seen := make(map[string]struct{}, 3)
	add := func(target string, ok bool) {
		if !ok {
			return
		}
		if _, dup := seen[target]; dup {
			return
		}
		seen[target] = struct{}{}
		targets = append(targets, target)
	}
	add(TargetForAsset(asset))
	// Populate the Claude tree first if the two mirrors share it.
	add(ClaudeSkillTargetForAsset(asset))
	add(AgentSkillTargetForAsset(asset))
	return targets
}

// Allow only a discovery tree or an individual skill directory to alias
// its exact counterpart. Validate the physical path independently, including
// the tail a fresh install will create. File and reference links stay forbidden.
func mirrorDestination(root, target string) (string, error) {
	return validateDestination(root, target, true)
}

func validateDestination(root, target string, allowAlias bool) (string, error) {
	var rel string
	for _, part := range strings.Split(target, "/") {
		rel = path.Join(rel, part)
		info, err := os.Lstat(filepath.Join(root, rel))
		if os.IsNotExist(err) {
			return target, nil
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if allowAlias && rel != target {
				if peer, ok := mirrorPeer(rel); ok && strings.Count(rel, "/") <= 2 {
					base, err := filepath.EvalSymlinks(root)
					if err != nil {
						return "", err
					}
					resolved, err := resolvePath(base, rel, true)
					if err != nil {
						return "", err
					}
					if resolved == filepath.Join(base, peer) {
						return validateDestination(base, peer+strings.TrimPrefix(target, rel), false)
					}
				}
			}
			return "", fmt.Errorf("unsafe symlink %s for %s: move the link and retry", rel, target)
		}
		if (rel == target && !info.Mode().IsRegular()) || (rel != target && !info.IsDir()) {
			return "", fmt.Errorf("unexpected file type at %s for %s", rel, target)
		}
	}
	return target, nil
}

func mirrorPeer(target string) (string, bool) {
	dir, rest, ok := strings.Cut(target, "/")
	if !ok || (rest != "skills" && !strings.HasPrefix(rest, "skills/")) {
		return "", false
	}
	switch dir {
	case ".claude":
		return ".agents/" + rest, true
	case ".agents":
		return ".claude/" + rest, true
	}
	return "", false
}

type fileInventory struct {
	assets, previous, retired []string
	destinations              map[string]string
}

func inventory(root string) (fileInventory, error) {
	if _, err := mirrorDestination(root, managedSkillReferencesFile); err != nil {
		return fileInventory{}, err
	}
	previous, err := readManagedSkillReferences(root)
	if err != nil {
		return fileInventory{}, err
	}
	paths, err := ListAssets()
	if err != nil {
		return fileInventory{}, err
	}
	return fileInventory{assets: paths, previous: previous, retired: retiredTargets(paths, previous)}, nil
}

// Preview uses the same preflight as Install. Removed lists retirement
// candidates, including references from the previous installation.
func Preview(root string, generated ...Generated) (Result, error) {
	plan, err := prepareInstall(root, generated...)
	if err != nil {
		return Result{}, fmt.Errorf("install preflight failed: %w", err)
	}
	result := plan.result
	result.Written = []string{managedSkillReferencesFile}
	// SR-5407: the classes an install would give, from the bytes on disk now.
	manifest, err := referencesManifest(managedSkillReferenceTargets(plan.files.assets))
	if err != nil {
		return Result{}, err
	}
	class, err := fileClass(filepath.Join(root, managedSkillReferencesFile), manifest)
	if err != nil {
		return Result{}, err
	}
	result.classify(class, managedSkillReferencesFile)
	for _, asset := range plan.files.assets {
		targets := TargetsForAsset(asset)
		if len(targets) == 0 {
			continue
		}
		body, err := assets.ReadFile(asset)
		if err != nil {
			return Result{}, fmt.Errorf("read embedded %s: %w", asset, err)
		}
		for _, target := range targets {
			class, err := fileClass(filepath.Join(root, plan.files.destinations[target]), body)
			if err != nil {
				return Result{}, err
			}
			result.Written = append(result.Written, target)
			result.classify(class, target)
		}
	}
	for _, g := range generated {
		class, err := fileClass(filepath.Join(root, g.Target), g.Body)
		if err != nil {
			return Result{}, err
		}
		result.classify(class, g.Target)
	}
	sort.Strings(result.Written)
	for _, class := range [][]string{result.Added, result.Changed, result.Unchanged} {
		sort.Strings(class)
	}
	result.Removed = plan.files.retired
	return result, nil
}

// An instruction symlink is allowed to share another instruction file, but
// never a skill, a generated file or a path that cleanup is about to remove.
func (files fileInventory) validateInstructions(root string, generated []Generated) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	// Include parent directories that may only come into existence during
	// this install. Compare case-insensitively on common folding filesystems.
	reserved := map[string]bool{".gitignore": true}
	reserve := func(target string) {
		for t := strings.ToLower(target); t != "." && t != "/"; t = path.Dir(t) {
			if reserved[t] {
				break
			}
			reserved[t] = true
		}
	}
	reserve(managedSkillReferencesFile)
	for _, g := range generated {
		reserve(g.Target)
	}
	for _, target := range files.retired {
		reserve(target)
	}
	for _, asset := range files.assets {
		for _, target := range TargetsForAsset(asset) {
			reserve(target)
		}
	}
	for _, m := range mergeTargets {
		dest, err := resolveTarget(root, m.target)
		if err != nil {
			return err
		}
		if info, err := os.Stat(dest); err == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("%s must be a regular file: repair the instruction file or link before installing", m.target)
		} else if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("stat %s: %w", m.target, err)
		}
		rel, err := filepath.Rel(base, dest)
		if err != nil {
			return err
		}
		linked := dest != filepath.Join(base, m.target)
		boundary := base
		if linked {
			boundary = worktreeRoot(base)
		}
		if !filepath.IsLocal(rel) {
			// A service may share its repository's root instructions. Only
			// permit known instruction destinations outside the service.
			if (m.target != "AGENTS.md" && m.target != "CLAUDE.md") ||
				(dest != filepath.Join(boundary, "AGENTS.md") && dest != filepath.Join(boundary, "CLAUDE.md")) {
				return fmt.Errorf("%s points outside the connected folder: link to the Git worktree's root instructions or move the file into the connected folder", m.target)
			}
			if err := validateSharedInstruction(base, boundary, m.target, dest); err != nil {
				return err
			}
		}
		rel = filepath.ToSlash(rel)
		key := strings.ToLower(rel)
		if reserved[key] || protectedProjectDirectory("/"+key+"/") || path.Base(key) == ".gitignore" {
			return fmt.Errorf("%s points to %s: move the instruction link outside the protected files before installing", m.target, rel)
		}
		if err := checkProjectFileAliases(base, boundary, m.target, dest, HarnessFiles()); err != nil {
			return err
		}
		if linked {
			data, err := os.ReadFile(dest)
			if err != nil && !os.IsNotExist(err) {
				return err
			}
			if LooksLikeHarnessConfig(data) {
				return fmt.Errorf("%s points to harness settings or an extension at %s: keep the files separate", m.target, rel)
			}
		}
	}
	return nil
}

func (files *fileInventory) validate(root string, generated []Generated, installing bool) error {
	if err := files.validateInstructions(root, generated); err != nil {
		return err
	}
	for _, g := range generated {
		if _, err := mirrorDestination(root, g.Target); err != nil {
			return err
		}
	}
	owned := make(map[string]bool)
	upgrading := false
	for _, target := range files.previous {
		owned[target] = true
		upgrading = upgrading || strings.HasPrefix(target, ".agents/skills/")
	}
	files.destinations = make(map[string]string)
	for _, target := range files.retired {
		dest, err := mirrorDestination(root, target)
		if err != nil {
			return fmt.Errorf("cannot remove retired %s: %w", target, err)
		}
		files.destinations[target] = dest
		if !installing || owned[dest] || !strings.HasPrefix(target, ".claude/skills/") {
			continue
		}
		// A former Claude-only skill may now be visible through either
		// mirror. A retired name alone cannot establish ownership there.
		peer, _ := mirrorPeer(target)
		other, err := mirrorDestination(root, peer)
		if err != nil {
			// A customer file link is not a supported directory mirror,
			// but retiring its target would still break the customer's skill.
			candidate, statErr := os.Stat(filepath.Join(root, dest))
			if os.IsNotExist(statErr) {
				continue
			}
			if statErr != nil {
				return statErr
			}
			linked, linkErr := os.Stat(filepath.Join(root, peer))
			if os.IsNotExist(linkErr) || (linkErr == nil && !os.SameFile(candidate, linked)) {
				continue
			}
			return fmt.Errorf("cannot remove %s: %w", target, err)
		}
		if other != dest {
			continue
		}
		got, err := os.ReadFile(filepath.Join(root, dest))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		canonical := strings.Replace(target, ".claude/skills/", ".modernpath/rdd/skills/", 1)
		if !matchesPrevious(root, canonical, got) && !legacyToolSkill(target, got) {
			return fmt.Errorf("cannot remove %s from the shared skill directory: move the conflicting file before installing", target)
		}
	}
	for _, asset := range files.assets {
		for _, target := range TargetsForAsset(asset) {
			dest, err := mirrorDestination(root, target)
			if err != nil {
				return err
			}
			files.destinations[target] = dest
			if !installing || !strings.HasPrefix(target, ".agents/skills/") {
				continue
			}
			peer, _ := mirrorPeer(target)
			shared := dest == files.destinations[peer]
			// A separate tooling copy must still match its Claude counterpart.
			// A shared one has no independent copy to compare on upgrade.
			if owned[dest] && (path.Base(target) != "SKILL.md" || shared && owned[peer] && owned[target]) {
				continue
			}
			if err := checkAgentConflict(root, asset, target, shared, upgrading); err != nil {
				return err
			}
		}
	}
	return nil
}

// These pre-inventory tools carried an explicit ownership marker. Match
// both their declared skill name and marker, never a customer's filename alone.
func legacyToolSkill(target string, body []byte) bool {
	name := path.Base(path.Dir(target))
	if path.Base(target) != "SKILL.md" || (name != "mp-knowledge-search" && name != "mp-process-cli") {
		return false
	}
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	return strings.HasPrefix(text, "---\nname: "+name+"\n") && strings.Contains(text, "\n<!-- TOOL-OWNED. Installed by `modernpath install`. -->\n")
}

func matchesPrevious(root, canonical string, got []byte) bool {
	if _, err := mirrorDestination(root, canonical); err != nil {
		return false
	}
	old, err := os.ReadFile(filepath.Join(root, canonical))
	return err == nil && bytes.Equal(got, old)
}

// For paths missing from the inventory, verify the previous installation
// before refreshing its canonical copy.
func checkAgentConflict(root, asset, target string, shared, upgrading bool) error {
	got, err := os.ReadFile(filepath.Join(root, target))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	want, err := assets.ReadFile(asset)
	if err != nil {
		return err
	}
	if bytes.Equal(got, want) || (shared && legacyToolSkill(target, got)) {
		return nil
	}
	if shared || (upgrading && path.Base(target) == "SKILL.md") {
		canonical, _ := TargetForAsset(asset)
		// For tooling skills the Claude copy is itself the canonical
		// destination, so it cannot prove ownership of a shared copy.
		if (!shared || strings.HasPrefix(canonical, ".modernpath/")) && matchesPrevious(root, canonical, got) {
			return nil
		}
	}
	return fmt.Errorf("cannot replace %s: move the conflicting file outside the managed skill paths and retry", target)
}

// Track references and the tooling skill without a separate canonical
// copy. RDD skills can prove ownership against .modernpath/rdd/skills/.
func managedSkillReferenceTargets(assetPaths []string) []string {
	targets := map[string]struct{}{}
	for _, asset := range assetPaths {
		clean := strings.TrimPrefix(asset, "./")
		relative, ok := strings.CutPrefix(clean, "assets/rdd/skills/")
		if clean != "assets/skills/mp-knowledge-search/SKILL.md" && (!ok || !strings.Contains(relative, "/references/") || !strings.HasSuffix(relative, ".md")) {
			continue
		}
		for _, target := range TargetsForAsset(clean) {
			targets[target] = struct{}{}
		}
	}
	out := make([]string, 0, len(targets))
	for target := range targets {
		out = append(out, target)
	}
	sort.Strings(out)
	return out
}

func readManagedSkillReferences(root string) ([]string, error) {
	body, err := os.ReadFile(filepath.Join(root, managedSkillReferencesFile))
	if os.IsNotExist(err) {
		return nil, nil // old installs predate the reference inventory
	}
	if err != nil {
		return nil, err
	}
	var targets []string
	if err := json.Unmarshal(body, &targets); err != nil {
		return nil, fmt.Errorf("parse %s: %w", managedSkillReferencesFile, err)
	}
	for _, target := range targets {
		if !validManagedSkillReference(target) {
			return nil, fmt.Errorf("invalid managed skill reference path %q in %s", target, managedSkillReferencesFile)
		}
	}
	sort.Strings(targets)
	return targets, nil
}

func validManagedSkillReference(target string) bool {
	// Never accept arbitrary SKILL.md paths as removal authority.
	if target == ".agents/skills/mp-knowledge-search/SKILL.md" || target == ".claude/skills/mp-knowledge-search/SKILL.md" {
		return true
	}
	clean := path.Clean(target)
	if clean != target || strings.HasPrefix(target, "/") || strings.Contains(target, "\\") {
		return false
	}
	for _, prefix := range []string{".modernpath/rdd/skills/", ".agents/skills/", ".claude/skills/"} {
		relative, ok := strings.CutPrefix(target, prefix)
		if !ok {
			continue
		}
		skill, rest, ok := strings.Cut(relative, "/")
		directory, file, hasFile := strings.Cut(rest, "/")
		if ok && skill != "" && hasFile && directory == "references" && file != "" && !strings.Contains(file, "/") && strings.HasSuffix(file, ".md") {
			return true
		}
	}
	return false
}

// LegacyTargetForAsset returns the old Claude-specific destination for a
// process asset. It exists only to migrate installations made before the
// shared package moved to the tool-neutral .modernpath/rdd path.
func LegacyTargetForAsset(asset string) (string, bool) {
	clean := strings.TrimPrefix(asset, "./")
	if relative, ok := strings.CutPrefix(clean, "assets/rdd/"); ok && relative != "" {
		return path.Join(".claude/rdd", relative), true
	}
	return "", false
}

// RetiredTargets lists process files an upgrade may remove. Sorted and
// repository-relative. Unknown files are never included.
func RetiredTargets() ([]string, error) {
	assetPaths, err := ListAssets()
	if err != nil {
		return nil, err
	}
	return retiredTargets(assetPaths, nil), nil
}

func retiredTargets(assetPaths, previous []string) []string {
	targets := make(map[string]struct{})
	for _, target := range previous {
		targets[target] = struct{}{}
	}
	for _, asset := range assetPaths {
		if target, ok := LegacyTargetForAsset(asset); ok {
			targets[target] = struct{}{}
		}
	}
	for _, target := range retiredInstallTargets {
		targets[target] = struct{}{}
	}
	// A path retired by one layout can be claimed again by a later one. Since
	// retirement runs after the write pass, a name collision would delete the
	// file this very install just produced — silently, and reported as success.
	// A live target always wins over a retired one.
	for _, asset := range assetPaths {
		for _, target := range TargetsForAsset(asset) {
			delete(targets, target)
		}
	}
	for _, m := range mergeTargets {
		delete(targets, m.target)
	}
	out := make([]string, 0, len(targets))
	for target := range targets {
		out = append(out, target)
	}
	sort.Strings(out)
	return out
}

// MergeTargets lists the files a client may co-own, which are merged rather
// than replaced. Sorted, repository-relative.
func MergeTargets() []string {
	out := make([]string, 0, len(mergeTargets))
	for _, m := range mergeTargets {
		out = append(out, m.target)
	}
	sort.Strings(out)
	return out
}

// ListAssets returns every embedded asset path, so callers can enumerate what
// an install touches without duplicating the target table.
func ListAssets() ([]string, error) {
	var out []string
	err := fs.WalkDir(assets, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// Installed reports whether root holds any file Check compares in whole: a
// generated file, the managed reference inventory, a kit file (process, skill
// or agent) or a file of an earlier kit that install removes. A managed block
// in a file of the team's does not count (Epic 547, f490a2de): an AGENTS.md
// that a team copied with the block is not an installed kit.
func Installed(root string, generated ...Generated) (bool, error) {
	targets := []string{managedSkillReferencesFile}
	for _, g := range generated {
		targets = append(targets, g.Target)
	}
	assetPaths, err := ListAssets()
	if err != nil {
		return false, fmt.Errorf("list embedded assets: %w", err)
	}
	for _, asset := range assetPaths {
		targets = append(targets, TargetsForAsset(asset)...)
	}
	retired, err := RetiredTargets()
	if err != nil {
		return false, err
	}
	targets = append(targets, retired...)
	for _, target := range targets {
		if _, err := os.Stat(filepath.Join(root, target)); err == nil {
			return true, nil
		} else if !os.IsNotExist(err) {
			return false, fmt.Errorf("stat %s: %w", target, err)
		}
	}
	return false, nil
}

// Check reports which kit-owned files differ from what this binary would
// install — edited, or missing entirely. Process changes belong in this
// repository's assets/rdd sources and arrive through a new CLI build rather
// than edits to generated files.
//
// Check compares only the kit-namespaced files. Files a client co-owns are
// deliberately excluded: their content is supposed to differ.
func Check(root string, generated ...Generated) ([]string, error) {
	files, err := inventory(root)
	if err != nil {
		return nil, err
	}
	if err := files.validate(root, generated, false); err != nil {
		return nil, err
	}
	var drift []string
	for _, g := range generated {
		got, err := os.ReadFile(filepath.Join(root, g.Target))
		if os.IsNotExist(err) || (err == nil && !bytes.Equal(got, g.Body)) {
			drift = append(drift, g.Target+" (generated from this build)")
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", g.Target, err)
		}
	}
	assetPaths := files.assets
	for _, target := range files.retired {
		if _, err := os.Stat(filepath.Join(root, target)); err == nil {
			drift = append(drift, target+" (retired managed target)")
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("stat %s: %w", target, err)
		}
	}
	currentReferences := managedSkillReferenceTargets(assetPaths)
	manifest, err := json.MarshalIndent(currentReferences, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode managed skill references: %w", err)
	}
	manifest = append(manifest, '\n')
	manifestPath := filepath.Join(root, managedSkillReferencesFile)
	installedManifest, err := os.ReadFile(manifestPath)
	if os.IsNotExist(err) || (err == nil && !bytes.Equal(installedManifest, manifest)) {
		drift = append(drift, managedSkillReferencesFile+" (managed reference inventory)")
	} else if err != nil {
		return nil, fmt.Errorf("read %s: %w", managedSkillReferencesFile, err)
	}
	for _, asset := range assetPaths {
		targets := TargetsForAsset(asset)
		if len(targets) == 0 {
			continue
		}
		want, err := assets.ReadFile(asset)
		if err != nil {
			return nil, fmt.Errorf("read embedded %s: %w", asset, err)
		}
		for _, target := range targets {
			got, err := os.ReadFile(filepath.Join(root, target))
			if os.IsNotExist(err) || (err == nil && string(got) != string(want)) {
				drift = append(drift, target)
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", target, err)
			}
		}
	}
	// Managed blocks are generated content too: an edit inside one is silently
	// reverted by the next install, and a CLI release that changes only the
	// adapter blocks would otherwise produce no drift signal at all. Only the
	// marker-delimited region is compared — the rest of these files belongs to
	// the client and is supposed to differ. An aliased target is its owner's
	// file, so its owner's block is the one checked.
	aliases, err := MergeAliases(root)
	if err != nil {
		return nil, err
	}
	for _, m := range mergeTargets {
		asset, target := m.asset, m.target
		if _, aliased := aliases[target]; aliased {
			continue
		}
		block, err := assets.ReadFile(asset)
		if err != nil {
			return nil, fmt.Errorf("read embedded %s: %w", asset, err)
		}
		got, err := os.ReadFile(filepath.Join(root, target))
		if os.IsNotExist(err) {
			drift = append(drift, target)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", target, err)
		}
		doc := string(got)
		if MarkersDamaged(doc) {
			drift = append(drift, target+" (managed block markers damaged)")
			continue
		}
		begin := strings.Index(doc, BeginMarker)
		end := strings.Index(doc, EndMarker)
		want := BeginMarker + "\n" + strings.Trim(string(block), "\n") + "\n" + EndMarker
		if begin < 0 || doc[begin:end+len(EndMarker)] != want {
			drift = append(drift, target+" (managed block)")
		}
	}
	sort.Strings(drift)
	return drift, nil
}
