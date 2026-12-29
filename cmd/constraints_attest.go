package cmd

import (
	"fmt"
	"github.com/modernpath/cli/internal/config"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// Epic 557 (SR-5193): the evidence behind a link. `constraints link attest`
// records an attestation or a measurement on a requirement's approved
// governed_by link, as audit events on its trace; nothing else is stored. The
// form is the attribution's: without --agent the person's, on their USER:
// words and the commit; with --agent the agent's, with model, rationale,
// confidence and its reason (or value and target for a measurement) and the
// commit or files. The approved evidence kind decides what a link takes; a
// test-kind link takes none (its criteria prove it) and the server refuses.
// The mark of a link is derived on read and rendered with one set of words on
// every CLI surface: Met by test, Attested by <person> on <date> · agent
// <slug> (<confidence>), Measured <value> <unit> against <target>, No
// evidence yet.

var (
	constraintAttestKinds       = []string{"attestation", "measurement"}
	constraintConfidences       = []string{"high", "medium", "low"}
	constraintRefPatternForFile = regexp.MustCompile(`^(?i)EC-[1-9][0-9]*$`)
	// linkCriterionStateOrder is the order the test mark counts the pointed
	// criteria's states in; a state outside it follows, alphabetically.
	linkCriterionStateOrder = []string{"pass", "fail", "error", "skip", "inconclusive", "unverified", "missing"}
)

const constraintNoCommitRefusal = "no commit: run inside the repository or pass --git-sha"

const constraintAttestFileHelp = `The file is a JSON object {"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation",
"model":"...","rationale":"...","confidence":"high","confidence_reason":"...","files":["..."]}]} or, for a
measurement, {"requirement":"SR-5139","constraint":"EC-7","kind":"measurement","value":120,"unit":"ms",
"target":"at most 200 ms"}: for each link the requirement's ref (UR-<n>, SR-<n>, with or without the
revision), the constraint's ref and the evidence kind attestation or measurement, which must be the
kind the link was approved with. Any other top-level key is refused locally. Without --agent the
entry is the person's attestation: --reason "USER:<date>: ..." carries their words and the other
keys are optional. With --agent <slug> it is the agent's: an attestation needs model, rationale,
confidence (high, medium or low) and confidence_reason, a measurement needs value and target
(unit optional); files, the paths read, are optional. The commit is the connected repository's HEAD, read at the workspace root the CLI is bound to, or
at the top of a linked worktree of that repository when the command runs in one (with its dirty
flag), or --git-sha <sha>, put into every entry. Use ` + "`--file -`" + ` to read the object
from standard input.`

// newConstraintLinkAttestCommand is `constraints link attest`.
func newConstraintLinkAttestCommand(load func() (*cliEnv, error)) *cobra.Command {
	attest := &cobra.Command{Use: "attest <epic-id>", Short: "Record the evidence behind approved links from a JSON file: an attestation or a measurement", Args: cobra.ExactArgs(1),
		Long: `Record the evidence behind the approved links of Epic <epic-id>'s requirements from a JSON
object using --file or --file - for stdin, in one write; with --requirement <ref> the one
requirement of the plan, whose entries the file holds.
` + constraintAttestFileHelp + `
The session records its own attestation at verify with --agent <slug>, the slug it uses for its
other --agent writes (claude-code in this workspace); a CLI-constant slug such as mp-cli is
rewritten to the signed-in person by the server, which then records the person's form and needs
--reason. A person's attestation is theirs: --reason "USER:<date>: ..." without --agent; the
command refuses locally with '` + constraintReasonRefusal + `' when the flag is
missing, blank or does not start with USER:, and with '` + constraintNoCommitRefusal + `'
when there is no commit. The server refuses link_not_approved (no approved link from the
requirement to the constraint), evidence_kind_mismatch (the link was approved with another kind;
a test-kind link is proven by its criteria and takes none), attestation_incomplete (the first
missing key), invalid_confidence, invalid_commit (a full 40- or 64-hex SHA), evidence_too_large
(more than 200 entries), constraint_not_found, requirement_outside_plan and
human_decision_required. Nothing gates on evidence. Prints one line per link the file named,
"<ref>  governed by EC-<n> rev <r>  <mark>" where the mark reads Met by test, Attested by
<person> on <date> · agent <slug> (<confidence>) (the person first; only the forms recorded),
Measured <value> <unit> against <target> or No evidence yet; --json prints the requirements'
rows as served.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			epicID, ref, err := constraintReviewScope(cmd, args[0])
			if err != nil {
				return err
			}
			path, _ := cmd.Flags().GetString("file")
			payload, err := readObjectInput(cmd, path)
			if err != nil {
				return err
			}
			agent, _ := cmd.Flags().GetString("agent")
			entries, err := validateConstraintAttestFile(payload, agent != "")
			if err != nil {
				return err
			}
			if agent == "" || cmd.Flags().Changed("reason") {
				reason, err := constraintUserReason(cmd)
				if err != nil {
					return err
				}
				payload["reason"] = reason
			}
			commit, dirty, err := constraintAttestCommit(cmd)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				entry["commit"] = commit
				if dirty != nil {
					entry["dirty"] = *dirty
				}
			}
			constraintActor(cmd, payload)
			env, err := loadConstraintReviewEnv(load)
			if err != nil {
				return err
			}
			data, err := constraintReviewRequest(env, "constraints link attest", "POST", constraintReviewPath(env, epicID, ref)+"/attest", payload)
			if err != nil {
				return err
			}
			rows, ok := data["requirements"].([]any)
			if !ok {
				return fmt.Errorf("link attest response is missing its requirements")
			}
			if machine, _ := cmd.Flags().GetBool("json"); machine {
				return writeCommandJSON(cmd, rows)
			}
			for _, line := range attestedLinkLines(rows, entries) {
				fmt.Fprintln(cmd.OutOrStdout(), line)
			}
			return nil
		}}
	attest.Flags().String("file", "", "evidence JSON file, or - for stdin (required)")
	_ = attest.MarkFlagRequired("file")
	attest.Flags().String("reason", "", `the person's own words, beginning "USER:" (required without --agent)`)
	attest.Flags().String("requirement", "", constraintRequirementFlagHelp)
	attest.Flags().String("git-sha", "", "the commit the evidence is about, a full 40- or 64-character hexadecimal Git SHA; without it the connected repository's HEAD")
	addConstraintWriteFlags(attest)
	return attest
}

// validateConstraintAttestFile is the file shape of `constraints link attest`:
// a non-empty evidence list, each entry with a requirement ref, a constraint
// ref and the kind attestation or measurement; the agent's form also needs
// the keys the server would refuse as attestation_incomplete. It returns the
// entries so the command can put the commit into each.
func validateConstraintAttestFile(payload map[string]any, agentForm bool) ([]map[string]any, error) {
	for key := range payload {
		if key != "evidence" {
			return nil, fmt.Errorf("unsupported evidence field %q", key)
		}
	}
	raw, ok := payload["evidence"].([]any)
	if !ok || len(raw) == 0 {
		return nil, fmt.Errorf("evidence file requires a non-empty %q list", "evidence")
	}
	entries := make([]map[string]any, 0, len(raw))
	for i, item := range raw {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("evidence[%d] must be an object", i)
		}
		if requirement, _ := entry["requirement"].(string); !constraintReviewRefPattern.MatchString(requirement) {
			return nil, fmt.Errorf("evidence[%d] requirement must be UR-<number> or SR-<number>, with or without the revision, got %q", i, requirement)
		}
		if constraint, _ := entry["constraint"].(string); !constraintRefPatternForFile.MatchString(constraint) {
			return nil, fmt.Errorf("evidence[%d] constraint must be EC-<number>, got %q", i, constraint)
		}
		kind, _ := entry["kind"].(string)
		if !contains(constraintAttestKinds, kind) {
			return nil, fmt.Errorf("evidence[%d] kind must be attestation or measurement, got %q", i, kind)
		}
		if confidence, present := entry["confidence"]; present {
			if text, _ := confidence.(string); !contains(constraintConfidences, text) {
				return nil, fmt.Errorf("evidence[%d] confidence must be high, medium or low, got %q", i, text)
			}
		}
		if agentForm {
			if missing := attestEntryMissingKey(entry, kind); missing != "" {
				return nil, fmt.Errorf("%s entry %d needs %q", kind, i, missing)
			}
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// attestEntryMissingKey names the first key the agent's form lacks, in the
// server's order: model, rationale, confidence, confidence_reason for an
// attestation; value, target for a measurement.
func attestEntryMissingKey(entry map[string]any, kind string) string {
	if kind == "measurement" {
		if value, present := entry["value"]; !present || value == nil || isBlankString(value) {
			return "value"
		}
		if isBlankString(entry["target"]) || entry["target"] == nil {
			return "target"
		}
		return ""
	}
	for _, key := range []string{"model", "rationale", "confidence", "confidence_reason"} {
		if text, _ := entry[key].(string); strings.TrimSpace(text) == "" {
			return key
		}
	}
	return ""
}

func isBlankString(value any) bool {
	text, ok := value.(string)
	return ok && strings.TrimSpace(text) == ""
}

// constraintAttestCommit is the commit every entry carries: --git-sha when
// given (checked, lowercased, no dirty flag), else the checkout's HEAD with
// its dirty flag from `git status --porcelain`, both read at the connected repository's
// root (the workspace root the CLI is bound to) or, when the current directory is a
// linked worktree of that repository, at the worktree's top; a missing commit is a
// local refusal.
func constraintAttestCommit(cmd *cobra.Command) (string, *bool, error) {
	if cmd.Flags().Changed("git-sha") {
		override, _ := cmd.Flags().GetString("git-sha")
		if !fullGitSHA.MatchString(override) {
			return "", nil, fmt.Errorf("--git-sha must be a full 40- or 64-character hexadecimal Git SHA")
		}
		return strings.ToLower(override), nil, nil
	}
	root := constraintAttestRoot()
	if root == "" {
		return "", nil, fmt.Errorf("%s", constraintNoCommitRefusal)
	}
	head := strings.ToLower(gitOut(root, "rev-parse", "HEAD"))
	if !fullGitSHA.MatchString(head) {
		return "", nil, fmt.Errorf("%s", constraintNoCommitRefusal)
	}
	dirty := gitOut(root, "status", "--porcelain") != ""
	return head, &dirty, nil
}

// attestedLinkLines is the receipt: one line per served link the file named,
// "<ref>  governed by EC-<n> rev <r>  <mark words>", in the server's order.
func attestedLinkLines(rows []any, entries []map[string]any) []string {
	named := map[string]bool{}
	for _, entry := range entries {
		requirement, _ := entry["requirement"].(string)
		constraint, _ := entry["constraint"].(string)
		named[attestPairKey(requirement, constraint)] = true
	}
	var lines []string
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		state, _ := row["link_state"].(map[string]any)
		links, _ := state["links"].([]any)
		for _, rawLink := range links {
			link, ok := rawLink.(map[string]any)
			if !ok || !named[attestPairKey(str(row, "ref"), str(link, "constraint"))] {
				continue
			}
			lines = append(lines, joinConstraintParts(str(row, "ref"), "governed by "+constraintRevisionRef(link), linkEvidenceWords(link)))
		}
	}
	return lines
}

// attestPairKey matches a file entry to a served link: the refs upper-cased,
// the requirement's revision suffix dropped (SR-5139-0 names SR-5139).
func attestPairKey(requirement, constraint string) string {
	requirement = strings.ToUpper(strings.TrimSpace(requirement))
	if parts := strings.Split(requirement, "-"); len(parts) == 3 {
		requirement = parts[0] + "-" + parts[1]
	}
	return requirement + " " + strings.ToUpper(strings.TrimSpace(constraint))
}

// linkEvidenceWords is the mark of a served link as a person reads it, the
// same on `constraints link attest`, `constraints review show` and
// `requirements get`; "" when the link carries no evidence (an older server).
func linkEvidenceWords(link map[string]any) string {
	evidence, ok := link["evidence"].(map[string]any)
	if !ok {
		return ""
	}
	switch str(evidence, "mark") {
	case "met_by_test":
		return "Met by test"
	case "attested":
		return attestedWords(evidence)
	case "measured":
		return measuredWords(evidence["measurement"])
	case "no_evidence":
		if str(link, "evidence_kind") == "test" {
			return "No evidence yet: " + criterionStateCounts(evidence)
		}
		return "No evidence yet"
	}
	return orDash(str(evidence, "mark"))
}

// attestedWords: the person first with the date, then the agent as
// `agent <slug> (<confidence>)`, the one rendering of the agent everywhere;
// the agent alone carries its date.
func attestedWords(evidence map[string]any) string {
	person, _ := evidence["person"].(map[string]any)
	agent, _ := evidence["agent"].(map[string]any)
	agentWords := ""
	if agent != nil {
		agentWords = "agent " + orDash(str(agent, "slug")) + " (" + orDash(str(agent, "confidence")) + ")"
	}
	switch {
	case person != nil && agent != nil:
		return "Attested by " + personName(person["by"]) + " on " + linkStateDate(str(person, "at")) + " · " + agentWords
	case person != nil:
		return "Attested by " + personName(person["by"]) + " on " + linkStateDate(str(person, "at"))
	case agent != nil:
		return "Attested by " + agentWords + " on " + linkStateDate(str(agent, "at"))
	}
	return "Attested"
}

// measuredWords is "Measured <value> <unit> against <target>", the unit left
// out when absent; no comparison is computed.
func measuredWords(raw any) string {
	measurement, _ := raw.(map[string]any)
	if measurement == nil {
		return "Measured"
	}
	words := "Measured " + measurementValueText(measurement["value"])
	if unit := str(measurement, "unit"); unit != "" {
		words += " " + unit
	}
	return words + " against " + orDash(str(measurement, "target"))
}

// measurementValueText prints a served number without a float's trailing
// zeros (120, 0.5) and a string as given.
func measurementValueText(value any) string {
	switch v := value.(type) {
	case string:
		return orDash(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case nil:
		return "—"
	}
	return fmt.Sprint(value)
}

// criterionStateCounts counts the pointed criteria by state in the order
// pass, fail, error, skip, inconclusive, unverified, missing ("1 pass, 1
// missing"), or says that no criteria are named.
func criterionStateCounts(evidence map[string]any) string {
	criteria, _ := evidence["criteria"].([]any)
	if len(criteria) == 0 {
		return "no criteria named"
	}
	counts := map[string]int{}
	for _, raw := range criteria {
		criterion, _ := raw.(map[string]any)
		counts[orDash(str(criterion, "state"))]++
	}
	var others []string
	for state := range counts {
		if !contains(linkCriterionStateOrder, state) {
			others = append(others, state)
		}
	}
	sort.Strings(others)
	var parts []string
	for _, state := range append(append([]string{}, linkCriterionStateOrder...), others...) {
		if n := counts[state]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, state))
		}
	}
	return strings.Join(parts, ", ")
}

// constraintAttestRoot is the connected repository's root: the parent of the
// workspace's .modernpath (the main checkout's for a linked git worktree), found
// without loading the workspace; "" when the command runs outside one.
func constraintAttestRoot() string {
	dir, err := config.BindingDir()
	if err != nil || dir == "" {
		return ""
	}
	root := filepath.Dir(dir)
	if worktree := sameRepositoryCheckout(root); worktree != "" {
		return worktree
	}
	return root
}

// sameRepositoryCheckout is the top of the current directory's checkout when it
// shares root's git common directory, as a linked worktree of the workspace's
// repository does (SR-5193 8fa816f1), and "" otherwise: another repository
// nested in the workspace never supplies the commit.
func sameRepositoryCheckout(root string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	top := gitOut(cwd, "rev-parse", "--show-toplevel")
	here := gitOut(cwd, "rev-parse", "--path-format=absolute", "--git-common-dir")
	there := gitOut(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if top == "" || here == "" || !sameGitPath(here, there) {
		return ""
	}
	return top
}

func sameGitPath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}
