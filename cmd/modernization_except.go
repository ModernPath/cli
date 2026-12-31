package cmd

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/spf13/cobra"
)

// SR-5450 (Epic 631): a person accepts a red test of a step in their own words,
// or withdraws that.

const modernizationExceptHelp = `Accept red tests of one step of the Proof Set in a person's own words, such as a
test that was removed with its feature. The person makes this call: the agent
shows them the dry run and records what they said. A red that is not meant is
fixed instead.

Name each test with --test, as modernization proof --step prints it: its name,
or its unit and its name joined by one space. Or give 1 to 200 tests in a file:
{"tests": ["Billing.OldReport totals", {"unit": "Billing.OldReport", "name": "prints"}]}
A test is taken from the run that counts, else from the newest run of the step.
Either every named test is accepted or none.

The exception holds while the test stays as it was accepted: missing, skipped,
with the same number of cases, or failing in any way. The first later run in
which it is not, on any branch, ends the exception for good. The test is then
red again when it fails.

--withdraw takes back exceptions given by mistake; the tests are red again,
unless a drop decision accepts them (proof-set set explains it).

--dry-run prints each test and a digest. The write takes that digest and is
refused when anything it covers has changed since (dry_run_outdated).

Example: modernpath modernization except --release-id 12 --step unit --test "Billing.OldReport totals" --epic 77 --dry-run
Example: modernpath modernization except --release-id 12 --step unit --test "Billing.OldReport totals" --epic 77 --words "We removed the report." --reason "USER:2026-12-29: We removed the report." --agent claude-code --digest sha256:<the digest the dry run printed>`

func newModernizationExcept(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "except", Short: "Record a person's acceptance of red tests, or withdraw it (on their explicit word)", Long: modernizationExceptHelp, Args: cobra.NoArgs}
	proofFlags(c)
	c.Flags().String("step", "", "the step of the Proof Set (required)")
	c.MarkFlagRequired("step")
	c.Flags().StringArray("test", nil, "a test: its name, or its unit and its name joined by one space (repeat for more)")
	c.Flags().String("file", "", "JSON file with tests, or - for stdin, in place of --test")
	c.Flags().Int("epic", 0, "the Epic that changed the test on purpose")
	c.Flags().Bool("withdraw", false, "take back the exceptions of these tests")
	personWordFlags(c, "this decision", "the dry run printed", " (required without --dry-run)")
	c.Flags().String("agent", "", "the coding agent recording the person's decision, beside the signed-in person (required without --dry-run)")
	c.Flags().Bool("dry-run", false, "print the tests and a digest; write nothing")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		withdraw, _ := cmd.Flags().GetBool("withdraw")
		tests, err := exceptTests(cmd)
		if err != nil {
			return err
		}
		payload, err := personDecisionPayload(cmd, "modernization except", "decision")
		if err != nil {
			return err
		}
		payload["step"], _ = cmd.Flags().GetString("step")
		payload["tests"] = tests
		if cmd.Flags().Changed("epic") {
			epic, _ := cmd.Flags().GetInt("epic")
			switch {
			case withdraw:
				return fmt.Errorf("--epic belongs to an acceptance: leave it out with --withdraw")
			case epic < 1:
				return fmt.Errorf("--epic must be a positive integer")
			}
			payload["epic_id"] = epic
		}
		path := "/proof-set/exceptions"
		if withdraw {
			path += "/withdraw"
		}
		data, err := proofRequest(cmd, load, http.MethodPost, path, "", payload)
		if err != nil {
			if strings.Contains(err.Error(), "it is older than this CLI") {
				return fmt.Errorf("The server does not support exceptions yet. Nothing was stored.\n%w", err)
			}
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeExcept(out, data, withdraw) })
	}
	return c
}

// personWordFlags are the flags of a person's word that personDecisionPayload reads.
func personWordFlags(c *cobra.Command, what, digest, needed string) {
	c.Flags().String("words", "", "the person's own words for "+what+needed)
	c.Flags().String("reason", "", "the USER: source with the person's words, such as USER:<date>: <their words>"+needed)
	c.Flags().String("digest", "", "the digest "+digest+", once the person confirmed what it showed"+needed)
}

