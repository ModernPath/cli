package kit

import (
	"bytes"
	"strings"
	"testing"
)

// Epic 437 (SR-4922, criteria 2874c295, a940c395, cfd8ced4; UR-907 criterion
// 436299a5): the delivery process text the CLI installs reads the System's
// Active Engineering Constraints at the moments it reads the planning
// contexts. rdd-start reads them at session entry, rdd-plan again before
// planning and names in the reconnaissance each one the change touches by its
// EC ref, rdd-build again before the first change; each opens the ones the
// change may touch with `constraints get <ref>`, whose Active text is the
// current revision. PROCESS.md names the read moments, the bundle field, that
// a constraint change does not outdate a review and that a finding whose only
// ground is a constraint is a note. Each skill's .claude/skills copy equals
// its .modernpath/rdd copy. Phrases are compared on folded text, as the
// planning-context rules are (planningContextText).

const (
	constraintsListRead   = "constraints list --state active"
	constraintsGetRead    = "constraints get <ref>"
	constraintsActiveText = "the active text is the current revision, not the row text when a change is pending"
)

// TestCase c3622dce-8bb8-4f8e-8a9b-018a5b4de9c5
func TestInstalledProcessNamesTheEngineeringConstraintsRead(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	asset, err := assets.ReadFile("assets/rdd/PROCESS.md")
	if err != nil {
		t.Fatal(err)
	}
	installed := installedKitFile(t, root, ".modernpath", "rdd", "PROCESS.md")
	if !bytes.Equal(asset, installed) {
		t.Error("the installed PROCESS.md differs from the embedded asset")
	}
	process := planningContextText(installed)
	for _, phrase := range []string{
		// The read moments, the same as the planning contexts'.
		"active engineering constraints",
		"at session entry and before the agent plans and before it builds",
		constraintsListRead,
		constraintsGetRead,
		constraintsActiveText,
		// The bundle field the cold review reads.
		"the review bundle carries them as engineering_constraints",
		"the cold review reads them beside the planning contexts",
		// A constraint change leaves a review current; a citing finding is information.
		"a constraint accepted or changed after a plan review does not outdate that review",
		"a finding that cites a constraint names it as ec-<number> with the revision read and is information, not a verdict",
		"a finding whose only ground is a constraint is recorded with severity note and blocks no gate",
	} {
		if !strings.Contains(process, phrase) {
			t.Errorf("the installed PROCESS.md is missing %q", phrase)
		}
	}
}

// TestCase c3622dce-8bb8-4f8e-8a9b-018a5b4de9c5
func TestInstalledSkillsReadTheEngineeringConstraints(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, skill := range []struct {
		name    string
		phrases []string
	}{
		{"rdd-start", []string{
			"read the system's active engineering constraints at the same moment with " + constraintsListRead,
			"the epic is held to them as written, by ref and revision",
			"open each one the change may touch with " + constraintsGetRead,
			constraintsActiveText,
		}},
		{"rdd-plan", []string{
			"read the system's active engineering constraints at the same moment with " + constraintsListRead,
			"open each one the change may touch with " + constraintsGetRead,
			constraintsActiveText,
			"name in the reconnaissance each active constraint the change touches by its ec ref",
			"a change that contradicts one is a question for the human",
		}},
		{"rdd-build", []string{
			"read the system's active engineering constraints beside them with " + constraintsListRead,
			"open each one the change may touch with " + constraintsGetRead,
			constraintsActiveText,
			"build keeps to them as written",
		}},
	} {
		asset, err := assets.ReadFile("assets/rdd/skills/" + skill.name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", skill.name, "SKILL.md")
		claude := installedKitFile(t, root, ".claude", "skills", skill.name, "SKILL.md")
		if !bytes.Equal(asset, canonical) {
			t.Errorf("%s: the installed .modernpath/rdd copy differs from the embedded asset", skill.name)
		}
		if !bytes.Equal(canonical, claude) {
			t.Errorf("%s: the .claude/skills copy differs from the .modernpath/rdd copy", skill.name)
		}
		text := planningContextText(canonical)
		for _, phrase := range skill.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("the installed %s is missing %q", skill.name, phrase)
			}
		}
		// The read sits beside the planning-context read, not elsewhere in the skill.
		contexts := strings.Index(text, planningContextRead)
		constraints := strings.Index(text, constraintsListRead)
		if contexts < 0 || constraints < 0 || constraints-contexts > 600 || constraints < contexts {
			t.Errorf("the installed %s must name %q after and beside %q (positions %d, %d)", skill.name, constraintsListRead, planningContextRead, contexts, constraints)
		}
	}
}

