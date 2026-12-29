package cmd

// TC-D2-29, criterion 94aab61d (SR-D2-8, SR-4663)
//   - `modernpath epics record-merge <epic-id> --commit <sha> [--agent <slug>]
//     [--json]` POSTs {"commit": <sha>} to /api/work/epics/<id>/merge-commit,
//     with "actor": {"kind": "agent", "agent_slug": <slug>} only with --agent;
//   - it prints the recorded commit from the body's merge_commit_sha, and the
//     commit it replaced when the body names one; --json prints the data;
//   - it refuses without --commit, sending nothing, and prints a refusal's
//     sentence, the body's error message.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const d2MergePath = "/api/work/epics/42/merge-commit"
const d2MergeSha = "a3f2c9d8e1b7406f5c2d9a8b7e6f5d4c3b2a1908"
const d2MergeReplaced = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c"

type d2MergeRequest struct {
	method, path string
	body         map[string]any
}

// d2MergeServer answers the reachability probe and records every other
// request, replying with status and reply.
func d2MergeServer(t *testing.T, status int, reply string) (*httptest.Server, *[]d2MergeRequest) {
	t.Helper()
	seen := []d2MergeRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		var decoded map[string]any
		_ = json.NewDecoder(r.Body).Decode(&decoded)
		seen = append(seen, d2MergeRequest{method: r.Method, path: r.URL.Path, body: decoded})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(server.Close)
	return server, &seen
}

func d2MergeFolded(text string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "`", "")), " ")
}

func TestD2_94aab61d_RecordMergeSendsTheCommitAndPrintsTheRecordedCommit(t *testing.T) {
	reply := `{"data":{"id":42,"merge_commit_sha":"` + d2MergeSha + `","merge_commit_recorded_at":"2026-11-03T10:00:00Z","replaced_merge_commit_sha":null}}`
	server, seen := d2MergeServer(t, http.StatusOK, reply)
	cobraWorkspace(t, server)

	out, err := runRoot(t, "epics", "record-merge", "42", "--commit", strings.ToUpper(d2MergeSha))
	if err != nil {
		t.Fatalf("record-merge: %v\n%s", err, out)
	}
	if len(*seen) != 1 || (*seen)[0].method != http.MethodPost || (*seen)[0].path != d2MergePath {
		t.Fatalf("requests = %#v; want one POST %s", *seen, d2MergePath)
	}
	body := (*seen)[0].body
	if body["commit"] != strings.ToUpper(d2MergeSha) {
		t.Errorf("commit sent = %v; want the flag's value as given, %s", body["commit"], strings.ToUpper(d2MergeSha))
	}
	if _, has := body["actor"]; has {
		t.Errorf("an actor was sent without --agent: %v", body["actor"])
	}
	if !strings.Contains(out, d2MergeSha) || !strings.Contains(out, "42") {
		t.Errorf("the output does not print the recorded commit from the body for Epic 42:\n%s", out)
	}
}

func TestD2_94aab61d_RecordMergeSendsTheAgentAndPrintsTheReplacedCommit(t *testing.T) {
	reply := `{"data":{"id":42,"merge_commit_sha":"` + d2MergeSha + `","merge_commit_recorded_at":"2026-11-03T10:00:00Z","replaced_merge_commit_sha":"` + d2MergeReplaced + `"}}`
	server, seen := d2MergeServer(t, http.StatusOK, reply)
	cobraWorkspace(t, server)

	out, err := runRoot(t, "epics", "record-merge", "42", "--commit", d2MergeSha, "--agent", "claude-code")
	if err != nil {
		t.Fatalf("record-merge --agent: %v\n%s", err, out)
	}
	if len(*seen) != 1 {
		t.Fatalf("requests = %#v; want one POST %s", *seen, d2MergePath)
	}
	actor, _ := (*seen)[0].body["actor"].(map[string]any)
	if actor["kind"] != "agent" || actor["agent_slug"] != "claude-code" {
		t.Errorf("actor sent = %v; want {kind: agent, agent_slug: claude-code}", (*seen)[0].body["actor"])
	}
	if !strings.Contains(out, d2MergeReplaced) {
		t.Errorf("the output does not name the commit the recording replaced:\n%s", out)
	}

	jsonOut, err := runRoot(t, "epics", "record-merge", "42", "--commit", d2MergeSha, "--json")
	if err != nil {
		t.Fatalf("record-merge --json: %v\n%s", err, jsonOut)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(jsonOut)), &printed); err != nil {
		t.Fatalf("--json did not print the data object: %v\n%s", err, jsonOut)
	}
	if printed["merge_commit_sha"] != d2MergeSha || printed["replaced_merge_commit_sha"] != d2MergeReplaced {
		t.Errorf("--json printed %v; want the route's data", printed)
	}
}

func TestD2_94aab61d_RecordMergeRefusesWithoutCommitAndPrintsTheRefusalSentence(t *testing.T) {
	sentence := "Record merge commit needs a DONE Epic; this Epic is IN_PROGRESS. Any authorized workspace member records the merge commit once the Epic is DONE."
	server, seen := d2MergeServer(t, http.StatusConflict, `{"error":{"code":"invalid_lifecycle_state","message":"`+sentence+`"}}`)
	cobraWorkspace(t, server)

	out, err := runRoot(t, "epics", "record-merge", "42")
	if err == nil {
		t.Fatalf("record-merge without --commit was not refused:\n%s", out)
	}
	if len(*seen) != 0 {
		t.Fatalf("a request was sent without --commit: %#v", *seen)
	}
	if !strings.Contains(err.Error()+out, "commit") {
		t.Errorf("the refusal does not name --commit: %v\n%s", err, out)
	}

	out, err = runRoot(t, "epics", "record-merge", "42", "--commit", d2MergeSha)
	if err == nil {
		t.Fatalf("a 409 refusal was not reported:\n%s", out)
	}
	if !strings.Contains(err.Error()+out, sentence) {
		t.Errorf("the refusal does not print the body's sentence %q: %v\n%s", sentence, err, out)
	}
}

func TestD2_94aab61d_RecordMergeHelpDescribesTheCommand(t *testing.T) {
	help, err := runRoot(t, "epics", "record-merge", "--help")
	if err != nil {
		t.Fatal(err)
	}
	text := d2MergeFolded(help)
	for _, want := range []string{
		"--commit",
		"the merge commit of the last pull request that carried the change",
		"once that pull request is merged",
		"before the run that proves the kept or changed requirements is captured",
		"Recording it again replaces it.",
		"Any authorized workspace member records it, and only on a DONE Epic.",
		"--agent",
		"--json",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("epics record-merge --help lacks %q", want)
		}
	}
	for _, gone := range []string{"approver", "assignee"} {
		if strings.Contains(strings.ToLower(text), gone) {
			t.Errorf("epics record-merge --help still names the %s", gone)
		}
	}
}
