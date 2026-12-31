package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// UR-885. Accept legacy scripts without reading or sending their choice files.
func addReleaseChoiceFlag(c *cobra.Command) {
	c.Flags().String("release-choice", "", "Ignored for compatibility")
	_ = c.Flags().MarkHidden("release-choice")
}

// Only an older server asks for a decision. A retry cannot apply it.
func releaseChoiceRequired(body map[string]any) error {
	if body["error"] != "release_choice_required" {
		return nil
	}
	choice, _ := body["release_choice"].(map[string]any)
	rows, _ := choice["requirements"].([]any)
	lines := []string{"An older server requires a Release decision. Update the server before retrying."}
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		if ref := str(row, "display_ref"); ref != "" {
			lines = append(lines, oneLine(ref))
		}
	}
	return fmt.Errorf("%s", strings.Join(lines, "\n"))
}
