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
	reviewer := planningContextText(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "SKILL.md"))
	for _, phrase := range []string{
		"engineering_constraints",
		"beside the planning contexts",
		"cite a constraint finding as ec-<number> with the revision read and say what the plan does against it",
		"a finding whose only ground is a constraint is recorded with severity note (information, not a verdict, and blocks no gate)",
	} {
		if !strings.Contains(reviewer, phrase) {
			t.Errorf("the installed rdd-epic-plan/SKILL.md checklist is missing %q", phrase)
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
			constraintsListRead,
			constraintsGetRead,
			"active text is current_revision",
		}},
		{"rdd-epic-plan", []string{
			constraintsListRead,
			constraintsGetRead,
			"active text is current_revision, not a pending edit",
			"name touched constraints by ec-<number> in reconnaissance",
			"a conflict with one is a question for the human",
		}},
		{"rdd-epic-build", []string{
			constraintsListRead,
			constraintsGetRead,
			"active text is current_revision",
			"keep to active constraints as written",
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
	entry := planningContextText(installedKitFile(t, root, ".modernpath", "rdd", "AGENTS.md"))
	for _, phrase := range []string{
		"constraint review",
		"link state",
		"governed_by traces (which never outdate a plan review or implementation review)",
	} {
		if !strings.Contains(entry, phrase) {
			t.Errorf("the installed AGENTS.md is missing %q", phrase)
		}
	}
	reviewRef := planningContextText(installedKitFile(t, root, ".modernpath", "rdd", "skills", "rdd-epic-plan", "references", "review-of-the-change.md"))
	if !strings.Contains(reviewRef, "governed_by traces written by link-state approval") {
		t.Error("review-of-the-change.md must state governed_by traces leave a plan review current")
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
		{"rdd-epic-plan", []string{
			constraintsReviewRecord,
			constraintsReviewShow,
			constraintsLinkApprove,
			"before requesting independent cold review",
		}},
		{"rdd-start", []string{
			constraintsReviewShow,
			"never reviewed, review proposed, approved on <date> by <person>, or outdated with cause",
		}},
		{"rdd-epic-complete", []string{
			constraintsReviewShow,
			"approved on <date> by <person>",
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
		if skill.name == "rdd-epic-plan" {
			record, review := strings.Index(text, constraintsReviewRecord), strings.Index(text, "run an independent read-only review")
			if record < 0 || review < 0 || record > review {
				t.Errorf("rdd-epic-plan must record the constraint review before independent review (positions %d, %d)", record, review)
			}
		}
	}
}
