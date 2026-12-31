package cmd

import (
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// Epic 554 (SR-5141): the constraint review of an Epic plan and the link
// states of its requirements. `constraints review record` records the agent's
// judgement of the plan's requirements against the System's Active Engineering
// Constraints (proposed links and gaps; no trace is written); `constraints
// review show` reads the latest review with each requirement's link state;
// `constraints link approve` is the person's approval of a requirement's
// links, with a USER: reason, the one writer of governed_by traces. The file
// and the reason are checked before the workspace loads, as the other
// constraints writes do; the server's refusal is printed as one line.

var (
	constraintEvidenceKinds = []string{"test", "attestation", "measurement"}
	// constraintReviewRefPattern is a requirement's display ref with an
	// optional revision, which the server resolves: SR-5139, SR-5139-0, UR-956.
	constraintReviewRefPattern = regexp.MustCompile(`^(?i)(UR|SR)-[1-9][0-9]*(-[0-9]+)?$`)
)

const constraintReviewFileHelp = `The file is a JSON object {"requirements":[{"ref":"SR-5139","proposals":[{"constraint":"EC-7",
"reason":"...","evidence_kind":"test"}],"judged":["EC-7","EC-9"]}],"gaps":[{"constraint":"EC-12",
"note":"..."}]}: for each requirement of the plan its ref (UR-<n>, SR-<n>, with or without
the revision, or a UUID), the links it proposes, each with the constraint's ref, a reason
and the evidence kind test, attestation or measurement, and the constraints it judged;
the gaps are Active constraints relevant to the plan that no requirement carries. Any
other key, actor among them, is refused locally; --agent names the agent that ran the
review. Use ` + "`--file -`" + ` to read the object from standard input.`

const constraintLinkFileHelp = `The file is a JSON object {"requirements":[{"ref":"SR-5139","links":[{"constraint":"EC-7",
"evidence_kind":"test","criteria":["<criterion uuid>"]}]}]}: for each requirement the links
the person confirms, each with the constraint's ref, the evidence kind test, attestation
or measurement, and the criteria the evidence will cover (optional). An empty links list
approves an empty state and retires the requirement's governed_by traces. The reason is
the --reason flag, never a key of the file; any other key is refused locally. Use
` + "`--file -`" + ` to read the object from standard input.`

const constraintRequirementFlagHelp = "one requirement of the plan instead of the Epic: its display ref (UR-<number> or SR-<number>, with or without the revision); the file then holds that one entry"

// newConstraintReviewCommand is `constraints review` with record and show.
func newConstraintReviewCommand(load func() (*cliEnv, error)) *cobra.Command {
	review := &cobra.Command{Use: "review", Short: "Record and show the constraint review of an Epic plan",
		Long: epicDraftHelp + `

A constraint review is the agent's judgement of an Epic plan's requirements against
the System's Active Engineering Constraints: for each requirement the links it proposes
(constraint, reason, evidence kind) and the constraints it judged, and the gaps. It is
recorded after the plan save and before the independent review, writes no trace, and
supersedes the Epic's earlier unapproved review. A requirement's link state is Never
reviewed, Review proposed, Approved on <date> by <person>, or Outdated with its cause
(text changed, EC-<n> accepted or EC-<n> revised since approval); the person approves it
with 'constraints link approve'. While the System has an Active constraint, the
plan-ready gate holds an Epic in planning whose requirement has no approved and current
link state (blocker constraint_review).`}

	record := &cobra.Command{Use: "record <epic-id>", Short: "Record a constraint review of the Epic's plan from a JSON file", Args: cobra.ExactArgs(1),
		Long: `Record the constraint review of the plan of Epic <epic-id> from a JSON object using
--file or --file - for stdin; with --requirement <ref> the review covers that one
requirement of the plan and the file holds its one entry.
` + constraintReviewFileHelp + `
The server resolves the refs and refuses epic_not_proposed, requirement_outside_plan,
constraint_not_active, invalid_evidence_kind, review_too_large (more than 200
requirements or 5,000 judged pairs), no_active_constraints and, for a requirement an
Epic in progress or in review owns, requirement_owned. Prints
"Epic <id> · constraint review recorded · <n> requirements · <n> proposals · <n> gaps · <n> await approval",
or the review as served with --json.`,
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
			if err := validateConstraintReviewFile(payload, ref); err != nil {
				return err
			}
			constraintActor(cmd, payload)
			env, err := loadConstraintReviewEnv(load)
			if err != nil {
				return err
			}
			data, err := constraintReviewRequest(env, "constraints review record", "POST", constraintReviewPath(env, epicID, ref), payload)
			if err != nil {
				return err
			}
			reviewRecord, ok := data["review"].(map[string]any)
			if !ok {
				return fmt.Errorf("constraint review response is missing its review")
			}
			if machine, _ := cmd.Flags().GetBool("json"); machine {
				return writeCommandJSON(cmd, reviewRecord)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s · constraint review recorded · %s\n", constraintReviewScopeLabel(epicID, ref), constraintReviewCounts(reviewRecord["counts"]))
			return err
		}}
	record.Flags().String("file", "", "constraint review JSON file, or - for stdin (required)")
	_ = record.MarkFlagRequired("file")
	record.Flags().String("requirement", "", constraintRequirementFlagHelp)
	addConstraintWriteFlags(record)
	review.AddCommand(record)

	show := &cobra.Command{Use: "show <epic-id>", Short: "Show the latest constraint review of the Epic and each requirement's link state", Args: cobra.ExactArgs(1),
		Long: `Read the latest constraint review of Epic <epic-id> with the current link state of each
requirement of its plan, in plan order. --filter-requirement <ref> selects one row
within the Epic and retains Epic-wide totals and gaps. It requires server support
for Epic review filtering. --requirement <ref> reads the standalone review instead.
The flags cannot be combined.
Prints the review's time and author (or "no constraint review"), then one line per
requirement: "<ref>  Never reviewed", "<ref>  Review proposed  <n> proposals",
"<ref>  Approved on <date> by <person>  <n> links" or "<ref>  Outdated  <causes>  <n> links",
then the gaps as "EC-<n> rev <r>  <note>" and the counts with the number of Active
constraints. --json prints the answer as served: review, link_states and
active_constraints and rulebooks.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			epicID, ref, err := constraintReviewScope(cmd, args[0])
			if err != nil {
				return err
			}
			filter, _ := cmd.Flags().GetString("filter-requirement")
			filter = strings.ToUpper(strings.TrimSpace(filter))
			if cmd.Flags().Changed("filter-requirement") {
				if ref != "" {
					return fmt.Errorf("--filter-requirement and --requirement cannot be combined")
				}
				if !constraintReviewRefPattern.MatchString(filter) || strings.Count(filter, "-") != 1 {
					return fmt.Errorf("--filter-requirement must be UR-<number> or SR-<number> without a revision")
				}
			}
			env, err := loadConstraintReviewEnv(load)
			if err != nil {
				return err
			}
			path := constraintReviewPath(env, epicID, ref)
			if filter != "" {
				path += "?requirement=" + url.QueryEscape(filter)
			}
			data, err := constraintReviewRequest(env, "constraints review show", "GET", path, nil)
			if err != nil {
				return err
			}
			if filter != "" && !constraintReviewMatchesFilter(data, filter) {
				return fmt.Errorf("server returned a mismatched review for --filter-requirement %s. Upgrade the server if it does not support Epic review filtering", filter)
			}
			if machine, _ := cmd.Flags().GetBool("json"); machine {
				return writeCommandJSON(cmd, data)
			}
			renderConstraintReview(cmd.OutOrStdout(), constraintReviewScopeLabel(epicID, ref), data)
			return nil
		}}
	show.Flags().String("requirement", "", "Read a standalone requirement review by ref")
	show.Flags().String("filter-requirement", "", "Show one requirement within the Epic review (UR-<number> or SR-<number>)")
	show.Flags().Bool("json", false, "Emit JSON")
	review.AddCommand(show)
	return review
}

// SR-5326: an older server can ignore the filter and return a full Epic review.
func constraintReviewMatchesFilter(data map[string]any, filter string) bool {
	rows, _ := data["link_states"].([]any)
	if len(rows) != 1 {
		return false
	}
	row, _ := rows[0].(map[string]any)
	id := str(row, "id")
	if str(row, "ref") != filter || id == "" {
		return false
	}
	if data["review"] == nil {
		return true
	}
	review, _ := data["review"].(map[string]any)
	requirements, ok := review["requirements"].([]any)
	if !ok {
		return false
	}
	// The selected member may have joined the plan since the review was recorded.
	for _, raw := range requirements {
		requirement, _ := raw.(map[string]any)
		if str(requirement, "id") != id {
			return false
		}
	}
	return true
}

// newConstraintLinkCommand is `constraints link` with approve and attest.
func newConstraintLinkCommand(load func() (*cliEnv, error)) *cobra.Command {
	link := &cobra.Command{Use: "link", Short: "Approve the link states of an Epic plan's requirements with the person's USER: reason, and record the evidence behind a link",
		Long: `A requirement's links are the Engineering Constraints it is held to, each at the
constraint's current revision with an evidence kind. Only a person approves them, with a
USER: reason; the approval writes the governed_by traces from the requirement to the
constraints' revisions and retires the links left out. The evidence behind an approved link
(Epic 557) is an attestation by a person or by an agent, or a measurement, recorded with
'attest' as audit events on the link's trace; its mark, Met by test, Attested, Measured or
No evidence yet, is derived on read and nothing gates on it.`}

	approve := &cobra.Command{Use: "approve <epic-id>", Short: "Approve each requirement's link state from a JSON file", Args: cobra.ExactArgs(1),
		Long: `Approve the link states of the requirements of Epic <epic-id> from a JSON object using
--file or --file - for stdin, in one write; with --requirement <ref> the one requirement
of the plan, whose entry the file holds.
` + constraintLinkFileHelp + `
The decision is the person's: pass it as --reason "USER:<date>: ..."; the command refuses
locally with '` + constraintReasonRefusal + `' when the flag is
missing, blank or does not start with USER:, and the server refuses the same as
human_decision_required. The server also refuses constraint_not_active,
criterion_outside_requirement, invalid_evidence_kind, requirement_outside_plan and,
for a requirement an Epic in progress or in review owns, requirement_owned. Prints one
line per requirement, "<ref>  Approved on <date> by <person>  <n> links", or the
approved rows as served with --json.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			epicID, ref, err := constraintReviewScope(cmd, args[0])
			if err != nil {
				return err
			}
			reason, err := constraintUserReason(cmd)
			if err != nil {
				return err
			}
			path, _ := cmd.Flags().GetString("file")
			payload, err := readObjectInput(cmd, path)
			if err != nil {
				return err
			}
			if err := validateConstraintLinkFile(payload, ref); err != nil {
				return err
			}
			payload["reason"] = reason
			constraintActor(cmd, payload)
			env, err := loadConstraintReviewEnv(load)
			if err != nil {
				return err
			}
			data, err := constraintReviewRequest(env, "constraints link approve", "POST", constraintReviewPath(env, epicID, ref)+"/approve", payload)
			if err != nil {
				return err
			}
			rows, ok := data["requirements"].([]any)
			if !ok {
				return fmt.Errorf("link approval response is missing its requirements")
			}
			if machine, _ := cmd.Flags().GetBool("json"); machine {
				return writeCommandJSON(cmd, rows)
			}
			for _, raw := range rows {
				row, ok := raw.(map[string]any)
				if !ok {
					return fmt.Errorf("link approval response holds a row that is not an object")
				}
				fmt.Fprintln(cmd.OutOrStdout(), linkStateLine(row))
			}
			return nil
		}}
	approve.Flags().String("file", "", "link approval JSON file, or - for stdin (required)")
	_ = approve.MarkFlagRequired("file")
	approve.Flags().String("reason", "", `the person's decision, beginning "USER:" (required)`)
	approve.Flags().String("requirement", "", constraintRequirementFlagHelp)
	addConstraintWriteFlags(approve)
	link.AddCommand(approve, newConstraintLinkAttestCommand(load))
	return link
}

