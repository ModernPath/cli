package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The CLI side of Epic 631: exceptions, the words for a confirmed step, and an
// activation the Proof Set refuses.

const exceptAnswer = `{"data":{"dry_run":true,"release":{"id":12,"name":"Move to .NET 10"},"step":"unit","tests":[
{"unit":"N.C","name":"Gone","state":"missing","now":null,"baseline":{"outcome":"pass","cases":3,"skipped":0},"warning":null},
{"unit":"N.C","name":"Adds","state":"failed","now":{"outcome":"fail","cases":2,"skipped":0},"baseline":null,"warning":"This accepts any failure of this test until it passes again."}],"digest":"sha256:e1"}}`

var exceptWord = []string{"--words", "We removed it.", "--reason", "USER:2026-12-29: We removed it.", "--agent", "claude-code", "--digest", "sha256:e1"}

// SR-5450 (criteria 551f343a and 9c2f81bb).
func TestModernizationExcept(t *testing.T) {
	s := newPSServer(t, map[string]psAnswer{"POST /proof-set/exceptions": {200, exceptAnswer}})
	base := []string{"except", "--release-id", "12", "--step", "unit"}
	with := func(more ...string) []string { return append(append([]string{}, base...), more...) }

	out, _, err := s.run(t, "", with("--test", "N.C Gone", "--test", "Adds", "--epic", "77", "--dry-run")...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "unit", "tests": []any{"N.C Gone", "Adds"}, "epic_id": float64(77), "dry_run": true}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Dry run: nothing was written.", `Accept 2 red tests of the step unit in Release 12 "Move to .NET 10":`,
		"N.C Gone: missing · at the baseline pass, 3 cases",
		"N.C Adds: failed, 2 cases · not at the baseline", "This accepts any failure of this test until it passes again.",
		"Digest: sha256:e1", "Only on their explicit word", "--words", "--reason")

	file := filepath.Join(t.TempDir(), "tests.json")
	if err := os.WriteFile(file, []byte(`{"tests":["Gone",{"unit":"N.C","name":"Adds"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s.answers["POST /proof-set/exceptions"] = psAnswer{200, strings.Replace(exceptAnswer, `"dry_run":true`, `"dry_run":false,"status":"red","red":1`, 1)}
	out, _, err = s.run(t, "", with(append([]string{"--file", file}, exceptWord...)...)...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "unit", "tests": []any{"Gone", map[string]any{"unit": "N.C", "name": "Adds"}}, "words": exceptWord[1], "source": exceptWord[3], "agent": "claude-code", "digest": "sha256:e1"}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Accepted 2 red tests of the step unit.", "The step is red: 1 red test left.")

	s.answers["POST /proof-set/exceptions"] = psAnswer{200, strings.Replace(exceptAnswer, `"dry_run":true`, `"dry_run":false,"status":"green","red":0`, 1)}
	out, _, _ = s.run(t, "", with(append([]string{"--test", "Gone"}, exceptWord...)...)...)
	wantText(t, out, "The step is green.")

	before := len(s.seen)
	for _, c := range []struct {
		args []string
		want string
	}{
		{with("--dry-run"), "--test"},
		{with("--dry-run", "--test", "A", "--file", file), "--file"},
		{with("--dry-run", "--test", " "), "--test"},
		{with("--dry-run", "--test", "A", "--epic", "0"), "--epic"},
		{with("--withdraw", "--dry-run", "--test", "A", "--epic", "7"), "--epic"},
		{with("--test", "A"), "--words"},
		{with(append([]string{"--test", "A"}, exceptWord[2:]...)...), "--words"},
		{with("--dry-run", "--file", proofSetFile(t, `{"tests":["A"],"more":1}`)), `"more"`},
		{with("--dry-run", "--file", proofSetFile(t, `{"tests":[]}`)), "tests"},
	} {
		_, _, err := s.run(t, "", c.args...)
		wantError(t, err, c.want)
	}
	if len(s.seen) != before {
		t.Fatal("a refused command reached the server")
	}

	s.answers["POST /proof-set/exceptions"] = psAnswer{422, `{"error":"test_ambiguous","message":"Adds fits several tests, in A, B."}`}
	_, _, err = s.run(t, "", with("--test", "Adds", "--dry-run")...)
	wantError(t, err, "modernization except refused (server 422)", "Adds fits several tests, in A, B.")

	// An older server does not know the route.
	s.answers["POST /proof-set/exceptions"] = psAnswer{404, `{"error":{"code":"route_not_found","message":"Not Found"},"errors":{"detail":"Not Found"}}`}
	_, _, err = s.run(t, "", with("--test", "Adds", "--dry-run")...)
	wantError(t, err, "The server does not support exceptions yet.")
}

func TestModernizationExceptWithdraw(t *testing.T) {
	answer := `{"data":{"dry_run":true,"release":{"id":12,"name":"M"},"step":"unit","tests":[{"unit":"N.C","name":"Gone","state":"missing","cases":0,"words":"We removed it.","accepted_at":"2026-12-28T09:00:00Z","person":{"id":"p","name":"Ivan S."},"agent":"claude-code","epic":{"id":77,"title":"Remove"}}],"digest":"sha256:e1"}}`
	s := newPSServer(t, map[string]psAnswer{"POST /proof-set/exceptions/withdraw": {200, answer}})
	args := []string{"except", "--withdraw", "--release-id", "12", "--step", "unit", "--test", "Gone"}
	out, _, err := s.run(t, "", append(args, "--dry-run")...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, `Withdraw 1 exception of the step unit in Release 12 "M":`,
		`N.C Gone: missing · accepted 2026-12-28 09:00 UTC by Ivan S. through claude-code for Epic 77: "We removed it."`, "Digest: sha256:e1")
	s.answers["POST /proof-set/exceptions/withdraw"] = psAnswer{200, strings.Replace(answer, `"dry_run":true`, `"dry_run":false,"status":"red","red":1`, 1)}
	out, _, err = s.run(t, "", append(args, exceptWord...)...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Withdrew 1 exception of the step unit.", "The step is red: 1 red test left.")
}

// SR-5452 (criterion d93f1c41).
func TestProofSetSetConfirmedStep(t *testing.T) {
	loss := `"needs_person":[{"step":"old","change":"removed","from":"tests","to":null},{"step":"unit","change":"kind","from":"tests","to":"comparison"}],"ended_exceptions":[{"step":"old","unit":"N.C","name":"Gone","state":"missing","cases":0}],"digest":"sha256:e1"`
	s := newPSServer(t, map[string]psAnswer{"PUT /proof-set": {200, `{"data":{"dry_run":true,"changed":true,` + loss + `,"proof_set":` + proofSetView + `}}`}})
	file := proofSetFile(t, `{"steps":[{"key":"unit","kind":"tests"}]}`)
	args := []string{"proof-set", "set", "--release-id", "12", "--file", file}
	out, _, err := s.run(t, "", append(args, "--dry-run")...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "A person confirmed these steps, so this needs their word:", "old: it is taken out", "unit: its kind changes from tests to comparison",
		"This ends the exception of old: N.C Gone", "Digest: sha256:e1", "Only on their explicit word")

	if _, _, err = s.run(t, "", append(args, exceptWord...)...); err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; got["words"] != exceptWord[1] || got["source"] != exceptWord[3] || got["digest"] != "sha256:e1" || got["agent"] != "claude-code" {
		t.Fatalf("sent %v", got)
	}
	_, _, err = s.run(t, "", append(args, "--words", "Yes.")...)
	wantError(t, err, "--reason")

	s.answers["POST /proof-set/copy"] = s.answers["PUT /proof-set"]
	if _, _, err = s.run(t, "", append([]string{"proof-set", "copy", "--release-id", "12", "--from-release", "9"}, exceptWord...)...); err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; got["words"] != exceptWord[1] || got["from_release_id"] != float64(9) {
		t.Fatalf("sent %v", got)
	}

	// A push that ends an exception and needs no word asks for none.
	s.answers["PUT /proof-set"] = psAnswer{200, `{"data":{"dry_run":true,"changed":true,"needs_person":[],"ended_exceptions":[{"step":"old","unit":"N.C","name":"Gone"}],"digest":null,"proof_set":` + proofSetView + `}}`}
	out, _, _ = s.run(t, "", append(args, "--dry-run")...)
	wantText(t, out, "This ends the exception of old: N.C Gone")
	if strings.Contains(out, "Digest") || strings.Contains(out, "explicit word") {
		t.Fatalf("it asks for a word nobody needs:\n%s", out)
	}
}

// SR-5448 (criterion bc94cf5f) and SR-5450 (criterion 32d0d345).
func TestModernizationPrintsExceptions(t *testing.T) {
	exception := `{"id":"x","unit":"N.C","name":"Gone","state":"missing","cases":0,"words":"We removed it.","source":"USER: x","agent":"claude-code","accepted_at":"2026-12-28T09:00:00Z","person":{"id":"p","name":"Ivan S."},"epic":null}`
	green := strings.Replace(proofAnswer, `"status":"red"`, `"status":"green","exceptions":[`+exception+`],"exceptions_total":3`, 1)
	green = strings.Replace(green, `"red":2`, `"red":0`, 1)
	green = strings.Replace(green, `"agent_note":"Linux."`, `"excepted":1,"agent_note":"Linux."`, 1)
	green = strings.Replace(green, `"message":null}}`, `"close":{"blocked":true,"steps":["partner"]},"message":null}}`, 1)
	s := newPSServer(t, map[string]psAnswer{
		"GET /modernization/proof":                        {200, green},
		"GET /modernization/proof/steps/unit/differences": {200, `{"data":{"step":"unit","run":{"commit":"abc"},"against":{"commit":"def"},"page":1,"page_size":200,"total":1,"differences":[{"unit":"N.C","name":"Gone","group":"missing","red":false,"reason":"missing","accepted":{"id":"x","person":{"name":"Ivan S."},"accepted_at":"2026-12-28T09:00:00Z"},"baseline":{"outcome":"pass","cases":1,"skipped":0},"now":null}]}}`},
	})
	out, _, err := s.run(t, "", "proof", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "green with 1 exception", `Accepted: N.C Gone: missing · accepted 2026-12-28 09:00 UTC by Ivan S. through claude-code: "We removed it."`,
		"and 2 more exceptions", "The Release cannot close until these steps are green: partner")

	out, _, err = s.run(t, "", "proof", "--release-id", "12", "--step", "unit")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "accepted: N.C Gone: missing, and in the baseline · accepted 2026-12-28 09:00 UTC by Ivan S.")

	pinGit(t)
	repo := newChainRepo(t)
	sha := repo.commit(t, "f", "a\n", "First")
	answer := strings.Replace(stepRecordAnswer, `"red_tests":[`, `"excepted":2,"ended_exceptions":[{"unit":"N.C","name":"Back","state":"missing","cases":0}],"red_tests":[`, 1)
	s.answers["POST /modernization/test-runs"] = psAnswer{201, answer}
	file := stepRunFile(t, sha)
	out, _, err = s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "2 accepted", "The exception of N.C Back ended: the test is no longer as the person accepted it.")
	s.answers["POST /modernization/test-runs"] = psAnswer{200, strings.Replace(answer, `"dry_run":false`, `"dry_run":true`, 1)}
	out, _, _ = s.run(t, repo.dir, "record", "--release-id", "12", "--file", file, "--dry-run")
	wantText(t, out, "This would end the exception of N.C Back")

	// Correction of the first slice: a step added later says that it has none.
	s.answers["POST /modernization/test-runs"] = psAnswer{201, strings.Replace(stepRecordAnswer, `"against":"baseline","red":4`, `"against":null,"red":4`, 1)}
	out, _, _ = s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
	wantText(t, out, "2 skipped · this step has no baseline yet")
}

// SR-5447 (criterion 2877e003) and SR-5452 (criteria 7af27646 and b0455f1c).
func TestModernizationBaselinePrintsExceptions(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	repo.commit(t, "f", "a\n", "First")
	red := `{"unit":"N.C","name":"Adds","group":"changed","red":true,"reason":"fail","now":{"outcome":"fail","cases":1,"skipped":0}}`
	answer := strings.Replace(baselineAnswer, `"red_tests":[]`, `"confirmed_before":true,"stops_being_required":true,"red_tests":[`+red+`],"accepted_tests":[{"unit":"N.C","name":"Gone","reason":"missing","person":{"name":"Ivan S."},"accepted_at":"2026-12-28T09:00:00Z"}]`, 1)
	answer = strings.Replace(answer, `"confirms":false`, `"confirms":false,"stays_required":true`, 1)
	s := newPSServer(t, map[string]psAnswer{"PUT /proof-set/baseline": {200, answer}})
	out, _, err := s.run(t, repo.dir, "baseline", "--release-id", "12", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "confirmed before", "red: N.C Adds: failed", "accepted: N.C Gone: missing, and in the baseline · accepted 2026-12-28 09:00 UTC by Ivan S.",
		"With this baseline the close no longer needs this step.", "The close still needs this step: it gets no new baseline.")
	if strings.Contains(out, "unit     green") {
		t.Fatalf("a run with a red test reads green:\n%s", out)
	}
}

// SR-5445 (criterion 9ffc8ba4): every format says that it holds no test.
func TestModernizationRecordEmptyFiles(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	sha := repo.commit(t, "f", "a\n", "First")
	for format, content := range map[string]string{
		"trx":   `<TestRun xmlns="http://microsoft.com/schemas/VisualStudio/TeamTest/2010"><ResultSummary outcome="Completed"><Counters total="0"/></ResultSummary></TestRun>`,
		"junit": `<testsuites/>`,
		"go":    `{"Action":"start","Package":"p"}` + "\n" + `{"Action":"pass","Package":"p"}` + "\n",
	} {
		s := newPSServer(t, map[string]psAnswer{"POST /modernization/test-runs": {201, stepRecordAnswer}})
		file := proofSetFile(t, `{"sha":"`+sha+`","steps":[{"step":"unit","results":[{"path":"empty","format":"`+format+`"}]}]}`)
		if err := os.WriteFile(filepath.Join(filepath.Dir(file), "empty"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		want := []any{map[string]any{"step": "unit", "could_not_run": "The result files hold no tests."}}
		if got := s.last(t).body["steps"]; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: steps %v", format, got)
		}
	}
}

// SR-5451 (criterion ca15667a): from the named fields alone, never the body.
// 8521138d-4d81-42e6-9ae5-9d426ba846ae
func TestReleaseActivationProofSetRefusal(t *testing.T) {
	var body map[string]any
	if err := json.Unmarshal([]byte(`{"error":"proof_set_not_green","message":"echo 482913","pin":"482913","release":{"id":12,"name":"Autumn"},"steps":[
{"step":"unit","status":"red","red":2,"reason":null},{"step":"one","status":"red","red":1,"reason":null},
{"step":"partner","status":"not_up_to_date","red":null,"reason":{"code":"no_baseline","message":"It has no baseline."}}]}`), &body); err != nil {
		t.Fatal(err)
	}
	got := releaseFailure(422, body).Error()
	wantText(t, got, "release operation refused (HTTP 422): proof_set_not_green", "Autumn cannot close: its Proof Set is not green.",
		"\n  unit: 2 red tests", "\n  one: 1 red test", "\n  partner: not up to date: It has no baseline.")
	if strings.Contains(got, "482913") {
		t.Fatalf("the refusal prints the body: %s", got)
	}
}
