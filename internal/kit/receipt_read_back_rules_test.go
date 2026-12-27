package kit

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Epic 622 (SR-5400): the kit names the writes whose answer holds the stored
// record and counts as the read-back, and the cases that still need a fresh
// read. No kit file and no part of the loop table asks for a separate read
// after one of those writes.

// readBackSources is every kit asset of the delivery process, the CLI guide
// and the loop table the CLI renders into .modernpath/cli-reference.md, each
// with whitespace folded and code ticks removed.
func readBackSources(t *testing.T) map[string]string {
	t.Helper()
	sources := map[string]string{}
	err := fs.WalkDir(assets, "assets", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		body, err := assets.ReadFile(path)
		if err != nil {
			return err
		}
		sources[path] = foldReadBackText(string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	loop, err := os.ReadFile(filepath.Join("..", "..", "cmd", "reference-loop.md"))
	if err != nil {
		t.Fatalf("read cmd/reference-loop.md: %v", err)
	}
	sources["cmd/reference-loop.md"] = foldReadBackText(string(loop))
	return sources
}

// foldReadBackText folds a source like foldBuildRecordText and ends a
// sentence at each code fence, so a command block does not join the prose
// around it.
func foldReadBackText(text string) string {
	return foldBuildRecordText(strings.ReplaceAll(text, "```", " | "))
}

var sentenceEnd = regexp.MustCompile(`[.;!?](\s|$)|\|`)

// The writes whose answer counts as the read-back, as the kit names them, and
// the words a passage uses for their records.
var answeredWrites = []string{
	"evidence record", "build record", "backlog update", "gates review", "gates resolve",
	"gates decision", "declare-decision", "confirm-removal",
	"CriterionTestResults", "evidence latest", "disposition", "routing", "proof and Traces",
	"each target",
}

// UR-1026, SR-5400
// TestCase a9d6c7bb-7e2e-48a0-9084-d62cd851997a
func TestKitCountsAWriteAnswerAsItsReadBack(t *testing.T) {
	sources := readBackSources(t)

	t.Run("the AGENTS.md rule names the answered writes and the fresh reads", func(t *testing.T) {
		agents := sources["assets/rdd/AGENTS.md"]
		start := strings.Index(agents, "**Read-back after writes:**")
		if start < 0 {
			t.Fatal("AGENTS.md has no Read-back after writes rule")
		}
		rule := agents[start:]
		if end := strings.Index(rule[1:], "- **"); end > 0 {
			rule = rule[:end+1]
		}
		for _, phrase := range []string{
			"epics gates review", "resolutions", "next_gate", "epics gates resolve",
			"epics gates decision", "epics gates declare-decision", "epics gates confirm-removal",
			"epics build record", "evidence record", "backlog update",
			"timeout or another non-2xx answer", "differs from what was sent",
			"after epics plan save", "approve-implementation", "submit-review",
			"approve-completion", "return-to-implementation", "return-to-planning",
			"counts as its read-back",
			"instead of running a gate check or fetching a review bundle only to learn what is still missing",
			"does not list every resolution it sent", "record each missing one with epics gates resolve",
		} {
			if !strings.Contains(rule, phrase) {
				t.Errorf("the read-back rule is missing %q:\n%s", phrase, rule)
			}
		}
	})

	t.Run("no kit file asks for a separate read after an answered write", func(t *testing.T) {
		for path, text := range sources {
			for _, sentence := range sentenceEnd.Split(text, -1) {
				lower := strings.ToLower(sentence)
				if !strings.Contains(lower, "read back") && !strings.Contains(lower, "read it back") &&
					!strings.Contains(lower, "read them back") && !strings.Contains(lower, "read again") {
					continue
				}
				// The rule itself and its applications say the answer is the read-back.
				if strings.Contains(lower, "answer") {
					continue
				}
				for _, write := range answeredWrites {
					if strings.Contains(lower, strings.ToLower(write)) {
						t.Errorf("%s asks for a separate read after %q: %q", path, write, strings.TrimSpace(sentence))
					}
				}
			}
		}
	})

	t.Run("no kit file compares a digest or fingerprint of a write answer", func(t *testing.T) {
		for path, text := range sources {
			for _, sentence := range sentenceEnd.Split(text, -1) {
				lower := strings.ToLower(sentence)
				if strings.Contains(lower, "answer") &&
					(strings.Contains(lower, "digest") || strings.Contains(lower, "fingerprint")) {
					t.Errorf("%s mentions a digest or fingerprint of a write answer: %q", path, strings.TrimSpace(sentence))
				}
			}
		}
	})

	t.Run("the skills apply the rule", func(t *testing.T) {
		for path, phrases := range map[string][]string{
			"assets/rdd/skills/rdd-epic-plan/SKILL.md": {
				"Save the plan through the CLI and read back exact saved content",
				"record the resolutions of earlier findings it confirms and the dispositions of its build notes in the review write",
				"compare the answer's resolutions with what was sent",
			},
			"assets/rdd/skills/rdd-epic-plan/references/initiative-rounds.md": {
				"A round review takes no resolutions",
				"record each disposition after a round review with epics gates resolve",
			},
			"assets/rdd/skills/rdd-epic-complete/SKILL.md": {
				"record the resolutions of earlier findings it confirms in the review write",
				"Run the completion-review gate check (epics gates check <id> --phase completion-review)",
				"read back IN_REVIEW",
				"next_gate",
			},
			"assets/rdd/skills/rdd-epic-build/SKILL.md": {"next_gate"},
			"cmd/reference-loop.md":                     {"next_gate"},
		} {
			for _, phrase := range phrases {
				if !strings.Contains(sources[path], phrase) {
					t.Errorf("%s is missing %q", path, phrase)
				}
			}
		}
	})
}

// SR-5400
// TestCase 8bf22fc1-e43b-4094-b070-a104907d7a86
func TestCLIGuideDescribesNextGateResolutionsAndTheReadBackRule(t *testing.T) {
	guide := foldBuildRecordText(embeddedCLIGuide(t))
	if strings.Contains(guide, "Write commands return a short receipt") {
		t.Error("the CLI guide still says write commands return a short receipt")
	}
	for _, phrase := range []string{
		"A write whose answer holds the stored record counts as its read-back",
		"after epics plan save",
		"next_gate",
		"resolutions",
		"finding_already_resolved",
		"invalid_resolution",
		"a note's resolution",
	} {
		if !strings.Contains(guide, phrase) {
			t.Errorf("the CLI guide is missing %q", phrase)
		}
	}
	if strings.Contains(guide, "Read back with backlog get <uuid> --full --json") {
		t.Error("the backlog update passage still asks for a separate read")
	}
	build := foldBuildRecordText(guideSectionRunning(embeddedCLIGuide(t), "modernpath epics build record"))
	if !strings.Contains(build, "next_gate") {
		t.Errorf("the build record section does not document next_gate: %.300s", build)
	}
}
