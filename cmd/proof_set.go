package cmd

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// SR-5444 (Epic 630): the Proof Set of a Modernization Release in place. The
// server owns every rule; the CLI sends the file, warns about text that looks
// like a secret and prints the answer.

const proofSetHelp = `A Proof Set names the steps, such as a test suite, that must stay green while a
System is modernized in place. A Modernization Release in place has one; each
change of it is a new version.

  1. proof-set set           store the steps
  2. record --file           record a run of the steps
  3. baseline                a person confirms the runs at one commit
  4. proof                   read each step: green, red or not up to date
  5. except                  a person accepts a red test in their own words; the
                             removed tests of a dropped requirement need no word
  6. golden                  a person confirms a changed golden file`

const proofSetSetHelp = `Store a JSON file as the Proof Set of a Modernization Release in place. The file
holds the whole Proof Set, 1 to 20 steps in order:

{"steps": [
  {"key": "unit", "kind": "tests", "required": true,
   "description": "Unit tests of the invoice module",
   "how_to_run": {"script": "build/test.ps1",
                  "command": "pwsh build/test.ps1 -Configuration Release",
                  "needs": "Docker, and DB_PASSWORD in the environment"}}]}

A step can also name its golden files, the saved expected outputs it compares
with, and its compare scripts:

   "golden_files": ["tests/invoices/expected", "tests/**/*.snap"],
   "compare_scripts": ["tools/compare.py"]

Each list holds at most 20 paths from the top of the repository: a file, a
folder with everything below it, or a pattern with * inside a folder and **
across folders. The project decides where these files are. When one of them
changes, the step is green again only after a person confirmed the change
(modernization golden).

A step can also state what it covers: requirements, contexts or both, with all
its tests or with those whose names start with a text:

   "covers": [{"requirements": ["SR-12"], "contexts": ["billing"],
               "tests": "Invoices.Totals."}]

Then the baseline's dry run lists the kept requirements that no step covers, and
a red test puts only the requirements of its own entry at risk. A context stands
for the kept requirements that have it when the coverage is read. A test belongs
to an entry when the text starts its unit and name, joined by a space or a dot,
or the name alone. Letter case counts. End the text with a separator:
"Invoices.Total" also takes the tests of Invoices.Totals. Without "tests" the
entry covers with the whole step. The answer names a step that covered something
and covers nothing now, as a file written before covers existed does. It is no
proof: it changes no level of proof. A changed statement needs a new confirmation
of the baseline, which the runs already recorded can give.

Name also the tests of a requirement that is decided as drop:

   "covers": [{"requirements": ["SR-40"], "tests": "Fax "}]

They have to pass while the feature exists. When a done Epic retired SR-40, a
missing test of them is no red, and nobody is asked: the drop decision accepts
it. A test that another text also names for something that stays, or that fails
instead of being missing, is still red. An entry without "tests" accepts nothing.

kind is tests, or comparison with the surface output, data or screen: what the
step compares with the legacy system. The same file again changes nothing; a
changed one is stored as the next version.

A step that a person confirmed in a baseline is taken out, or gets another kind,
only on a person's word (baseline_step_needs_person). The dry run names such a
step, the exceptions that end with it, and a digest; the write then takes
--words, --reason, --agent and --digest. A confirmed step that the file makes
optional still holds the close until a person confirms a new baseline of it.

Everyone in the workspace can read a Proof Set. When a text looks like it holds
a secret, the command warns and still sends it: name an environment variable,
such as $DB_PASSWORD, instead.

Example: modernpath modernization proof-set set --release-id 12 --file proof-set.json --dry-run`

func newProofSetCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "proof-set", Short: "The steps that must stay green in a modernization in place", Long: proofSetHelp}

	set := &cobra.Command{Use: "set", Short: "Store the Proof Set of a Modernization Release from a file", Long: proofSetSetHelp, Args: cobra.NoArgs}
	set.Flags().String("file", "", "Proof Set JSON file, or - for stdin (required)")
	set.MarkFlagRequired("file")
	proofSetWord(set)
	proofSetWrite(set, load, http.MethodPut, "/proof-set", func(cmd *cobra.Command) (map[string]any, error) {
		file, _ := cmd.Flags().GetString("file")
		payload, err := readObjectInput(cmd, file)
		if err != nil {
			return nil, err
		}
		for key := range payload {
			if key != "steps" {
				return nil, fmt.Errorf("unsupported Proof Set field %q: the file holds only steps", key)
			}
		}
		for _, warning := range proofSetSecretWarnings(payload) {
			fmt.Fprintln(cmd.ErrOrStderr(), warning)
		}
		return payload, nil
	})

	copied := &cobra.Command{Use: "copy", Short: "Store the steps of another Release's Proof Set", Args: cobra.NoArgs,
		Long: "Store the steps of the current Proof Set of another Release of the same System as\nthe next version. Its baseline and its runs stay with that Release. A copy that\ntakes out a confirmed step or changes its kind needs a person's word, as\nproof-set set does.\nExample: modernpath modernization proof-set copy --release-id 12 --from-release 9 --dry-run"}
	copied.Flags().Int("from-release", 0, "the Release whose Proof Set is copied (required)")
	copied.MarkFlagRequired("from-release")
	proofSetWord(copied)
	proofSetWrite(copied, load, http.MethodPost, "/proof-set/copy", func(cmd *cobra.Command) (map[string]any, error) {
		from, _ := cmd.Flags().GetInt("from-release")
		if from < 1 {
			return nil, fmt.Errorf("--from-release must be a positive integer")
		}
		return map[string]any{"from_release_id": from}, nil
	})

	deleted := &cobra.Command{Use: "delete", Short: "Delete a Proof Set that has no baseline", Args: cobra.NoArgs,
		Long: "Delete every version of the Release's Proof Set with the recorded steps nobody\nconfirmed. A Proof Set with a baseline is not deleted (proof_set_has_baseline).\nExample: modernpath modernization proof-set delete --release-id 12 --dry-run"}
	proofSetWrite(deleted, load, http.MethodDelete, "/proof-set", func(*cobra.Command) (map[string]any, error) {
		return map[string]any{}, nil
	})

	show := &cobra.Command{Use: "show", Short: "Show the current Proof Set of a Release", Args: cobra.NoArgs,
		Long: "Show the current version of the Release's Proof Set: its steps, how to run each\nand who stored it.\nExample: modernpath modernization proof-set show --release-id 12"}
	proofFlags(show)
	show.RunE = func(cmd *cobra.Command, _ []string) error {
		data, err := proofRequest(cmd, load, http.MethodGet, "/proof-set", "", nil)
		if err != nil {
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) {
			set, ok := data["proof_set"].(map[string]any)
			if !ok {
				fmt.Fprintln(out, terminalLine(str(data, "message")))
				return
			}
			id, _ := cmd.Flags().GetInt("release-id")
			baseline := "no baseline yet"
			if has, _ := set["has_baseline"].(bool); has {
				baseline = "with a baseline"
			}
			fmt.Fprintf(out, "Proof Set of Release %d: version %d, %s\n", id, number(set, "number"), baseline)
			fmt.Fprintf(out, "Stored %s%s\n", proofTime(str(set, "pushed_at")), proofBy(set["pushed_by"], str(set, "agent")))
			writeProofSetSteps(out, set)
		})
	}

	root.AddCommand(set, show, copied, deleted)
	return root
}

// proofFlags are the flags every command of a Release's proof takes.
func proofFlags(cmd *cobra.Command) {
	cmd.Flags().Int("release-id", 0, "the Modernization Release in place (required)")
	cmd.MarkFlagRequired("release-id")
	cmd.Flags().Bool("json", false, "emit JSON")
}

// proofSetWord gives cmd the flags of a person's word, which only the loss of a
// confirmed step needs.
func proofSetWord(cmd *cobra.Command) {
	personWordFlags(cmd, "taking out a confirmed step or changing its kind", "the dry run printed", "")
}

// proofSetWrite makes cmd a write of the Proof Set: its own part of the body
// comes from body, and it takes --agent and --dry-run.
func proofSetWrite(cmd *cobra.Command, load func() (*cliEnv, error), method, path string, body func(*cobra.Command) (map[string]any, error)) {
	proofFlags(cmd)
	cmd.Flags().String("agent", "", "the coding agent that sends this, beside the signed-in person")
	cmd.Flags().Bool("dry-run", false, "check it and print what it would do; write nothing")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		agent, _ := cmd.Flags().GetString("agent")
		if err := checkAgentName(agent); agent != "" && err != nil {
			return err
		}
		payload, err := body(cmd)
		if err != nil {
			return err
		}
		if agent != "" {
			payload["agent"] = agent
		}
		if dry, _ := cmd.Flags().GetBool("dry-run"); dry {
			payload["dry_run"] = true
		} else if cmd.Flags().Changed("words") || cmd.Flags().Changed("reason") || cmd.Flags().Changed("digest") {
			word, err := personDecisionPayload(cmd, proofCommandName(cmd), "change")
			if err != nil {
				return err
			}
			for key, value := range word {
				payload[key] = value
			}
		}
		data, err := proofRequest(cmd, load, method, path, "", payload)
		if err != nil {
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeProofSetWrite(out, data) })
	}
}

