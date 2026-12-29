package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Epic 382 (SR-4625, criterion 09248c80, test case f1f06ddd)
func TestKitSaysEachDecisionHasAOneLineTitleOptionsAndItsBackgroundInTheQuestion(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	skill := installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md")
	if claude := installedKitFile(t, root, ".claude", "skills", "rdd-epic-plan", "SKILL.md"); !bytes.Equal(skill, claude) {
		t.Errorf("rdd-epic-plan: the .claude/skills copy differs from the .modernpath/rdd copy")
	}
	skillText := strings.ReplaceAll(kitWhitespaceNormalised(skill), "`", "")
	for _, marker := range []string{"one-line title naming the choice", "alternatives in options (recommended marked)", "background in the question text"} {
		if !strings.Contains(skillText, marker) {
			t.Errorf("installed rdd-epic-plan/SKILL.md does not say %q", marker)
		}
	}
}
