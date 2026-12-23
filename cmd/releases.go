package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func init() {
	rootCmd.AddCommand(newReleasesCommand(cliEnvLoad))
	// Keep only the two supported legacy entry points, not the retired factory machinery.
	factory := &cobra.Command{Use: "factory", Short: "Compatibility commands; use releases instead"}
	release := &cobra.Command{Use: "release", Short: "Compatibility release commands"}
	release.AddCommand(newReleaseActivate(cliEnvLoad))
	factory.AddCommand(release, newReleasePin(cliEnvLoad))
	rootCmd.AddCommand(factory)
}

func newReleasesCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "releases", Short: "Read delivery releases, activate them, move requirement membership, and record a person's reference revision choice"}
	root.AddCommand(newReleaseList(load), newReleaseActivate(load), newReleasePin(load), newReleaseRequirementMove(load), newReleaseMembers(load), newReleaseSetReferenceRevision(load))
	return root
}

func releaseList(env *cliEnv) ([]any, error) {
	status, body, err := env.get(fmt.Sprintf("/api/compliance/releases?system_id=%d", env.SystemID))
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, releaseFailure(status, body)
	}
	data, _ := body["data"].(map[string]any)
	items, ok := data["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("release list is missing its items")
	}
	for _, raw := range items {
		row, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid release row")
		}
		sid, valid := numberAsInt(row["system_id"])
		id, idOK := numberAsInt(row["id"])
		if !valid || sid != int64(env.SystemID) || !idOK || id <= 0 {
			return nil, fmt.Errorf("release row has no identity or belongs to a different System")
		}
	}
	return items, nil
}

func newReleaseList(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "list", Short: "List releases in the bound System", Args: cobra.NoArgs}
	c.Flags().Bool("json", false, "Emit JSON")
	c.RunE = func(c *cobra.Command, _ []string) error {
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("releases require a bound System")
		}
		items, err := releaseList(env)
		if err != nil {
			return err
		}
		return writeRecord(c, map[string]any{"items": items})
	}
	return c
}

func newReleaseActivate(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "activate <id|slug>", Short: "Make a delivery release active with your compliance PIN", Args: cobra.ExactArgs(1),
		Long: "Activate or reactivate a release in the bound System. Use --pin-stdin for secret-store input; otherwise the terminal prompts without echo. --close-current consents to closing the active incumbent read from this System. Unfinished work must be handled through the release close flow first: a refusal names each release to close and each Initiative whose decisions would go on, with its INIT-<n> and how many. For an active in-place Modernization Release it also lists the dropped requirements that its close sets obsolete, at most 50, and how many more. Creation stays planned. No retired process-store gate is written."}
	c.Flags().String("by", "auto", "Select by auto, id, or exact slug; disambiguate numeric slugs explicitly")
	c.Flags().Bool("pin-stdin", false, "Read PIN from stdin instead of a hidden terminal prompt")
	c.Flags().Bool("close-current", false, "Explicitly consent to closing the current active delivery release")
	c.Flags().String("reason", "", "Optional activation reason")
	c.Flags().Bool("json", false, "Emit JSON")
	c.RunE = func(c *cobra.Command, args []string) error {
		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("activation requires a bound System")
		}
		items, err := releaseList(env)
		if err != nil {
			return err
		}
		requested := args[0]
		id, numericErr := strconv.ParseInt(requested, 10, 64)
		by, _ := c.Flags().GetString("by")
		if by != "auto" && by != "id" && by != "slug" {
			return fmt.Errorf("--by must be auto, id, or slug")
		}
		if by == "id" && (numericErr != nil || id <= 0) {
			return fmt.Errorf("--by id requires a positive release ID")
		}
		var target map[string]any
		var incumbent map[string]any
		for _, raw := range items {
			row := raw.(map[string]any)
			rid, _ := numberAsInt(row["id"])
			idMatch := by != "slug" && numericErr == nil && id > 0 && rid == id
			slugMatch := by != "id" && row["slug"] == requested
			if idMatch || slugMatch {
				if target != nil {
					return fmt.Errorf("ambiguous release; use --by id or --by slug to select explicitly")
				}
				target = row
			}
			if row["status"] == "active" && row["is_base"] != true {
				if incumbent != nil {
					return fmt.Errorf("multiple active delivery releases; resolve this before activation")
				}
				incumbent = row
			}
		}
		if target == nil {
			return fmt.Errorf("release not found in the bound System")
		}
		if target["is_base"] == true {
			return fmt.Errorf("Base cannot be activated")
		}
		id, _ = numberAsInt(target["id"])
		consent, _ := c.Flags().GetBool("close-current")
		payload := map[string]any{"system_id": env.SystemID, "close_current": false}
		if incumbent != nil && incumbent["id"] != target["id"] {
			if !consent {
				return fmt.Errorf("another release is active; use --close-current only if you consent to closing it")
			}
			payload["close_current"] = true
			payload["expected_current_release_id"] = incumbent["id"]
		}
		pin, err := readReleasePIN(c, false)
		if err != nil {
			return err
		}
		reason, _ := c.Flags().GetString("reason")
		payload["pin"] = pin
		payload["reason"] = strings.TrimSpace(reason)
		status, body, err := env.write("POST", fmt.Sprintf("/api/compliance/releases/%d/activate", id), payload)
		if err != nil {
			return fmt.Errorf("activation request failed: %s", strings.ReplaceAll(err.Error(), pin, "[redacted]"))
		}
		if status != 200 {
			return releaseFailure(status, body)
		}
		data, _ := body["data"].(map[string]any)
		row, _ := data["release"].(map[string]any)
		rid, ok := numberAsInt(row["id"])
		sid, scoped := numberAsInt(row["system_id"])
		if !ok || rid != id || !scoped || sid != int64(env.SystemID) || row["status"] != "active" {
			return fmt.Errorf("activation receipt names a different release/System or is not active")
		}
		return writeRecord(c, map[string]any{"release": selectKeys(row, []string{"id", "name", "slug", "status", "system_id"})})
	}
	return c
}