// constraintUserReason is the one USER: check of accept, deactivate and link
// approve: the flag must begin USER: and say something after it.
func constraintUserReason(cmd *cobra.Command) (string, error) {
	reason, _ := cmd.Flags().GetString("reason")
	if !strings.HasPrefix(reason, "USER:") || strings.TrimSpace(strings.TrimPrefix(reason, "USER:")) == "" {
		return "", fmt.Errorf("%s", constraintReasonRefusal)
	}
	return reason, nil
}

// constraintReviewScope checks the Epic id and the optional --requirement ref
// before anything is read.
func constraintReviewScope(cmd *cobra.Command, rawEpic string) (int64, string, error) {
	epicID, err := strconv.ParseInt(rawEpic, 10, 64)
	if err != nil || epicID <= 0 {
		return 0, "", fmt.Errorf("Epic ID must be a positive integer")
	}
	ref, _ := cmd.Flags().GetString("requirement")
	if cmd.Flags().Changed("requirement") && !constraintReviewRefPattern.MatchString(ref) {
		return 0, "", fmt.Errorf("--requirement must be UR-<number> or SR-<number>, with or without the revision, got %q", ref)
	}
	return epicID, ref, nil
}

func loadConstraintReviewEnv(load func() (*cliEnv, error)) (*cliEnv, error) {
	env, err := load()
	if err != nil {
		return nil, err
	}
	if env.SystemID <= 0 {
		return nil, fmt.Errorf("constraints commands require a bound System")
	}
	return env, nil
}