func exceptTests(cmd *cobra.Command) ([]any, error) {
	named, _ := cmd.Flags().GetStringArray("test")
	file, _ := cmd.Flags().GetString("file")
	switch {
	case len(named) > 0 && file != "":
		return nil, fmt.Errorf("give the tests with --test or in --file, not both")
	case file == "" && len(named) == 0:
		return nil, fmt.Errorf("name the tests with --test, or give a --file that lists them")
	}
	if file == "" {
		var tests []any
		for _, test := range named {
			if strings.TrimSpace(test) == "" {
				return nil, fmt.Errorf("--test is empty: give the name of a test")
			}
			tests = append(tests, test)
		}
		return tests, nil
	}
	payload, err := readObjectInput(cmd, file)
	if err != nil {
		return nil, err
	}
	for key := range payload {
		if key != "tests" {
			return nil, fmt.Errorf("unsupported field %q: the file holds only tests", key)
		}
	}
	tests, _ := payload["tests"].([]any)
	if len(tests) == 0 {
		return nil, fmt.Errorf("the file lists no tests")
	}
	return tests, nil
}

func writeExcept(out io.Writer, data map[string]any, withdraw bool) {
	release, _ := data["release"].(map[string]any)
	tests := objects(data["tests"])
	step := terminalLine(str(data, "step"))
	what, done, ask := pluralCount(len(tests), "red test", "red tests"), "Accepted", "Accept"
	if withdraw {
		what, done, ask = pluralCount(len(tests), "exception", "exceptions"), "Withdrew", "Withdraw"
	}
	if dry, _ := data["dry_run"].(bool); !dry {
		fmt.Fprintf(out, "%s %s of the step %s.\n", done, what, step)
		switch status := strings.ReplaceAll(str(data, "status"), "_", " "); status {
		case "red":
			fmt.Fprintf(out, "The step is red: %s left.\n", pluralCount(number(data, "red"), "red test", "red tests"))
		default:
			fmt.Fprintf(out, "The step is %s.\n", terminalLine(status))
		}
		return
	}
	fmt.Fprintln(out, "Dry run: nothing was written.")
	fmt.Fprintf(out, "%s %s of the step %s in %s:\n", ask, what, step, releaseTitle(release))
	for _, test := range tests {
		if withdraw {
			fmt.Fprintf(out, "  %s\n", exceptionLine(test))
			continue
		}
		now, _ := test["now"].(map[string]any)
		earlier, _ := test["baseline"].(map[string]any)
		text := exceptionState(str(test, "state"))
		if now != nil {
			text += ", " + pluralCount(number(now, "cases"), "case", "cases")
		}
		if earlier != nil {
			text += fmt.Sprintf(" · at the baseline %s, %s", str(earlier, "outcome"), pluralCount(number(earlier, "cases"), "case", "cases"))
		} else {
			text += " · not at the baseline"
		}
		fmt.Fprintf(out, "  %s: %s\n", testTitle(test), terminalLine(text))
		if warning := str(test, "warning"); warning != "" {
			fmt.Fprintf(out, "    %s\n", terminalLine(warning))
		}
	}
	writeNextWord(out, data)
}

// writeNextWord prints the digest of a dry run and that a person decides.
func writeNextWord(out io.Writer, data map[string]any) {
	digest := terminalLine(str(data, "digest"))
	fmt.Fprintf(out, "Digest: %s\n", digest)
	fmt.Fprintf(out, "Next: show this to the person. Only on their explicit word, run it again without --dry-run, with --digest %s, their own words as --words and a USER: source with them as --reason.\n", digest)
}

func exceptionState(state string) string { return strings.ReplaceAll(state, "_", " ") }

// exceptionLine prints an exception with who accepted it, when and why.
func exceptionLine(exception map[string]any) string {
	text := testTitle(exception) + ": " + exceptionState(str(exception, "state")) + acceptedBy(exception)
	if epic, ok := exception["epic"].(map[string]any); ok {
		text += fmt.Sprintf(" for Epic %d", number(epic, "id"))
	}
	if words := str(exception, "words"); words != "" {
		text += fmt.Sprintf(": %q", words)
	}
	return terminalLine(text)
}

func acceptedBy(exception map[string]any) string {
	return " · accepted " + proofTime(str(exception, "accepted_at")) + proofBy(exception["person"], str(exception, "agent"))
}

// acceptedTest names a red test a person accepted.
func acceptedTest(test, exception map[string]any) string {
	return "accepted: " + strings.TrimPrefix(redTest(test), "red: ") + acceptedBy(exception)
}
