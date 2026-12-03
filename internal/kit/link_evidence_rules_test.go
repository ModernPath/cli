package kit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Epic 557 (SR-5193 criterion 1608423c; UR-978 scenario 6ad48060): the kit
// says who records the evidence behind a link and who only reads it. rdd-verify
// records the session's attestation of each attestation-kind link after the
// minimal tests, a measurement-kind link's value against its target, never a
// test-kind link, and a person's attestation only on their words;
// rdd-completion-review presents each link's mark beside its link state and
// says no review records evidence; rdd-cold-review and the reviewer definitions
// read each link's evidence in an implementation review and raise a note for
// an attestation-kind link with no evidence or a weak one; PROCESS.md defines
// Link evidence; rdd-pr-review, its reviewer, AGENTS.md and agents-block.md are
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
		// The vocabulary row after Link state.
		"| link state |",
		"| link evidence | an attestation by a person (their user: words and the commit) or by an agent (model, commit or files, rationale, confidence high, medium or low), or a measurement (value, unit, target), recorded as audit events on the governed_by trace through constraints link attest by the session at verify, or by the chat; the mark met by test, attested, measured or no evidence yet is derived; no review writes it and nothing gates on it |",
		// The Active-constraints paragraph's sentence after the gate.
		"link evidence (an attestation by a person or an agent, or a measurement) is recorded on an approved link's governed_by trace by the session at verify (constraints link attest) or by the chat, never by a review, and nothing gates on it; the review bundle and the completion presentation carry each link's evidence with its derived mark",
	} {
		if !strings.Contains(process, phrase) {
			t.Errorf("the installed PROCESS.md is missing %q", phrase)
		}
	}
	linkState, linkEvidence := strings.Index(process, "| link state |"), strings.Index(process, "| link evidence |")
	if linkState < 0 || linkEvidence < linkState {
		t.Errorf("the Link evidence row must follow the Link state row (positions %d, %d)", linkState, linkEvidence)
	}
	section := planningContextText([]byte(processSection(t, string(installed), "## Evidence and completion")))
	for _, phrase := range []string{
		"link evidence is recorded at verify, after the epic's minimal tests",
		"for each attestation-kind link the session records its attestation (model, the commit the checks ran at, the files it read, its rationale and a confidence high, medium or low with its reason) with " + constraintsLinkAttestAgent,
		"for a measurement-kind link the value, its unit and the target when the plan says how it is measured",
		"a test-kind link is proven by its criteria and takes no recorded evidence",
		"a person's attestation is theirs, on their words (--reason \"user:<date>: ...\") with the commit",
		"no review writes evidence: the implementation reviewer raises a finding for an attestation-kind link with no evidence or a weak one",
		"the completion presentation shows each link's mark (met by test, attested, measured, no evidence yet) beside its link state; nothing gates on it",
	} {
		if !strings.Contains(section, phrase) {
			t.Errorf("the installed PROCESS.md §Evidence and completion is missing %q", phrase)
		}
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
		{"rdd-verify", []string{
			"then read the epic's link states (constraints review show <id> --json)",
			"for each attestation-kind link, read the constraint's current text (constraints get <ref>; its verification method, when written, says what evidence it expects) and the code the requirement's traces name",
			"record the session's attestation with " + constraintsLinkAttestAgent + ": the model, the head the checks ran at, the files read, the rationale and a confidence high, medium or low with its one line",
			"for a measurement-kind link, record the value against the target when the plan says how it is measured; otherwise report that it is not measured",
			"never attest a test-kind link: its criteria prove it",
			"a person's attestation is theirs: on their words, " + constraintsLinkAttestPerson,
		}},
		{"rdd-completion-review", []string{
			"present each link's mark beside its link state (met by test, attested, measured, no evidence yet; constraints review show <id> prints one line per link)",
			"read it in the completion presentation's review.link_states[].link_state.links[].evidence",
			"the implementation reviewer raises a finding for an attestation-kind link with no evidence or a weak one, as it does for a criterion with thin proof",
			"no review records evidence",
			"a person who agrees with a reviewer attests on their own words",
		}},
		{"rdd-cold-review", []string{
			"in an implementation review the bundle's link_states carry each link's evidence",
			linkEvidenceReviewerRule,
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
		if skill.name == "rdd-verify" {
			tests, attest := strings.Index(text, "run the epic's minimal tests after cleanup"), strings.Index(text, constraintsLinkAttestAgent)
			if tests < 0 || attest < 0 || attest < tests {
				t.Errorf("rdd-verify must record the attestation after the minimal tests (positions %d, %d)", tests, attest)
			}
		}
	}

	// The reviewer definitions, in the assets and the installed copies.
	reviewerPhrases := []string{
		"in an implementation review the bundle's link_states carry each link's evidence",
		linkEvidenceReviewerRule,
	}
	for _, asset := range []string{"assets/agents/rdd-cold-reviewer.md", "assets/agents-codex/rdd-cold-reviewer.toml"} {
		body, err := assets.ReadFile(asset)
		if err != nil {
			t.Fatal(err)
		}
		for _, phrase := range reviewerPhrases {
			if !strings.Contains(planningContextText(body), phrase) {
				t.Errorf("%s is missing %q", asset, phrase)
			}
		}
	}
	for _, path := range []string{".claude/agents/rdd-cold-reviewer.md", ".codex/agents/rdd-cold-reviewer.toml"} {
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

	// The PR review records nothing and is untouched, as are the shared agent rules.
	for _, asset := range []string{"assets/rdd/skills/rdd-pr-review/SKILL.md", "assets/agents/rdd-pr-reviewer.md", "assets/agents-codex/rdd-pr-reviewer.toml", "assets/rdd/AGENTS.md", "assets/agents-block.md"} {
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