// constraintReviewPath is the Epic's constraint-review route, or the one
// requirement's when --requirement names it (user or system by its prefix).
func constraintReviewPath(env *cliEnv, epicID int64, ref string) string {
	if ref == "" {
		return fmt.Sprintf("/api/v1/systems/%d/epics/%d/constraint-review", env.SystemID, epicID)
	}
	kind := "system"
	if strings.HasPrefix(strings.ToUpper(ref), "UR-") {
		kind = "user"
	}
	return fmt.Sprintf("/api/v1/systems/%d/requirements/%s/%s/constraint-review", env.SystemID, kind, url.PathEscape(ref))
}

func constraintReviewScopeLabel(epicID int64, ref string) string {
	if ref != "" {
		return ref
	}
	return fmt.Sprintf("Epic %d", epicID)
}

// validateConstraintReviewFile is the file shape of `constraints review
// record`: requirements, each with a ref, proposals and judged lists, and
// optional gaps; nothing else.
func validateConstraintReviewFile(payload map[string]any, ref string) error {
	for key := range payload {
		if key != "requirements" && key != "gaps" {
			return fmt.Errorf("unsupported constraint review field %q", key)
		}
	}
	requirements, ok := payload["requirements"].([]any)
	if !ok {
		return fmt.Errorf("constraint review file requires a %q list", "requirements")
	}
	if ref != "" && len(requirements) != 1 {
		return fmt.Errorf("--requirement %s takes a file with exactly one requirements entry, got %d", ref, len(requirements))
	}
	for i, raw := range requirements {
		entry, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("requirements[%d] must be an object", i)
		}
		if text, _ := entry["ref"].(string); strings.TrimSpace(text) == "" {
			return fmt.Errorf("requirements[%d] requires a non-empty %q", i, "ref")
		}
		proposals, err := optionalList(entry, "proposals", fmt.Sprintf("requirements[%d]", i))
		if err != nil {
			return err
		}
		for j, rawProposal := range proposals {
			proposal, ok := rawProposal.(map[string]any)
			if !ok {
				return fmt.Errorf("requirements[%d].proposals[%d] must be an object", i, j)
			}
			where := fmt.Sprintf("requirements[%d].proposals[%d]", i, j)
			for _, key := range []string{"constraint", "reason"} {
				if text, _ := proposal[key].(string); strings.TrimSpace(text) == "" {
					return fmt.Errorf("%s requires a non-empty %q", where, key)
				}
			}
			if err := validateEvidenceKind(proposal, where); err != nil {
				return err
			}
		}
		judged, err := optionalList(entry, "judged", fmt.Sprintf("requirements[%d]", i))
		if err != nil {
			return err
		}
		for j, raw := range judged {
			if text, _ := raw.(string); strings.TrimSpace(text) == "" {
				return fmt.Errorf("requirements[%d].judged[%d] must be a constraint ref", i, j)
			}
		}
	}
	gaps, err := optionalList(payload, "gaps", "constraint review file")
	if err != nil {
		return err
	}
	for i, raw := range gaps {
		gap, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("gaps[%d] must be an object", i)
		}
		if text, _ := gap["constraint"].(string); strings.TrimSpace(text) == "" {
			return fmt.Errorf("gaps[%d] requires a non-empty %q", i, "constraint")
		}
		if note, present := gap["note"]; present {
			if _, ok := note.(string); !ok {
				return fmt.Errorf("gaps[%d] %q must be a string", i, "note")
			}
		}
	}
	return nil
}

