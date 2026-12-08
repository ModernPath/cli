package kit

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// REQ-CROSS-029: install writes the tool-owned process snapshot and adapters
// wholesale and merges only its managed block into the client's AGENTS.md.
func TestInstallWritesTheKitAndLeavesClientContentAlone(t *testing.T) {
	root := t.TempDir()
	clientAgents := "# AGENTS.md — acme\n\nStack: Rails 7, Postgres.\nDeploy with `make ship`.\n"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(clientAgents), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"CLAUDE.md",
		".modernpath/rdd/AGENTS.md",
		".modernpath/rdd/README.md",
		".modernpath/rdd/skills/rdd-start/SKILL.md",
		".claude/skills/rdd-start/SKILL.md",
		".claude/skills/rdd-epic-plan/SKILL.md",
		".claude/skills/rdd-epic-build/SKILL.md",
		".claude/skills/rdd-epic-complete/SKILL.md",
		".claude/skills/rdd-small-change/SKILL.md",
		".github/copilot-instructions.md",
	} {
		if _, err := os.Stat(filepath.Join(root, want)); err != nil {
			t.Errorf("missing after install: %s", want)
		}
	}

	agents, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	got := string(agents)
	if !strings.Contains(got, "Stack: Rails 7, Postgres.") || !strings.Contains(got, "make ship") {
		t.Fatal("client content was lost from AGENTS.md")
	}
	if !HasManagedBlock(got) {
		t.Fatal("managed block not merged into AGENTS.md")
	}
	if !strings.Contains(got, ".modernpath/rdd/AGENTS.md") {
		t.Fatal("the managed block must point non-Claude agents at the installed process")
	}
	if res.AgentsCreated {
		t.Error("AGENTS.md existed; it should be reported as merged, not created")
	}

	// The root CLAUDE.md must import the installed package, or nothing loads at session start.
	claude, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if !strings.Contains(string(claude), "@.modernpath/rdd/AGENTS.md") {
		t.Error("CLAUDE.md must @-import the installed process")
	}

	entry, _ := os.ReadFile(filepath.Join(root, ".modernpath/rdd/AGENTS.md"))
	if !strings.Contains(string(entry), "# Requirement-driven delivery: agent entry") {
		t.Error("the entry AGENTS.md must be installed from the embedded snapshot")
	}

	// The package skills install twice on purpose: the tool-neutral canonical
	// path and the Claude Code discovery path must be byte-identical.
	canonical, _ := os.ReadFile(filepath.Join(root, ".modernpath/rdd/skills/rdd-start/SKILL.md"))
	claudeCopy, _ := os.ReadFile(filepath.Join(root, ".claude/skills/rdd-start/SKILL.md"))
	if len(canonical) == 0 || string(canonical) != string(claudeCopy) {
		t.Error("the .claude/skills copy of a package skill must be byte-identical to the canonical one")
	}
}

// Re-installing is how upgrades happen; it must not drift the client's file.
func TestInstallIsIdempotent(t *testing.T) {
	root := t.TempDir()
	client := "# acme\n\nStack: Rails.\n"
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(client), 0o644)

	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if string(first) != string(second) {
		t.Fatal("second install changed AGENTS.md — upgrades would show spurious diffs")
	}
}

// A fresh repository with no AGENTS.md still gets one, so Codex is served.
func TestInstallCreatesAgentsWhenAbsent(t *testing.T) {
	root := t.TempDir()
	res, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if !res.AgentsCreated {
		t.Error("expected AGENTS.md to be reported as created")
	}
	agents, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if !HasManagedBlock(string(agents)) {
		t.Fatal("created AGENTS.md must carry the managed block")
	}
}

// Damaged markers must abort the whole install, not half-write it.
func TestInstallRefusesDamagedMarkersWithoutWritingAnything(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# acme\n"+BeginMarker+"\nhalf\n"), 0o644)

	if _, err := Install(root); err == nil {
		t.Fatal("expected an error for damaged markers")
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); err == nil {
		t.Error("nothing should have been written when the merge cannot be done safely")
	}
}