func writeProofSetWrite(out io.Writer, data map[string]any) {
	dry, _ := data["dry_run"].(bool)
	if dry {
		fmt.Fprintln(out, "Dry run: nothing was written.")
	}
	if _, deleted := data["deleted"]; deleted {
		verb := "Deleted"
		if dry {
			verb = "It would delete"
		}
		if d, _ := data["deleted"].(bool); !d {
			fmt.Fprintln(out, "This Release has no Proof Set to delete.")
			return
		}
		runs := "no recorded run"
		if steps := listedWords(data["candidates"]); steps != "" {
			runs = "the recorded runs of: " + steps
		}
		fmt.Fprintf(out, "%s %s, with %s.\n", verb, pluralCount(number(data, "versions"), "version", "versions"), runs)
		return
	}
	set, _ := data["proof_set"].(map[string]any)
	switch changed, _ := data["changed"].(bool); {
	case !changed:
		fmt.Fprintf(out, "Nothing changed: version %d holds the same steps.\n", number(set, "number"))
	case dry:
		fmt.Fprintf(out, "It would be stored as version %d.\n", number(set, "number"))
	default:
		fmt.Fprintf(out, "Stored as version %d.\n", number(set, "number"))
	}
	writeProofSetSteps(out, set)
	writeCoverageLoss(out, data)
	writeProofSetLoss(out, data, dry)
}

// writeProofSetLoss names the confirmed steps a push takes out or gives another
// kind and the exceptions that end, and asks for the person's word.
func writeProofSetLoss(out io.Writer, data map[string]any, dry bool) {
	steps := objects(data["needs_person"])
	if len(steps) > 0 {
		if dry {
			fmt.Fprintln(out, "A person confirmed these steps, so this needs their word:")
		} else {
			fmt.Fprintln(out, "Changed on the person's word:")
		}
	}
	for _, step := range steps {
		change := "it is taken out"
		if str(step, "change") == "kind" {
			change = fmt.Sprintf("its kind changes from %s to %s", str(step, "from"), str(step, "to"))
		}
		fmt.Fprintf(out, "  %s: %s\n", terminalLine(str(step, "step")), terminalLine(change))
	}
	for _, exception := range objects(data["ended_exceptions"]) {
		fmt.Fprintf(out, "This ends the exception of %s: %s\n", terminalLine(str(exception, "step")), testTitle(exception))
	}
	if dry && len(steps) > 0 {
		writeNextWord(out, data)
	}
}

func writeProofSetSteps(out io.Writer, set map[string]any) {
	steps := objects(set["steps"])
	width := keyWidth(steps, "key")
	for _, step := range steps {
		facts := str(step, "kind")
		if surface := str(step, "surface"); surface != "" {
			facts += ", " + surface
		}
		if required, _ := step["required"].(bool); required {
			facts += ", required"
		} else {
			facts += ", not required"
		}
		fmt.Fprintf(out, "%-*s  %s\n", width, terminalLine(str(step, "key")), terminalLine(facts))
		run, _ := step["how_to_run"].(map[string]any)
		for _, line := range [][2]string{{"", str(step, "description")}, {"Script: ", str(run, "script")}, {"Command: ", str(run, "command")}, {"Needs: ", str(run, "needs")},
			{"Golden files: ", strings.Join(texts(step["golden_files"]), ", ")}, {"Compare scripts: ", strings.Join(texts(step["compare_scripts"]), ", ")}} {
			if line[1] != "" {
				fmt.Fprintf(out, "  %s%s\n", line[0], terminalLine(line[1]))
			}
		}
		writeCovers(out, step)
	}
}

// ---------------------------------------------------------------- requests