// validateConstraintLinkFile is the file shape of `constraints link approve`:
// requirements, each with a ref and a links list (constraint, evidence_kind,
// optional criteria); the reason comes from the flag, nothing else is sent.
func validateConstraintLinkFile(payload map[string]any, ref string) error {
	for key := range payload {
		if key != "requirements" {
			return fmt.Errorf("unsupported link approval field %q", key)
		}
	}
	requirements, ok := payload["requirements"].([]any)
	if !ok {
		return fmt.Errorf("link approval file requires a %q list", "requirements")
	}
	if ref != "" && len(requirements) != 1 {
		return fmt.Errorf("--requirement %s takes a file with exactly one requirements entry, got %d", ref, len(requirements))
	}
	for i, raw := range requirements {
		entry, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("requirements[%d] must be an object", i)
		}
		if text, _ := entry["ref"].(string); strings.TrimSpace(text) == "" {
			return fmt.Errorf("requirements[%d] requires a non-empty %q", i, "ref")
		}
		links, ok := entry["links"].([]any)
		if !ok {
			return fmt.Errorf("requirements[%d] requires a %q list (empty to approve no link)", i, "links")
		}
		for j, rawLink := range links {
			link, ok := rawLink.(map[string]any)
			if !ok {
				return fmt.Errorf("requirements[%d].links[%d] must be an object", i, j)
			}
			where := fmt.Sprintf("requirements[%d].links[%d]", i, j)
			if text, _ := link["constraint"].(string); strings.TrimSpace(text) == "" {
				return fmt.Errorf("%s requires a non-empty %q", where, "constraint")
			}
			if err := validateEvidenceKind(link, where); err != nil {
				return err
			}
			if criteria, present := link["criteria"]; present {
				if _, ok := criteria.([]any); !ok {
					return fmt.Errorf("%s %q must be a list of criterion ids", where, "criteria")
				}
			}
		}
	}
	return nil
}

