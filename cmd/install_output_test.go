package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

func TestInstallJSONReturnsWriteReceipt(t *testing.T) {
	t.Chdir(t.TempDir())
	stdout, stderr, err := runAskStreams(t, "install", "--json")
	if err != nil {
		t.Fatalf("install --json: %v\nstdout=%s\nstderr=%s", err, stdout, stderr)
	}
	var receipt map[string]any
	if err := json.Unmarshal([]byte(stdout), &receipt); err != nil {
		t.Fatalf("install stdout must be JSON only, got %q: %v", stdout, err)
	}
	if receipt["installed"] != true || receipt["written"] == nil {
		t.Fatalf("unexpected install receipt: %#v", receipt)
	}
	if stderr != "" {
		t.Fatalf("successful JSON install should not emit diagnostics: %s", stderr)
	}
}

var installCountLine = regexp.MustCompile(`^Added (\d+), changed (\d+), unchanged (\d+), removed (\d+)\.$`)

// installSummary runs install in the current folder and answers N of the
// first line, the four counts and the group lines of its standard output.
func installSummary(t *testing.T) (int, [4]int, []string) {
	t.Helper()
	stdout, stderr, err := runAskStreams(t, "install")
	if err != nil {
		t.Fatalf("install: %v\n%s%s", err, stdout, stderr)
	}
	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	var n int
	if _, err := fmt.Sscanf(lines[0], "✓ Installed %d process and adapter files", &n); err != nil {
		t.Fatalf("first line %q: %v", lines[0], err)
	}
	if len(lines) < 2 {
		t.Fatalf("install printed no count line:\n%s", stdout)
	}
	match := installCountLine.FindStringSubmatch(lines[1])
	if match == nil {
		t.Fatalf("second line %q is not the count line:\n%s", lines[1], stdout)
	}
	var counts [4]int
	for i := range counts {
		counts[i], _ = strconv.Atoi(match[i+1])
	}
	return n, counts, lines[2:]
}

// SR-5407
// TestCase 9975fcfe-8b24-4147-b3ba-7aa5abeea86d
func TestInstallNamesTheOneChangedSkillAndCountsTheUnchangedFiles(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if _, _, err := runAskStreams(t, "install"); err != nil {
		t.Fatal(err)
	}
	// Two of the three copies of one rdd-start asset differ on disk.
	for _, copy := range []string{".modernpath/rdd/skills/rdd-start/SKILL.md", ".agents/skills/rdd-start/SKILL.md"} {
		writeTestFile(t, root, copy, "edited by hand\n")
	}
	n, counts, groups := installSummary(t)
	if counts != [4]int{0, 2, n - 2, 0} {
		t.Fatalf("counts = %v, want added 0, changed 2, unchanged %d, removed 0", counts, n-2)
	}
	if !slices.Equal(groups, []string{"skill rdd-start: changed 2"}) {
		t.Fatalf("group lines = %q, want only skill rdd-start", groups)
	}

	// A changed managed block in AGENTS.md is the adapter's change.
	agents := settingsText(t, filepath.Join(root, "AGENTS.md"))
	edited := strings.Replace(agents, kit.BeginMarker+"\n", kit.BeginMarker+"\nA line the kit does not have.\n", 1)
	if edited == agents {
		t.Fatal("AGENTS.md has no managed block to edit")
	}
	writeTestFile(t, root, "AGENTS.md", edited)
	n, counts, groups = installSummary(t)
	if counts != [4]int{0, 1, n - 1, 0} || !slices.Equal(groups, []string{"adapter: changed 1"}) {
		t.Fatalf("a changed managed block: counts=%v groups=%q", counts, groups)
	}
	for _, line := range groups {
		if strings.Contains(line, "/") || strings.Contains(line, ".md") {
			t.Fatalf("a group line names a file: %q", line)
		}
	}
}

