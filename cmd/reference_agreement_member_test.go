package cmd

// Epic 581, TestCase TC-AM-K1, SR-5241 criterion 78ddfe28

import (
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
func TestAM_K1_HelpAndReferenceNameAMemberOfTheTeamAndTheLatestAgreement(t *testing.T) {
	reference := renderCLIReference(rootCmd)
	for path, phrases := range amHelpPhrases {
		cmd, _, err := rootCmd.Find(strings.Fields(strings.TrimPrefix(path, "modernpath "))) // the command's own help
		if err != nil || cmd == nil {
			t.Fatalf("there is no command %s: %v", path, err)
		}
		amCheck(t, path+"'s help", cmd.Long, phrases)
		amCheck(t, "the CLI reference's "+path+" section", referenceSection(t, reference, path), phrases)
	}
}
