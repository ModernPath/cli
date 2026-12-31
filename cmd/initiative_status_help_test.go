package cmd

import (
	"strings"
	"testing"
)

// Epic 604, 36b2ff11.
func TestInitiativeStatusHelp(t *testing.T) {
	for _, args := range [][]string{{"initiative", "list", "--help"}, {"roadmap", "show", "--help"}} {
		out, err := runRoot(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		for _, term := range []string{"Planning", "Ready to build", "Being built", "Waiting on someone", "Done", "Deferred", "Backlog items not routed", "3 of 11 Epics done"} {
			if !strings.Contains(strings.Join(strings.Fields(out), " "), term) {
				t.Errorf("%v missing %q", args, term)
			}
		}
	}
}