func validateEvidenceKind(entry map[string]any, where string) error {
	kind, _ := entry["evidence_kind"].(string)
	if kind == "" {
		return fmt.Errorf("%s requires an %q", where, "evidence_kind")
	}
	if !contains(constraintEvidenceKinds, kind) {
		return fmt.Errorf("%s evidence_kind must be %s, got %q", where, "test, attestation or measurement", kind)
	}
	return nil
}

// optionalList reads a key that must be a list when present.
func optionalList(entry map[string]any, key, where string) ([]any, error) {
	raw, present := entry[key]
	if !present {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s %q must be a list", where, key)
	}
	return list, nil
}

// constraintReviewRequest sends one request and returns the data object of a
// 2xx answer; a refusal reads `<what> (server <status>): <reason>`.
func constraintReviewRequest(env *cliEnv, what, method, path string, payload any) (map[string]any, error) {
	var (
		status int
		body   map[string]any
		err    error
	)
	if method == "GET" {
		status, body, err = env.get(path)
	} else {
		status, body, err = env.write(method, path, payload)
	}
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, serverRefusal(what, status, body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("constraint review response is missing its data")
	}
	return data, nil
}

// renderConstraintReview is the text form of `constraints review show`.
func renderConstraintReview(w io.Writer, scope string, data map[string]any) {
	if reviewRecord, ok := data["review"].(map[string]any); ok {
		fmt.Fprintf(w, "%s · constraint review recorded %s by %s\n", scope, orDash(str(reviewRecord, "recorded_at")), personName(reviewRecord["recorded_by"]))
	} else {
		fmt.Fprintf(w, "%s · no constraint review\n", scope)
	}
	rows, _ := data["link_states"].([]any)
	for _, raw := range rows {
		if row, ok := raw.(map[string]any); ok {
			fmt.Fprintln(w, linkStateLine(row))
			for _, line := range linkEvidenceLines(row) {
				fmt.Fprintln(w, "  "+line)
			}
		}
	}
	reviewRecord, _ := data["review"].(map[string]any)
	if gaps, _ := reviewRecord["gaps"].([]any); len(gaps) > 0 {
		fmt.Fprintln(w, "gaps:")
		for _, raw := range gaps {
			gap, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			fmt.Fprintf(w, "  %s\n", joinConstraintParts(constraintRevisionRef(gap), str(gap, "note")))
		}
	}
	if names, ok := data["rulebooks"].(map[string]any); ok && len(names) > 0 {
		refs := make([]string, 0, len(names))
		for ref := range names {
			refs = append(refs, ref)
		}
		sort.Strings(refs)
		fmt.Fprintln(w, "Rulebooks:")
		for _, ref := range refs {
			fmt.Fprintf(w, "  %s  %s\n", ref, str(names, ref))
		}
	}
	if reviewRecord != nil {
		if strings.HasPrefix(scope, "Epic ") {
			fmt.Fprint(w, "Epic totals: ")
		}
		active := ""
		if n, ok := numberAsInt(data["active_constraints"]); ok {
			active = " · " + pluralCount(int(n), "active constraint", "active constraints")
		}
		fmt.Fprintf(w, "%s%s\n", constraintReviewCounts(reviewRecord["counts"]), active)
	}
}

