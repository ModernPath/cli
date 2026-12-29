package cmd

// Epic 529 (E1b), SR 1dd91c2f criterion 35c0268d

import (
	"strings"
	"testing"
)

// 10c8319e-0e63-4701-8fd2-309a28ebd258
func TestE1b_GlossaryHasARowForSelectionRowClosed(t *testing.T) {
	loop := renderedLoop()
	cells := strings.Split(strings.Trim(glossaryRow(t, loop, "selection_row_closed"), "| "), " | ")
	want := []string{
		"`selection_row_closed`",
		"server 422",
		"`roadmap apply`, with or without `--dry-run`, for a `set_selection` row with `move: true` for a decision of an Initiative stored in a released or archived Modernization Release, also when the row is held; nothing was written",
		"the decision stays with that Release while it stays closed",
	}
	if len(cells) != len(want) {
		t.Fatalf("the selection_row_closed row has %d cells, want %d: %q", len(cells), len(want), cells)
	}
	for i := range want {
		if cells[i] != want[i] {
			t.Errorf("cell %d of the selection_row_closed row:\n got %q\nwant %q", i, cells[i], want[i])
		}
	}
}
