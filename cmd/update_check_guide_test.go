package cmd

import (
	"strings"
	"testing"
)

// ucNormalize lowercases text, drops Markdown backticks and joins line breaks.
func ucNormalize(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(text, "`", "")), " "))
}

// Criteria 1a10c714, 5607ba0b and 1abd8f02
func TestHelpDescribesTheUpdateCheck(t *testing.T) {
	prepareHelp, err := runRoot(t, "prepare", "--help")
	if err != nil {
		t.Fatal(err)
	}
	rootHelp, err := runRoot(t, "--help")
	if err != nil {
		t.Fatal(err)
	}
	for name, check := range map[string]struct {
		text               string
		phrases, forbidden []string
	}{
		"prepare --help": {prepareHelp, []string{
			"cli_release", "local_build", "lookup_failed", "release-latest.json", "user's cache folder",
			"modernpath_no_update_check", "any value except empty, 0, false, no or off", "waits up to 3 seconds",
		}, []string{"at most one second"}},
		"modernpath --help": {rootHelp, []string{
			"modernpath --version", "newer cli release", "update notice", "modernpath_no_update_check",
		}, nil},
	} {
		text := ucNormalize(check.text)
		for _, phrase := range check.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("%s does not say %q", name, phrase)
			}
		}
		for _, phrase := range check.forbidden {
			if strings.Contains(text, phrase) {
				t.Errorf("%s still says %q", name, phrase)
			}
		}
	}
}