// Epic 554 (SR-5141 criterion eb600a06): the kit asks for the link-state
// approval before the independent review and presents the link states at
// session entry, implementation approval and completion review. PROCESS.md
// names the link states in the plan-readiness row, says the constraint_review
// gate reads the Active constraints while a citing finding stays information,
// that a governed_by trace never outdates a review, and defines the two words.

const (
	constraintsReviewRecord = "constraints review record <id> --file run.json"
	constraintsReviewShow   = "constraints review show <id>"
	constraintsLinkApprove  = "constraints link approve <id> --file approve.json --reason \"user:<date>: ...\""
)

// TestCase d1deda34-3e7c-4c1d-9608-caba170b00bb
func TestInstalledProcessNamesTheLinkStates(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	installed := installedKitFile(t, root, ".modernpath", "rdd", "PROCESS.md")
	process := planningContextText(installed)
	for _, phrase := range []string{
		// The vocabulary rows beside EC.
		"| constraint review |",
		"| link state |",
		"never reviewed, review proposed, approved on <date> by <person>, or outdated",
		// The Active-constraints section: the gate reads them; a finding stays information.
		"the constraint_review planning gate reads the active constraints",
		"a review finding citing one stays information only",
		"the review bundle carries them as engineering_constraints",
		"each plan requirement's link state as link_states",
		constraintsReviewShow,
		constraintsLinkApprove,
		// The stored_trace definition: a link approval never outdates a review.
		"a governed_by trace, written only by a person's link-state approval, is not a stored trace of the plan and never outdates a plan review",
	} {
		if !strings.Contains(process, phrase) {
			t.Errorf("the installed PROCESS.md is missing %q", phrase)
		}
	}
	row := ""
	for _, line := range strings.Split(string(installed), "\n") {
		if strings.HasPrefix(line, "| Plan readiness (`plan-ready`) |") {
			row = planningContextText([]byte(line))
		}
	}
	if row == "" {
		t.Fatal("the gate table has no plan-readiness row")
	}
	for _, phrase := range []string{"an approved and current link state for each requirement of the plan", "constraint_review"} {
		if !strings.Contains(row, phrase) {
			t.Errorf("the plan-readiness row does not say %q: %s", phrase, row)
		}
	}
}

// TestCase d1deda34-3e7c-4c1d-9608-caba170b00bb
func TestInstalledSkillsPresentTheLinkStates(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, skill := range []struct {
		name    string
		phrases []string
	}{
		{"rdd-plan", []string{
			"record the constraint review of the saved plan",
			constraintsReviewRecord,
			"show the person its proposals and gaps",
			constraintsReviewShow,
			"ask the person to approve each requirement's link state",
			constraintsLinkApprove,
			"before you delegate the independent review",
		}},
		{"rdd-start", []string{
			"read each requirement's link state with " + constraintsReviewShow,
			"never reviewed, review proposed, approved on <date> by <person>, or outdated with its cause",
		}},
		{"rdd-entry-review", []string{
			"present each requirement's link state (" + constraintsReviewShow + ")",
			"constraint_review",
			"constraints link approve",
		}},
		{"rdd-completion-review", []string{
			"present each requirement's link state (" + constraintsReviewShow + ")",
		}},
	} {
		asset, err := assets.ReadFile("assets/rdd/skills/" + skill.name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		canonical := installedKitFile(t, root, ".modernpath", "rdd", "skills", skill.name, "SKILL.md")
		claude := installedKitFile(t, root, ".claude", "skills", skill.name, "SKILL.md")
		if !bytes.Equal(asset, canonical) || !bytes.Equal(canonical, claude) {
			t.Errorf("%s: the installed copies differ from the embedded asset", skill.name)
		}
		text := planningContextText(canonical)
		for _, phrase := range skill.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("the installed %s is missing %q", skill.name, phrase)
			}
		}
		if skill.name == "rdd-plan" {
			record, handoff := strings.Index(text, constraintsReviewRecord), strings.Index(text, "hand off for independent review")
			if record < 0 || handoff < 0 || record > handoff {
				t.Errorf("rdd-plan must record the constraint review before the hand-off for independent review (positions %d, %d)", record, handoff)
			}
		}
	}
}