// REQ-CROSS-029: `.modernpath/rdd/PROCESS.md` is generated.
// Editing it is silently reverted by the next
// install, which is the same shape as every other failure this week: no error,
// no signal, the change simply stops existing. Check() makes that state
// detectable instead.
func TestCheckDetectsAnEditedGeneratedFile(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("a fresh install must be clean: drift=%v err=%v", drift, err)
	}

	edited := filepath.Join(root, ".modernpath/rdd/AGENTS.md")
	body, _ := os.ReadFile(edited)
	os.WriteFile(edited, append(body, []byte("\n\nlocal edit that install would revert\n")...), 0o644)

	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(drift) != 1 || drift[0] != ".modernpath/rdd/AGENTS.md" {
		t.Fatalf("expected the edited file to be reported, got %v", drift)
	}

	// A deleted tool-owned file is drift too — it means the repo is missing
	// part of the process it claims to follow.
	os.Remove(filepath.Join(root, ".claude/skills/rdd-epic-complete/SKILL.md"))
	drift, _ = Check(root)
	if len(drift) != 2 {
		t.Fatalf("a missing tool-owned file must count as drift, got %v", drift)
	}
}

// A released package may stop embedding a reference after its upstream source
// removes it. Keep the previous install's ownership inventory so --check can
// still identify that leftover while leaving adjacent client files alone.
func TestCheckDetectsUpstreamRemovedManagedReference(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	managed := filepath.Join(root, ".modernpath/skill-references.json")
	prior, err := os.ReadFile(managed)
	if err != nil {
		t.Fatalf("install must write the managed-reference inventory: %v", err)
	}
	var paths []string
	if err := json.Unmarshal(prior, &paths); err != nil {
		t.Fatalf("managed-reference inventory must be a JSON string array: %v", err)
	}
	for _, prefix := range []string{".modernpath/rdd/skills/", ".claude/skills/"} {
		found := false
		for _, target := range paths {
			found = found || strings.HasPrefix(target, prefix)
		}
		if !found {
			t.Fatalf("managed-reference inventory must include targets under %s; got %v", prefix, paths)
		}
	}
	paths = append(paths, ".claude/skills/rdd-reverse-engineer/references/removed-upstream.md")
	prior, err = json.Marshal(paths)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(managed, prior, 0o644); err != nil {
		t.Fatal(err)
	}
	removed := filepath.Join(root, ".claude/skills/rdd-reverse-engineer/references/removed-upstream.md")
	custom := filepath.Join(root, ".claude/skills/rdd-reverse-engineer/references/local-notes.md")
	for name, body := range map[string]string{removed: "old package reference", custom: "client notes"} {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(drift, ".claude/skills/rdd-reverse-engineer/references/removed-upstream.md (retired managed target)") {
		t.Fatalf("removed managed reference must be reported as drift, got %v", drift)
	}
	if slices.Contains(drift, ".claude/skills/rdd-reverse-engineer/references/local-notes.md (retired managed target)") {
		t.Fatalf("unlisted client file must not be claimed, got %v", drift)
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(removed); !os.IsNotExist(err) {
		t.Fatalf("upgrade must remove the stale managed reference, stat err=%v", err)
	}
	if body, err := os.ReadFile(custom); err != nil || string(body) != "client notes" {
		t.Fatalf("upgrade must preserve the unlisted client file, body=%q err=%v", body, err)
	}
}

func TestInstallRejectsUnsafeManagedReferenceManifestBeforeWriting(t *testing.T) {
	for _, invalid := range []string{
		".claude/skills/rdd-reverse-engineer/references/../../../../outside.md",
		".modernpath/rdd/skills/rdd-reverse-engineer/private.md",
	} {
		t.Run(invalid, func(t *testing.T) {
			root := t.TempDir()
			if _, err := Install(root); err != nil {
				t.Fatal(err)
			}
			agentsPath := filepath.Join(root, "AGENTS.md")
			agentsBefore, err := os.ReadFile(agentsPath)
			if err != nil {
				t.Fatal(err)
			}
			manifestPath := filepath.Join(root, ".modernpath/skill-references.json")
			body, err := json.Marshal([]string{invalid})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(manifestPath, body, 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Install(root); err == nil {
				t.Fatal("unsafe or non-reference manifest path must be rejected")
			}
			agentsAfter, err := os.ReadFile(agentsPath)
			if err != nil || !bytes.Equal(agentsBefore, agentsAfter) {
				t.Fatalf("install wrote before validating the manifest: err=%v", err)
			}
		})
	}
}

func TestInstallWithoutHistoricalReferenceManifestPreservesExistingReferences(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, ".claude/skills/rdd-reverse-engineer/references/old.md")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("pre-manifest user file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(legacy); err != nil || string(body) != "pre-manifest user file" {
		t.Fatalf("without a historical inventory ownership is unknown, body=%q err=%v", body, err)
	}
}

// REQ-CROSS-029: a real client repository already had a 403-line CLAUDE.md —
// its own process manual, with project-specific non-negotiables the kit does
// not contain. The installer would have deleted it. Any file a client may
// already own is merged, never overwritten; only kit-namespaced paths are
// replaced wholesale.
func TestInstallPreservesAnExistingClaudeMdAndCopilotInstructions(t *testing.T) {
	root := t.TempDir()
	theirs := "# ACME — Development Process\n\n## 1. The non-negotiables\n\n" +
		"1. **Agents are never the system of record.**\n" +
		"5. **Money is integer minor units.**\n"
	os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte(theirs), 0o644)
	os.MkdirAll(filepath.Join(root, ".github"), 0o755)
	os.WriteFile(filepath.Join(root, ".github/copilot-instructions.md"), []byte("# ours\n\nUse tabs.\n"), 0o644)

	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}

	claude, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	got := string(claude)
	if !strings.Contains(got, "Agents are never the system of record") ||
		!strings.Contains(got, "Money is integer minor units") {
		t.Fatal("the client's own CLAUDE.md content was destroyed")
	}
	if !strings.Contains(got, "@.modernpath/rdd/AGENTS.md") {
		t.Fatal("the installed process import must still be added")
	}
	if !HasManagedBlock(got) {
		t.Fatal("CLAUDE.md must carry a managed block so upgrades can refresh it")
	}

	copilot, _ := os.ReadFile(filepath.Join(root, ".github/copilot-instructions.md"))
	if !strings.Contains(string(copilot), "Use tabs.") {
		t.Fatal("the client's copilot instructions were destroyed")
	}

	before, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if string(before) != string(after) {
		t.Fatal("second install changed a co-owned file")
	}
}

