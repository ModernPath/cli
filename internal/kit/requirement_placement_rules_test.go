package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 79901df0 16b851b7-f146-4471-8169-834cc2e6ebf0
func TestKitRequirementPlacement(t *testing.T) {
	for path, phrases := range map[string][]string{
		"AGENTS.md":                            {"belongs to an Epic or is a small change", "reverse-engineered requirements stay outside Epics"},
		"skills/rdd-start/SKILL.md":            {"requirements list --without-epic"},
		"skills/rdd-epic-plan/SKILL.md":        {"at least one system requirement", "active criterion on every requirement", "retire-only", "--epic", "requirements list --without-epic"},
		"skills/rdd-small-change/SKILL.md":     {"--small-change"},
		"skills/rdd-reverse-engineer/SKILL.md": {"outside Epics"},
	} {
		raw, err := assets.ReadFile("assets/rdd/" + path)
		if err != nil {
			t.Fatal(err)
		}
		assertPlacementText(t, path, string(raw), phrases)
	}
}

// 79901df0 565d37f6-0265-432d-b9f7-d825ad2c3fcd
func TestDocsRequirementPlacement(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..")
	for _, file := range []string{"modernpath-core/docs/cli.md", "knowledge-base/pages/troubleshooting/troubleshoot-delivery-gates.md", "knowledge-base/pages/how-to/create-a-requirement.md", "knowledge-base/pages/reference/cli-commands.md"} {
		raw, err := os.ReadFile(filepath.Join(root, file))
		if os.IsNotExist(err) && file == "modernpath-core/docs/cli.md" {
			t.Skip("repository pages live outside the isolated CLI module")
		}
		if err != nil {
			t.Fatal(err)
		}
		assertPlacementText(t, file, string(raw), []string{"system_requirement_required", "requirement_epic_required", "small_change_not_available", "--epic", "--small-change", "--without-epic"})
	}
}

func assertPlacementText(t *testing.T, path, body string, wants []string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
			t.Errorf("%s misses %q", path, want)
		}
	}
}
