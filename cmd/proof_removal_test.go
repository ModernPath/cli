package cmd

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// SR-5543 (criterion 57050028), TestCase 5857c0e8: a person removes proof files
// sent by mistake, and every read says so.

const (
	removalAnswer = `{"data":{"dry_run":true,"release":{"id":12,"name":"Move to .NET 10"},"step":"unit","runs":[
{"id":"` + pfRun + `","commit":"` + rvFull + `","recorded_at":"2026-12-23T07:10:00Z","person":{"id":"p","name":"Ivan S."},"files":3,"bytes":1234,"baseline":true,"closing":false},
{"id":"99999999-2222-3333-4444-555555555555","commit":"` + rvFull + `","recorded_at":"2026-12-22T07:10:00Z","person":null,"files":1,"bytes":10,"baseline":false,"closing":true}],"digest":"sha256:r1"}}`
	removedJSON = `{"at":"2026-12-31T09:00:00Z","person":{"id":"p","name":"Ivan S."},"agent":"claude-code","words":"Wrong\u001b[2J files.","files":3,"bytes":1234}`
	removedLine = "Files removed by Ivan S. on 2026-12-31: Wrong [2J files."
)

func removed(t *testing.T) (value map[string]any) {
	t.Helper()
	if err := json.Unmarshal([]byte(removedJSON), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestModernizationRemoveFiles(t *testing.T) {
	s := newPSServer(t, map[string]psAnswer{"POST /proof-set/file-removals": {200, removalAnswer}})
	base := []string{"remove-files", "--release-id", "12", "--step", "unit", "--run", pfRun, "--run", "99999999-2222-3333-4444-555555555555"}
	runs := []any{pfRun, "99999999-2222-3333-4444-555555555555"}
	with := func(more ...string) []string { return append(append([]string{}, base...), more...) }

	out, _, err := s.run(t, "", with("--dry-run")...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "unit", "runs": runs, "dry_run": true}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Dry run: nothing was written.", `Remove the files of 2 runs of the step unit in Release 12 "Move to .NET 10":`,
		"  "+pfRun+"  2026-12-23 07:10 UTC  "+rvFull[:12]+"  3 files, 1,234 bytes  baseline\n",
		"  99999999-2222-3333-4444-555555555555  2026-12-22 07:10 UTC  "+rvFull[:12]+"  1 file, 10 bytes  closing\n",
		"This removes all files of these runs for good. The test results stay. Files that someone downloaded before and backups of the storage are not touched.",
		"Digest: sha256:r1", "Only on their explicit word")

	word := []string{"--words", "Wrong files.", "--reason", "USER:2026-12-31: Wrong files.", "--agent", "claude-code", "--digest", "sha256:r1"}
	s.answers["POST /proof-set/file-removals"] = psAnswer{200, strings.Replace(removalAnswer, `"dry_run":true`, `"dry_run":false`, 1)}
	out, _, err = s.run(t, "", with(word...)...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "unit", "runs": runs, "words": word[1], "source": word[3], "agent": "claude-code", "digest": "sha256:r1"}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Removed 4 files of 2 runs of the step unit.", "The files are no longer listed or served.")

	out, _, err = s.run(t, "", with(append(word, "--json")...)...)
	var answer map[string]any
	if err != nil || json.Unmarshal([]byte(out), &answer) != nil || answer["digest"] != "sha256:r1" {
		t.Fatalf("%v: %s", err, out)
	}

	before := len(s.seen)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"remove-files", "--release-id", "12", "--step", "unit", "--dry-run"}, "run"},
		{[]string{"remove-files", "--release-id", "12", "--run", pfRun, "--dry-run"}, "step"},
		{with("--run", " ", "--dry-run"), "--run"},
		{with(word[2:]...), "--words"},
		{with(append([]string{"--words", "x"}, word[4:]...)...), "--reason"},
		{with(word[:4]...), "--agent"},
		{with(word[:6]...), "--digest"},
	} {
		_, _, err := s.run(t, "", c.args...)
		wantError(t, err, c.want)
	}
	if len(s.seen) != before {
		t.Fatal("a refused command reached the server")
	}

	s.answers["POST /proof-set/file-removals"] = psAnswer{422, `{"error":"nothing_to_remove","message":"No proof files are stored for these runs."}`}
	_, _, err = s.run(t, "", with("--dry-run")...)
	wantError(t, err, "nothing_to_remove", "No proof files are stored")

	s.answers["POST /proof-set/file-removals"] = psAnswer{404, routeNotFoundBodyNew}
	_, _, err = s.run(t, "", with("--dry-run")...)
	wantError(t, err, "This server cannot remove proof files yet. Nothing was removed.")
	// A Release that is not found is no older server.
	s.answers["POST /proof-set/file-removals"] = psAnswer{404, `{"error":"not_found","message":"Release not found"}`}
	_, _, err = s.run(t, "", with("--dry-run")...)
	if err == nil || strings.Contains(err.Error(), "cannot remove proof files yet") {
		t.Fatalf("got %v", err)
	}
}

