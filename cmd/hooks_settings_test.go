package cmd

import (
	"os"
	"strings"
	"testing"
)

func TestWriteSettingsFileFallsBackToSortedKeysForANewFile(t *testing.T) {
	path := t.TempDir() + "/settings.json"
	if err := writeSettingsFile(path, map[string]interface{}{"zeta": 1, "alpha": "x > y"}); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(path)
	text := string(out)
	if strings.Index(text, `"alpha"`) > strings.Index(text, `"zeta"`) {
		t.Fatalf("new keys are not sorted:\n%s", text)
	}
	if !strings.Contains(text, "x > y") {
		t.Fatalf("value was escaped:\n%s", text)
	}
	if !strings.HasSuffix(text, "}\n") {
		t.Fatalf("file does not end with a newline:\n%q", text)
	}
}

func TestLinkedSettingsRejectInvalidTargets(t *testing.T) {
	for _, name := range []string{"team.json", "../external.json", ".modernpath/skill-references.json", ".agents/skills/team/SKILL.md"} {
		t.Run(name, func(t *testing.T) {
			parent := chdirTemp(t)
			root := parent + "/repo"
			if err := os.MkdirAll(root+"/.cursor", 0755); err != nil {
				t.Fatal(err)
			}
			t.Chdir(root)
			seed := `{"theme":"user"}`
			if name == "team.json" {
				seed = "malformed settings"
			}
			writeTestFile(t, root, name, seed)
			agent := hookAgents["cursor"]
			if err := os.Symlink("../"+name, agent.configPath); err != nil {
				t.Fatal(err)
			}
			if err := writeCursorConfig(agent); err == nil {
				t.Fatal("overwrote a protected or malformed file")
			}
			if got := settingsText(t, name); got != seed {
				t.Fatal(got)
			}
		})
	}
}
