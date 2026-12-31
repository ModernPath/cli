package kit

import (
	"regexp"
	"strings"
	"testing"
)

// Epic 634 (SR-5463): the kit ships rdd-proof-set, which leads an agent from the
// setup of a Proof Set over its baseline to the runs, and says where a person
// decides. Phrases are compared on folded text without backticks, as the other
// skill tests compare them (buildRecordText).

const rddProofSetAsset = "assets/rdd/skills/rdd-proof-set/SKILL.md"

// proofSetPart returns the folded text below the heading of the skill, up to the
// next one of the same level.
func proofSetPart(t *testing.T, heading string) string {
	t.Helper()
	body, err := assets.ReadFile(rddProofSetAsset)
	if err != nil {
		t.Fatalf("the kit must embed %s: %v", rddProofSetAsset, err)
	}
	_, rest, found := strings.Cut(string(body), "\n## "+heading+"\n")
	if !found {
		t.Fatalf("%s has no part %q", rddProofSetAsset, heading)
	}
	part, _, _ := strings.Cut(rest, "\n## ")
	return foldBuildRecordText(part)
}

// SR-5463 criterion 9effaf65.
// TestCase d1246b8f-2fb4-4d54-b04c-d5817fc5801b
func TestRddProofSetSetup(t *testing.T) {
	requireBuildRecordPhrases(t, rddProofSetAsset+" Setup", proofSetPart(t, "Setup"), []string{
		"Read the Release, its keep, change and drop decisions, a Proof Set it already has, and the project's tests and scripts",
		"Ask whether the kept requirements were rechecked against the code at this commit. The answer informs the person and blocks nothing",
		"Sort the kept requirements by context into three groups: proven by tests, tests exist but are not linked, and no tests",
		"For each context ask the person once how to prove what has no proof: add tests, add a golden or screen comparison, or review only",
		"A review cannot be recorded yet, so such a requirement stays Not proved yet, with the person's reason",
		"Start with the whole test suites that exist",
		"what it proves, how it runs, what it needs, whether it is required and what it covers",
		"Ask once for each comparison step whether its files and its log may be stored",
		"Name golden files and compare scripts by the places the project itself keeps them",
		"Commit the scripts before the baseline, in the commit that becomes the reference revision",
		"When a reference revision that does not hold them is already chosen, ask the person to change it",
		"Show the person the dry run before you store the Proof Set",
	})
	requireBuildRecordPhrases(t, rddProofSetAsset, buildRecordText(t, rddProofSetAsset), []string{
		"The project's own rules come before this skill",
	})
}

// SR-5463 criterion 116e4103.
// TestCase 731126b9-ff0e-437d-bfd3-6794ab4f1dd1
func TestRddProofSetBaselineRunsAndRules(t *testing.T) {
	requireBuildRecordPhrases(t, rddProofSetAsset+" Baseline", proofSetPart(t, "Baseline"), []string{
		"Run every step at one commit",
		"Show the person the dry run of the baseline",
		"Stop there until they confirm it",
		// The next step of the platform names the reference revision, which a fix
		// in a new commit leaves behind.
		"When you fix a red in a new commit and a reference revision is already set, ask the person to make that commit the reference revision",
	})
	requireBuildRecordPhrases(t, rddProofSetAsset+" Runs", proofSetPart(t, "Runs"), []string{
		"After an Epic is done and its merge commit is recorded, run every step at that commit or a later one",
		"Before the close every required step is green",
		"say what failed and propose a fix or an acceptance. The person decides",
	})
	requireBuildRecordPhrases(t, rddProofSetAsset+" One run", proofSetPart(t, "One run"), []string{
		"Use a clean checkout of the commit and write the output outside it",
		"Ask once for everything that is missing",
		"Retry a flaky test before you record, and name it in the note",
		"Record a step that could not run as such, with the reason. Never leave it out silently",
		"Look at the dry run before each record",
		"Write in the note what a reader cannot see",
		"Read the status back and tell the person",
	})
	requireBuildRecordPhrases(t, rddProofSetAsset+" Where a person decides", proofSetPart(t, "Where a person decides"), []string{
		"the baseline, an accepted red, a confirmed golden file, and taking out a confirmed step or changing its kind",
		"only on the person's explicit word, after they saw the dry run, with their own words",
		"Otherwise stop and tell the person what waits for them",
	})
	requireBuildRecordPhrases(t, rddProofSetAsset+" Rules", proofSetPart(t, "Rules"), []string{
		"Never edit a result, remove a test, or loosen a comparison or a baseline to get green",
		"Never write a person's words for them",
		"Put no secret in a Proof Set, a run or a note",
		"Use test data only",
	})
}

