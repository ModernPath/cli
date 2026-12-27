package cmd

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modernpath/cli/internal/kit"
)

// Epic 626, SR-5436 criterion 89879a2d (S2c): the refusal glossary, the
// rdd-epic-build and rdd-small-change skills name decision_not_in_plan and the
// in-build removal of a stale code Trace (SR-5437), and `epics gates
// decision` prints the refusal code and the server's message.
// TestCase 36e9ccec-32d7-46a6-8ec7-51ec2ca6c866
func TestSR5436DecisionNotInPlanAndStaleTraceRemovalAreDocumentedAndPrinted(t *testing.T) {
	loop := renderedLoop()
	flat := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

	notInPlan := glossaryRow(t, loop, "decision_not_in_plan")
	for _, want := range []string{"plan.verification.decisions", "epics plan save"} {
		if !strings.Contains(notInPlan, want) {
			t.Errorf("the decision_not_in_plan row must name %q: %s", want, notInPlan)
		}
	}
	needsPlanning := glossaryRow(t, loop, "trace_removal_needs_planning")
	if !strings.Contains(flat(needsPlanning), "stale code trace") ||
		!strings.Contains(flat(needsPlanning), "approved plan does not name") {
		t.Errorf("the trace_removal_needs_planning row must name a stale code Trace the approved plan does not name: %s", needsPlanning)
	}
	inProgress := glossaryRow(t, loop, "requirement_in_progress")
	if !strings.Contains(flat(inProgress), "traces remove") || !strings.Contains(flat(inProgress), "stale code trace") {
		t.Errorf("the requirement_in_progress row must name the stale code Trace removal as an exception: %s", inProgress)
	}

	asset := func(path string) string {
		body, err := fs.ReadFile(kit.Assets(), path)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(body))
	}
	build := asset("assets/rdd/skills/rdd-epic-build/SKILL.md")
	for _, want := range []string{"work-lock holder", "traces remove", "stale"} {
		if !strings.Contains(build, want) {
			t.Errorf("rdd-epic-build must say the work-lock holder removes a stale code Trace with traces remove (missing %q)", want)
		}
	}
	small := asset("assets/rdd/skills/rdd-small-change/SKILL.md")
	if strings.Contains(small, "refused for active epic or open proposal work") {
		t.Error("rdd-small-change must no longer say traces remove is refused for all active Epic work")
	}

	const message = "This decision is not in the saved plan. Add its ID to plan.verification.decisions, save the plan with epics plan save, then answer it."
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"code": "decision_not_in_plan", "message": message},
		})
	}))
	defer server.Close()
	command := newEpicGatesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 105), nil })
	command.SetArgs([]string{"decision", "287", "--file", "-", "--json"})
	command.SetIn(strings.NewReader(`{"decision_id":"55555555-5555-4555-8555-555555555555","answer":"A","source":"USER: keep"}`))
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&out)
	err := command.Execute()
	if err == nil || !strings.Contains(err.Error(), "decision_not_in_plan — "+message) {
		t.Fatalf("epics gates decision must print the code and the server's message: %v %s", err, out.String())
	}
}

// A gate refusal with plain fields besides code and message (Core's
// invalid_lifecycle_state carries current_state, required_states and
// operation) still prints its code (assumed default 1941, Epic 626).
// TestCase 36e9ccec-32d7-46a6-8ec7-51ec2ca6c866
func TestEpicGateRefusalWithExtraFieldsPrintsItsCode(t *testing.T) {
	const message = "This operation needs the Epic in PROPOSED."
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code": "invalid_lifecycle_state", "message": message,
				"current_state": "IN_PROGRESS", "required_states": []string{"PROPOSED"}, "operation": "answer_decision",
			},
		})
	}))
	defer server.Close()
	command := newEpicGatesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 105), nil })
	command.SetArgs([]string{"decision", "287", "--file", "-", "--json"})
	command.SetIn(strings.NewReader(`{"decision_id":"55555555-5555-4555-8555-555555555555","answer":"A","source":"USER: keep"}`))
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetErr(&out)
	err := command.Execute()
	if err == nil || !strings.Contains(err.Error(), "invalid_lifecycle_state — "+message) {
		t.Fatalf("a refusal with extra fields must print its code and message: %v %s", err, out.String())
	}
}
