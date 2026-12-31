package cmd

import (
	"fmt"
	"io"
	"strings"
)

// SR-5459 (Epic 651): the missing tests that the drop decision of their
// requirements accepts. The server decides which; an older one says nothing.

// writeDropped prints one line for each set of requirements of a step.
func writeDropped(out io.Writer, step map[string]any) {
	dropped, _ := step["dropped"].(map[string]any)
	for _, group := range objects(dropped["groups"]) {
		fmt.Fprintf(out, "  %s %s\n", pluralCount(number(group, "tests"), "missing test", "missing tests"), droppedFor(group["requirements"]))
	}
}

// droppedFor names the requirements, each with the Epic that retired it.
func droppedFor(requirements any) string {
	var names []string
	for _, requirement := range objects(requirements) {
		epic, _ := requirement["epic"].(map[string]any)
		names = append(names, fmt.Sprintf("%s, Epic %d", str(requirement, "requirement"), number(epic, "id")))
	}
	return "accepted by the drop decision: " + terminalLine(strings.Join(names, "; "))
}

// writeNamedForDropped says before a baseline is confirmed which tests the drop
// decision will accept, and for how many a person is still asked.
func writeNamedForDropped(out io.Writer, step map[string]any) {
	for _, named := range objects(step["named_for_dropped"]) {
		requirements := references(named["requirements"])
		is := "which is"
		if len(requirements) > 1 {
			is = "which are"
		}
		line := fmt.Sprintf("Tests that start with %q and are named for %s, %s decided as drop: %d.",
			str(named, "text"), roadmapJoinWords(requirements), is, number(named, "tests"))
		if accepted := number(named, "accepted"); accepted > 0 {
			first := references(named["retired_first"])
			when := "an Epic that retires " + roadmapJoinWords(first) + " is done"
			if len(first) > 1 {
				when = "the Epics that retire " + roadmapJoinWords(first) + " are done"
			}
			line += fmt.Sprintf(" When %s and they are missing, nobody is asked for %d of them.", when, accepted)
		}
		if asked := number(named, "asked"); asked > 0 {
			because := "it is"
			if asked > 1 {
				because = "they are"
			}
			line += fmt.Sprintf(" A person is still asked for %d, because %s also named for something that stays.", asked, because)
		}
		fmt.Fprintf(out, "  %s\n", terminalLine(line))
	}
}

func references(requirements any) []string {
	var names []string
	for _, requirement := range objects(requirements) {
		names = append(names, str(requirement, "requirement"))
	}
	return names
}
