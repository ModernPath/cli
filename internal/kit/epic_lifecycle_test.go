package kit

import "testing"

// Epic 599, 7e08e4e7
func TestEpicLifecycleInstructions(t *testing.T) {
	for _, file := range []string{"AGENTS.md", "skills/rdd-start/SKILL.md", "skills/rdd-epic-plan/SKILL.md", "skills/rdd-epic-plan/references/retirement.md", "skills/rdd-epic-build/SKILL.md", "skills/rdd-epic-complete/SKILL.md", "skills/rdd-small-change/SKILL.md"} {
		text := buildRecordText(t, "assets/rdd/"+file)
		if file != "skills/rdd-small-change/SKILL.md" {
			requireBuildRecordPhrases(t, file, text, []string{"Ready for implementation", "epics start-building", "epics hand-back"})
		}
		switch file {
		case "AGENTS.md", "skills/rdd-start/SKILL.md", "skills/rdd-epic-plan/SKILL.md", "skills/rdd-small-change/SKILL.md":
			requireBuildRecordPhrases(t, file, text, []string{"Draft", "epics propose", "In planning", "Draft or Proposed"})
		}
	}
}
