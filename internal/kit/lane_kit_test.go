package kit

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

var expectedLaneSkills = []string{
	"rdd-autopilot",
	"rdd-constraint",
	"rdd-epic-build",
	"rdd-epic-complete",
	"rdd-epic-plan",
	"rdd-modernize",
	"rdd-pr-review",
	"rdd-proof-set",
	"rdd-reverse-engineer",
	"rdd-reverse-engineer-accept",
	"rdd-reverse-engineer-verify",
	"rdd-small-change",
	"rdd-start",
}

var retiredPhaseSkills = []string{
	"rdd-audit",
	"rdd-build",
	"rdd-cold-review",
	"rdd-completion-review",
	"rdd-deliver",
	"rdd-discover",
	"rdd-entry-review",
	"rdd-plan",
	"rdd-triage",
	"rdd-verify",
}

// UR-977 (5a2b3284) & SR-5188 (3c14d26c): modernpath install ships AGENTS.md,
// README.md, and the thirteen lane skills while removing PROCESS.md and all ten
// retired skills across all three legacy paths without touching client files.
func TestLaneKitInstallAndRetirement(t *testing.T) {
	// Embedded inventory check (3c14d26c).
	if _, err := assets.ReadFile("assets/rdd/PROCESS.md"); err == nil {
		t.Error("assets/rdd/PROCESS.md must be retired and absent from embedded assets")
	}
	entries, err := assets.ReadDir("assets/rdd/skills")
	if err != nil {
		t.Fatal(err)
	}
	var gotSkills []string
	for _, e := range entries {
		if e.IsDir() {
			gotSkills = append(gotSkills, e.Name())
		}
	}
	sort.Strings(gotSkills)
	if !reflect.DeepEqual(gotSkills, expectedLaneSkills) {
		t.Fatalf("shipped RDD skills = %v, want %v", gotSkills, expectedLaneSkills)
	}

	// retiredInstallTargets must list PROCESS.md, all 3 legacy paths for all 10 retired skills,
	// plus the live-overlap guard .claude/skills/rdd-reverse-engineer/SKILL.md.
	rawRetired := map[string]bool{}
	for _, p := range retiredInstallTargets {
		rawRetired[p] = true
	}
	for _, req := range []string{".modernpath/rdd/PROCESS.md", ".claude/skills/rdd-reverse-engineer/SKILL.md"} {
		if !rawRetired[req] {
			t.Errorf("retiredInstallTargets missing %s", req)
		}
	}
	for _, name := range retiredPhaseSkills {
		for _, prefix := range []string{".modernpath/rdd/skills/", ".claude/skills/", ".claude/rdd/skills/"} {
			p := prefix + name + "/SKILL.md"
			if !rawRetired[p] {
				t.Errorf("retiredInstallTargets missing %s", p)
			}
		}
	}

	// Full upgrade simulation in a temp repo (5a2b3284).
	root := t.TempDir()
	seed := func(rel, body string) {
		t.Helper()
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	seed(".modernpath/rdd/PROCESS.md", "legacy process\n")
	for _, name := range retiredPhaseSkills {
		seed(".modernpath/rdd/skills/"+name+"/SKILL.md", "legacy\n")
		seed(".claude/skills/"+name+"/SKILL.md", "legacy\n")
		seed(".claude/rdd/skills/"+name+"/SKILL.md", "legacy\n")
	}
	seed(".claude/skills/custom-client-skill/SKILL.md", "keep me\n")

	gen := []Generated{{Target: ".modernpath/cli-reference.md", Body: []byte("# ref\n")}}
	if _, err := Install(root, gen...); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// Retired files must be gone.
	if _, err := os.Stat(filepath.Join(root, ".modernpath/rdd/PROCESS.md")); !os.IsNotExist(err) {
		t.Error(".modernpath/rdd/PROCESS.md still present after upgrade install")
	}
	for _, name := range retiredPhaseSkills {
		for _, prefix := range []string{".modernpath/rdd/skills/", ".claude/skills/", ".claude/rdd/skills/"} {
			p := filepath.Join(root, prefix+name+"/SKILL.md")
			if _, err := os.Stat(p); !os.IsNotExist(err) {
				t.Errorf("retired file %s still present after upgrade install", prefix+name+"/SKILL.md")
			}
		}
	}

	// Unknown client skill must remain untouched.
	if body, err := os.ReadFile(filepath.Join(root, ".claude/skills/custom-client-skill/SKILL.md")); err != nil || string(body) != "keep me\n" {
		t.Errorf("unknown client skill was altered or deleted: err=%v body=%q", err, string(body))
	}

	// Live files must be installed and byte-identical where mirrored.
	for _, rel := range []string{
		".modernpath/rdd/AGENTS.md",
		".modernpath/rdd/README.md",
		".modernpath/cli-reference.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("expected installed file %s missing: %v", rel, err)
		}
	}
	for _, name := range expectedLaneSkills {
		a, err := os.ReadFile(filepath.Join(root, ".modernpath/rdd/skills/"+name+"/SKILL.md"))
		if err != nil {
			t.Errorf("missing .modernpath/rdd/skills/%s/SKILL.md: %v", name, err)
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, ".claude/skills/"+name+"/SKILL.md"))
		if err != nil {
			t.Errorf("missing .claude/skills/%s/SKILL.md: %v", name, err)
			continue
		}
		if string(a) != string(b) {
			t.Errorf(".claude/skills/%s/SKILL.md differs from .modernpath/rdd/skills/%s/SKILL.md", name, name)
		}
	}

	drifts, err := Check(root, gen...)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if len(drifts) != 0 {
		t.Errorf("Check after clean Install reported drift: %+v", drifts)
	}
}

