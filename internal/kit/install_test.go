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

// REQ-CROSS-029, SR-5254 (bc7f8dfb, 799d6df2, 9618a483): install writes the
// tool-owned process snapshot and .agents/skills + .claude/skills mirrors
// wholesale, merges the instruction files, and leaves
// repo-authored skills untouched.
func TestInstallWritesTheKitAndLeavesClientContentAlone(t *testing.T) {
	root := t.TempDir()
	clientAgents := "# AGENTS.md — acme\n\nStack: Rails 7, Postgres.\nDeploy with `make ship`.\n"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(clientAgents), 0o644); err != nil {
		t.Fatal(err)
	}
	repoSkill := filepath.Join(root, ".agents/skills/documentation-writer/SKILL.md")
	if err := os.MkdirAll(filepath.Dir(repoSkill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(repoSkill, []byte("# Repo-authored skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		".modernpath/rdd/AGENTS.md",
		".modernpath/rdd/README.md",
		".modernpath/rdd/skills/rdd-start/SKILL.md",
		".agents/skills/rdd-start/SKILL.md",
		".agents/skills/rdd-epic-plan/SKILL.md",
		".agents/skills/rdd-epic-build/SKILL.md",
		".agents/skills/rdd-epic-complete/SKILL.md",
		".agents/skills/rdd-small-change/SKILL.md",
		".agents/skills/mp-knowledge-search/SKILL.md",
		".claude/skills/rdd-start/SKILL.md",
		".claude/skills/rdd-epic-plan/SKILL.md",
		".claude/skills/rdd-epic-build/SKILL.md",
		".claude/skills/rdd-epic-complete/SKILL.md",
		".claude/skills/rdd-small-change/SKILL.md",
		".claude/skills/mp-knowledge-search/SKILL.md",
		"CLAUDE.md",
		".github/copilot-instructions.md",
	} {
		if _, err := os.Stat(filepath.Join(root, want)); err != nil {
			t.Errorf("missing after install: %s", want)
		}
	}

	if got, err := os.ReadFile(repoSkill); err != nil || string(got) != "# Repo-authored skill\n" {
		t.Fatalf("install must preserve repo-authored skill under .agents/skills/: %q, %v", got, err)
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

	entry, _ := os.ReadFile(filepath.Join(root, ".modernpath/rdd/AGENTS.md"))
	if !strings.Contains(string(entry), "# Requirement-driven delivery: agent entry") {
		t.Error("the entry AGENTS.md must be installed from the embedded snapshot")
	}
	// SR-5254 (9618a483): installed kit docs name both .agents/skills/ and .claude/skills/.
	if !strings.Contains(string(entry), ".agents/skills/") || !strings.Contains(string(entry), ".claude/skills/") {
		t.Error(".modernpath/rdd/AGENTS.md must name both .agents/skills/ and .claude/skills/")
	}
	readme, _ := os.ReadFile(filepath.Join(root, ".modernpath/rdd/README.md"))
	if !strings.Contains(string(readme), ".agents/skills/") || !strings.Contains(string(readme), ".claude/skills/") {
		t.Error(".modernpath/rdd/README.md must name both .agents/skills/ and .claude/skills/")
	}

	// SR-5254 (bc7f8dfb): canonical, .agents/skills, and .claude/skills copies are byte-identical.
	canonical, _ := os.ReadFile(filepath.Join(root, ".modernpath/rdd/skills/rdd-start/SKILL.md"))
	agentCopy, _ := os.ReadFile(filepath.Join(root, ".agents/skills/rdd-start/SKILL.md"))
	claudeCopy, _ := os.ReadFile(filepath.Join(root, ".claude/skills/rdd-start/SKILL.md"))
	if len(canonical) == 0 || string(canonical) != string(claudeCopy) || string(canonical) != string(agentCopy) {
		t.Error("the .agents/skills and .claude/skills copies of a package skill must be byte-identical to the canonical one")
	}
	agentKS, _ := os.ReadFile(filepath.Join(root, ".agents/skills/mp-knowledge-search/SKILL.md"))
	claudeKS, _ := os.ReadFile(filepath.Join(root, ".claude/skills/mp-knowledge-search/SKILL.md"))
	if len(agentKS) == 0 || string(agentKS) != string(claudeKS) {
		t.Error("mp-knowledge-search must be byte-identical in .agents/skills and .claude/skills")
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
// SR-5254 (799d6df2): verify replacement of existing instruction blocks.
func TestInstallRefusesDamagedMarkersWithoutWritingAnything(t *testing.T) {
	for _, target := range []string{"AGENTS.md", "CLAUDE.md"} {
		t.Run(target, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, target), []byte("# acme\n"+BeginMarker+"\nhalf\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			if _, err := Install(root); err == nil {
				t.Fatal("expected an error for damaged markers")
			}
			for _, created := range []string{
				".modernpath/rdd/AGENTS.md",
				".agents/skills/rdd-start/SKILL.md",
				".github/copilot-instructions.md",
			} {
				if _, err := os.Stat(filepath.Join(root, created)); err == nil {
					t.Errorf("nothing should have been written when the merge cannot be done safely, found %s", created)
				}
			}
		})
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
	for _, prefix := range []string{".modernpath/rdd/skills/", ".agents/skills/", ".claude/skills/"} {
		found := false
		for _, target := range paths {
			found = found || strings.HasPrefix(target, prefix)
		}
		if !found {
			t.Fatalf("managed-reference inventory must include targets under %s; got %v", prefix, paths)
		}
	}
	paths = append(paths,
		".claude/skills/rdd-reverse-engineer/references/removed-upstream.md",
		".agents/skills/rdd-reverse-engineer/references/removed-upstream.md",
	)
	prior, err = json.Marshal(paths)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(managed, prior, 0o644); err != nil {
		t.Fatal(err)
	}
	removedClaude := filepath.Join(root, ".claude/skills/rdd-reverse-engineer/references/removed-upstream.md")
	removedAgent := filepath.Join(root, ".agents/skills/rdd-reverse-engineer/references/removed-upstream.md")
	custom := filepath.Join(root, ".claude/skills/rdd-reverse-engineer/references/local-notes.md")
	for name, body := range map[string]string{
		removedClaude: "old package reference",
		removedAgent:  "old package reference",
		custom:        "client notes",
	} {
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
	for _, wantDrift := range []string{
		".claude/skills/rdd-reverse-engineer/references/removed-upstream.md (retired managed target)",
		".agents/skills/rdd-reverse-engineer/references/removed-upstream.md (retired managed target)",
	} {
		if !slices.Contains(drift, wantDrift) {
			t.Fatalf("removed managed reference must be reported as drift (%s), got %v", wantDrift, drift)
		}
	}
	if slices.Contains(drift, ".claude/skills/rdd-reverse-engineer/references/local-notes.md (retired managed target)") {
		t.Fatalf("unlisted client file must not be claimed, got %v", drift)
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{removedClaude, removedAgent} {
		if _, err := os.Stat(removed); !os.IsNotExist(err) {
			t.Fatalf("upgrade must remove the stale managed reference %s, stat err=%v", removed, err)
		}
	}
	if body, err := os.ReadFile(custom); err != nil || string(body) != "client notes" {
		t.Fatalf("upgrade must preserve the unlisted client file, body=%q err=%v", body, err)
	}
}

func TestInstallRejectsUnsafeManagedReferenceManifestBeforeWriting(t *testing.T) {
	for _, invalid := range []string{
		".claude/skills/rdd-reverse-engineer/references/../../../../outside.md",
		".modernpath/rdd/skills/rdd-reverse-engineer/private.md",
		".agents/skills/customer/SKILL.md",
		".claude/skills/mp-process-cli/SKILL.md",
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

// SR-5254 (799d6df2): a checkout upgraded from a kit without CLAUDE.md
// needs the same imports as a fresh checkout.
func TestInstallReportsCreatedEntryFilesAsCreated(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "CLAUDE.md")
	var first []byte
	for _, phase := range []string{"fresh", "repeat", "repair"} {
		if phase == "repair" {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if drift, err := Check(root); err != nil || !slices.Equal(drift, []string{"CLAUDE.md"}) {
				t.Fatalf("missing file drift = %v, %v", drift, err)
			}
		}
		res, err := Install(root)
		if err != nil {
			t.Fatal(err)
		}
		if phase == "fresh" && (len(res.Created) != 3 || len(res.Merged) != 0) {
			t.Errorf("fresh entry files created %v merged %v", res.Created, res.Merged)
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			t.Fatalf("%s CLAUDE.md must be a regular file: %v", phase, err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if phase == "fresh" {
			first = raw
			block, err := assets.ReadFile("assets/CLAUDE.md")
			if err != nil || !HasManagedBlock(string(raw)) || !bytes.Contains(raw, block) {
				t.Fatal("expected the managed Claude adapter")
			}
			for _, name := range []string{".modernpath/rdd/AGENTS.md", "AGENTS.md"} {
				source, err := os.ReadFile(filepath.Join(root, name))
				if err != nil || bytes.Contains(raw, source) || bytes.Count(raw, []byte("\n@"+name+"\n")) != 1 {
					t.Fatalf("expected a single import of %s: %v\n%s", name, err, raw)
				}
			}
		} else if !bytes.Equal(raw, first) {
			t.Fatalf("%s changed CLAUDE.md", phase)
		}
		if drift, err := Check(root); err != nil || len(drift) != 0 {
			t.Fatalf("%s drift = %v, %v", phase, drift, err)
		}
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
		for _, prefix := range []string{".modernpath/rdd/skills/", ".agents/skills/", ".claude/skills/"} {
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

// SR-5254 (eaa54c83): kit.Installed recognizes .agents/skills/ managed files,
// and upgrades retire legacy .claude/skills/ paths while never deleting
// pre-existing customer files under .agents/skills/ via retiredInstallTargets.
func TestAgentsSkillsRetirementAndInstalledDetection(t *testing.T) {
	for _, sample := range []string{
		".agents/skills/rdd-start/SKILL.md",
		".agents/skills/mp-knowledge-search/SKILL.md",
	} {
		t.Run("installed="+sample, func(t *testing.T) {
			root := t.TempDir()
			p := filepath.Join(root, filepath.FromSlash(sample))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("installed"), 0o644); err != nil {
				t.Fatal(err)
			}
			installed, err := Installed(root)
			if err != nil {
				t.Fatal(err)
			}
			if !installed {
				t.Fatalf("Installed(%s) = false, want true", sample)
			}
		})
	}

	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	retiredClaude := filepath.Join(root, ".claude/skills/rdd-plan/SKILL.md")
	customerAgentsSameName := filepath.Join(root, ".agents/skills/rdd-plan/SKILL.md")
	custom := filepath.Join(root, ".agents/skills/documentation-writer/SKILL.md")
	for p, body := range map[string]string{
		retiredClaude:          "legacy claude skill",
		customerAgentsSameName: "customer skill with legacy name",
		custom:                 "repo skill",
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	drift, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(drift, ".claude/skills/rdd-plan/SKILL.md (retired managed target)") {
		t.Fatalf("retired .claude/skills/ target must be reported as drift, got %v", drift)
	}
	if slices.Contains(drift, ".agents/skills/rdd-plan/SKILL.md (retired managed target)") {
		t.Fatalf("customer file under .agents/skills/ must NOT be flagged as retired drift, got %v", drift)
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(retiredClaude); !os.IsNotExist(err) {
		t.Fatalf("upgrade must remove retired .claude/skills/rdd-plan/SKILL.md, err=%v", err)
	}
	if got, err := os.ReadFile(customerAgentsSameName); err != nil || string(got) != "customer skill with legacy name" {
		t.Fatalf("upgrade must never delete pre-existing customer file under .agents/skills/rdd-plan/SKILL.md: %q, %v", got, err)
	}
	if got, err := os.ReadFile(custom); err != nil || string(got) != "repo skill" {
		t.Fatalf("upgrade must preserve repo-authored skill under .agents/skills/: %q, %v", got, err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("install --check must stay clean with customer .agents/skills/ files present: %v, %v", drift, err)
	}
}

// SR-5254: on first adoption, matching a new destination name does not
// transfer ownership of a customer's file to the kit.
func TestAgentMirrorPreflight(t *testing.T) {
	for _, target := range []string{
		".agents/skills/rdd-start/SKILL.md",
		".agents/skills/mp-knowledge-search/SKILL.md",
		".agents/skills/rdd-epic-plan/references/retirement.md",
	} {
		t.Run(target, func(t *testing.T) {
			root := t.TempDir()
			dest := filepath.Join(root, target)
			if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dest, []byte("my own skill"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := ValidateInstall(root); err == nil || !strings.Contains(err.Error(), target) {
				t.Errorf("preflight must name %s, got %v", target, err)
			}
			if _, err := Install(root); err == nil {
				t.Error("accepted a customer file")
			}
			if got, err := os.ReadFile(dest); err != nil || string(got) != "my own skill" {
				t.Error("customer file changed")
			}
			if _, err := os.Stat(filepath.Join(root, ".modernpath")); !os.IsNotExist(err) {
				t.Fatal("partial install")
			}
		})
	}
}

func TestAgentMirrorLinks(t *testing.T) {
	for _, target := range []string{".agents", ".agents/skills", ".agents/skills/rdd-start", ".agents/skills/rdd-start/SKILL.md", ".agents/skills/old/references", ".claude/skills/old/references", ".modernpath/rdd/skills/old/references"} {
		t.Run(target, func(t *testing.T) {
			root, external := t.TempDir(), t.TempDir()
			link := filepath.Join(root, target)
			if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(target, "SKILL.md") {
				external = filepath.Join(external, "missing")
			}
			if strings.Contains(target, "/old/") {
				if err := os.MkdirAll(filepath.Join(root, ".modernpath"), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, managedSkillReferencesFile), []byte(`["`+target+`/doc.md"]`), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(external, "doc.md"), []byte("keep"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(external, link); err != nil {
				t.Fatal(err)
			}
			if _, err := Check(root); err == nil {
				t.Error("check followed a link")
			}
			if _, err := Install(root); err == nil {
				t.Error("install followed a link")
			}
			if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
				t.Error("partial install")
			}
			if strings.Contains(target, "/old/") {
				if got, err := os.ReadFile(filepath.Join(external, "doc.md")); err != nil || string(got) != "keep" {
					t.Error("external reference removed")
				}
			} else if _, err := os.Stat(filepath.Join(root, ".agents/skills/rdd-start/SKILL.md")); !os.IsNotExist(err) {
				t.Error("external skill written")
			}
		})
	}
}

func TestAgentMirrorUpgrade(t *testing.T) {
	for _, link := range []string{"", "../.claude/skills", "../.claude/skills/"} {
		root := t.TempDir()
		if link != "" {
			if err := os.Mkdir(filepath.Join(root, ".agents"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(link, filepath.Join(root, ".agents/skills")); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Install(root); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{".agents/skills/", ".modernpath/rdd/skills/", ".claude/skills/"} {
			if err := os.WriteFile(filepath.Join(root, p, "rdd-start/SKILL.md"), []byte("previous kit"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Install(root); err != nil {
			t.Fatal(err)
		}
		if drift, err := Check(root); err != nil || len(drift) > 0 {
			t.Fatalf("upgrade drift %v %v", drift, err)
		}
	}
}

func TestCopilotCannotAliasAbsentClaude(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".github"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../CLAUDE.md", filepath.Join(root, ".github/copilot-instructions.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err == nil || !strings.Contains(err.Error(), "copilot-instructions.md") {
		t.Errorf("expected actionable refusal for broken alias, got %v", err)
	}
	if drift, err := Check(root); err == nil && len(drift) == 0 {
		t.Error("reported clean with missing instructions")
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Error("partial install")
	}
}

func TestAgentMirrorAdoptsSharedClaudeTree(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".agents"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../.claude/skills", filepath.Join(root, ".agents/skills")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"rdd-start/SKILL.md", "rdd-epic-plan/references/retirement.md"} {
		// A previous installation has the same bytes in its canonical tree.
		for _, dir := range []string{".claude/skills", ".modernpath/rdd/skills"} {
			file := filepath.Join(root, dir, name)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("previous kit"), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("upgrade drift %v %v", drift, err)
	}
}

// A link in another kit tree can redirect an ordinary write or a retired
// path into a customer skill. Validate those paths before touching the kit.
func TestSkillAliasCannotReachCustomerFile(t *testing.T) {
	for _, tc := range []struct{ link, dest, customer string }{
		{".claude/skills/rdd-plan", "../../.agents/skills/customer", "customer"},
		{".claude/skills", "../.agents/skills", "rdd-plan"},
		{".claude/skills/rdd-start", "../../.agents/skills/customer", "customer"},
		{".modernpath/rdd/skills/rdd-start", "../../../.agents/skills/customer", "customer"},
	} {
		t.Run(tc.link, func(t *testing.T) {
			root := t.TempDir()
			link := filepath.Join(root, tc.link)
			skill := filepath.Join(root, ".agents/skills", tc.customer, "SKILL.md")
			for _, file := range []string{link, skill} {
				if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(skill, []byte("customer"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.dest, link); err != nil {
				t.Fatal(err)
			}
			drift, err := Check(root)
			if tc.customer == "rdd-plan" {
				// This is a safe alias, but the retired customer file still
				// needs attention. Check reports its path and install refuses.
				if err != nil || !slices.Contains(drift, ".claude/skills/rdd-plan/SKILL.md (retired managed target)") {
					t.Errorf("missing retired skill drift %v %v", drift, err)
				}
			} else if err == nil {
				t.Error("check missed redirected path")
			}
			if _, err := Install(root); err == nil || !strings.Contains(err.Error(), tc.link) {
				t.Errorf("expected preflight to identify %s, got %v", tc.link, err)
			}
			if got, err := os.ReadFile(skill); err != nil || string(got) != "customer" {
				t.Errorf("customer skill changed: %.30q, %v", got, err)
			}
			if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
				t.Error("partial install")
			}
		})
	}
}

func TestDanglingAgentsLinkDoesNotCreateClaude(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink("CLAUDE.md", filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err == nil || !strings.Contains(err.Error(), "AGENTS.md") {
		t.Errorf("expected actionable error, got %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Error("install created CLAUDE.md")
	}
}

// SR-5254: writing through a hard link also changes an unowned file's mode.
func TestInstallSeparatesHardLinkedFiles(t *testing.T) {
	generated := Generated{Target: ".modernpath/cli-reference.md", Body: []byte("current")}
	for _, target := range []string{
		".agents/skills/rdd-epic-plan/references/retirement.md",
		".claude/skills/rdd-start/SKILL.md",
		managedSkillReferencesFile, generated.Target, "AGENTS.md",
	} {
		t.Run(target, func(t *testing.T) {
			root := t.TempDir()
			if _, err := Install(root, generated); err != nil {
				t.Fatal(err)
			}
			file, other := filepath.Join(root, target), filepath.Join(root, "notes.md")
			before := []byte("my notes")
			if target == managedSkillReferencesFile {
				before = []byte("[]")
			}
			if err := os.WriteFile(file, before, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(file, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(file, other); err != nil {
				t.Fatal(err)
			}
			if _, err := Install(root, generated); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(other)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(other); err != nil || !bytes.Equal(got, before) || info.Mode().Perm() != 0600 {
				t.Errorf("changed customer file (%v, %v)", info.Mode(), err)
			}
			if drift, err := Check(root, generated); err != nil || len(drift) > 0 {
				t.Errorf("drift %v %v", drift, err)
			}
		})
	}
}

func TestInstructionCannotRedirectIntoKit(t *testing.T) {
	for _, tc := range []struct{ entry, target string }{
		{"AGENTS.md", ".agents/skills/rdd-start/SKILL.md"},
		{".github/copilot-instructions.md", ".agents/skills/rdd-start/SKILL.md"},
		{"CLAUDE.md", ".claude/skills/rdd-start/SKILL.md"},
		{"AGENTS.md", ".claude/skills/rdd-plan/SKILL.md"},
		{"AGENTS.md", ".modernpath/skill-references.json"},
		{"AGENTS.md", "doc/generated.md"},
		{"AGENTS.md", ".agents/skills/customer/SKILL.md"},
	} {
		t.Run(tc.entry+"/"+tc.target, func(t *testing.T) {
			root := t.TempDir()
			loc := filepath.Join(root, tc.entry)
			if err := os.MkdirAll(filepath.Dir(loc), 0755); err != nil {
				t.Fatal(err)
			}
			rel, err := filepath.Rel(filepath.Dir(loc), filepath.Join(root, tc.target))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(rel, loc); err != nil {
				t.Fatal(err)
			}
			g := Generated{Target: "doc/generated.md", Body: []byte("doc")}
			if _, err := Check(root, g); err == nil {
				t.Error("check missed conflicting target")
			}
			if _, err := Install(root, g); err == nil || !strings.Contains(err.Error(), tc.entry) {
				t.Errorf("expected actionable refusal, got %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, ".modernpath")); !os.IsNotExist(err) {
				t.Error("wrote part of kit")
			}
		})
	}
}

func TestSharedMirrorRefusesUnownedSkills(t *testing.T) {
	for _, name := range []string{"rdd-plan/SKILL.md", "rdd-start/SKILL.md", "rdd-epic-plan/references/retirement.md"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, ".agents"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("../.claude/skills", filepath.Join(root, ".agents/skills")); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(root, ".claude/skills", name)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("customer"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Install(root); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("unowned skill accepted: %v", err)
			}
			if got, err := os.ReadFile(file); err != nil || string(got) != "customer" {
				t.Error("customer file changed")
			}
			if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
				t.Error("partial install")
			}
		})
	}
}

func TestInstallRejectsInstructionAliasToSkillParent(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(".agents/skills", filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if err := ValidateInstall(root); err == nil {
		t.Error("preflight missed a directory that install creates")
	}
	if _, err := Install(root); err == nil {
		t.Error("accepted a link to a skill directory")
	}
	if _, err := os.Stat(filepath.Join(root, ".agents")); !os.IsNotExist(err) {
		t.Error("partial install")
	}
}

func TestInstructionCannotRedirectOutsideCheckout(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(t.TempDir(), "shared.md")
	if err := os.WriteFile(dest, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dest, filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err == nil || !strings.Contains(err.Error(), "AGENTS.md") {
		t.Errorf("missing link diagnosis: %v", err)
	}
	if body, err := os.ReadFile(dest); err != nil || string(body) != "private" {
		t.Error("changed an external instruction file")
	}
}

func TestSharedSkillLayouts(t *testing.T) {
	for _, tc := range []struct{ link, dest string }{
		{".agents/skills", "./../.claude/skills/"},
		{".claude/skills", "../.agents/skills"},
		{".agents/skills/rdd-start", "../../.claude/skills/rdd-start"},
		{".claude/skills/rdd-epic-plan", "../../.agents/skills/rdd-epic-plan"},
		{".claude/skills/mp-knowledge-search", "../../.agents/skills/mp-knowledge-search"},
		{".agents/skills", "absolute"},
	} {
		t.Run(tc.link, func(t *testing.T) {
			root := t.TempDir()
			if tc.dest == "absolute" {
				alias := filepath.Join(t.TempDir(), "checkout")
				if err := os.Symlink(root, alias); err != nil {
					t.Fatal(err)
				}
				tc.dest = filepath.Join(root, ".claude/skills")
				root = alias
			}
			link := filepath.Join(root, tc.link)
			if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.dest, link); err != nil {
				t.Fatal(err)
			}
			if drift, err := Check(root); err != nil || !slices.Contains(drift, ".agents/skills/rdd-start/SKILL.md") {
				t.Fatalf("missing skill drift %v %v", drift, err)
			}
			if err := ValidateInstall(root); err != nil {
				t.Fatal(err)
			}
			if _, err := Install(root); err != nil {
				t.Fatal(err)
			}
			tool := ".agents/skills/mp-knowledge-search/SKILL.md"
			for _, tree := range []string{".agents", ".claude"} {
				if err := os.WriteFile(filepath.Join(root, tree, "skills/mp-knowledge-search/SKILL.md"), []byte("previous kit"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if drift, err := Check(root); err != nil || !slices.Contains(drift, tool) {
				t.Fatalf("tool drift %v %v", drift, err)
			}
			if _, err := Install(root); err != nil {
				t.Fatal(err)
			}
			if drift, err := Check(root); err != nil || len(drift) > 0 {
				t.Fatalf("after upgrade %v %v", drift, err)
			}
			if target, err := os.Readlink(link); err != nil || target != tc.dest {
				t.Fatalf("link changed %s %v", target, err)
			}
		})
	}
}

func TestSharedLegacyToolOwnership(t *testing.T) {
	for _, name := range []string{"mp-knowledge-search", "mp-process-cli"} {
		for _, owned := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				root := t.TempDir()
				if err := os.Mkdir(filepath.Join(root, ".claude"), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("../.agents/skills", filepath.Join(root, ".claude/skills")); err != nil {
					t.Fatal(err)
				}
				skill := filepath.Join(root, ".agents/skills", name, "SKILL.md")
				if err := os.MkdirAll(filepath.Dir(skill), 0755); err != nil {
					t.Fatal(err)
				}
				body := "---\nname: " + name + "\n---\n# Old tool\n"
				if owned {
					body += "\n<!-- TOOL-OWNED. Installed by `modernpath install`. -->\n"
				}
				if err := os.WriteFile(skill, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
				_, err := Install(root)
				got, readErr := os.ReadFile(skill)
				if !owned {
					if err == nil || readErr != nil || string(got) != body {
						t.Fatalf("customer skill was not protected: %v %v", err, readErr)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if name == "mp-process-cli" && !os.IsNotExist(readErr) {
					t.Fatal("retired tool remains")
				}
				if name == "mp-knowledge-search" && (readErr != nil || string(got) == body) {
					t.Fatal("old tool version remains")
				}
			})
		}
	}
}

func TestSharedToolUpgradeAfterJoiningMirrors(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	agent := filepath.Join(root, ".agents/skills")
	if err := os.Rename(agent, agent+"-backup"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../.claude/skills", agent); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(root, ".claude/skills/mp-knowledge-search/SKILL.md")
	if err := os.WriteFile(tool, []byte("previous kit"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if drift, err := Check(root); err != nil || len(drift) != 0 {
		t.Fatalf("tool upgrade: %v %v", drift, err)
	}
}

func TestSeparateAgentToolConflictOnUpgrade(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(root, ".agents/skills/mp-knowledge-search/SKILL.md")
	if err := os.WriteFile(tool, []byte("customer replacement"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err == nil {
		t.Fatal("overwrote an independent customer skill")
	}
	if got, err := os.ReadFile(tool); err != nil || string(got) != "customer replacement" {
		t.Fatalf("changed customer file: %v", err)
	}
}

func TestRetiringSkillChecksCustomerFileLinks(t *testing.T) {
	const retired = ".claude/skills/rdd-plan/SKILL.md"
	const peer = ".agents/skills/rdd-plan/SKILL.md"
	for _, tc := range []struct {
		name, destination string
		shared            bool
	}{
		{"direct", retired, true},
		{"indirect", "team/linked.md", true},
		{"unrelated", "team/custom.md", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{retired, peer, tc.destination} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0755); err != nil {
					t.Fatal(err)
				}
			}
			target := filepath.Join(root, retired)
			if err := os.WriteFile(target, []byte("customer"), 0644); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(root, tc.destination)
			if !tc.shared {
				if err := os.WriteFile(dest, []byte("customer"), 0644); err != nil {
					t.Fatal(err)
				}
			} else if tc.destination != retired {
				if err := os.Symlink(target, dest); err != nil {
					t.Fatal(err)
				}
			}
			link := filepath.Join(root, peer)
			if err := os.Symlink(dest, link); err != nil {
				t.Fatal(err)
			}
			if drift, err := Check(root); err != nil || !slices.Contains(drift, retired+" (retired managed target)") {
				t.Fatalf("retirement drift = %v, %v", drift, err)
			}
			for _, run := range []func(string, ...Generated) (Result, error){Preview, Install} {
				_, err := run(root)
				if tc.shared {
					if err == nil || !strings.Contains(err.Error(), peer) || !strings.Contains(err.Error(), retired) {
						t.Errorf("expected refusal naming both paths, got %v", err)
					}
					if _, err := os.Stat(filepath.Join(root, ".modernpath")); !os.IsNotExist(err) {
						t.Error("partial install")
					}
				} else if err != nil {
					t.Fatal(err)
				}
				if got, err := os.ReadFile(link); err != nil || string(got) != "customer" {
					t.Errorf("customer file lost: %q, %v", got, err)
				}
				if got, err := os.Readlink(link); err != nil || got != dest {
					t.Errorf("customer link changed: %q, %v", got, err)
				}
			}
			if !tc.shared {
				if _, err := os.Stat(target); !os.IsNotExist(err) {
					t.Error("unrelated link blocked retirement")
				}
			}
		})
	}
}

func TestRetiringLinkedSkillPreservesTheDirectoryLink(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{".agents/skills/rdd-plan", ".modernpath/rdd/skills/rdd-plan"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("previous kit"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, ".claude/skills/rdd-plan")
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../.agents/skills/rdd-plan", link); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Readlink(link); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(link); err != nil || len(entries) != 0 {
		t.Fatalf("expected a working link to an empty directory: %v %v", entries, err)
	}
	if drift, err := Check(root); err != nil || len(drift) > 0 {
		t.Fatalf("after retirement: %v %v", drift, err)
	}
}

func TestDanglingLinkWithMissingParentCannotRedirectInstall(t *testing.T) {
	for name, target := range map[string]string{
		"AGENTS.md":      "missing/../team.md",
		".agents/skills": "../missing/../.claude/skills",
		".claude/skills": "../missing/../.agents/skills/",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			link := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "team.md"), []byte("original"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			if err := ValidateInstall(root); err == nil {
				t.Error("preview accepted broken link")
			}
			if _, err := Check(root); err == nil {
				t.Error("check accepted broken link")
			}
			if _, err := Install(root); err == nil {
				t.Error("install accepted broken link")
			}
			if got, err := os.ReadFile(filepath.Join(root, "team.md")); err != nil || string(got) != "original" {
				t.Error("overwrote user file")
			}
			if _, err := os.Stat(filepath.Join(root, ".modernpath/rdd")); !os.IsNotExist(err) {
				t.Error("partial install")
			}
		})
	}
}

// SR-5407 (Epic 624): a destination two targets share is read once before
// it is written, so every target of it gets the class of its old bytes.
// Criterion acbaded8
// TestCase e89f75c6-5a4d-4815-8530-3c35c2486edc
func TestInstallClassifiesSharedDestinationsOnce(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, ".agents/skills")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../.claude/skills", filepath.Join(root, ".agents/skills")); err != nil {
		t.Fatal(err)
	}
	// A previous kit's bytes, the same in the canonical tree and the shared one.
	for _, dir := range []string{".claude/skills", ".modernpath/rdd/skills"} {
		if err := os.WriteFile(filepath.Join(root, dir, "rdd-start/SKILL.md"), []byte("previous kit"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Install(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{".agents/skills/rdd-start/SKILL.md", ".claude/skills/rdd-start/SKILL.md", ".modernpath/rdd/skills/rdd-start/SKILL.md"}
	changed := append([]string(nil), res.Changed...)
	slices.Sort(changed)
	if !slices.Equal(changed, want) || len(res.Added) != 0 {
		t.Fatalf("the shared file and the canonical copy changed, each target once: added=%v changed=%v", res.Added, changed)
	}
	if got := len(res.Added) + len(res.Changed) + len(res.Unchanged); got != len(res.Written)+len(res.Merged)+len(res.Created) {
		t.Fatalf("classes hold %d files, want %d", got, len(res.Written)+len(res.Merged)+len(res.Created))
	}
}
