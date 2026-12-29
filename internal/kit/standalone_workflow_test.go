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
	for _, skill := range []string{"rdd-start", "rdd-small-change"} {
		path := filepath.Join(root, ".modernpath", "rdd", "skills", skill, "SKILL.md")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		phrases := []string{"no_user_requirement_reason", "proposal_generation", "requirements get", "same-System", "never waives", "read-only"}
		if skill != "rdd-start" {
			phrases = append(phrases, "each proposal generation", "including retained criteria", "traces: []", "legacy proposals")
		}
		if skill == "rdd-small-change" {
			phrases = append(phrases, "Create a requirement only for", "human completion")
		}
		for _, phrase := range phrases {
			if !strings.Contains(string(body), phrase) {
				t.Errorf("%s must explain %s for standalone small changes", path, phrase)
			}
		}
	}
}
