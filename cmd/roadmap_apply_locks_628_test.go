package cmd

// Epic 628, SR-5338 criterion b6a0441c, TestCase 4908738b: `roadmap apply`,
// with and without --dry-run, prints each requirement_locked entry of the
// server's answer, wherever the answer carries its list, as the operation
// number, the op and the requirement's display reference, then the holder's
// name and `Epic <id>`, `standalone work` when its epic_id is null, or the
// server's message when its holder is null. Other entries keep their line
// and order; an older server's refusal without entries prints its reason and
// message as before.

import (
	"net/http"
	"strings"
	"testing"
)

const (
	e628Epic       = `{"index":%d,"op":"move_epic","reason":"requirement_locked","requirement_kind":"user_requirement","requirement_id":"a1","display_ref":"UR-5-1","holder":{"id":"42","name":"Lea Holder"},"lock_revision":1,"epic_id":73,"message":"Lea Holder is already working on requirement UR-5-1."}`
	e628Standalone = `{"index":%d,"op":"move_epic","reason":"requirement_locked","requirement_kind":"user_requirement","requirement_id":"a2","display_ref":"UR-5-2","holder":{"id":"42","name":"Lea Holder"},"lock_revision":1,"epic_id":null,"message":"Lea Holder is already working on requirement UR-5-2."}`
	e628NoHolder   = `{"index":%d,"op":"move_epic","reason":"requirement_locked","requirement_kind":"user_requirement","requirement_id":"a3","display_ref":"UR-5-3","holder":null,"lock_revision":1,"epic_id":74,"message":"Requirement UR-5-3 has no current holder. Confirm takeover before changing it."}`
	e628Same       = `{"index":%d,"op":"move_epic","reason":"same_release"}`
	e628Placement  = `{"index":%d,"op":"move_epic","reason":"approved_epic_placement_locked","placement_reason":"planning_context_changed","message":"The approved planning basis of Epic 9 would change."}`
	e628PlanFile   = `{"request_id":"e628","operations":[{"op":"move_epic","epic_id":9,"release_id":2},{"op":"move_epic","epic_id":10,"release_id":2},{"op":"move_epic","epic_id":11,"release_id":2}]}`
)

func e628Entry(format string, index int) string {
	return strings.Replace(format, "%d", string(rune('0'+index)), 1)
}

func e628Lines(index int) map[string]string {
	at := string(rune('0' + index))
	return map[string]string{
		"epic":       "operation " + at + " (move_epic): requirement_locked — UR-5-1 is held by Lea Holder in Epic 73.",
		"standalone": "operation " + at + " (move_epic): requirement_locked — UR-5-2 is held by Lea Holder in standalone work.",
		"noholder":   "operation " + at + " (move_epic): requirement_locked — UR-5-3: Requirement UR-5-3 has no current holder. Confirm takeover before changing it.",
	}
}