func newReleasePin(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "pin", Short: "Manage your compliance PIN"}
	for _, action := range []string{"status", "set"} {
		action := action
		c := &cobra.Command{Use: action, Args: cobra.NoArgs, Short: action + " your compliance PIN"}
		c.Flags().Bool("json", false, "Emit JSON")
		if action == "set" {
			c.Flags().Bool("pin-stdin", false, "Read a 4–6 digit PIN from stdin instead of prompting twice")
		}
		c.RunE = func(c *cobra.Command, _ []string) error {
			env, err := load()
			if err != nil {
				return err
			}
			method := "GET"
			var input any
			pin := ""
			if action == "set" {
				pin, err = readReleasePIN(c, true)
				if err != nil {
					return err
				}
				input = map[string]any{"pin": pin}
				method = "POST"
			}
			status, body, err := env.request(method, "/api/compliance/pin", input)
			if err != nil {
				if pin != "" {
					return fmt.Errorf("PIN request failed: %s", strings.ReplaceAll(err.Error(), pin, "[redacted]"))
				}
				return err
			}
			if status < 200 || status >= 300 {
				return releaseFailure(status, body)
			}
			data, _ := body["data"].(map[string]any)
			has, ok := data["has_pin"].(bool)
			if !ok || (action == "set" && !has) {
				return fmt.Errorf("invalid PIN status receipt")
			}
			return writeRecord(c, map[string]any{"has_pin": has})
		}
		root.AddCommand(c)
	}
	return root
}