func TestProofFilesRemovedShown(t *testing.T) {
	gone := `"proof_data":{"stored":false,"files":0,"output_files":0,"bytes":0,"message":"The proof files of this run were removed.","removed":` + removedJSON + `}`

	t.Run("the status, the dry run of a baseline and a record that is there already", func(t *testing.T) {
		s := newPSServer(t, map[string]psAnswer{"GET /modernization/proof": {200, strings.Replace(proofAnswer, `"agent_note":"Linux."`, gone, 1)}})
		out, _, err := s.run(t, "", "proof", "--release-id", "12")
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, "  "+removedLine+"\n")

		var text strings.Builder
		var run map[string]any
		if err := json.Unmarshal([]byte(`{"counts":{},"recorded_at":"2026-12-23T07:10:00Z",`+gone+`}`), &run); err != nil {
			t.Fatal(err)
		}
		writeBaseline(&text, map[string]any{"dry_run": true, "steps": []any{map[string]any{"step": "unit", "confirms": true, "run": run}}})
		wantText(t, text.String(), "  "+removedLine+"\n")

		text.Reset()
		var record struct{ Data map[string]any }
		answer := strings.Replace(stepRecordAnswer, `"already_recorded":false`, `"already_recorded":true`, 1)
		answer = strings.Replace(answer, `{"step":"unit",`, `{"step":"unit","removed":`+removedJSON+`,`, 1)
		answer = strings.Replace(answer, `{"step":"partner",`, `{"step":"partner","removed":null,`, 1)
		if err := json.Unmarshal([]byte(answer), &record); err != nil {
			t.Fatal(err)
		}
		writeStepRecord(&text, record.Data, 12, map[string]string{"unit": "Files: 3 sent", "partner": "Files: 1 sent"})
		wantText(t, text.String(), "  "+removedLine+"\n", "  Files: 1 sent\n")
		if strings.Contains(text.String(), "3 sent") {
			t.Fatalf("it prints files that are gone:\n%s", text.String())
		}
	})

	t.Run("the files of a step, and saving them", func(t *testing.T) {
		s := newPFServer(t)
		empty := pfList([]any{}, 1, 0)
		empty["message"], empty["pack"], empty["removed"] = "The proof files of this run were removed.", nil, removed(t)
		runs := empty["runs"].([]any)
		runs[0].(map[string]any)["removed"] = nil
		runs[1].(map[string]any)["removed"] = removed(t)
		s.reads[filesPath+"?page=1"] = empty
		step := []string{"proof", "--release-id", "12", "--step", "unit"}
		out, _, err := s.run(t, "", append(step, "--files")...)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, removedLine+"\n", rvFull[:12]+"  files removed  baseline\n", rvFull[:12]+"  3 files, 1,234 bytes  closing\n")

		for _, name := range []string{"folder", "all.zip"} {
			target := filepath.Join(t.TempDir(), name)
			out, _, err = s.run(t, "", append(step, "--save-to", target)...)
			if err != nil {
				t.Fatal(err)
			}
			if out != removedLine+"\n" {
				t.Fatalf("got %q", out)
			}
			out, _, err = s.run(t, "", append(step, "--save-to", target, "--json")...)
			var report map[string]any
			if err != nil || json.Unmarshal([]byte(out), &report) != nil || !reflect.DeepEqual(report["removed"], any(removed(t))) {
				t.Fatalf("%v: %s", err, out)
			}
			if _, there := report["runs_removed"]; there {
				t.Fatalf("the report of one run counts runs: %s", out)
			}
		}
	})

	t.Run("saving the whole Release", func(t *testing.T) {
		s := newPFServer(t)
		page := map[string]any{"page": 1, "page_size": 200, "total": 0, "bytes": 0, "runs": []any{}}
		s.reads["/modernization/proof-packs?page=1"] = page
		save := func(more ...string) string {
			t.Helper()
			out, _, err := s.run(t, "", append([]string{"proof", "--release-id", "12", "--all", "--save-to", filepath.Join(t.TempDir(), "out")}, more...)...)
			if err != nil {
				t.Fatal(err)
			}
			return out
		}
		for count, want := range map[any]string{nil: "", 0: "", 1: "The files of 1 run were removed.\n", 2: "The files of 2 runs were removed.\n"} {
			if page["runs_removed"] = count; count == nil {
				delete(page, "runs_removed")
			}
			if out := save(); out != "Nothing is stored to save.\n"+want {
				t.Fatalf("%v: got %q", count, out)
			}
			var report map[string]any
			if err := json.Unmarshal([]byte(save("--json")), &report); err != nil {
				t.Fatal(err)
			}
			if got, there := report["runs_removed"]; there != (count != nil) || there && got != float64(count.(int)) {
				t.Fatalf("%v: report %v", count, report)
			}
		}
	})
}

