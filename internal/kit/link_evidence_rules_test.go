package kit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Epic 557 (SR-5193 criterion 1608423c; UR-978 scenario 6ad48060): the kit
// says who records the evidence behind a link and who only reads it.
// rdd-epic-build records the session's attestation of each attestation-kind
// link after the minimal tests, a measurement-kind link's value against its
// target, never a test-kind link, and a person's attestation only on their
// words; rdd-epic-complete presents each link's mark beside its link state and
// says no review records evidence; the cold reviewer definitions read each
// link's evidence in an implementation review and raise a note for an
// attestation-kind link with no evidence or a weak one; AGENTS.md defines
// Link evidence; rdd-pr-review, its reviewer, and agents-block.md are
// untouched. Phrases are compared on folded text (planningContextText).

const (
	constraintsLinkAttestAgent  = "constraints link attest <id> --file evidence.json --agent <slug>"
	constraintsLinkAttestPerson = "constraints link attest <id> --file evidence.json --reason \"user:<date>: ...\""
	linkEvidenceReviewerRule    = "an attestation-kind link with no evidence or a weak one is a finding of severity note, since its only ground is a constraint"
)

// TestCase bf276156-1aca-4c4d-ac89-3b249333be01
func TestInstalledProcessDefinesTheLinkEvidence_bf276156(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	asset, err := assets.ReadFile("assets/rdd/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	installed := installedKitFile(t, root, ".modernpath", "rdd", "AGENTS.md")
	if !bytes.Equal(asset, installed) {
		t.Error("the installed AGENTS.md differs from the embedded asset")
	}
	agents := planningContextText(installed)
	for _, phrase := range []string{
		// The vocabulary row after Link state.
		"| link state |",
		"| link evidence | an attestation by a person (their user: words and the commit) or by an agent (model, commit or files, rationale, confidence high, medium or low), or a measurement (value, unit, target), recorded as audit events on the governed_by trace through constraints link attest by the session at verify, or by the chat; the mark met by test, attested, measured or no evidence yet is derived; no review writes it and nothing gates on it. |",
	} {
		if !strings.Contains(agents, phrase) {
			t.Errorf("the installed AGENTS.md is missing %q", phrase)
		}
	}
	linkState, linkEvidence := strings.Index(agents, "| link state |"), strings.Index(agents, "| link evidence |")
	if linkState < 0 || linkEvidence < linkState {
		t.Errorf("the Link evidence row must follow the Link state row (positions %d, %d)", linkState, linkEvidence)
	}
}

// TestCase bf276156-1aca-4c4d-ac89-3b249333be01
func TestInstalledSkillsRecordAndPresentTheLinkEvidence_bf276156(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, skill := range []struct {
		name    string
		phrases []string
	}{
		{"rdd-epic-build", []string{
			"then read the epic's link states (constraints review show <id> --json)",
			"for each attestation-kind link, read the constraint's current text (constraints get <ref>; its verification method, when written, says what evidence it expects) and the code the requirement's traces name",
			"record the session's attestation with " + constraintsLinkAttestAgent + ": the model, the head the checks ran at, the files read, the rationale and a confidence high, medium or low with its one line",
			"for a measurement-kind link, record the value against the target when the plan says how it is measured; otherwise report that it is not measured",
			"never attest a test-kind link: its criteria prove it",
			"a person's attestation is theirs: on their words, " + constraintsLinkAttestPerson,
		}},
		{"rdd-epic-complete", []string{
			"each link's mark beside its link state (met by test, attested, measured, no evidence yet; constraints review show <id> prints one line per link",
			"review.link_states[].link_state.links[].evidence",
			"the implementation reviewer raises a finding of severity note for an attestation-kind link with no evidence or a weak one, as it does for a criterion with thin proof",
			"no review records evidence",
			"a person who agrees with a reviewer attests on their own words",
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
		if skill.name == "rdd-epic-build" {
			tests, attest := strings.Index(text, "run the epic's minimal tests after cleanup"), strings.Index(text, constraintsLinkAttestAgent)
			if tests < 0 || attest < 0 || attest < tests {
				t.Errorf("rdd-epic-build must record the attestation after the minimal tests (positions %d, %d)", tests, attest)
			}
		}
	}

	// The folded review checklist in rdd-epic-complete, in the asset and the installed copies.
	reviewerPhrases := []string{
		"link_states (including each link's evidence)",
		linkEvidenceReviewerRule,
	}
	for _, path := range []string{
		".modernpath/rdd/skills/rdd-epic-complete/SKILL.md",
		".claude/skills/rdd-epic-complete/SKILL.md",
	} {
		body, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Errorf("install must write %s: %v", path, err)
			continue
		}
		for _, phrase := range reviewerPhrases {
			if !strings.Contains(planningContextText(body), phrase) {
				t.Errorf("installed %s is missing %q", path, phrase)
			}
		}
	}

	// The PR review records nothing and is untouched, as is agents-block.md.
	for _, asset := range []string{"assets/rdd/skills/rdd-pr-review/SKILL.md", "assets/agents-block.md"} {
		body, err := assets.ReadFile(asset)
		if err != nil {
			t.Fatal(err)
		}
		text := planningContextText(body)
		for _, phrase := range []string{"link attest", "link evidence"} {
			if strings.Contains(text, phrase) {
				t.Errorf("%s must not speak of %q: the PR review records nothing", asset, phrase)
			}
		}
	}
}
