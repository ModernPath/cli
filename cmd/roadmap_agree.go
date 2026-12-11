package cmd

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
)

// Epic 577: modernpath roadmap agree records the signed-in person's agreement
// of the Now plan, on their word, through POST /api/roadmap/agreement/decision.
// The command checks its flags, the agent name and the USER: source before it
// sends anything (criterion 2a58e60e) and prints what the server answers
// (criterion b1bd750e). Every other rule is the server's, the length of the
// words and of the source included.

const roadmapAgreeHelp = `Record the agreement of the Now plan, on their word, of the person signed in to
modernpath, as Agree to Now on the Status page records it. It records only the
agreement of the person signed in to modernpath: while a business owner is
named, only the business owner's own, from their own sign-in; while none is
named, that of the member of the team who is signed in. The agreement names
that person, as one made on the Status page does. Run it from a folder bound to
the System.

An agent runs it only on that person's explicit word, after showing them the
dry run's output. It runs it first with --dry-run, which writes nothing and
prints whose agreement a write records, the Status page's "You agree to"
sentence, then each Initiative in Now with its keep, change and drop rows,
their agreed levels of proof and what changed since the latest agreement, the
planning context the agreement locks, and the digest of the plan. The agent
shows this to the person and runs the command again without --dry-run, with
that --digest, only on their explicit yes.

It records a yes only: a "not yet" or a yes with conditions is never recorded
as an agreement, and the agent tells the team what the person said instead. The
person's own words go into --words and the USER: source (--reason
"USER:<date>: <their words>"), never from a template.

--agent names the coding agent (lowercase letters, digits, '.', '_' and '-', at
most 63 characters; not chat): the agreement's audit event keeps it beside the
person's words and the USER: source, under the signed-in person. Without
--dry-run, a missing or blank --words, --reason, --agent or --digest, a
--reason that is not USER: followed by text and an agent name outside that rule
are refused before anything is sent. With --dry-run none of them is needed; it
sends --agent when it is given and refuses one outside that rule in the same
way.

The server refuses, writing nothing: invalid_dry_run, invalid_agent,
words_required, words_too_long (over 2,000 characters), human_source_required
(no USER: followed by text), source_too_long (over 2,000 characters),
digest_required, nothing_to_agree (Now holds no Initiative, or Now is agreed as
it stands), business_owner_session_required (a business owner is named and the
person signed in is someone else: ask the business owner to sign in and run the
command, or to agree on the Status page), forbidden (only a member of the team
agrees while no business owner is named) and plan_changed (Now changed since
the dry run: run the dry run again and show the person what changed); the
command prints the code and the server's sentence and exits non-zero.

A dry run prints "Dry run: nothing was written.", whose agreement a write
records, the "You agree to" sentence, each line of what the plan holds, the
digest, and what the agent does next. A write prints "The Now plan is agreed by
<name> on <YYYY-MM-DD>". --json writes the server's answer.
Example: modernpath roadmap agree --dry-run --agent claude-code
Example: modernpath roadmap agree --words "Agreed, go ahead with the order intake." --reason "USER:2026-12-08: Agreed, go ahead with the order intake." --agent claude-code --digest sha256:<the digest the dry run printed>`

func newRoadmapAgreeCommand(load func() (*cliEnv, error)) *cobra.Command {
	agree := &cobra.Command{Use: "agree", Short: "Record the signed-in person's agreement of the Now plan (on their explicit word)", Args: cobra.NoArgs,
		Long: roadmapAgreeHelp}
	agree.Flags().Bool("dry-run", false, "print what the agreement covers and the plan's digest; write nothing")
	agree.Flags().String("words", "", "the person's own words for this agreement (required without --dry-run)")
	agree.Flags().String("reason", "", "the USER: source with the person's words, such as USER:<date>: <their words> (required without --dry-run)")
	agree.Flags().String("agent", "", "the coding agent recording the person's agreement, beside the signed-in person (required without --dry-run)")
	agree.Flags().String("digest", "", "the digest the dry run printed (required without --dry-run)")
	agree.Flags().Bool("json", false, "print the server's answer as JSON")
	agree.RunE = func(cmd *cobra.Command, _ []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		words, _ := cmd.Flags().GetString("words")
		reason, _ := cmd.Flags().GetString("reason")
		agent, _ := cmd.Flags().GetString("agent")
		digest, _ := cmd.Flags().GetString("digest")
		if !dryRun {
			if strings.TrimSpace(words) == "" {
				return fmt.Errorf("--words is required: the person's own words for this agreement")
			}
			if strings.TrimSpace(reason) == "" {
				return fmt.Errorf("--reason is required: the human's answer, such as USER:<date>: <their words>")
			}
			if strings.TrimSpace(agent) == "" {
				return fmt.Errorf("roadmap agree needs --agent <name>: the coding agent that records the person's agreement")
			}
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

		env, err := roadmapEnv(load)
		if err != nil {
			return err
		}
		payload := map[string]any{}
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
		route := "/api/roadmap/agreement/decision?system_id=" + strconv.Itoa(env.SystemID)
		status, body, err := env.write(http.MethodPost, route, payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("roadmap agree refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("roadmap agree response is missing its data")
		}
		if machine, _ := cmd.Flags().GetBool("json"); machine {
			return writeCommandJSON(cmd, data)
		}
		writeRoadmapAgreeAnswer(cmd.OutOrStdout(), data)
		return nil
	}
	return agree
}

// terminalLine is one line of the answer as one line of output: each run of
// line breaks and other control characters becomes one space, so no text the
// server sends prints a line of its own or reaches the terminal as a control
// sequence (review note 2). The server composes clean lines; this keeps an
// older or another server's answer on its lines too. Indentation is kept.
func terminalLine(text string) string {
	var b strings.Builder
	inRun := false
	for _, r := range text {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			if !inRun {
				b.WriteByte(' ')
			}
			inRun = true
			continue
		}
		inRun = false
		b.WriteRune(r)
	}
	return strings.TrimRight(b.String(), " ")
}

// writeRoadmapAgreeAnswer prints a dry run's sentences, lines, digest and what
// the agent does next, or the written agreement: by whom and on which date.
func writeRoadmapAgreeAnswer(out io.Writer, data map[string]any) {
	if dry, _ := data["dry_run"].(bool); dry {
		fmt.Fprintln(out, "Dry run: nothing was written.")
		for _, key := range []string{"agrees_sentence", "summary"} {
			if text := terminalLine(str(data, key)); text != "" {
				fmt.Fprintln(out, text)
			}
		}
		lines, _ := data["lines"].([]any)
		for _, line := range lines {
			if text, ok := line.(string); ok {
				fmt.Fprintln(out, terminalLine(text))
			}
		}
		digest := terminalLine(str(data, "digest"))
		fmt.Fprintf(out, "Digest: %s\n", digest)
		fmt.Fprintf(out, "Show this to the person. Record their agreement only on their explicit yes: run modernpath roadmap agree again without --dry-run, with --digest %s, their own words as --words and a USER: source with them as --reason.\n", digest)
		return
	}
	by := "the signed-in person"
	if person, ok := data["agreed_by"].(map[string]any); ok && strings.TrimSpace(terminalLine(str(person, "name"))) != "" {
		by = strings.TrimSpace(terminalLine(str(person, "name")))
	}
	day := terminalLine(str(data, "agreed_at"))
	if len(day) >= 10 {
		day = day[:10]
	}
	fmt.Fprintf(out, "The Now plan is agreed by %s on %s.\n", by, day)
}