// Epic 651 (UR-1057): what lets the drop decision accept the removed tests.
func TestRddProofSetNamesTheTestsOfDroppedRequirements(t *testing.T) {
	requireBuildRecordPhrases(t, rddProofSetAsset+" Setup", proofSetPart(t, "Setup"), []string{
		"Name the tests of each dropped requirement too, with their own text",
	})
	requireBuildRecordPhrases(t, rddProofSetAsset+" Runs", proofSetPart(t, "Runs"), []string{
		"An Epic that removes a dropped requirement lists it under retire in its plan",
		"When an Epic removes every test of a step, the step cannot be green again. Take it out on the person's word",
	})
}

// SR-5463 criterion a90ffaf9; its CLI reference row is TestReferenceProofSetRow.
// TestCase 8c9fa5a5-b988-41a6-9972-71a5fb4a6583
func TestRddProofSetSkillAndPointers(t *testing.T) {
	body, err := assets.ReadFile(rddProofSetAsset)
	if err != nil {
		t.Fatalf("the kit must embed %s: %v", rddProofSetAsset, err)
	}
	if !strings.HasPrefix(string(body), "---\nname: rdd-proof-set\ndescription: ") {
		t.Errorf("the frontmatter opens with %q", firstLines(string(body), 3))
	}
	if lines := strings.Count(string(body), "\n"); lines >= 150 {
		t.Errorf("the skill has %d lines, want fewer than 150", lines)
	}
	if command := regexp.MustCompile(`--[a-z]|modernpath (?:modernization|releases|roadmap|epics|requirements)|\bproof-set (?:set|show|copy|delete)\b`).FindString(string(body)); command != "" {
		t.Errorf("the skill names the command %q; the commands are in the CLI reference", command)
	}
	for name, target := range map[string]func(string) (string, bool){
		".modernpath/rdd/skills/rdd-proof-set/SKILL.md": TargetForAsset,
		".claude/skills/rdd-proof-set/SKILL.md":         ClaudeSkillTargetForAsset,
	} {
		if got, ok := target(rddProofSetAsset); !ok || got != name {
			t.Errorf("the skill installs to %q, want %q", got, name)
		}
	}
	for _, pointer := range []struct{ asset, text string }{
		{"assets/rdd/skills/rdd-start/SKILL.md", "Route the setup, baseline and runs of a Release's Proof Set to rdd-proof-set"},
		{"assets/rdd/skills/rdd-modernize/SKILL.md", "In place, rdd-proof-set sets up the Release's Proof Set and its baseline before the first Epic changes anything"},
		{"assets/rdd/skills/rdd-modernize/SKILL.md", "In place, also run the steps of the Proof Set at that commit with rdd-proof-set"},
		{"assets/rdd/skills/rdd-epic-complete/SKILL.md", "When the Epic's Release has a Proof Set, run its steps at the merge commit or a later one with rdd-proof-set"},
		{"assets/rdd/AGENTS.md", "[rdd-proof-set](skills/rdd-proof-set/SKILL.md)"},
		{"assets/rdd/README.md", "[rdd-proof-set](skills/rdd-proof-set/SKILL.md)"},
		{"assets/agents-block.md", "rdd-proof-set —"},
	} {
		requireBuildRecordPhrases(t, pointer.asset, buildRecordText(t, pointer.asset), []string{pointer.text})
	}
}

// SR-5188 criterion 8b1b0c87: the skill owns the setup, the baseline and the
// runs; the skill of the lane points to it and does not repeat them.
func TestRddProofSetOwnsTheProofSet(t *testing.T) {
	for _, part := range []string{"Setup", "Baseline", "Runs"} {
		if len(proofSetPart(t, part)) < 200 {
			t.Errorf("the part %s of %s says too little to own it", part, rddProofSetAsset)
		}
	}
	lane := buildRecordText(t, "assets/rdd/skills/rdd-modernize/SKILL.md")
	for _, owned := range []string{"golden files and compare scripts", "dry run of the baseline"} {
		if strings.Contains(lane, owned) {
			t.Errorf("rdd-modernize repeats %q, which rdd-proof-set owns", owned)
		}
	}
}