func TestInstallUsesBundledProcessWithoutSourcePins(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatalf("bundled process installation failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".modernpath/rdd/AGENTS.md")); err != nil {
		t.Fatalf("embedded entry AGENTS.md was not installed: %v", err)
	}
	for _, pin := range []string{".modernpath/rdd/.source", ".claude/rdd/.source"} {
		if _, err := os.Stat(filepath.Join(root, pin)); !os.IsNotExist(err) {
			t.Errorf("fresh installation must not create a source pin: %s (%v)", pin, err)
		}
	}
}

func TestInstallRetiresProcessSourcePinsAndPreservesLocalFiles(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	pins := []string{".modernpath/rdd/.source", ".claude/rdd/.source"}
	custom := []string{".modernpath/rdd/local-notes.md", ".claude/rdd/local-notes.md"}
	for _, target := range append(append([]string{}, pins...), custom...) {
		name := filepath.Join(root, target)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("retained client notes\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, pin := range pins {
		if !slices.Contains(drift, pin+" (retired managed target)") {
			t.Errorf("source pin must be reported as retired: %s; drift=%v", pin, drift)
		}
	}

	result, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, pin := range pins {
		if _, err := os.Stat(filepath.Join(root, pin)); !os.IsNotExist(err) {
			t.Errorf("source pin must be removed: %s (%v)", pin, err)
		}
		if !slices.Contains(result.Removed, pin) {
			t.Errorf("removed source pin must appear in the receipt: %s", pin)
		}
	}
	for _, target := range custom {
		if body, err := os.ReadFile(filepath.Join(root, target)); err != nil || string(body) != "retained client notes\n" {
			t.Errorf("client notes must survive: %s (%v)", target, err)
		}
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("process and skills must remain current after removing pins: %v (%v)", drift, err)
	}
}

// REQ-CROSS-029: upgrades move the shared package out of the Claude-specific
// directory and retire old flat paths without deleting client-added files.
func TestInstallMigratesKnownLegacyProcessFilesOnly(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, ".claude/rdd")
	oldLayout := filepath.Join(root, ".modernpath/rdd")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(oldLayout, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"state-tracking.md", "custom.md", ".source"} {
		if err := os.WriteFile(filepath.Join(legacy, name), []byte("old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"state-tracking.md", "custom.md"} {
		if err := os.WriteFile(filepath.Join(oldLayout, name), []byte("old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	compat := filepath.Join(oldLayout, "compat")
	if err := os.MkdirAll(compat, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compat, "PROCESS.md"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	process := filepath.Join(oldLayout, "process")
	if err := os.MkdirAll(process, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(process, "interview-flows.md"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	optionalTemplates := filepath.Join(oldLayout, "templates/docs")
	if err := os.MkdirAll(optionalTemplates, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"DOMAIN_DOC.md", "custom.md"} {
		if err := os.WriteFile(filepath.Join(optionalTemplates, name), []byte("old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	res, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".modernpath/rdd/AGENTS.md")); err != nil {
		t.Fatalf("replacement entry file was not installed: %v", err)
	}
	for _, retired := range []string{"state-tracking.md", ".source"} {
		if _, err := os.Stat(filepath.Join(legacy, retired)); !os.IsNotExist(err) {
			t.Fatalf("known legacy process file was not removed: %s", retired)
		}
	}
	if _, err := os.Stat(filepath.Join(legacy, "custom.md")); err != nil {
		t.Fatalf("client-owned legacy file must be preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(oldLayout, "state-tracking.md")); !os.IsNotExist(err) {
		t.Fatal("known file from the old flat package layout was not removed")
	}
	if _, err := os.Stat(filepath.Join(compat, "PROCESS.md")); !os.IsNotExist(err) {
		t.Fatal("known file from the old compatibility directory was not removed")
	}
	if _, err := os.Stat(compat); !os.IsNotExist(err) {
		t.Fatal("empty retired compatibility directory was not removed")
	}
	if _, err := os.Stat(filepath.Join(process, "interview-flows.md")); !os.IsNotExist(err) {
		t.Fatal("retired interview guide was not removed")
	}
	if _, err := os.Stat(filepath.Join(optionalTemplates, "DOMAIN_DOC.md")); !os.IsNotExist(err) {
		t.Fatal("retired optional documentation template was not removed")
	}
	if _, err := os.Stat(filepath.Join(optionalTemplates, "custom.md")); err != nil {
		t.Fatalf("client-owned file beside retired templates must be preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(oldLayout, "custom.md")); err != nil {
		t.Fatalf("client-owned file in the package namespace must be preserved: %v", err)
	}
	if len(res.Removed) != 6 {
		t.Fatalf("expected six retired files to be reported, got %v", res.Removed)
	}
}

func TestInstallRetiresRemovedPackageAdapters(t *testing.T) {
	root := t.TempDir()
	retired := []string{
		".claude/agents/rdd-context-deriver.md",
		".codex/agents/rdd-context-deriver.toml",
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
		".modernpath/rdd/CLAUDE.md",
		".claude/rdd/CLAUDE.md",
		".modernpath/rdd/skills/rdd-start/agents/openai.yaml",
		".claude/rdd/skills/rdd-start/agents/openai.yaml",
	}
	custom := ".modernpath/rdd/skills/rdd-start/agents/custom.yaml"
	for _, target := range append(append([]string{}, retired...), custom) {
		file := filepath.Join(root, target)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("existing\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range retired {
		if !slices.Contains(drift, target+" (retired managed target)") {
			t.Fatalf("retired adapter is missing from drift: %s", target)
		}
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, target := range retired {
		if _, err := os.Stat(filepath.Join(root, target)); !os.IsNotExist(err) {
			t.Fatalf("retired adapter remains: %s (%v)", target, err)
		}
	}
	if body, err := os.ReadFile(filepath.Join(root, custom)); err != nil || string(body) != "existing\n" {
		t.Fatalf("custom adapter must be preserved: %q (%v)", body, err)
	}
}

// REQ-CROSS-039 (`USER:2026-08-11`): every agent that reads AGENTS.md must know
// where the knowledge core lives and when a live read is needed.
func TestAgentsBlockPointsAtTheKnowledgeCore(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	agents := string(raw)

	for _, want := range []string{
		"rg -n",                      // find locally
		".modernpath/<system-slug>/", // read locally
		"modernpath search",          // live fallback
		"modernpath read-doc",        // live fallback
	} {
		if !strings.Contains(agents, want) {
			t.Fatalf("AGENTS.md never mentions %q:\n%s", want, agents)
		}
	}

	// The precedence rule is the point: a stale export that answers confidently
	// is the failure this sentence exists to prevent (USER:2026-08-11).
	if !strings.Contains(agents, "cache") {
		t.Fatal("AGENTS.md must say which source wins when they disagree")
	}

	// It has to live inside the managed region, or an upgrade cannot refresh it.
	managed := agents[strings.Index(agents, BeginMarker):strings.Index(agents, EndMarker)]
	if !strings.Contains(managed, "modernpath docs sync") {
		t.Fatal("the knowledge section must be inside the managed block")
	}
}

// Managed blocks are generated content — an edit
// inside one was invisible to Check and silently reverted by the next install,
// and a CLI release changing only the adapter blocks raised no drift at all.
func TestCheckDetectsAManagedBlockEdit(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("fresh install must be drift-free, got %v, %v", drift, err)
	}

	path := filepath.Join(root, "AGENTS.md")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(body)
	at := strings.Index(doc, BeginMarker) + len(BeginMarker)
	edited := doc[:at] + "\nlocal override: skip the upper loop" + doc[at:]
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	want := "AGENTS.md (managed block)"
	found := false
	for _, d := range drift {
		if d == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("an edit inside the managed block must be reported as %q, got %v", want, drift)
	}
}

// A fresh install reported "managed block merged;
// your content untouched" for three files it had just created.
func TestInstallReportsCreatedEntryFilesAsCreated(t *testing.T) {
	root := t.TempDir()
	res, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Merged) != 0 {
		t.Fatalf("nothing pre-existed, so nothing was merged: %v", res.Merged)
	}
	if len(res.Created) != 3 {
		t.Fatalf("expected the three entry files to be reported created, got %v", res.Created)
	}
}

// RUN:2026-08-12: a client repository deliberately symlinked CLAUDE.md ->
// AGENTS.md so one file serves every agent. `modernpath install` replaced the
// symlink with a regular copy, silently ending their convention — and because
// the copy still carried the managed block, nothing looked wrong.
func TestInstallDoesNotClobberASymlinkedTarget(t *testing.T) {
	root := t.TempDir()
	agents := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(agents, []byte("# Their guide\n\nProject rules.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("AGENTS.md", filepath.Join(root, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("install replaced a symlink with a regular file — the project's convention is gone")
	}

	// And the process must still reach an agent through the link.
	raw, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), BeginMarker) {
		t.Fatal("the managed block did not reach the symlink's target")
	}
	if !strings.Contains(string(raw), "Project rules.") {
		t.Fatal("their content was lost")
	}
}

// RUN:2026-09-11: with CLAUDE.md and AGENTS.md as one file, install merged both
// managed blocks into it under the same markers; the last write won in map
// order and `install --check` flagged the other block on every run. The
// AGENTS.md block must win in either link direction — and on a fresh repository
// whose link dangles — and the result must be stable and drift-free.
func TestInstallMergesOneBlockIntoASharedEntryFile(t *testing.T) {
	agentsBlock, err := assets.ReadFile("assets/agents-block.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, link, dest string
		seed             bool
	}{
		{"CLAUDE.md links to AGENTS.md", "CLAUDE.md", "AGENTS.md", true},
		{"AGENTS.md links to CLAUDE.md", "AGENTS.md", "CLAUDE.md", true},
		{"dangling link on a fresh repository", "CLAUDE.md", "AGENTS.md", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.seed {
				if err := os.WriteFile(filepath.Join(root, tc.dest), []byte("# Their guide\n\nProject rules.\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(tc.dest, filepath.Join(root, tc.link)); err != nil {
				t.Fatal(err)
			}

			var first string
			for run := range 2 {
				res, err := Install(root)
				if err != nil {
					t.Fatal(err)
				}
				if res.Aliased["CLAUDE.md"] != "AGENTS.md" {
					t.Fatalf("CLAUDE.md should be reported as AGENTS.md's file, got %v", res.Aliased)
				}
				raw, err := os.ReadFile(filepath.Join(root, tc.dest))
				if err != nil {
					t.Fatal(err)
				}
				doc := string(raw)
				if run == 0 {
					first = doc
				} else if doc != first {
					t.Fatal("a second install changed the shared file")
				}
				if strings.Count(doc, BeginMarker) != 1 {
					t.Fatalf("expected exactly one managed block, got:\n%s", doc)
				}
				if !strings.Contains(doc, strings.Trim(string(agentsBlock), "\n")) {
					t.Fatal("the AGENTS.md block must be the one merged — it is the only channel non-Claude agents read")
				}
				if strings.Contains(doc, "@.modernpath/rdd/AGENTS.md") {
					t.Fatal("the CLAUDE.md block replaced the AGENTS.md block")
				}
				if tc.seed && !strings.Contains(doc, "Project rules.") {
					t.Fatal("their content was lost")
				}
			}

			if info, err := os.Lstat(filepath.Join(root, tc.link)); err != nil || info.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("the %s symlink was not preserved (err %v)", tc.link, err)
			}
			drift, err := Check(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(drift) != 0 {
				t.Fatalf("a freshly installed shared entry file must not drift: %v", drift)
			}
		})
	}
}

// REQ-CROSS-040 (EPIC-ONB-001, `USER:2026-08-11`): the brownfield path — a
// repository with code and no ledgers — existed only as a prompt someone retyped
// per repo. It ships as a skill so the agent finds the method by itself.
func TestInstallPlacesTheReverseEngineeringSkill(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, ".claude", "skills", "rdd-reverse-engineer", "SKILL.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("skill not installed: %v", err)
	}
	skill := string(raw)

	// The description is how an agent finds it without being handed the path, and
	// it must distinguish initial adoption from safe additions to an existing corpus.
	if !strings.Contains(skill, "name: rdd-reverse-engineer") {
		t.Fatalf("skill needs its frontmatter name:\n%s", skill[:min(400, len(skill))])
	}
	for _, want := range []string{"requirements", "typed Traces", "PROPOSED", "identity and kind"} {
		if !strings.Contains(skill, want) {
			t.Fatalf("the method never mentions %q — the decisions it encodes are missing", want)
		}
	}
}

func TestAgentsBlockNamesTheReverseEngineeringSkill(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	agents := string(raw)

	if !strings.Contains(agents, "rdd-reverse-engineer") {
		t.Fatalf("AGENTS.md never names the skill, so a harness without skills cannot follow it:\n%s", agents)
	}
	// Inside the managed region, or an upgrade cannot refresh it.
	managed := agents[strings.Index(agents, BeginMarker):strings.Index(agents, EndMarker)]
	if !strings.Contains(managed, "rdd-reverse-engineer") {
		t.Fatal("the pointer must live inside the managed block")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// The installed reverse-engineering skill carries source and lifecycle boundaries.
func TestReverseEngineerSkillCarriesSourceAndLifecycleBoundaries(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	skill := installedReverseEngineeringInstructions(t, root)
	for _, want := range []string{
		"actual endpoint IDs",
		"repository/path references",
		"PROPOSED for new requirements",
		"source changes do not invalidate recorded requirements or Traces",
		"return to rdd-start",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("installed reverse-engineering skill is missing %q", want)
		}
	}
}

// Read the installed entrypoint and only the references it actually links, so
// moving detail out of the entrypoint cannot leave an unusable instruction set.
func installedReverseEngineeringInstructions(t *testing.T, root string) string {
	t.Helper()
	dir := filepath.Join(root, ".claude", "skills", "rdd-reverse-engineer")
	body, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	instructions := string(body)
	for _, link := range regexp.MustCompile(`\]\((references/[^)]+\.md)\)`).FindAllStringSubmatch(instructions, -1) {
		reference, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(link[1])))
		if err != nil {
			t.Fatalf("broken installed skill reference %s: %v", link[1], err)
		}
		instructions += "\n" + string(reference)
	}
	return strings.Join(strings.Fields(strings.NewReplacer("**", "", "`", "").Replace(instructions)), " ")
}

func TestInstallAndCheckSkillReferences(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"batch.md", "coverage.md"} {
		relative := "rdd-reverse-engineer/references/" + name
		want, err := assets.ReadFile("assets/rdd/skills/" + relative)
		if err != nil {
			t.Fatal(err)
		}
		for _, prefix := range []string{".modernpath/rdd/skills/", ".claude/skills/"} {
			t.Run(prefix+name, func(t *testing.T) {
				rel := prefix + relative
				target := filepath.Join(root, filepath.FromSlash(rel))
				got, err := os.ReadFile(target)
				if err != nil || string(got) != string(want) {
					t.Fatalf("reference not installed byte-identically: %s: %v", rel, err)
				}
				for _, remove := range []bool{false, true} {
					if remove {
						err = os.Remove(target)
					} else {
						err = os.WriteFile(target, []byte("stale reference"), 0o644)
					}
					if err != nil {
						t.Fatal(err)
					}
					drift, err := Check(root)
					if err != nil || !strings.Contains(strings.Join(drift, "\n"), rel) {
						t.Fatalf("reference drift not reported for %s: %v, %v", rel, drift, err)
					}
					if _, err := Install(root); err != nil {
						t.Fatal(err)
					}
					if drift, err := Check(root); err != nil || len(drift) != 0 {
						t.Fatalf("reinstall did not repair reference: %v, %v", drift, err)
					}
				}
			})
		}
	}
}

// REQ-CROSS-129: `install --check` is what makes the build script able to say
// DRIFT, so every state it treats as drift has to be one it can actually detect.
//
// Damaged markers were covered for Install — which refuses to write — but not for
// Check. That gap matters more than an ordinary edit: with the markers gone the
// managed block can no longer be located, so the next install cannot update it
// and the workspace silently keeps whatever it has. That is the exact
// invisible-staleness this row exists to catch, and it reported clean.
func TestCheckReportsDamagedMarkersAsDrift(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("fresh install must be drift-free, got %v, %v", drift, err)
	}

	path := filepath.Join(root, "AGENTS.md")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Remove the closing marker: the block's content is untouched, so only the
	// damage detection can notice this.
	damaged := strings.Replace(string(body), EndMarker, "", 1)
	if damaged == string(body) {
		t.Fatalf("end marker not present in the installed file — fixture assumption broken")
	}
	if err := os.WriteFile(path, []byte(damaged), 0o644); err != nil {
		t.Fatal(err)
	}

	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range drift {
		if strings.HasPrefix(d, "AGENTS.md") && strings.Contains(d, "markers damaged") {
			return
		}
	}
	t.Fatalf("damaged markers reported as %v — a workspace whose managed block cannot be located "+
		"reads as up to date, and the next install cannot repair what it cannot find", drift)
}