func readReleasePIN(c *cobra.Command, confirm bool) (pin string, err error) {
	fromStdin, _ := c.Flags().GetBool("pin-stdin")
	if fromStdin {
		b, err := io.ReadAll(io.LimitReader(c.InOrStdin(), 64))
		if err != nil {
			return "", fmt.Errorf("cannot read PIN")
		}
		pin = strings.TrimSpace(string(b))
	} else {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return "", fmt.Errorf("PIN requires a terminal or --pin-stdin")
		}
		// Disable terminal echo before displaying either prompt, including when
		// input arrives immediately. Terminal handles editing and cancellation.
		fd := int(os.Stdin.Fd())
		state, rawErr := term.MakeRaw(fd)
		if rawErr != nil {
			return "", fmt.Errorf("cannot read PIN")
		}
		defer func() {
			if restoreErr := term.Restore(fd, state); restoreErr != nil {
				pin, err = "", fmt.Errorf("cannot restore terminal")
			}
		}()
		terminal := term.NewTerminal(struct {
			io.Reader
			io.Writer
		}{os.Stdin, c.ErrOrStderr()}, "")
		pin, err = terminal.ReadPassword("Compliance PIN: ")
		if err != nil {
			return "", fmt.Errorf("cannot read PIN")
		}
		if confirm {
			confirmation, err := terminal.ReadPassword("Confirm PIN: ")
			if err != nil || confirmation != pin {
				return "", fmt.Errorf("PINs do not match")
			}
		}
	}
	if len(pin) < 4 || len(pin) > 6 || strings.IndexFunc(pin, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return "", fmt.Errorf("PIN must be 4–6 digits")
	}
	return pin, nil
}

// Never render arbitrary response/error bodies from an endpoint that receives a secret.
func releaseFailure(status int, body map[string]any) error {
	code, _ := body["error"].(string)
	switch code {
	case "incumbent_has_unfinished_work":
		return errors.New(withBindingHint(status, body, fmt.Sprintf("release operation refused (HTTP %d): %s", status, code)+unfinishedReleases(body)))
	case "pin_required", "pin_not_set", "invalid_pin", "pin_locked", "locked", "release_open", "incumbent_changed", "not_found", "system_not_found", "forbidden", "base_release", "invalid_close_current", "invalid_incumbent", "invalid_reason":
		return errors.New(withBindingHint(status, body, fmt.Sprintf("release operation refused (HTTP %d): %s", status, code)))
	}
	return errors.New(withBindingHint(status, body, fmt.Sprintf("release operation refused (HTTP %d)", status)))
}

// unfinishedReleases names, from the named fields only (the activation sends a
// PIN, so its body is never printed), each release the activation must close
// first and, Epic 458 (H1a), each partly done Initiative whose decisions would
// go on: its title, INIT-<n> and count. Epic 530 (E1c): the unfinished-work
// line prints when has_unfinished_work is true or missing (an older server),
// and the dropped requirements the release's close sets obsolete follow it,
// as the server cut them at the close record's list bound, then how many more.
func unfinishedReleases(body map[string]any) string {
	releases, _ := body["open_releases"].([]any)
	var text strings.Builder
	for _, r := range releases {
		release, ok := r.(map[string]any)
		if !ok {
			continue
		}
		if unfinished, known := release["has_unfinished_work"].(bool); unfinished || !known {
			fmt.Fprintf(&text, "\n%s (%s) still has unfinished work or decisions that go on; close it on its close page first.",
				str(release, "name"), str(release, "slug"))
			undelivered, _ := release["undelivered_decisions"].([]any)
			for _, u := range undelivered {
				entry, ok := u.(map[string]any)
				if !ok {
					continue
				}
				count := roadmapCount(entry["decisions"])
				noun := "decisions go"
				if count == 1 {
					noun = "decision goes"
				}
				fmt.Fprintf(&text, "\n  %s (INIT-%v): %d %s on", str(entry, "title"), entry["display_number"], count, noun)
			}
		}
		writeRequirementsToSetObsolete(&text, release)
	}
	return text.String()
}

// writeRequirementsToSetObsolete prints the release's requirements_to_set_obsolete
// (Epic 530): its line, "  <reference> <title>" for each item served, then how
// many more the bounded list leaves out. An empty or missing list prints nothing.
func writeRequirementsToSetObsolete(text *strings.Builder, release map[string]any) {
	list, _ := release["requirements_to_set_obsolete"].(map[string]any)
	items, _ := list["items"].([]any)
	count := roadmapCount(list["count"])
	if count == 0 && len(items) == 0 {
		return
	}
	fmt.Fprintf(text, "\n%s (%s) still has dropped requirements to set obsolete; close it on its close page first.",
		str(release, "name"), str(release, "slug"))
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		fmt.Fprintf(text, "\n  %s %s", str(item, "display_ref"), str(item, "title"))
	}
	switch more := count - len(items); {
	case more == 1:
		text.WriteString("\n  1 more dropped requirement is not shown here.")
	case more > 1:
		fmt.Fprintf(text, "\n  %d more dropped requirements are not shown here.", more)
	}
}

