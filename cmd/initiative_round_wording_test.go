package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

// TestCase e14986a8 (Epic 345): "initiative help, the CLI guide, PROCESS.md,
// the three review skills, ADR 0006, the vocabulary and the roadmap feature
// describe approval rounds and drop one Epic as the rule".

// roundWordingRepoRoot is the monorepo root, four levels above this package.
var roundWordingRepoRoot = filepath.Join("..", "..", "..", "..")

// roundWordingText lowercases and collapses whitespace, since Markdown wraps lines.
func roundWordingText(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

func TestInitiativeHelpTheCLIGuidePROCESSMdTheThreeReviewSkillsADR0006TheVocabularyAndTheRoadmapFeatureDescribeApprovalRoundsAndDropOneEpicAsTheRule(t *testing.T) {
	asset := func(t *testing.T, path string) string {
		t.Helper()
		body, err := fs.ReadFile(kit.Assets(), path)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	// Each document states the round rules it uses, in the approved wording
	// (plan §Wording and the corrections after return to planning). Phrases
	// are compared lowercased with collapsed whitespace.
	helpAndGuide := []string{
		"explicit list of the initiative's epics",
		"each epic's own records, all or nothing",
		"the member who submits a round must hold every affected active requirement",
		"any one person may approve a round's completion",
	}
	documents := []struct {
		name, text string
		phrases    []string
	}{
		{"rendered CLI reference (initiative help)", renderCLIReference(rootCmd), helpAndGuide},
		{"CLI operation lookup (round review)", referenceLoop, []string{
			"`initiative review-bundle <initiative-id> --epics <id,id> --phase plan-ready --json`, `initiative review <initiative-id> --file <json>` with `phase: plan` and one `members` entry per epic in the bundle, then `initiative check <initiative-id> --epics <id,id> --phase plan-ready --json`",
		}},
		{"kit asset cli-guide/cli.md", asset(t, "assets/cli-guide/cli.md"), helpAndGuide},
		{"kit asset rdd-epic-plan/references/initiative-rounds.md", asset(t, "assets/rdd/skills/rdd-epic-plan/references/initiative-rounds.md"), []string{
			"an explicit list of epics named by a cli command",
			"round operations apply each epic's ordinary records atomically: every epic passes or none changes",
			"must hold the write lock on every affected active requirement",
			"any one authorized person may approve a round's completion",
			"record one review for all named epics and run the `plan-ready` check on the same round once",
			"present every named epic in the round",
		}},
		{"kit asset rdd-epic-complete", asset(t, "assets/rdd/skills/rdd-epic-complete/SKILL.md"), []string{
			"for an initiative round, follow [initiative rounds](../rdd-epic-plan/references/initiative-rounds.md)",
			"`initiative submit-review`, `initiative presentation`, `initiative approve-completion`",
		}},
	}
	// docs/cli.md is identical to the kit copy (reference_test.go); it is read
	// when present, as are the monorepo documents below.
	if body, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "cli.md")); err == nil {
		documents = append(documents, struct {
			name, text string
			phrases    []string
		}{"docs/cli.md", string(body), helpAndGuide})
	}
	for _, document := range documents {
		t.Run(document.name, func(t *testing.T) {
			text := roundWordingText(document.text)
			for _, phrase := range document.phrases {
				if !strings.Contains(text, phrase) {
					t.Errorf("%s must state %q", document.name, phrase)
				}
			}
		})
	}

	t.Run("initiative help names the round commands", func(t *testing.T) {
		text := roundWordingText(renderCLIReference(rootCmd))
		for _, command := range []string{
			"modernpath initiative review-bundle", "modernpath initiative review", "modernpath initiative check",
			"modernpath initiative approve-implementation", "modernpath initiative submit-review",
			"modernpath initiative presentation", "modernpath initiative approve-completion",
		} {
			if !strings.Contains(text, command) {
				t.Errorf("the CLI reference must document %q", command)
			}
		}
	})

	// ADR 0006, the vocabulary and the roadmap feature exist only in the
	// monorepo checkout; a module built alone checks the kit and help above.
	docs := filepath.Join(roundWordingRepoRoot, "docs")
	if _, err := os.Stat(filepath.Join(docs, "adr")); err != nil {
		return
	}
	// The vocabulary is the copy of the brand repository's terminology.md.
	vocabulary := filepath.Join("..", "company-brand-brain", "terminology.md")
	for _, name := range []string{
		filepath.Join("adr", "0006-initiative-and-modernization-release.md"),
		vocabulary,
		filepath.Join("features", "roadmap.md"),
	} {
		t.Run(name, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(docs, name))
			if err != nil {
				t.Fatal(err)
			}
			text := roundWordingText(string(body))
			if !strings.Contains(text, "delivered through its epics, one or several, in approval rounds") {
				t.Errorf("%s must say the Initiative is delivered through its Epics, one or several, in approval rounds", name)
			}
			if strings.Contains(text, "delivered by one epic as the rule") {
				t.Errorf("%s must not say %q", name, "delivered by one Epic as the rule")
			}
			if name == vocabulary && !regexp.MustCompile(`(?m)^\|\s*Round\s*\|`).MatchString(string(body)) {
				t.Errorf("the vocabulary must have a Round row")
			}
		})
	}
}

