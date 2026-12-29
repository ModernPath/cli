package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Epic 557 (SR-5193 criteria b940aa07 and 475806fb): `constraints link
// attest` records the evidence behind an approved link, an attestation or a
// measurement, against the httptest store of constraints_test.go. The file,
// the form (the person's with --reason, the agent's with --agent) and the
// commit are checked before the workspace loads (neverLoad); the request path
// and body are the HTTP contract of the attest routes; the receipt prints one
// line per link the file named with the mark words the three CLI surfaces
// share: Met by test, Attested by <person> on <date> · agent <slug>
// (<confidence>), Measured <value> <unit> against <target>, No evidence yet.

const (
	attestEpicPath        = reviewEpicPath + "/attest"
	attestRequirementPath = reviewRequirementPath + "/attest"
	attestCommit          = "0123456789abcdef0123456789abcdef01234567"
)

const validAgentAttestFile = `{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation","model":"claude-fable-5-1","rationale":"the controller calls Core","confidence":"high","confidence_reason":"read every controller action","files":["apps/core_http_api/lib/x.ex"]}]}`

const validMeasurementFile = `{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"measurement","value":120,"unit":"ms","target":"at most 200 ms"}]}`

// evidenceLink is one served link with its derived evidence.
func evidenceLink(constraint string, revision int, kind string, evidence map[string]any) map[string]any {
	link := map[string]any{"constraint": constraint, "title": "Core, not Repo", "revision": revision, "evidence_kind": kind, "criteria": []any{}, "trace_status": "active"}
	if evidence != nil {
		link["evidence"] = evidence
	}
	return link
}

func personEvidence() map[string]any {
	return map[string]any{"by": map[string]any{"id": 4, "name": "Ivan Stankevichus"}, "at": "2026-12-03T10:00:00Z", "commit": attestCommit, "words": "USER:2026-12-03: I read the controllers"}
}

func agentEvidence() map[string]any {
	return map[string]any{"slug": "claude-code", "model": "claude-fable-5-1", "confidence": "high", "at": "2026-12-03T09:00:00Z", "commit": attestCommit, "files": []any{"apps/core_http_api/lib/x.ex"}, "rationale": "the controller calls Core", "by": map[string]any{"id": 4, "name": "Ivan Stankevichus"}}
}

func attestRow(ref string, links ...map[string]any) map[string]any {
	linkRows := make([]any, 0, len(links))
	for _, link := range links {
		linkRows = append(linkRows, link)
	}
	return map[string]any{"ref": ref, "kind": "system_requirement", "id": "11111111-1111-4111-8111-111111111111", "title": "t",
		"link_state": map[string]any{"state": "approved", "approved_at": "2026-11-30T09:30:00Z", "approved_by": map[string]any{"id": 4, "name": "Ivan Stankevichus"}, "reason": "USER:2026-11-30: the links hold", "causes": []any{}, "notes": []any{}, "links": linkRows, "proposals": []any{}}}
}