// Epic 572: modernpath releases set-reference-revision records the signed-in
// person's choice of a Modernization Release's reference revision, on their
// word, through PUT /api/compliance/releases/<id>/reference-revision/decision.
// The command checks its flags, the agent name, the USER: source and a
// --legacy-checkout, and gives the commit in full (criterion a06661ee); it
// prints what the server answers (criterion 600d688e). Every other rule is the
// server's.

const releaseSetReferenceRevisionHelp = `Record, on their word, the signed-in person's choice of a Modernization
Release's reference revision, as a person makes it with Choose on the Release
page's Modernization tab. It records only the choice of
the person signed in to modernpath: the event that records it names that
person, and the Release page then reads "Chosen by <their name> on <day>", as
for a choice made there. Run it from a folder bound to the Release's System.

An agent runs it only on that person's explicit word, with the person's own
words as --words and in the USER: source (--reason "USER:<date>: <their
words>"), never from a template. It runs it first with --dry-run, whose output
it shows the person: the Release, the commit, who chose it, what a change of
a set revision does (in place the open Releases that move with it, by name,
the replay tests that stop counting and what they need, the lower levels
accepted by name and the Epics with a recorded merge commit; onto a new system
the replay tests that stop and start counting and what those that stop need,
whether the new commit is in the analysed history and the lower levels
accepted by name), on a first setting in place the other open in-place
Releases it sets too, the commit's legacy test results, that the revision can
be changed later, and a digest. Then, only when the person confirms what it
showed, it runs it without --dry-run with the --digest the dry run printed,
which every write needs. When the server answers dry_run_outdated, what the
dry run showed has changed since: the agent runs the dry run again and shows
the person what it says now. Otherwise it asks the person to choose the
commit on the Release page's Modernization tab.

The commit is given in full: a 40- or 64-character commit id, in upper or
lower case, is sent in lower case as it is. Any other commit, such as a short
id, a branch or a tag, is resolved with git to the full id of the one commit it
names, in lower case: for a Release in place in the folder the command runs
in, for a Release onto a new system in the checkout of the legacy repository
that --legacy-checkout names, as the Release read's in_place says. A commit it
cannot resolve there is refused before anything is written.

When the dry run says that no legacy test result is recorded at the commit,
the agent does not confirm: it tells the person, because a capture matches
the reference revision only as the same text, and a capture recorded at a
short or upper-case commit id is recorded again at the full lower-case id with
modernpath modernization record before the choice is made.

--agent names the coding agent (lowercase letters, digits, '.', '_' and '-', at
most 63 characters; not chat): each event that records the choice keeps it
beside the person's words and the USER: source, under the signed-in person. A
missing or blank --release-id or --commit, and, without --dry-run, a missing or
blank --words, --reason, --agent or --digest, a --reason that is not USER:
followed by text and an agent name outside that rule, and a --legacy-checkout
that is not a git checkout are refused before anything is sent. With --dry-run
none of --words, --reason, --agent and --digest is needed; it sends --agent
when it is given and refuses one outside that rule in the same way.

The server refuses, writing nothing: invalid_dry_run, invalid_agent,
words_required, words_too_long (over 2,000 characters), human_source_required
(no USER: followed by text), source_too_long (a USER: source over 2,000
characters), digest_required (a write without the dry run's digest),
release_not_modernization, release_closed, legacy_system_deleted,
invalid_revision, results_not_recorded (no legacy test result of the legacy
System is recorded yet) and dry_run_outdated (what the dry run showed has
changed since); the command prints the code and the server's sentence and
exits non-zero. A change in place also moves every other open in-place
Release of the System that shares the revision. The revision already set
writes nothing.

A dry run prints "Dry run: nothing was written.", the server's message,
"Digest: <digest>" and the next step: show this to the person and, only on
their explicit word, run it again without --dry-run, with --digest <digest>,
their own words as --words and a USER: source with them as --reason. A write
prints "Reference revision of <Release>: <revision>" and "Chosen by <name> on
<YYYY-MM-DD>". --json writes the server's answer.
Example: modernpath releases set-reference-revision --release-id 12 --commit 4f2a9c1 --dry-run
Example: modernpath releases set-reference-revision --release-id 12 --commit 4f2a9c1 --words "Use 4f2a9c1, where every order test passed." --reason "USER:2026-12-08: Use 4f2a9c1, where every order test passed." --agent claude-code --digest sha256:<the digest the dry run printed>`

