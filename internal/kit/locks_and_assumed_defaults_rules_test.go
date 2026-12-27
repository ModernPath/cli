package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Epic 329 (A6), test case bd44c890: the delivery process text the CLI
// installs says how a planning context locks and is opened for change, and
// how an assumed default is recorded, routed and confirmed.
//
// Criterion 928a5d6c: PROCESS.md says a planning context locks when the
// business owner agrees it and at the first approval of an Epic that reads
// it, that it changes only through Open for change, by a team member with a
// reason, that the next agreement locks it again, and that an authorized user
// can return an active Epic to planning with an explicit human decision when
// the change needs a new plan. rdd-build reads the changes since approval with
// `epics gates presentation` before building and tells the approver about one
// the plan did not know.
//
// Criterion a7fba45b: PROCESS.md and rdd-autopilot say an assumed default is a
// backlog record of kind assumption with its question, routed once to the Epic
// being built; that the server refuses any later change of its disposition
// without a USER: source; and that the agent writes that source only from the
// person's own words, never from a template. rdd-triage creates and directly
// routes an assumed default under autopilot without changing the approved plan;
// moving one that is already routed needs the person's own words. rdd-completion-review
// and rdd-deliver close only backlog, gap and tooling records by the Epic,
// never an assumed default, and present the changes since approval and the
// assumed defaults not yet confirmed, which block nothing.
//
// The phrases are read from the installed copy under .modernpath/rdd with
// planningContextText (whitespace folded, Markdown code and emphasis marks
// dropped, typographic quotes made plain, letters lowered), so they may wrap
// or be formatted. Each skill's .claude/skills copy equals its .modernpath/rdd
// copy. The sentences TestInstalledKitRoutesAndClosesBacklogRecords pins stay
// as they are.

func installedA6Process(t *testing.T, root string) string {
	t.Helper()
	return planningContextText(installedKitFile(t, root, ".modernpath", "rdd", "PROCESS.md"))
}

func installedA6Skill(t *testing.T, root, skill string) string {
	t.Helper()
	canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", skill, "SKILL.md")
	claude := installedKitFile(t, root, ".claude", "skills", skill, "SKILL.md")
	if !bytes.Equal(canonical, claude) {
		t.Errorf("%s: the .claude/skills copy differs from the .modernpath/rdd copy", skill)
	}
	return planningContextText(canonical)
}

func requireA6Phrases(t *testing.T, where, text string, phrases []string) {
	t.Helper()
	for _, phrase := range phrases {
		if !strings.Contains(text, phrase) {
			t.Errorf("the installed %s is missing %q", where, phrase)
		}
	}
}

func installA6Kit(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	return root
}

// a6AssumedDefaultPhrases are what PROCESS.md and rdd-autopilot both say of an
// assumed default (criterion a7fba45b).
var a6AssumedDefaultPhrases = []string{
	"an assumed default chosen during the build is recorded as a backlog record of kind assumption with its question",
	"routed once to the epic being built",
	"the server refuses any later change of its disposition without a user: source",
	"the agent writes that source only from the person's own words, never from a template",
}

func TestA6BD44C890ProcessSaysHowAPlanningContextLocksAndOpens(t *testing.T) {
	root := installA6Kit(t)
	requireA6Phrases(t, "rdd-epic-plan", installedA6Skill(t, root, "rdd-epic-plan"), []string{
		"locks when the business owner agrees the now plan on the roadmap and on first approval of an epic reading it",
		"reopens it with a reason on the release/initiative page or with modernpath roadmap open-for-change",
		"until the next agreement",
		"holds every affected active requirement's write lock",
	})
}

func TestA6BD44C890BuildReadsTheChangesSinceApproval(t *testing.T) {
	root := installA6Kit(t)
	requireA6Phrases(t, "rdd-epic-build", installedA6Skill(t, root, "rdd-epic-build"), []string{
		"read the release and initiative planning contexts",
		"changes_since_approval",
		"tell the approver about any planning-context changes the plan did not account for",
		"take open release/initiative questions to the human",
	})
}

func TestA6BD44C890ProcessAndAutopilotRecordAnAssumedDefault(t *testing.T) {
	root := installA6Kit(t)
	requireA6Phrases(t, "rdd-autopilot", installedA6Skill(t, root, "rdd-autopilot"), []string{
		"create a backlog record of kind assumption through the cli",
		"route it directly to the epic being built; the answer of the routing backlog update holds the record and its routing and counts as the read-back",
		"never change an already-routed assumption's disposition without the person's own words as its user: source",
		"never a template",
	})
}

func TestA6BD44C890TriageRoutesAnAssumedDefaultOnlyOnce(t *testing.T) {
	root := installA6Kit(t)
	requireA6Phrases(t, "rdd-autopilot", installedA6Skill(t, root, "rdd-autopilot"), []string{
		"this first routing requires no plan save or return to planning; keep the approved plan read-only",
		"reuse an existing assumption record and routing on resume",
		"never change an already-routed assumption's disposition without the person's own words",
	})
}

func TestA6BD44C890CompletionClosesNoAssumedDefault(t *testing.T) {
	root := installA6Kit(t)
	requireA6Phrases(t, "rdd-autopilot", installedA6Skill(t, root, "rdd-autopilot"), []string{
		"epic completion leaves unconfirmed assumptions routed to the epic until a person decides each one",
		"assumed_defaults (unconfirmed autopilot defaults)",
		"never close an assumed default (assumption) automatically — leave assumed defaults routed until a person accepts",
	})
	requireA6Phrases(t, "rdd-epic-complete", installedA6Skill(t, root, "rdd-epic-complete"), []string{
		"unconfirmed assumption records disclosed in presentation — informational, never blocking",
		"leave any unconfirmed assumption record routed until a person decides it in their own user: words",
	})
}