// TestCase 419af260-8826-44a4-8409-d8847321c205
func TestConstraintsLinkAttestRefusesAnInvalidFileBeforeLoading_419af260(t *testing.T) {
	agent := []string{"link", "attest", "554", "--file", "-", "--agent", "claude-code", "--git-sha", attestCommit}
	for _, tc := range []struct{ input, want string }{
		{`[]`, "JSON object"},
		{`{}`, `"evidence"`},
		{`{"evidence":{}}`, `"evidence"`},
		{`{"evidence":[]}`, `"evidence"`},
		{`{"evidence":[],"reason":"USER:x"}`, `unsupported evidence field "reason"`},
		{`{"evidence":[],"actor":{"kind":"agent"}}`, `unsupported evidence field "actor"`},
		{`{"evidence":[{"constraint":"EC-7","kind":"attestation"}]}`, `evidence[0] requirement must be UR-<number> or SR-<number>`},
		{`{"evidence":[{"requirement":"nope","constraint":"EC-7","kind":"attestation"}]}`, `evidence[0] requirement must be UR-<number> or SR-<number>`},
		{`{"evidence":[{"requirement":"SR-5139","kind":"attestation"}]}`, `evidence[0] constraint must be EC-<number>`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"7","kind":"attestation"}]}`, `evidence[0] constraint must be EC-<number>`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7"}]}`, `evidence[0] kind must be attestation or measurement`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"test"}]}`, `evidence[0] kind must be attestation or measurement`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation","confidence":"sure"}]}`, `evidence[0] confidence must be high, medium or low`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation"}]}`, `attestation entry 0 needs "model"`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation","model":"m"}]}`, `attestation entry 0 needs "rationale"`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation","model":"m","rationale":"r"}]}`, `attestation entry 0 needs "confidence"`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"attestation","model":"m","rationale":"r","confidence":"low"}]}`, `attestation entry 0 needs "confidence_reason"`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"measurement","target":"t"}]}`, `measurement entry 0 needs "value"`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"measurement","value":1}]}`, `measurement entry 0 needs "target"`},
		{`{"evidence":[{"requirement":"SR-5139","constraint":"EC-7","kind":"measurement","value":1,"target":"t"},{"requirement":"SR-5140","constraint":"EC-9","kind":"attestation"}]}`, `attestation entry 1 needs "model"`},
	} {
		_, err := runConstraints(t, neverLoad(t), tc.input, agent...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("link attest with %s: error = %v; want %q", tc.input, err, tc.want)
		}
	}

	// The person's form needs the person's words; the agent's form does not.
	for _, args := range [][]string{
		{"link", "attest", "554", "--file", "-", "--git-sha", attestCommit},
		{"link", "attest", "554", "--file", "-", "--git-sha", attestCommit, "--reason", "approved by Ivan"},
		{"link", "attest", "554", "--file", "-", "--git-sha", attestCommit, "--reason", "USER:   "},
		{"link", "attest", "554", "--file", "-", "--git-sha", attestCommit, "--agent", "mp-cli", "--reason", "no prefix"},
	} {
		_, err := runConstraints(t, neverLoad(t), validMeasurementFile, args...)
		if err == nil || err.Error() != constraintReasonRefusal {
			t.Errorf("%v: error = %v", args, err)
		}
	}

	if _, err := runConstraints(t, neverLoad(t), validAgentAttestFile, "link", "attest", "x", "--file", "-", "--agent", "claude-code"); err == nil || !strings.Contains(err.Error(), "positive integer") {
		t.Errorf("link attest with a bad Epic id: error = %v", err)
	}
	if _, err := runConstraints(t, neverLoad(t), validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code", "--requirement", "nope"); err == nil || !strings.Contains(err.Error(), "UR-<number>") {
		t.Errorf("link attest with a bad --requirement: error = %v", err)
	}
	if _, err := runConstraints(t, neverLoad(t), validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code", "--git-sha", "abc"); err == nil || !strings.Contains(err.Error(), "--git-sha must be a full 40- or 64-character hexadecimal Git SHA") {
		t.Errorf("link attest with a short --git-sha: error = %v", err)
	}

	// Outside a repository and without --git-sha there is no commit to record.
	t.Chdir(t.TempDir())
	_, err := runConstraints(t, neverLoad(t), validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code")
	if err == nil || err.Error() != "no commit: run inside the repository or pass --git-sha" {
		t.Errorf("link attest outside a repository: error = %v", err)
	}
}

// TestCase 419af260-8826-44a4-8409-d8847321c205
func TestConstraintsLinkAttestPostsTheEvidenceAndPrintsTheMarks_419af260(t *testing.T) {
	rows := []any{attestRow("SR-5139",
		evidenceLink("EC-7", 2, "attestation", map[string]any{"mark": "attested", "person": nil, "agent": agentEvidence()}),
		evidenceLink("EC-9", 1, "test", map[string]any{"mark": "met_by_test", "criteria": []any{map[string]any{"id": "c1", "state": "pass"}}}),
	)}
	var calls []constraintCall
	server := constraintServer(t, 200, dataJSON(map[string]any{"requirements": rows}), &calls)
	defer server.Close()
	env := nativeCLIEnv(t, server, 4)
	load := func() (*cliEnv, error) { return env, nil }

	// The agent's form: the checkout's HEAD is the commit, with its dirty flag. Outside a
	// repository (the CI image builds the CLI from a bare tree) the command refuses locally
	// instead, which is the other half of the same rule.
	// The commit is the connected repository's HEAD, read at the workspace root (the
	// parent of .modernpath), never the current directory's: the command may run from a
	// nested checkout. The workspace itself is a git repository with one commit; the
	// current directory is a second repository nested in it with another commit.
	wantHead := gitInitWithCommit(t, env.Root, "workspace")
	nested := filepath.Join(env.Root, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	gitInitWithCommit(t, nested, "nested")
	t.Chdir(nested)
	out, err := runConstraints(t, load, validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code")
	if err != nil {
		t.Fatal(err)
	}
	if out != "SR-5139  governed by EC-7 rev 2  Attested by agent claude-code (high) on 2026-12-03\n" {
		t.Fatalf("attest receipt = %q", out)
	}
	if len(calls) != 1 || calls[0].method != "POST" || calls[0].path != attestEpicPath {
		t.Fatalf("calls = %#v", calls)
	}
	body := calls[0].body
	evidence, _ := body["evidence"].([]any)
	entry, _ := evidence[0].(map[string]any)
	actor, _ := body["actor"].(map[string]any)
	if len(evidence) != 1 || entry["requirement"] != "SR-5139" || entry["constraint"] != "EC-7" || entry["kind"] != "attestation" || entry["model"] != "claude-fable-5-1" || entry["confidence"] != "high" {
		t.Fatalf("attest body = %#v", body)
	}
	if entry["commit"] != wantHead {
		t.Fatalf("the entry must carry the connected repository's HEAD %s, got %#v", wantHead, entry["commit"])
	}
	if _, isBool := entry["dirty"].(bool); !isBool {
		t.Fatalf("the entry must carry the workspace's dirty flag, got %#v", entry["dirty"])
	}
	if actor["kind"] != "agent" || actor["agent_slug"] != "claude-code" {
		t.Fatalf("actor = %#v", body["actor"])
	}
	if _, has := body["reason"]; has {
		t.Fatalf("the agent's form without --reason sent a reason: %#v", body)
	}
	t.Chdir(env.Root)

	// SR-5193 8fa816f1 (backlog 1961): a linked worktree of the workspace's repository
	// supplies its own HEAD. The binding resolves to the main checkout, but the evidence
	// is about the code checked out in the worktree, one commit ahead.
	worktree := filepath.Join(t.TempDir(), "wt")
	gitIn(t, env.Root, "worktree", "add", "-q", "-b", "wt", worktree)
	if err := os.WriteFile(filepath.Join(worktree, "change.txt"), []byte("change"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, worktree, "add", "change.txt")
	gitIn(t, worktree, "-c", "commit.gpgsign=false", "commit", "-q", "-m", "change")
	worktreeHead := gitIn(t, worktree, "rev-parse", "HEAD")
	t.Chdir(worktree)
	calls = nil
	if _, err := runConstraints(t, load, validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code"); err != nil {
		t.Fatal(err)
	}
	evidence, _ = calls[0].body["evidence"].([]any)
	entry, _ = evidence[0].(map[string]any)
	if entry["commit"] != worktreeHead || worktreeHead == wantHead {
		t.Fatalf("in a linked worktree the entry must carry the worktree's HEAD %s (main checkout %s), got %#v", worktreeHead, wantHead, entry["commit"])
	}
	if entry["dirty"] != false {
		t.Fatalf("the dirty flag must be the clean worktree's, got %#v", entry["dirty"])
	}
	t.Chdir(env.Root)

	// --git-sha replaces HEAD, lowercased, with no dirty flag; --json prints the rows as served.
	calls = nil
	out, err = runConstraints(t, load, validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code", "--git-sha", strings.ToUpper(attestCommit), "--json")
	if err != nil {
		t.Fatal(err)
	}
	evidence, _ = calls[0].body["evidence"].([]any)
	entry, _ = evidence[0].(map[string]any)
	if entry["commit"] != attestCommit {
		t.Fatalf("--git-sha commit = %#v", entry["commit"])
	}
	if _, has := entry["dirty"]; has {
		t.Fatalf("--git-sha knows no dirty flag: %#v", entry)
	}
	var printed []any
	if err := json.Unmarshal([]byte(out), &printed); err != nil || len(printed) != 1 {
		t.Fatalf("--json receipt = %s (%v)", out, err)
	}

	// The person's form: --reason rides the body, no actor; both forms read the person first.
	both := []any{attestRow("SR-5139", evidenceLink("EC-7", 2, "attestation", map[string]any{"mark": "attested", "person": personEvidence(), "agent": agentEvidence()}))}
	server2 := constraintServer(t, 200, dataJSON(map[string]any{"requirements": both}), &calls)
	defer server2.Close()
	load2 := func() (*cliEnv, error) { return nativeCLIEnv(t, server2, 4), nil }
	calls = nil
	reason := "USER:2026-12-03: I read the controllers"
	out, err = runConstraints(t, load2, validAgentAttestFile, "link", "attest", "554", "--file", "-", "--reason", reason, "--git-sha", attestCommit)
	if err != nil {
		t.Fatal(err)
	}
	if out != "SR-5139  governed by EC-7 rev 2  Attested by Ivan Stankevichus on 2026-12-03 · agent claude-code (high)\n" {
		t.Fatalf("person receipt = %q", out)
	}
	if calls[0].body["reason"] != reason {
		t.Fatalf("person body = %#v", calls[0].body)
	}
	if _, has := calls[0].body["actor"]; has {
		t.Fatalf("the person's form sent an actor: %#v", calls[0].body)
	}

	// A CLI-constant slug with the person's words sends both: the server records the person's form.
	calls = nil
	if _, err := runConstraints(t, load2, validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "mp-cli", "--reason", reason, "--git-sha", attestCommit); err != nil {
		t.Fatal(err)
	}
	actor, _ = calls[0].body["actor"].(map[string]any)
	if calls[0].body["reason"] != reason || actor["agent_slug"] != "mp-cli" {
		t.Fatalf("mp-cli body = %#v", calls[0].body)
	}

	// A measurement reads its value, unit and target; one requirement posts to its own route.
	measured := []any{attestRow("SR-5139",
		evidenceLink("EC-7", 2, "measurement", map[string]any{"mark": "measured", "measurement": map[string]any{"value": 120, "unit": "ms", "target": "at most 200 ms", "at": "2026-12-03T09:00:00Z", "by": map[string]any{"id": 4, "name": "Ivan Stankevichus"}, "agent": "claude-code", "commit": attestCommit, "files": []any{}}}),
	)}
	server3 := constraintServer(t, 200, dataJSON(map[string]any{"requirements": measured}), &calls)
	defer server3.Close()
	load3 := func() (*cliEnv, error) { return nativeCLIEnv(t, server3, 4), nil }
	calls = nil
	out, err = runConstraints(t, load3, validMeasurementFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code", "--git-sha", attestCommit, "--requirement", "SR-5139")
	if err != nil {
		t.Fatal(err)
	}
	if out != "SR-5139  governed by EC-7 rev 2  Measured 120 ms against at most 200 ms\n" {
		t.Fatalf("measurement receipt = %q", out)
	}
	if len(calls) != 1 || calls[0].path != attestRequirementPath {
		t.Fatalf("calls = %#v", calls)
	}
	evidence, _ = calls[0].body["evidence"].([]any)
	entry, _ = evidence[0].(map[string]any)
	if value, _ := numberAsInt(entry["value"]); value != 120 || entry["unit"] != "ms" || entry["target"] != "at most 200 ms" {
		t.Fatalf("measurement body = %#v", entry)
	}

	// The server's refusal is printed as one line with its code's words.
	refusing := constraintServer(t, 422, `{"error":{"code":"evidence_kind_mismatch","message":"SR-5139's link to EC-7 was approved with evidence kind test; record that kind, or approve the link again."}}`, &calls)
	defer refusing.Close()
	_, err = runConstraints(t, func() (*cliEnv, error) { return nativeCLIEnv(t, refusing, 4), nil }, validAgentAttestFile, "link", "attest", "554", "--file", "-", "--agent", "claude-code", "--git-sha", attestCommit)
	if err == nil || !strings.Contains(err.Error(), "server 422") || !strings.Contains(err.Error(), "approved with evidence kind test") {
		t.Fatalf("refusal = %v", err)
	}
}

// The mark words of the three CLI surfaces, from the served evidence shape.
// TestCase 419af260-8826-44a4-8409-d8847321c205
func TestLinkEvidenceWordsRenderEveryMark_419af260(t *testing.T) {
	for _, tc := range []struct {
		evidence map[string]any
		kind     string
		want     string
	}{
		{map[string]any{"mark": "met_by_test", "criteria": []any{map[string]any{"id": "a", "state": "pass"}}}, "test", "Met by test"},
		{map[string]any{"mark": "no_evidence", "criteria": []any{map[string]any{"id": "a", "state": "missing"}, map[string]any{"id": "b", "state": "pass"}, map[string]any{"id": "c", "state": "fail"}, map[string]any{"id": "d", "state": "pass"}}}, "test", "No evidence yet: 2 pass, 1 fail, 1 missing"},
		{map[string]any{"mark": "no_evidence", "criteria": []any{}, "note": "no_criteria"}, "test", "No evidence yet: no criteria named"},
		{map[string]any{"mark": "attested", "person": personEvidence(), "agent": nil}, "attestation", "Attested by Ivan Stankevichus on 2026-12-03"},
		{map[string]any{"mark": "attested", "person": nil, "agent": agentEvidence()}, "attestation", "Attested by agent claude-code (high) on 2026-12-03"},
		{map[string]any{"mark": "attested", "person": personEvidence(), "agent": agentEvidence()}, "attestation", "Attested by Ivan Stankevichus on 2026-12-03 · agent claude-code (high)"},
		{map[string]any{"mark": "no_evidence", "person": nil, "agent": nil}, "attestation", "No evidence yet"},
		{map[string]any{"mark": "measured", "measurement": map[string]any{"value": 120.0, "unit": "ms", "target": "at most 200 ms"}}, "measurement", "Measured 120 ms against at most 200 ms"},
		{map[string]any{"mark": "measured", "measurement": map[string]any{"value": 0.5, "unit": nil, "target": "under 1"}}, "measurement", "Measured 0.5 against under 1"},
		{map[string]any{"mark": "measured", "measurement": map[string]any{"value": "p95 118", "unit": "", "target": "at most 200 ms"}}, "measurement", "Measured p95 118 against at most 200 ms"},
		{map[string]any{"mark": "no_evidence", "measurement": nil}, "measurement", "No evidence yet"},
	} {
		link := evidenceLink("EC-7", 2, tc.kind, tc.evidence)
		if got := linkEvidenceWords(link); got != tc.want {
			t.Errorf("linkEvidenceWords(%v) = %q; want %q", tc.evidence, got, tc.want)
		}
	}
	// A link served without evidence (an older server) has no mark words.
	if got := linkEvidenceWords(evidenceLink("EC-7", 2, "test", nil)); got != "" {
		t.Errorf("a link without evidence must render no mark, got %q", got)
	}
}

// gitIn runs git in dir with a fixed identity and returns its trimmed output.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// gitInitWithCommit makes dir a git repository with one commit and returns its HEAD.
func gitInitWithCommit(t *testing.T, dir, name string) string {
	t.Helper()
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(name), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", name+".txt")
	run("-c", "commit.gpgsign=false", "commit", "-q", "-m", name)
	return run("rev-parse", "HEAD")
}
