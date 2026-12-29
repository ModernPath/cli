package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCase 3b59260c (criterion 11aeb74e, Epic 348)
func TestKitAndCLIHelpDescribeReviewFreshnessWithoutDigests(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	read := func(t *testing.T, parts ...string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(parts...))
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	entry := installedKitFile(t, root, ".modernpath", "rdd", "AGENTS.md")
	texts := []struct {
		name string
		body []byte
	}{
		{"AGENTS.md", entry},
		{"rdd-epic-plan SKILL.md", installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md")},
		{"rdd-epic-complete SKILL.md", installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-complete", "SKILL.md")},
		// The help texts are raw string literals in the cmd package.
		{"epics gates help", read(t, "..", "..", "cmd", "epic_gates.go")},
		{"initiative help", read(t, "..", "..", "cmd", "initiative.go")},
	}

	gone := []string{
		"phase digest", "bundle_digest", "round_digest", "round digest", "digests.plan",
		"digests.implementation", "review_bundle_changed", "--since-review",
		"changed since the bundle was read", "diff since the last reviewed bundle",
	}
	for _, text := range texts {
		// Lowercased with collapsed whitespace, so wrapped lines still match.
		normalised := strings.ToLower(kitWhitespaceNormalised(text.body))
		for _, phrase := range gone {
			if strings.Contains(normalised, phrase) {
				t.Errorf("the %s still says %q", text.name, phrase)
			}
		}
	}

	for _, file := range []struct {
		name    string
		body    []byte
		clauses []string
	}{
		{"AGENTS.md", entry, []string{
			"Never invent local ledgers, snapshots, fingerprints, or generic gates",
		}},
		{"initiative help", read(t, "..", "..", "cmd", "initiative.go"), []string{
			"recorded on this Initiative for the same Epic list",
		}},
	} {
		normalised := kitWhitespaceNormalised(file.body)
		for _, clause := range file.clauses {
			if !strings.Contains(normalised, clause) {
				t.Errorf("the %s does not say %q", file.name, clause)
			}
		}
	}
}
