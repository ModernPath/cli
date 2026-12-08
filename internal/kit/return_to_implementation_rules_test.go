package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Epic 292 (SR-3835.2, TC-1432): the process installed into an empty folder
// says what the criterion promises. Both PROCESS.md lifecycles list
// IN_REVIEW -> IN_PROGRESS; PROCESS.md names a human's not-yet at completion
// review as a return that keeps the plan, the implementation approval and the
// ownership; rdd-completion-review records that answer, reads the return
// back, continues the build and renews
// whatever changed before submitting again; its .claude/skills copy is
// byte-identical. modernpath install --check matches a workspace's installed
// copies to these files.
func TestSR3835_2InstalledProcessNamesTheReturn(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-complete", "SKILL.md")
	claude := installedKitFile(t, root, ".claude", "skills", "rdd-epic-complete", "SKILL.md")
	if !bytes.Equal(canonical, claude) {
		t.Error("rdd-epic-complete: the .claude/skills copy differs from the .modernpath/rdd copy")
	}
	text := kitWhitespaceNormalised(canonical)
	for _, clause := range []string{
		"If the Epic is `IN_REVIEW` and the human has already said \"not yet\" with a reason, apply the CLI return-to-implementation transition immediately (available even when readiness fails or evidence changed; ask for the reason if missing)",
		"Read back `IN_PROGRESS` with the plan, implementation approval, ownership, and retirement target statuses retained, then resume in `rdd-epic-build`",
		"**On not-yet:** Apply return to implementation with the human's reason and read back `IN_PROGRESS` with retained approval and ownership before returning to `rdd-epic-build`.",
	} {
		if !strings.Contains(text, clause) {
			t.Errorf("the installed rdd-epic-complete does not say %q", clause)
		}
	}
}

// lifecycleLines returns one lifecycle of the canonical model: the line that
// starts with the label and the indented lines that continue it.
func lifecycleLines(process, label string) string {
	var lines []string
	for _, line := range strings.Split(process, "\n") {
		if len(lines) == 0 && !strings.HasPrefix(line, label) {
			continue
		}
		if len(lines) > 0 && !strings.HasPrefix(line, " ") {
			break
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
