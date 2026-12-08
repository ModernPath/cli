package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Epic 382 (SR-4625-0, criterion f8d17252, test case f1f06ddd): the kit's
// rdd-plan skill, PROCESS.md and CLI guide, as modernpath install renders
// them, tell an agent to give each declared question a one-line title naming
// the choice, to put its alternatives in options with the recommended one
// marked, and to keep its background in the question text. Your move shows
// the title on a two-line card; the question text is read in the drawer.
func TestKitSaysEachDecisionHasAOneLineTitleOptionsAndItsBackgroundInTheQuestion(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	markers := []string{
		"one-line title that names the choice",
		"with the recommended one marked",
		"background stays in the question text",
	}
	skill := installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md")
	if claude := installedKitFile(t, root, ".claude", "skills", "rdd-epic-plan", "SKILL.md"); !bytes.Equal(skill, claude) {
		t.Errorf("rdd-epic-plan: the .claude/skills copy differs from the .modernpath/rdd copy")
	}
	guide, err := assets.ReadFile("assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	skillText := strings.ReplaceAll(kitWhitespaceNormalised(skill), "`", "")
	for _, marker := range []string{"one-line title naming the choice", "alternatives in options (recommended marked)", "background in the question text"} {
		if !strings.Contains(skillText, marker) {
			t.Errorf("installed rdd-epic-plan/SKILL.md does not say %q", marker)
		}
	}
	guideText := strings.ReplaceAll(kitWhitespaceNormalised(guide), "`", "")
	for _, marker := range markers {
		if !strings.Contains(guideText, marker) {
			t.Errorf("cli-guide/cli.md does not say %q", marker)
		}
	}
	if !strings.Contains(guideText, "options") || !strings.Contains(guideText, "title") {
		t.Errorf("cli-guide/cli.md does not name the title and options fields")
	}
}

// Epic 388 (SR-4625-2, criterion f8d17252, test case f1f06ddd): the CLI guide
// shows the batch declare reply with its addressee and a refused item with
// the field at fault, as the help does.
func TestCLIGuideShowsTheBatchReplyAddresseeAndTheRefusedField(t *testing.T) {
	guide, err := assets.ReadFile("assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(kitWhitespaceNormalised(guide), "`", "")
	for _, phrase := range []string{
		`{"items":[{"index","id","question","title","options","addressee"}]}`,
		"addressee {id, name} only for an item that names one",
		"<code> — item <index> (<identity>) — <field>: <message>",
		"<code> — <field>: <message>",
		"<field>: part only when the refusal names one",
	} {
		if !strings.Contains(text, phrase) {
			t.Errorf("cli-guide/cli.md does not say %q", phrase)
		}
	}
}
