package cmd

// Epic 581, TestCase TC-AM-K1, SR-5241 criterion 78ddfe28: roadmap show's,
// roadmap open-for-change's and epics plan's help, the CLI reference that
// modernpath install renders, and modernpath-core/docs/cli.md with the kit's
// copy say that while no business owner is named any member of the team agrees
// the Now plan, and that roadmap show's agreement line then names A member of
// the team; they speak of the latest agreement, not the business owner's,
// where it is the agreement the legacy requirements New since the agreement
// count against, the agreement an Epic's approval needs, and the agreement
// that locks a planning context again after Open for change; none of them says
// that a workspace admin agrees it. The text is compared in lower case with
// quotes, backticks and line breaks collapsed (as h5bPlain does), so a
// sentence split across lines counts. Before the build the help says "A
// workspace admin" and the business owner's latest agreement, so it fails.

import (
	"os"
	"strings"
	"testing"
)

// amPlain is h5bPlain with double quotes removed too.
func amPlain(text string) string {
	return h5bPlain(strings.ReplaceAll(text, `"`, ""))
}

// What each help says, as roadmap show, roadmap open-for-change and epics plan give it.
var amHelpPhrases = map[string][]string{
	"modernpath roadmap show": {
		"the business owner when the owner has no name and a member of the team while none is named",
		"legacy requirements that the latest agreement did not record",
	},
	"modernpath roadmap open-for-change": {
		"the now plan is then agreed again, which locks it again",
	},
	"modernpath epics plan": {
		"is approved only while the latest agreement holds the initiative unchanged",
		"only the business owner, or any member of the team while none is named, can agree to the now plan again",
	},
}

// What the CLI guide and its kit copy say.
var amGuidePhrases = []string{
	"the business owner when the owner has no name and a member of the team while none is named",
	"legacy requirements that the latest agreement did not record",
	"the business owner, or a member of the team while none is named, agrees the selection with the now plan on the roadmap",
	"an epic's approval or an agreement of the now plan locks the planning context",
	"until the latest agreement holds the initiative among its now initiatives",
	"is refused with 409 epic_gate_blocked until the now plan is agreed again",
	"ask the business owner, or a member of the team while none is named",
}

// Words that say a workspace admin agrees, or speak of the business owner's agreement.
var amForbidden = []string{
	"workspace admin",
	"business owner's latest agreement",
	"business owner's agreement",
	"the business owner agrees again",
	"the business owner then agrees",
}

func amCheck(t *testing.T, name, text string, phrases []string) {
	t.Helper()
	plain := amPlain(text)
	for _, phrase := range phrases {
		if !strings.Contains(plain, strings.ToLower(phrase)) {
			t.Errorf("%s does not say %q", name, phrase)
		}
	}
	for _, phrase := range amForbidden {
		if strings.Contains(plain, phrase) {
			t.Errorf("%s still says %q", name, phrase)
		}
	}
}

// d87daa28-36d8-4afb-9834-6a364a5d4117
func TestAM_K1_HelpReferenceAndGuideNameAMemberOfTheTeamAndTheLatestAgreement(t *testing.T) {
	reference := renderCLIReference(rootCmd)
	for path, phrases := range amHelpPhrases {
		cmd, _, err := rootCmd.Find(strings.Fields(strings.TrimPrefix(path, "modernpath "))) // the command's own help
		if err != nil || cmd == nil {
			t.Fatalf("there is no command %s: %v", path, err)
		}
		amCheck(t, path+"'s help", cmd.Long, phrases)
		amCheck(t, "the CLI reference's "+path+" section", referenceSection(t, reference, path), phrases)
	}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		body, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; the core image tests the module
		// alone. Its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		amCheck(t, path, string(body), amGuidePhrases)
	}
}
