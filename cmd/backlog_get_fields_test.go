package cmd

// Epic 546, test case TC-YMA-S7 (a54aa73e-c9cc-4597-bf54-fd4672eb3707),
// criterion f78440ca: modernpath backlog get of a difference, a gap of gap_kind
// difference, prints gap_kind and difference, the object of its fields the
// server serves, beside id, display_ref, system_id, kind, title and
// disposition, so one recorded as a defect shows changes_stored_values true;
// any other record prints those six fields, and --fields and --full select
// the fields they name.
//
// Before Epic 546 the default read of a difference prints the six fields
// alone, so the assertions on gap_kind and difference fail.

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

var ymaSix = []string{"display_ref", "disposition", "id", "kind", "system_id", "title"}

func ymaDefect() map[string]any {
	record := maps.Clone(d3Difference)
	fields := maps.Clone(d3Difference["difference"].(map[string]any))
	fields["changes_stored_values"] = true
	fields["classification"] = "legacy"
	fields["defect_words"] = "The new archive writes a column the legacy one never wrote."
	record["difference"] = fields
	record["notes_md"] = "Found in the replay"
	return record
}

func ymaGet(t *testing.T, record map[string]any, args ...string) (string, map[string]any) {
	t.Helper()
	server, _ := d3BacklogServer(t, record)
	out, err := d3RunBacklog(t, server, "", append([]string{"get", d3DiffRecord}, args...)...)
	if err != nil {
		t.Fatalf("backlog get %v: %v\n%s", args, err, out)
	}
	if !slices.Contains(args, "--json") {
		return out, nil
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("backlog get %v did not write JSON: %v\n%s", args, err, out)
	}
	return out, decoded
}

func ymaKeys(record map[string]any) []string {
	keys := slices.Collect(maps.Keys(record))
	slices.Sort(keys)
	return keys
}

func TestYMA_S7_a54aa73e_BacklogGetOfADifferencePrintsItsGapKindAndFields(t *testing.T) {
	_, decoded := ymaGet(t, ymaDefect(), "--json")
	want := append(slices.Clone(ymaSix), "difference", "gap_kind")
	slices.Sort(want)
	if got := ymaKeys(decoded); !slices.Equal(got, want) {
		t.Errorf("backlog get of a difference gives %v; want %v", got, want)
	}
	if decoded["gap_kind"] != "difference" {
		t.Errorf("gap_kind is %#v; want difference", decoded["gap_kind"])
	}
	fields, _ := decoded["difference"].(map[string]any)
	if fields["changes_stored_values"] != true || fields["defect_words"] == nil || fields["what_changed"] != "Retries stop after three attempts" {
		t.Errorf("the difference is not the object served: %#v", fields)
	}

	// The text output: one line per field, the difference as one JSON value.
	text, _ := ymaGet(t, ymaDefect())
	for _, line := range []string{"gap_kind: difference", "kind: gap", "disposition: OPEN", "display_ref: Gap 7"} {
		if !strings.Contains(text, line+"\n") {
			t.Errorf("backlog get does not print %q:\n%s", line, text)
		}
	}
	if !strings.Contains(text, `"changes_stored_values":true`) {
		t.Errorf("backlog get does not show a defect's changes_stored_values true:\n%s", text)
	}
	if strings.Contains(text, "notes_md:") {
		t.Errorf("the default read prints a field it does not name:\n%s", text)
	}
}

func TestYMA_S7_a54aa73e_BacklogGetOfAnyOtherRecordPrintsTheSixFields(t *testing.T) {
	for _, record := range []map[string]any{
		{"id": d3DiffRecord, "system_id": 4, "display_ref": "Backlog 12", "kind": "backlog", "title": "A discovery", "disposition": "OPEN", "notes_md": "Seen"},
		{"id": d3DiffRecord, "system_id": 4, "display_ref": "Gap 3", "kind": "gap", "gap_kind": "capability", "title": "No export", "disposition": "OPEN"},
	} {
		_, decoded := ymaGet(t, record, "--json")
		if got := ymaKeys(decoded); !slices.Equal(got, ymaSix) {
			t.Errorf("backlog get of a %v record gives %v; want %v", record["kind"], got, ymaSix)
		}
	}
}

func TestYMA_S7_a54aa73e_BacklogGetFieldsAndFullSelectWhatTheyName(t *testing.T) {
	_, named := ymaGet(t, ymaDefect(), "--json", "--fields", "title,difference")
	if got := ymaKeys(named); !slices.Equal(got, []string{"difference", "title"}) {
		t.Errorf("--fields title,difference gives %v", got)
	}
	_, only := ymaGet(t, ymaDefect(), "--json", "--fields", "title")
	if got := ymaKeys(only); !slices.Equal(got, []string{"title"}) {
		t.Errorf("--fields title gives %v; want title alone, with no difference", got)
	}
	_, full := ymaGet(t, ymaDefect(), "--json", "--full")
	for _, key := range []string{"notes_md", "gap_kind", "difference", "id", "title"} {
		if _, ok := full[key]; !ok {
			t.Errorf("--full lacks %s: %v", key, ymaKeys(full))
		}
	}
}