func newReleaseSetReferenceRevision(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "set-reference-revision", Short: "Record a person's choice of a Modernization Release's reference revision (on their explicit word)", Args: cobra.NoArgs,
		Long: releaseSetReferenceRevisionHelp}
	c.Flags().Int("release-id", 0, "the open Modernization Release of the bound System (required)")
	c.Flags().String("commit", "", "the commit the person chose: its full id, or a short id, branch or tag that git resolves (required)")
	c.Flags().String("words", "", "the person's own words for this choice (required without --dry-run)")
	c.Flags().String("reason", "", "the USER: source with the person's words, such as USER:<date>: <their words> (required without --dry-run)")
	c.Flags().String("agent", "", "the coding agent recording the person's choice, beside the signed-in person (required without --dry-run)")
	c.Flags().String("legacy-checkout", "", "onto a new system, a git checkout of the legacy repository in which a commit that is not a full id is resolved")
	c.Flags().String("digest", "", "the digest the dry run printed, once the person confirmed what it showed (required without --dry-run)")
	c.Flags().Bool("dry-run", false, "check the choice and print what it would write and its digest; write nothing")
	c.Flags().Bool("json", false, "print the server's answer as JSON")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		releaseID, _ := cmd.Flags().GetInt("release-id")
		if releaseID < 1 {
			return fmt.Errorf("--release-id must be a positive integer")
		}
		commit, _ := cmd.Flags().GetString("commit")
		commit = strings.TrimSpace(commit)
		if commit == "" {
			return fmt.Errorf("--commit is required")
		}
		// Small change after Epic 572 (criterion de343311): as roadmap agree, a
		// dry run needs none of --words, --reason, --agent and --digest; a write
		// needs all four. A given --agent is checked either way.
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		words, _ := cmd.Flags().GetString("words")
		reason, _ := cmd.Flags().GetString("reason")
		agent, _ := cmd.Flags().GetString("agent")
		digest, _ := cmd.Flags().GetString("digest")
		if !dryRun {
			if strings.TrimSpace(words) == "" {
				return fmt.Errorf("--words is required: the person's own words for this choice")
			}
			if strings.TrimSpace(reason) == "" {
				return fmt.Errorf("--reason is required: the human's answer, such as USER:<date>: <their words>")
			}
			if strings.TrimSpace(agent) == "" {
				return fmt.Errorf("releases set-reference-revision needs --agent <name>: the coding agent that records the person's choice")
			}
			// Epic 572, revision 5: every write carries the digest its dry run printed.
			if strings.TrimSpace(digest) == "" {
				return fmt.Errorf("--digest is required: the digest the dry run printed")
			}
			if source := strings.TrimSpace(reason); !strings.HasPrefix(source, "USER:") || len(source) <= len("USER:") {
				return fmt.Errorf("--reason must be the human's decision beginning USER:, followed by the person's own words")
			}
		}
		if agent != "" || !dryRun {
			if !roadmapRecordingAgent.MatchString(agent) {
				return fmt.Errorf("--agent %q is not an agent name: it must match %s (lowercase letters, digits, '.', '_' and '-', at most 63 characters)",
					agent, roadmapRecordingAgentRule)
			}
			if agent == "chat" {
				return fmt.Errorf("--agent %q is not an agent name: the name chat is reserved for Chat", agent)
			}
		}
		legacyCheckout, _ := cmd.Flags().GetString("legacy-checkout")
		if legacyCheckout != "" && !modernizationIsCheckout(legacyCheckout) {
			return fmt.Errorf("--legacy-checkout %s is not a git checkout.", legacyCheckout)
		}

		env, err := load()
		if err != nil {
			return err
		}
		if env.SystemID <= 0 {
			return fmt.Errorf("releases require a bound System")
		}
		revision, err := releaseReferenceRevisionCommit(env, releaseID, commit, legacyCheckout)
		if err != nil {
			return err
		}
		// Criterion 7b899785: a dry run sends the revision, dry_run and the agent
		// when it is given; never the words, the source or a digest.
		payload := map[string]any{"revision": revision}
		if dryRun {
			payload["dry_run"] = true
			if agent != "" {
				payload["agent"] = agent
			}
		} else {
			payload["words"] = words
			payload["source"] = reason
			payload["agent"] = agent
			payload["digest"] = strings.TrimSpace(digest)
		}
		route := fmt.Sprintf("/api/compliance/releases/%d/reference-revision/decision?system_id=%d", releaseID, env.SystemID)
		status, body, err := env.write(http.MethodPut, route, payload)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if status < 200 || status >= 300 {
			return serverRefusal("releases set-reference-revision refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("releases set-reference-revision response is missing its data")
		}
		if machine, _ := cmd.Flags().GetBool("json"); machine {
			var buf bytes.Buffer
			encoder := json.NewEncoder(&buf)
			encoder.SetEscapeHTML(false)
			encoder.SetIndent("", "  ")
			if err := encoder.Encode(data); err != nil {
				return err
			}
			_, err := out.Write(buf.Bytes())
			return err
		}
		writeReferenceRevisionAnswer(out, data)
		return nil
	}
	return c
}