func TestProofFilesOfEveryRunListed(t *testing.T) {
	s := newPFServer(t)
	entry := func(step string, baseline, closing bool) map[string]any {
		return map[string]any{"step": step, "id": pfRun, "commit": rvFull, "recorded_at": "2026-12-23T07:10:00Z", "pack": "p", "files": 2, "bytes": 1234, "baseline": baseline, "closing": closing}
	}
	first := map[string]any{"page": 1, "page_size": 200, "total": 201, "bytes": 9, "runs_removed": 1,
		"runs": []any{entry("unit", true, true), entry("taken\u001b[2J-out", false, false)}}
	s.reads["/modernization/proof-packs?page=1"] = first
	list := []string{"proof", "--release-id", "12", "--all", "--files"}
	out, _, err := s.run(t, "", list...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "newest first",
		"  "+pfRun+"  unit           2026-12-23 07:10 UTC  "+rvFull[:12]+"  2 files, 1,234 bytes  baseline  closing\n",
		"  "+pfRun+"  taken [2J-out  2026-12-23 07:10 UTC  "+rvFull[:12]+"  2 files, 1,234 bytes\n",
		"Page 1 of 2; read the next one with --page 2\n", "The files of 1 run were removed.\n")
	if len(s.calls) != 0 {
		t.Fatalf("it downloads: %v", s.calls)
	}

	s.reads["/modernization/proof-packs?page=2"] = map[string]any{"page": 2, "page_size": 200, "total": 201, "bytes": 9, "runs": []any{entry("unit", false, false)}}
	out, _, err = s.run(t, "", append(list, "--page", "2")...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Page 2 of 2")
	if strings.Contains(out, "removed") {
		t.Fatalf("an older server names no removal:\n%s", out)
	}

	first["runs"], first["total"], first["runs_removed"] = []any{}, 0, 2
	out, _, err = s.run(t, "", list...)
	if err != nil || out != "No run of this Release has files.\nThe files of 2 runs were removed.\n" {
		t.Fatalf("%v: %q", err, out)
	}
	out, _, err = s.run(t, "", append(list, "--json")...)
	var answer map[string]any
	if err != nil || json.Unmarshal([]byte(out), &answer) != nil || answer["runs_removed"] != float64(2) {
		t.Fatalf("%v: %s", err, out)
	}

	_, _, err = s.run(t, "", append(list, "--save-to", "x")...)
	wantError(t, err, "--files", "--save-to")
	_, _, err = s.run(t, "", append(list, "--step", "unit")...)
	wantError(t, err, "--all")
}
