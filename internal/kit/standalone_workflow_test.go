package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 8dfbf917-331d-4da4-884e-e84ebca67fb2
func TestStandaloneSmallChangeGuidance(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"assets/rdd/skills/rdd-start/SKILL.md", "assets/rdd/skills/rdd-small-change/SKILL.md", "assets/cli-guide/cli.md"} {
		body, err := assets.ReadFile(path)
		if strings.HasPrefix(path, "assets/rdd/") {
			body, err = os.ReadFile(filepath.Join(root, ".modernpath", strings.TrimPrefix(path, "assets/")))
		}
		if err != nil {
			t.Fatal(err)
		}
		phrases := []string{"no_user_requirement_reason", "proposal_generation", "requirements get", "same-System", "never waives", "read-only"}
		// SR-5329 covers the installed procedure and the embedded CLI guide.
		if path != "assets/rdd/skills/rdd-start/SKILL.md" {
			phrases = append(phrases, "each proposal generation", "including retained criteria", "traces: []", "legacy proposals")
		}
		if path == "assets/rdd/skills/rdd-small-change/SKILL.md" {
			phrases = append(phrases, "Create a requirement only for", "human completion")
		}
		for _, phrase := range phrases {
			if !strings.Contains(string(body), phrase) {
				t.Errorf("%s must explain %s for standalone small changes", path, phrase)
			}
		}
	}
}