// constraintReviewCounts is "<n> requirements · <n> proposals · <n> gaps · <n> await approval".
func constraintReviewCounts(raw any) string {
	counts, _ := raw.(map[string]any)
	n := func(key string) int {
		value, _ := numberAsInt(counts[key])
		return int(value)
	}
	awaiting := n("awaiting_approval")
	await := fmt.Sprintf("%d await approval", awaiting)
	if awaiting == 1 {
		await = "1 awaits approval"
	}
	return strings.Join([]string{
		pluralCount(n("requirements"), "requirement", "requirements"),
		pluralCount(n("proposals"), "proposal", "proposals"),
		pluralCount(n("gaps"), "gap", "gaps"),
		await,
	}, " · ")
}

func pluralCount(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// linkStateLine is one requirement's row: "<ref>  <state>  [<causes>]  [<n> links]  [<n> proposals]".
func linkStateLine(row map[string]any) string {
	state, _ := row["link_state"].(map[string]any)
	parts := []string{str(row, "ref"), linkStateWords(state)}
	if causes := linkStateCauseWords(state["causes"]); causes != "" {
		parts = append(parts, causes)
	}
	links, _ := state["links"].([]any)
	proposals, _ := state["proposals"].([]any)
	switch str(state, "state") {
	case "approved", "outdated":
		parts = append(parts, pluralCount(len(links), "link", "links"))
	}
	if len(proposals) > 0 {
		parts = append(parts, pluralCount(len(proposals), "proposal", "proposals"))
	}
	return strings.Join(parts, "  ")
}

// linkStateWords is the state as a person reads it: Never reviewed, Review
// proposed, Approved on <date> by <person>, Outdated.
func linkStateWords(state map[string]any) string {
	switch str(state, "state") {
	case "never_run":
		return "Never reviewed"
	case "proposed":
		return "Review proposed"
	case "approved":
		return "Approved on " + linkStateDate(str(state, "approved_at")) + " by " + personName(state["approved_by"])
	case "outdated":
		return "Outdated"
	case "":
		return "—"
	}
	return str(state, "state")
}

func linkStateDate(at string) string {
	if len(at) >= 10 {
		return at[:10]
	}
	return orDash(at)
}

// linkStateCauseWords turns the served causes into the face's words.
func linkStateCauseWords(raw any) string {
	causes, _ := raw.([]any)
	words := make([]string, 0, len(causes))
	for _, cause := range causes {
		code, _ := cause.(string)
		switch {
		case code == "text_changed":
			words = append(words, "text changed since approval")
		case strings.HasPrefix(code, "constraint_accepted:"):
			words = append(words, strings.TrimPrefix(code, "constraint_accepted:")+" accepted since approval")
		case strings.HasPrefix(code, "constraint_revised:"):
			words = append(words, strings.TrimPrefix(code, "constraint_revised:")+" revised since approval")
		case code != "":
			words = append(words, code)
		}
	}
	return strings.Join(words, ", ")
}

// linkEvidenceLines are the indented lines `constraints review show` prints
// under an approved or outdated requirement, one per link:
// "EC-7 rev 2  <kind>  <mark words>" (Epic 557; no mark on an older server).
func linkEvidenceLines(row map[string]any) []string {
	state, _ := row["link_state"].(map[string]any)
	switch str(state, "state") {
	case "approved", "outdated":
	default:
		return nil
	}
	links, _ := state["links"].([]any)
	lines := make([]string, 0, len(links))
	for _, raw := range links {
		link, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		lines = append(lines, joinConstraintParts(constraintRevisionRef(link), orDash(str(link, "evidence_kind")), linkEvidenceWords(link)))
	}
	return lines
}

// linkStateSummary is the one-line form `requirements get` prints for
// link_state: the state words, the causes, each link as
// "governed by EC-7 rev 2 (test · <mark words>)" (Epic 557; "(test)" when the
// server sent no evidence) and the number of new proposals.
func linkStateSummary(raw any) string {
	state, ok := raw.(map[string]any)
	if !ok {
		return "—"
	}
	parts := []string{linkStateWords(state)}
	if causes := linkStateCauseWords(state["causes"]); causes != "" {
		parts = append(parts, causes)
	}
	links, _ := state["links"].([]any)
	for _, raw := range links {
		link, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		kind := orDash(str(link, "evidence_kind"))
		if mark := linkEvidenceWords(link); mark != "" {
			kind += " · " + mark
		}
		parts = append(parts, fmt.Sprintf("governed by %s (%s)", constraintRevisionRef(link), kind))
	}
	if proposals, _ := state["proposals"].([]any); len(proposals) > 0 {
		parts = append(parts, pluralCount(len(proposals), "proposal", "proposals"))
	}
	return strings.Join(parts, " · ")
}

// constraintRevisionRef is "EC-7 rev 2" for a served {constraint, revision}.
func constraintRevisionRef(entry map[string]any) string {
	return orDash(str(entry, "constraint")) + " rev " + constraintNumberText(entry["revision"])
}