// releaseReferenceRevisionCommit gives the commit in full, in lower case: a
// full id as it is, without git; any other commit resolved with git in the
// folder the command runs in for a Release in place, in legacyCheckout for one
// onto a new system, as the Release read's in_place says.
func releaseReferenceRevisionCommit(env *cliEnv, releaseID int, commit, legacyCheckout string) (string, error) {
	if fullGitSHA.MatchString(commit) {
		return strings.ToLower(commit), nil
	}
	status, body, err := env.get(fmt.Sprintf("/api/compliance/releases/%d?system_id=%d", releaseID, env.SystemID))
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", serverRefusal("Release read refused", status, body)
	}
	data, _ := body["data"].(map[string]any)
	release, ok := data["release"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("Release response is missing its release")
	}
	dir := legacyCheckout
	if inPlace, _ := release["in_place"].(bool); inPlace {
		dir = "."
	}
	full, ok := referenceRevisionCommit(dir, commit)
	if !ok {
		return "", fmt.Errorf("%s is not a full commit id and cannot be resolved here: give the full 40- or 64-character commit id, or run the command in a checkout of the legacy repository that holds the commit (onto a new system, name that checkout with --legacy-checkout).", commit)
	}
	return full, nil
}

// writeReferenceRevisionAnswer prints a dry run's lines with its digest and
// the next step, or the written revision and, when the answer's progress names
// one, who chose it and when.
func writeReferenceRevisionAnswer(out io.Writer, data map[string]any) {
	if dry, _ := data["dry_run"].(bool); dry {
		fmt.Fprintln(out, "Dry run: nothing was written.")
		fmt.Fprintln(out, terminalLine(str(data, "message")))
		digest := terminalLine(str(data, "digest"))
		fmt.Fprintf(out, "Digest: %s\n", digest)
		fmt.Fprintf(out, "Show this to the person. Record their choice only on their explicit word: run it again without --dry-run, with --digest %s, their own words as --words and a USER: source with them as --reason.\n", digest)
		return
	}
	release, _ := data["release"].(map[string]any)
	fmt.Fprintf(out, "Reference revision of %s: %s\n", str(release, "name"), str(release, "legacy_reference_revision"))
	modernization, _ := data["modernization"].(map[string]any)
	progress, _ := modernization["progress"].(map[string]any)
	revision, _ := progress["reference_revision"].(map[string]any)
	chosenBy, ok := revision["chosen_by"].(map[string]any)
	if !ok {
		return
	}
	name := str(chosenBy, "name")
	if name == "" {
		name = "a former member"
	}
	line := "Chosen by " + name
	if at := str(revision, "chosen_at"); len(at) >= 10 {
		if day, err := time.Parse("2006-01-02", at[:10]); err == nil {
			line += " on " + day.Format("2006-01-02")
		}
	}
	fmt.Fprintln(out, line)
}
