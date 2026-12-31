package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Epic 603, d8bcfec9, 6d56519c
func TestInitiativePropose(t *testing.T) {
	line := map[string]any{"id": iniLine, "text": "Pay in one step", "progress": "proposed", "proposed_at": "2026-12-30T12:00:00Z"}
	server, seen := iniServer(t, iniOK(line))
	cobraWorkspace(t, server, 7)
	out, err := runRoot(t, "initiative", "propose", "bad")
	if err == nil || len(*seen) != 0 {
		t.Fatalf("invalid id sent: %v %s", err, out)
	}
	out, err = runRoot(t, "initiative", "propose", iniLine)
	if err != nil || len(*seen) != 1 || strings.TrimSpace(out) != "Pay in one step is Proposed. Its planning context is locked." {
		t.Fatalf("propose: %v %v %s", *seen, err, out)
	}
	request := (*seen)[0]
	if request.method != "POST" || request.path != "/api/roadmap/lines/"+iniLine+"/propose" || len(request.body) != 1 || request.body["system_id"] != float64(7) {
		t.Fatalf("request = %#v", request)
	}
	out, err = runRoot(t, "initiative", "propose", iniLine, "--json")
	var got map[string]any
	if err != nil || json.Unmarshal([]byte(out), &got) != nil || iniJSON(t, got) != iniJSON(t, line) {
		t.Fatalf("JSON: %s %v", out, err)
	}
}

func TestInitiativeProposeRefusals(t *testing.T) {
	for _, code := range []string{"initiative_has_no_epic", "initiative_not_draft", "default_initiative_protected", "not_found"} {
		t.Run(code, func(t *testing.T) {
			server, seen := iniServer(t, func(*http.Request) (int, any) {
				status := 409
				if code == "not_found" {
					status = 404
				}
				return status, map[string]any{"error": code}
			})
			cobraWorkspace(t, server, 7)
			out, err := runRoot(t, "initiative", "propose", iniLine)
			if err == nil || len(*seen) != 1 || !strings.Contains(iniText(out, err), code) {
				t.Fatalf("calls=%d out=%q err=%v", len(*seen), out, err)
			}
		})
	}
}