// Epic 419: authorized workspace users may continue an approved build and
// record an explicit return-to-planning decision. Help also names the
// addressee of a declared human decision.
func TestAuthorizedMembersCollaborateInEveryDocumentAndDeclareDecisionNamesTheAddressee(t *testing.T) {
	asset := func(t *testing.T, path string) string {
		t.Helper()
		body, err := fs.ReadFile(kit.Assets(), path)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	help := func(t *testing.T, path ...string) string {
		t.Helper()
		cmd, _, err := rootCmd.Find(path)
		if err != nil || cmd == nil || cmd.Name() != path[len(path)-1] {
			t.Fatalf("command %v not found: %v", path, err)
		}
		return cmd.Short + "\n" + cmd.Long
	}
	// The old round sentence: "... each Epic's implementation approver; any
	// one person may approve ..." — the new phrase contains the old one's
	// beginning, so its end is what must be gone.
	roundGone := []string{"implementation approver; any one person may approve", "asking the epic's approver", "ask its implementation approver"}
	reference := renderCLIReference(rootCmd)
	documents := []struct {
		name, text      string
		present, absent []string
	}{
		{"kit asset rdd-epic-plan/references/initiative-rounds.md", asset(t, "assets/rdd/skills/rdd-epic-plan/references/initiative-rounds.md"),
			[]string{"must hold the write lock on every affected active requirement"}, roundGone},
		{"kit asset rdd-epic-complete", asset(t, "assets/rdd/skills/rdd-epic-complete/SKILL.md"),
			[]string{"read `.modernpath/rdd/agents.md`", "for an initiative round, follow [initiative rounds](../rdd-epic-plan/references/initiative-rounds.md)"}, roundGone},
		{"kit asset cli-guide/cli.md", asset(t, "assets/cli-guide/cli.md"),
			[]string{"the member who submits a round must hold every affected active requirement"}, roundGone},
		{"initiative round rules help", help(t, "initiative"),
			[]string{"the member who submits a round must hold every affected active requirement"}, roundGone},
		{"initiative submit-review help", help(t, "initiative", "submit-review"),
			[]string{"the submitting member must hold every affected active requirement"},
			[]string{"implementation approver; every epic's completion-review gate"}},
		{"epics plan submit-review help", help(t, "epics", "plan", "submit-review"),
			[]string{"the submitting member must hold every affected active requirement"},
			[]string{"only the implementation approver can submit"}},
		{"rendered CLI reference loop", reference,
			[]string{
				"a member must hold every affected active requirement to record proof",
				"when the caller holds every affected in_progress requirement",
				"[rdd-epic-build](rdd/skills/rdd-epic-build/skill.md)",
			},
			[]string{
				"the implementation approver's signed-in account must declare candidates",
				"(the approver runs it)",
				"ask its implementation approver",
				"`submit-review` or `return-to-planning` by someone other than the implementation approver",
			}},
	}
	// docs/cli.md is identical to the kit copy; docs/13-planning-delivery.md
	// exists only in the monorepo checkout.
	if body, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "cli.md")); err == nil {
		documents = append(documents, struct {
			name, text      string
			present, absent []string
		}{"docs/cli.md", string(body),
			[]string{"the member who submits a round must hold every affected active requirement"}, roundGone})
	}
	if body, err := os.ReadFile(filepath.Join(roundWordingRepoRoot, "docs", "13-planning-delivery.md")); err == nil {
		documents = append(documents, struct {
			name, text      string
			present, absent []string
		}{"docs/13-planning-delivery.md", string(body),
			[]string{"a member must hold every affected active requirement to record proof"},
			[]string{"the implementation approver's account registers candidates"}})
	}
	for _, document := range documents {
		t.Run(document.name, func(t *testing.T) {
			text := roundWordingText(document.text)
			for _, phrase := range document.present {
				if !strings.Contains(text, phrase) {
					t.Errorf("%s must state %q", document.name, phrase)
				}
			}
			for _, phrase := range document.absent {
				if strings.Contains(text, phrase) {
					t.Errorf("%s must no longer state %q", document.name, phrase)
				}
			}
		})
	}

	t.Run("epics gates declare-decision help names addressee", func(t *testing.T) {
		text := roundWordingText(help(t, "epics", "gates"))
		var line string
		for _, candidate := range strings.Split(help(t, "epics", "gates"), "\n") {
			if strings.Contains(candidate, "declare-decision:") {
				line = candidate
			}
		}
		if !strings.Contains(line, `"addressee"`) {
			t.Errorf("the declare-decision input example must name \"addressee\", got %q", line)
		}
		if !strings.Contains(text, "addressee") || !strings.Contains(text, "workspace member") {
			t.Errorf("epics gates help must say the addressee is the email of a workspace member")
		}
	})

	// Epic 382 (SR-4625-0, criterion f8d17252): the input example shows the
	// optional title and options, and the batch reply lists them.
	t.Run("epics gates declare-decision help shows title and options", func(t *testing.T) {
		raw := help(t, "epics", "gates")
		text := roundWordingText(raw)
		var line string
		for _, candidate := range strings.Split(raw, "\n") {
			if strings.Contains(candidate, "declare-decision:") {
				line = candidate
			}
		}
		for _, field := range []string{`"title"`, `"options"`} {
			if !strings.Contains(line, field) {
				t.Errorf("the declare-decision input example must name %s, got %q", field, line)
			}
		}
		for _, phrase := range []string{
			`"key"`, `"text"`, `"recommended"`,
			"1 to 120 characters",
			"2 to 6 options",
			`{"items":[{"index","id","question","title","options","addressee"}]}`,
		} {
			if !strings.Contains(text, phrase) {
				t.Errorf("epics gates help must state %q", phrase)
			}
		}
	})

	// Epic 388 (SR-4625-2, criterion f8d17252): the batch reply names the
	// addressee only for an item that names one, and a refused item names its
	// field only when the refusal names one.
	t.Run("epics gates declare-decision help shows the addressee in the batch reply and the refused field", func(t *testing.T) {
		text := roundWordingText(help(t, "epics", "gates"))
		for _, phrase := range []string{
			`{"items":[{"index","id","question","title","options","addressee"}]}`,
			"addressee {id, name} only for an item that names one",
			"<code> — item <index> (<identity>) — <field>: <message>",
			"<field>: part only when the refusal names one",
		} {
			if !strings.Contains(text, phrase) {
				t.Errorf("epics gates help must state %q", phrase)
			}
		}
	})
}
