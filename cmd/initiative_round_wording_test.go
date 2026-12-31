package cmd

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

// TestCase e14986a8 (Epic 345)

// roundWordingText lowercases and collapses whitespace, since Markdown wraps lines.
func roundWordingText(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

func TestInitiativeHelpAndSkillsDescribeApprovalRounds(t *testing.T) {
	asset := func(t *testing.T, path string) string {
		t.Helper()
		body, err := fs.ReadFile(kit.Assets(), path)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	helpPhrases := []string{
		"explicit list of the initiative's epics",
		"each epic's own records, all or nothing",
		"the member who submits a round must hold every affected active requirement",
		"any one person may approve a round's completion",
	}
	documents := []struct {
		name, text string
		phrases    []string
	}{
		{"rendered CLI reference (initiative help)", renderCLIReference(rootCmd), helpPhrases},
		{"CLI operation lookup (round review)", referenceLoop, []string{
			"`initiative review-bundle <initiative-id> --epics <id,id> --phase plan-ready --json`, `initiative review <initiative-id> --file <json>` with `phase: plan` and one `members` entry per epic in the bundle, then `initiative check <initiative-id> --epics <id,id> --phase plan-ready --json`",
		}},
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

	// TestCase 686fecdf-5fac-4044-8c4b-6d0c459cdafd (Epic 652, SR-5523)
	t.Run("initiative review help names the reviewed Epics and the retry read", func(t *testing.T) {
		review, _, err := rootCmd.Find([]string{"initiative", "review"})
		if err != nil {
			t.Fatal(err)
		}
		parent, _, err := rootCmd.Find([]string{"initiative"})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name, text      string
			present, absent []string
		}{
			{"initiative review help", roundWordingText(review.Long), []string{
				"name in epic_ids the epics you reviewed: at least every epic with review_needed true in the round review bundle",
				"the write records a review for exactly those epics and keeps the other epics' latest reviews",
				"round_review_findings_not_recorded", "round_review_selection_stale",
			}, []string{"it writes one review per epic"}},
			{"initiative round rules", roundWordingText(parent.Long), []string{
				"read its round review bundle with its explicit --epics and review the epics with review_needed true and every epic whose full review before approval is due",
				"read the round review bundle before retrying",
				"a plan review whose file names epic_ids records reviews only for the epics it names and keeps the other epics' reviews",
				"a refusal of the whole file, such as round_review_invalid_selection, names no epic",
			}, []string{"read an epic of the round back before retrying", "so every epic passes or nothing is written"}},
		} {
			for _, phrase := range tc.present {
				if !strings.Contains(tc.text, phrase) {
					t.Errorf("%s must state %q", tc.name, phrase)
				}
			}
			for _, phrase := range tc.absent {
				if strings.Contains(tc.text, phrase) {
					t.Errorf("%s must no longer state %q", tc.name, phrase)
				}
			}
		}
	})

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

	// Epic 382 (SR-4625, criterion 09248c80): the input example shows the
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

	// Epic 388 (SR-4625, criterion 09248c80): the batch reply names the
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