// SR-5188 (8b1b0c87) & SR-4653 (d3c8893a): lane skills own complete procedures
// and incorporate PR #1056 findings M1, M2, M3, M4, N3, and roadmap open-for-change.
func TestLaneKitRulesAndPR1056Fixes(t *testing.T) {
	readTree := func(prefix string) string {
		t.Helper()
		paths, err := ListAssets()
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, p := range paths {
			if strings.HasPrefix(p, prefix) && strings.HasSuffix(p, ".md") {
				body, err := assets.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				b.Write(body)
				b.WriteByte('\n')
			}
		}
		if b.Len() == 0 {
			t.Fatalf("no markdown assets found under %s", prefix)
		}
		return b.String()
	}

	epicPlan := readTree("assets/rdd/skills/rdd-epic-plan/")
	epicBuild := readTree("assets/rdd/skills/rdd-epic-build/")
	smallChange := readTree("assets/rdd/skills/rdd-small-change/")
	epicComplete := readTree("assets/rdd/skills/rdd-epic-complete/")
	modernize := readTree("assets/rdd/skills/rdd-modernize/")

	// M3 + roadmap open-for-change + SR-4653 retirement in rdd-epic-plan.
	for _, want := range []string{
		"approval, evidence recording and completion",
		"actual output of any tool",
		"roadmap open-for-change",
		"retire",
		"remove_traces",
		"authorized workspace member",
	} {
		if !strings.Contains(epicPlan, want) {
			t.Errorf("rdd-epic-plan missing %q", want)
		}
	}
	if strings.Contains(epicPlan, "the command line has no command for it") {
		t.Error("rdd-epic-plan must not carry PROCESS.md:398's false 'the command line has no command for it' claim")
	}

	// M4: upper/user-flow failure diagnosis in both rdd-epic-build and rdd-small-change.
	for name, text := range map[string]string{
		"rdd-epic-build":   epicBuild,
		"rdd-small-change": smallChange,
	} {
		lower := strings.ToLower(text)
		if !strings.Contains(lower, "user flow") || !strings.Contains(lower, "diagnose") {
			t.Errorf("%s must include upper/user-flow failure diagnosis when lower-level tests pass", name)
		}
	}

	// M2 & N3: rdd-epic-complete runs Trace audit before obtaining a new implementation review
	// (not before reusing a current review), adds no extra JSON keys, reports retirement in reason.
	for _, want := range []string{
		"before obtaining a new implementation review",
		"no extra json keys",
		"reason",
	} {
		if !strings.Contains(strings.ToLower(epicComplete), strings.ToLower(want)) {
			t.Errorf("rdd-epic-complete missing %q", want)
		}
	}
	if strings.Contains(epicComplete, "before reusing") {
		t.Error("rdd-epic-complete must not require Trace audit before reusing a current review")
	}

	// rdd-modernize owns selection, modernizes traces, differences, Proof tab, in-place Release close.
	for _, want := range []string{
		"modernizes",
		"Proof",
		"in-place",
		"release_close",
	} {
		if !strings.Contains(modernize, want) {
			t.Errorf("rdd-modernize missing %q", want)
		}
	}

	// N3: rdd-epic-plan carries requirement-text vs build note rubric inline.
	if !strings.Contains(epicPlan, "requirement text") || !strings.Contains(epicPlan, "false published content") {
		t.Error("assets/rdd/skills/rdd-epic-plan/SKILL.md must state the requirement text vs build note rubric inline")
	}
}
