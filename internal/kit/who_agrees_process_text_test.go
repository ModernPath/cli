package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Test case 032939dc-55a7-4f84-987c-da051758235d, of the requirement "The
// words of who agrees the Now plan name a member of the team while no
// business owner is named": the kit's installed procedures say who agrees the
// Now plan while no business owner is named, and how an agent records an
// agreement (the small change of 9 Dec 2026).
//
// rdd-modernize, right after its stop at the agreement of the selection, says
// that while no business owner is named a member of the team agrees the Now
// plan; that on the explicit word of the person who agrees, the agent records
// their agreement with the agreement command after it shows them that
// command's dry run; and that the agent never agrees on its own. Right after
// its sentence that an Epic's implementation approval waits for the business
// owner's agreement, it says that while no business owner is named the
// agreement that counts is the latest one, which a member of the team gave,
// and that the agent then asks a member of the team. rdd-epic-plan, right
// after its sentence on when a planning context locks, says that while no
// business owner is named a member of the team's agreement of the Now plan
// locks it in the same way. Neither procedure names the agreement command or
// a flag for it, and the sentences other requirements' tests assert whole
// stay as they are (guards).
//
// The procedures are read from the copies Install writes under .modernpath/rdd,
// whitespace folded and Markdown code and emphasis marks dropped, so a
// sentence may wrap; each skill's .claude/skills copy equals that copy.
//
// Before the small change the procedures hold none of the added sentences, so
// each of their subtests fails on its assertion; the guards hold.

const (
	whoAgreesStop          = "Stop where the business owner agrees the selection: the agent never agrees it. The business owner agrees it with the Now plan on the Roadmap."
	whoAgreesMember        = "While no business owner is named, a member of the team agrees the Now plan."
	whoAgreesRecords       = "On the explicit word of the person who agrees, the agent records their agreement with the agreement command, after it shows them that command's dry run."
	whoAgreesNeverOwn      = "The agent never agrees on its own."
	whoAgreesApproval      = "Such an Epic's implementation approval waits until the business owner's agreement holds its Initiative unchanged; the agent reports the gate's blocker and asks the business owner rather than working around it."
	whoAgreesLatest        = "While no business owner is named, the agreement that counts is the latest one, which a member of the team gave, and the agent asks a member of the team."
	whoAgreesLocks         = "A Release or Initiative planning context locks when the business owner agrees the Now plan on the Roadmap and on first approval of an Epic reading it (an empty context stays unlocked)."
	whoAgreesLocksInTheWay = "While no business owner is named, the agreement of the Now plan by a member of the team locks a planning context in the same way."
)

// whoAgreesSkill returns the installed .modernpath/rdd copy of a skill, folded,
// and its raw lines.
func whoAgreesSkill(t *testing.T, root, skill string) (folded string, lines []string) {
	t.Helper()
	canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", skill, "SKILL.md")
	claude := installedKitFile(t, root, ".claude", "skills", skill, "SKILL.md")
	if !bytes.Equal(canonical, claude) {
		t.Errorf("%s: the .claude/skills copy differs from the .modernpath/rdd copy", skill)
	}
	plain := strings.NewReplacer("`", "", "*", "").Replace(string(canonical))
	return strings.Join(strings.Fields(plain), " "), strings.Split(string(canonical), "\n")
}

// whoAgreesLine returns the raw line of a skill that holds marker.
func whoAgreesLine(lines []string, marker string) string {
	for _, line := range lines {
		if strings.Contains(line, marker) {
			return line
		}
	}
	return ""
}

// 032939dc-55a7-4f84-987c-da051758235d
func TestWhoAgreesTheNowPlanWhileNoBusinessOwnerIsNamed(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	modernize, modernizeLines := whoAgreesSkill(t, root, "rdd-modernize")
	plan, _ := whoAgreesSkill(t, root, "rdd-epic-plan")

	require := func(t *testing.T, where, text, want string) {
		t.Helper()
		if !strings.Contains(text, want) {
			t.Errorf("the installed %s is missing %q", where, want)
		}
	}

	// rdd-modernize, after its stop at the agreement of the selection.
	t.Run("032939dc rdd-modernize: the stop at the business owner's agreement stays (guard)", func(t *testing.T) {
		require(t, "rdd-modernize", modernize, whoAgreesStop)
	})
	t.Run("032939dc rdd-modernize: while no business owner is named a member of the team agrees the Now plan, right after the stop", func(t *testing.T) {
		require(t, "rdd-modernize", modernize, whoAgreesMember)
		require(t, "rdd-modernize", modernize, whoAgreesStop+" "+whoAgreesMember)
	})
	t.Run("032939dc rdd-modernize: on the explicit word of the person who agrees the agent records their agreement with the agreement command after its dry run", func(t *testing.T) {
		require(t, "rdd-modernize", modernize, whoAgreesMember+" "+whoAgreesRecords)
	})
	t.Run("032939dc rdd-modernize: the agent never agrees on its own", func(t *testing.T) {
		require(t, "rdd-modernize", modernize, whoAgreesRecords+" "+whoAgreesNeverOwn)
	})

	// rdd-modernize, where an Epic's implementation approval waits for the agreement.
	t.Run("032939dc rdd-modernize: approval waits for the business owner's agreement stays (guard)", func(t *testing.T) {
		require(t, "rdd-modernize", modernize, whoAgreesApproval)
	})
	t.Run("032939dc rdd-modernize: while no business owner is named the latest agreement, a member of the team's, counts and the agent asks a member of the team", func(t *testing.T) {
		require(t, "rdd-modernize", modernize, whoAgreesLatest)
		require(t, "rdd-modernize", modernize, whoAgreesApproval+" "+whoAgreesLatest)
	})

	// rdd-epic-plan, where it says when a planning context locks.
	t.Run("032939dc rdd-epic-plan: when a planning context locks stays (guard)", func(t *testing.T) {
		require(t, "rdd-epic-plan", plan, whoAgreesLocks)
	})
	t.Run("032939dc rdd-epic-plan: while no business owner is named a member of the team's agreement locks it in the same way", func(t *testing.T) {
		require(t, "rdd-epic-plan", plan, whoAgreesLocksInTheWay)
		require(t, "rdd-epic-plan", plan, whoAgreesLocks+" "+whoAgreesLocksInTheWay)
	})

	// Neither procedure names a command or flag for the agreement.
	t.Run("032939dc neither procedure names the agreement command or a flag for it (guard)", func(t *testing.T) {
		for where, text := range map[string]string{"rdd-modernize": modernize, "rdd-epic-plan": plan} {
			if strings.Contains(text, "roadmap agree") {
				t.Errorf("the installed %s names the command roadmap agree", where)
			}
		}
		for _, marker := range []string{"Stop where the business owner agrees the selection", "Such an Epic's implementation approval waits"} {
			line := whoAgreesLine(modernizeLines, marker)
			if line == "" {
				t.Errorf("the installed rdd-modernize has no line holding %q", marker)
				continue
			}
			for _, command := range []string{"modernpath", "--"} {
				if strings.Contains(line, command) {
					t.Errorf("the line of rdd-modernize holding %q names %q: %s", marker, command, line)
				}
			}
		}
	})
}