// TestCase 4908738b-a2eb-4ff0-8ff1-e1810e7f12fc (SR-5338, criterion b6a0441c)
func TestE628_RoadmapApplyNamesEachLockedRequirement(t *testing.T) {
	cases := []struct {
		name   string
		status int
		reply  string
		args   []string
		want   []string // in order
	}{
		{"dry run, a lock entry first and last", http.StatusOK,
			`{"data":{"operations":[],"dry_run":true,"errors":[` + e628Entry(e628Epic, 1) + `,` + e628Entry(e628Same, 2) + `,` + e628Entry(e628NoHolder, 3) + `]}}`,
			[]string{"--dry-run"},
			[]string{e628Lines(1)["epic"], "error: operation 2 (move_epic): same_release", e628Lines(3)["noholder"]}},
		{"dry run, standalone work", http.StatusOK,
			`{"data":{"operations":[],"dry_run":true,"errors":[` + e628Entry(e628Standalone, 2) + `]}}`,
			[]string{"--dry-run"},
			[]string{e628Lines(2)["standalone"]}},
		{"apply, a lock first: error.errors of a 409", http.StatusConflict,
			`{"error":{"code":"requirement_locked","reason":"requirement_locked","index":1,"conflicts":[],"message":"Lea Holder is already working on requirement UR-5-1. Requirement UR-5-3 has no current holder.","errors":[` +
				e628Entry(e628Epic, 1) + `,` + e628Entry(e628Same, 2) + `,` + e628Entry(e628Standalone, 3) + `]}}`,
			nil,
			[]string{"server 409", e628Lines(1)["epic"], "operation 2: same_release", e628Lines(3)["standalone"]}},
		{"apply, a placement first: top-level errors of a 409", http.StatusConflict,
			`{"error":"approved_epic_placement_locked","reason":"planning_context_changed","index":1,"message":"The approved planning basis of Epic 9 would change.","errors":[` +
				e628Entry(e628Placement, 1) + `,` + e628Entry(e628NoHolder, 2) + `]}`,
			nil,
			[]string{"server 409", "operation 1: approved_epic_placement_locked (planning_context_changed)", e628Lines(2)["noholder"]}},
		{"apply, another refusal first: top-level errors of a 422", http.StatusUnprocessableEntity,
			`{"error":"same_release","index":1,"errors":[` + e628Entry(e628Same, 1) + `,` + e628Entry(e628Epic, 3) + `]}`,
			nil,
			[]string{"server 422", "operation 1: same_release", e628Lines(3)["epic"]}},
		{"apply, an older server without errors", http.StatusConflict,
			`{"error":{"code":"requirement_locked","reason":"requirement_locked","index":2,"requirement_kind":"user_requirement","requirement_id":"a1","display_ref":"UR-5-1","holder":{"id":"42","name":"Lea Holder"},"epic_id":73,"message":"Lea Holder is already working on requirement UR-5-1."}}`,
			nil,
			[]string{"server 409): requirement_locked — Lea Holder is already working on requirement UR-5-1."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server, seen := roadmapServer(t, c.status, c.reply)
			cobraWorkspace(t, server, 1)
			plan := writeRoadmapPlan(t, "plan.json", e628PlanFile)

			out, err := runRoot(t, append([]string{"roadmap", "apply", "--file", plan}, c.args...)...)
			text := b3Text(out, err)
			if err == nil {
				t.Errorf("roadmap apply %s ended without an error:\n%s", c.name, text)
			}
			if len(*seen) != 1 {
				t.Errorf("roadmap apply %s sent %d requests; want 1", c.name, len(*seen))
			}
			at := -1
			for _, want := range c.want {
				next := strings.Index(text, want)
				if next < 0 {
					t.Fatalf("roadmap apply %s does not print %q:\n%s", c.name, want, text)
				}
				if next <= at {
					t.Fatalf("roadmap apply %s prints %q out of order:\n%s", c.name, want, text)
				}
				at = next
			}
		})
	}
}

// TestCase 4908738b-a2eb-4ff0-8ff1-e1810e7f12fc (SR-5338, criterion b6a0441c):
// the help of roadmap apply says how a lock refusal of a move_epic prints.
func TestE628_RoadmapApplyHelpSaysHowALockRefusalPrints(t *testing.T) {
	out, err := runRoot(t, "roadmap", "apply", "--help")
	if err != nil {
		t.Fatalf("roadmap apply --help: %v\n%s", err, out)
	}
	for _, sentence := range []string{
		"A lock the moving Epic holds for you, standalone work you hold, and an unheld requirement of the same approved Epic from before work locks do not refuse it.",
		"Another person's lock, your lock through another Epic, a lock whose stored holder left the workspace and any other lock with no holder refuse it with requirement_locked.",
		`Each such entry prints as "operation <n> (move_epic): requirement_locked — <requirement> is held by <name> in Epic <id>." or "... in standalone work.", or, when the lock has no current holder, the requirement and the server's sentence.`,
	} {
		if !strings.Contains(c1FoldedText(out), sentence) {
			t.Errorf("the help of roadmap apply does not say %q:\n%s", sentence, out)
		}
	}
}
