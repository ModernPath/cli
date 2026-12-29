package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// checkAgentName says whether name is a coding agent's name as the server
// takes it. The name chat is Chat's own.
func checkAgentName(name string) error {
	if !roadmapRecordingAgent.MatchString(name) {
		return fmt.Errorf("--agent %q is not an agent name: it must match %s (lowercase letters, digits, '.', '_' and '-', at most 63 characters)",
			name, roadmapRecordingAgentRule)
	}
	if name == "chat" {
		return fmt.Errorf("--agent %q is not an agent name: the name chat is reserved for Chat", name)
	}
	return nil
}

// personDecisionPayload reads --dry-run, --words, --reason, --agent and
// --digest of a command that records a person's what, such as their choice.
// A dry run needs none of the last four and sends only the agent; a write needs
// them all, with the digest its dry run printed (criteria de343311 and
// 7b899785).
func personDecisionPayload(cmd *cobra.Command, command, what string) (map[string]any, error) {
	agent, _ := cmd.Flags().GetString("agent")
	if dryRun, _ := cmd.Flags().GetBool("dry-run"); dryRun {
		payload := map[string]any{"dry_run": true}
		if agent != "" {
			if err := checkAgentName(agent); err != nil {
				return nil, err
			}
			payload["agent"] = agent
		}
		return payload, nil
	}
	words, _ := cmd.Flags().GetString("words")
	reason, _ := cmd.Flags().GetString("reason")
	digest, _ := cmd.Flags().GetString("digest")
	if strings.TrimSpace(words) == "" {
		return nil, fmt.Errorf("--words is required: the person's own words for this %s", what)
	}
	if strings.TrimSpace(reason) == "" {
		return nil, fmt.Errorf("--reason is required: the human's answer, such as USER:<date>: <their words>")
	}
	if strings.TrimSpace(agent) == "" {
		return nil, fmt.Errorf("%s needs --agent <name>: the coding agent that records the person's %s", command, what)
	}
	if strings.TrimSpace(digest) == "" {
		return nil, fmt.Errorf("--digest is required: the digest the dry run printed")
	}
	if source := strings.TrimSpace(reason); !strings.HasPrefix(source, "USER:") || len(source) <= len("USER:") {
		return nil, fmt.Errorf("--reason must be the human's decision beginning USER:, followed by the person's own words")
	}
	if err := checkAgentName(agent); err != nil {
		return nil, err
	}
	return map[string]any{"words": words, "source": reason, "agent": agent, "digest": strings.TrimSpace(digest)}, nil
}
