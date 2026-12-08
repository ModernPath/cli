package kit

import "testing"

// Epic 476 (SR-5050 criterion 4b6bcafb): the process text tells the planner
// to read the Epic briefing and how to use its records and its leads. Each
// test reads the packaged asset and the copies installed to a temporary
// directory, with whitespace folded.

// TestCase 8157cace-59c3-4e3b-8439-76e787a64fa4
func TestProcessSaysToReadTheEpicBriefingAndHowToUseIt(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Before reconnaissance, read the Epic briefing (`modernpath epics briefing <id>`), and read it again with `--path` for each file once you know which files the change touches.",
		"for the files it lists they give the active traces that the process-records area asks for",
		"a lead is not scope, not a trace and not a fact, and nothing goes into the plan from a lead before you have read the code it points at",
		"When `traces_truncated` is true, read again with fewer paths. The Epic's own files are part of every read, so when it stays true, read the traces of the file of the last listed trace and of each file after it in `files` with `modernpath traces list --entity-type source_file --entity-id <file id>`, following `--cursor`. When `files_truncated` is true, `files` holds only the first 500 records and the briefing does not cover the rest.",
		"A server without the read is a tooling gap, and the reads of the areas stay as they are.",
	}, nil)
}

// TestCase 8157cace-59c3-4e3b-8439-76e787a64fa4
func TestStartAndPlanSkillsSayToReadTheEpicBriefingFirst(t *testing.T) {
	root := planningLoopInstall(t)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-start"), []string{
		"Read the Epic briefing first (`modernpath epics briefing <id>`); `rdd-epic-plan` says how to use its records and its leads.",
	}, nil)
	requirePlanningLoopText(t, planningLoopSkill(t, root, "rdd-epic-plan"), []string{
		"Read the Epic briefing first (`modernpath epics briefing <id>`).",
	}, nil)
}