// SR-5407
// TestCase e89f75c6-5a4d-4815-8530-3c35c2486edc
func TestInstallClassifiesAFreshInstallAsAddedAndItsJSONAndDryRunAgree(t *testing.T) {
	const commit = "→ Next: commit the installed files on a branch and merge them through your team's review, so every checkout of this repository uses the same process."
	t.Setenv("HOME", t.TempDir())
	first := t.TempDir()
	if err := os.MkdirAll(filepath.Join(first, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(first)
	out, err := runCombined(t, "install")
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	var n int
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	for i, line := range lines {
		if _, err := fmt.Sscanf(line, "✓ Installed %d process and adapter files", &n); err == nil {
			if want := fmt.Sprintf("Added %d, changed 0, unchanged 0, removed 0.", n); i+1 >= len(lines) || lines[i+1] != want {
				t.Fatalf("a fresh install has no count line %q:\n%s", want, out)
			}
		}
	}
	if n == 0 || lastLine(out) != commit {
		t.Fatalf("a first install into a checkout ends with the Next line:\n%s", out)
	}

	root := t.TempDir()
	t.Chdir(root)
	stdout, _, err := runAskStreams(t, "install", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var receipt struct {
		Written, Merged, Created, Added, Changed, Unchanged []string
	}
	if err := json.Unmarshal([]byte(stdout), &receipt); err != nil {
		t.Fatal(err)
	}
	all := append(append(append([]string{}, receipt.Written...), receipt.Merged...), receipt.Created...)
	sort.Strings(all)
	union := append(append(append([]string{}, receipt.Added...), receipt.Changed...), receipt.Unchanged...)
	sort.Strings(union)
	if !slices.Equal(all, union) || len(receipt.Changed) != 0 || len(receipt.Unchanged) != 0 || receipt.Added == nil {
		t.Fatalf("added, changed and unchanged must hold exactly the written, merged and created files: added=%d changed=%d unchanged=%d of %d", len(receipt.Added), len(receipt.Changed), len(receipt.Unchanged), len(all))
	}
	if len(slices.Compact(union)) != len(union) {
		t.Fatal("a file is in two classes")
	}

	// The dry run uses the same classification.
	writeTestFile(t, root, ".claude/skills/rdd-start/SKILL.md", "edited\n")
	agents := settingsText(t, filepath.Join(root, "AGENTS.md"))
	writeTestFile(t, root, "AGENTS.md", strings.Replace(agents, kit.BeginMarker+"\n", kit.BeginMarker+"\nchanged\n", 1))
	plan, err := runRoot(t, "install", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	state := func(target string) string {
		for _, line := range strings.Split(plan, "\n") {
			fields := strings.Fields(line)
			if len(fields) > 0 && fields[0] == target {
				return strings.Join(fields[1:], " ")
			}
		}
		return ""
	}
	if got := state(".claude/skills/rdd-start/SKILL.md"); got != "would be changed" {
		t.Errorf("the edited skill copy: %q", got)
	}
	if got := state(".modernpath/rdd/skills/rdd-start/SKILL.md"); got != "would be unchanged" {
		t.Errorf("an unchanged copy: %q", got)
	}
	if got := state("AGENTS.md"); !strings.HasSuffix(got, "(would be changed)") {
		t.Errorf("the changed AGENTS.md managed block: %q", got)
	}
	if got := state("CLAUDE.md"); !strings.HasSuffix(got, "(would be unchanged)") {
		t.Errorf("an unchanged CLAUDE.md: %q", got)
	}
	var preview struct{ Added, Changed, Unchanged []string }
	raw, err := runRoot(t, "install", "--dry-run", "--json")
	if err != nil || json.Unmarshal([]byte(raw), &preview) != nil {
		t.Fatalf("dry-run --json: %v\n%s", err, raw)
	}
	if !slices.Equal(preview.Changed, []string{".claude/skills/rdd-start/SKILL.md", "AGENTS.md"}) || len(preview.Added) != 0 {
		t.Fatalf("dry-run --json classes: added=%v changed=%v", preview.Added, preview.Changed)
	}
	fresh := t.TempDir()
	t.Chdir(fresh)
	if got := func() string { plan, _ = runRoot(t, "install", "--dry-run"); return state(".modernpath/rdd/AGENTS.md") }(); got != "would be added" {
		t.Errorf("a fresh dry run: %q", got)
	}
}