// proofRequest sends one request below the Release --release-id names and gives
// the answer's data, or the refusal with the step and the field it names.
func proofRequest(cmd *cobra.Command, load func() (*cliEnv, error), method, path, query string, payload any) (map[string]any, error) {
	releaseID, _ := cmd.Flags().GetInt("release-id")
	if releaseID < 1 {
		return nil, fmt.Errorf("--release-id must be a positive integer")
	}
	env, err := load()
	if err != nil {
		return nil, err
	}
	route := fmt.Sprintf("/api/compliance/releases/%d%s?system_id=%d%s", releaseID, path, env.SystemID, query)
	status, body, err := env.request(method, route, payload)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, proofRefusal(proofCommandName(cmd)+" refused", status, body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s response is missing its data", proofCommandName(cmd))
	}
	return data, nil
}

func proofCommandName(cmd *cobra.Command) string {
	if cmd.HasParent() && cmd.Parent().Name() == "proof-set" {
		return "proof-set " + cmd.Name()
	}
	return "modernization " + cmd.Name()
}

func proofRefusal(what string, status int, body map[string]any) error {
	var at []string
	for _, key := range []string{"step", "field"} {
		if value := str(body, key); value != "" {
			at = append(at, key+" "+terminalLine(value))
		}
	}
	if len(at) > 0 {
		what += " for " + strings.Join(at, ", ")
	}
	return serverRefusal(what, status, body)
}

func proofPrint(cmd *cobra.Command, data map[string]any, text func(io.Writer)) error {
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		return writeCommandJSON(cmd, data)
	}
	text(cmd.OutOrStdout())
	return nil
}

// ---------------------------------------------------------------- secrets

var (
	secretAssignment = regexp.MustCompile(`(?i)(?:password|passphrase|secret|token|key)["']?\s*[=:]\s*(.+)`)
	secretInAddress  = regexp.MustCompile(`[a-zA-Z][\w+.-]*://[^\s/:@]*:([^\s/@]+)@`)
	secretKeyHeader  = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)
	// A value that only names where the secret is: $NAME, $env:NAME, ${NAME},
	// ${{ secrets.NAME }} or %NAME%.
	secretReference = regexp.MustCompile(`^["']?(?:\$(?:env:)?\w+|\$\{(?:env:)?\w+\}|\$\{\{\s*[\w.-]+\s*\}\}|%\w+%)(?:$|["'\s;,&|)}])`)
)

func looksLikeSecret(text string) bool {
	if secretKeyHeader.MatchString(text) {
		return true
	}
	for _, m := range secretInAddress.FindAllStringSubmatch(text, -1) {
		if !secretReference.MatchString(m[1]) {
			return true
		}
	}
	for {
		at := secretAssignment.FindStringSubmatchIndex(text)
		if at == nil {
			return false
		}
		value := text[at[2]:at[3]]
		if !secretReference.MatchString(value) {
			return true
		}
		text = text[at[2]:]
	}
}

// proofSetSecretWarnings names the step and the field of each text that looks
// like it holds a secret, and never repeats the text.
func proofSetSecretWarnings(file map[string]any) []string {
	var warnings []string
	for i, step := range objects(file["steps"]) {
		name := str(step, "key")
		if name == "" {
			name = fmt.Sprint(i + 1)
		}
		run, _ := step["how_to_run"].(map[string]any)
		for _, field := range []struct {
			name string
			in   map[string]any
		}{{"description", step}, {"script", run}, {"command", run}, {"needs", run}} {
			if looksLikeSecret(str(field.in, field.name)) {
				warnings = append(warnings, fmt.Sprintf("Warning: step %s: %s looks like it holds a secret. Everyone in the workspace can read a Proof Set. Name an environment variable instead.", terminalLine(name), field.name))
			}
		}
	}
	return warnings
}

// ---------------------------------------------------------------- text

// objects gives the objects of a JSON list.
func objects(value any) []map[string]any {
	list, _ := value.([]any)
	found := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if object, ok := item.(map[string]any); ok {
			found = append(found, object)
		}
	}
	return found
}

func keyWidth(steps []map[string]any, key string) int {
	width := 0
	for _, step := range steps {
		width = max(width, len([]rune(str(step, key))))
	}
	return width
}

func number(from map[string]any, key string) int {
	n, _ := numberAsInt(from[key])
	return int(n)
}

// proofTime prints a server time to the minute, in UTC.
func proofTime(text string) string {
	at, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return terminalLine(text)
	}
	return at.UTC().Format("2006-01-02 15:04") + " UTC"
}

func proofBy(person any, agent string) string {
	p, _ := person.(map[string]any)
	text := ""
	if name := str(p, "name"); name != "" {
		text = " by " + name
	} else if p != nil {
		text = " by a former member"
	}
	if agent != "" {
		text += " through " + agent
	}
	return terminalLine(text)
}
