package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The CLI side of Epic 632: golden files and compare scripts of a step.

func goldenSet(names string) psAnswer {
	return psAnswer{200, `{"data":{"proof_set":{"number":2,"has_baseline":true,"pushed_at":"2026-12-22T08:42:00Z","steps":[{"key":"unit","kind":"comparison","required":true,"how_to_run":{},` + names + `}]}}}`}
}

func write(t *testing.T, dir, file, content string) {
	t.Helper()
	path := filepath.Join(dir, file)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitAll(t *testing.T, dir string) string {
	t.Helper()
	gitRun(t, dir, "add", "--all")
	gitRun(t, dir, "commit", "--quiet", "--allow-empty", "-m", "Change")
	return gitRun(t, dir, "rev-parse", "HEAD")
}

// SR-5453 (criterion 3317d96d), TestCase 27f69542-fc4a-4bb8-bda8-7812278e7cb4.
func TestModernizationRecordGoldenFiles(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	write(t, repo.dir, "old/a.txt", "a\r\n")
	write(t, repo.dir, "old/deep/b ä.txt", "b\n")
	write(t, repo.dir, "old/compare.py", "strict\n")
	write(t, repo.dir, "other/a.snap", "s\n")
	write(t, repo.dir, "other/deep/b.snap", "s2\n")
	write(t, repo.dir, "readme", "r\n")
	if err := os.Symlink("../readme", filepath.Join(repo.dir, "old", "link")); err != nil {
		t.Fatal(err)
	}
	sha := commitAll(t, repo.dir)
	id := func(path string) string { return gitRun(t, repo.dir, "rev-parse", sha+":"+path) }
	write(t, repo.dir, "old/not-committed.txt", "x")
	file := stepRunFile(t, sha)

	names := `"golden_files":["old","other/*.snap","nothing/here"],"compare_scripts":["old/compare.py"]`
	s := newPSServer(t, map[string]psAnswer{"GET /proof-set": goldenSet(names), "POST /modernization/test-runs": {201, strings.Replace(stepRecordAnswer, `"red_tests":[`, `"golden":{"files":4,"scripts":1,"changes":2,"open":2,"open_changes":[{"path":"old/a.txt","change":"changed","from":"1","to":"2","script":false},{"path":"old/compare.py","change":"changed","from":"1","to":"2","script":true}]},"red_tests":[`, 1)}})
	// The command may run in a folder below the top of the repository.
	out, errOut, err := s.run(t, filepath.Join(repo.dir, "other"), "record", "--release-id", "12", "--file", file)
	if err != nil {
		t.Fatal(err)
	}
	entry := func(path string, script bool, names ...any) map[string]any {
		return map[string]any{"path": path, "id": id(path), "script": script, "names": names}
	}
	steps := s.last(t).body["steps"].([]any)
	want := map[string]any{
		"golden_files": []any{"old", "other/*.snap", "nothing/here"}, "compare_scripts": []any{"old/compare.py"},
		"files": []any{entry("old/a.txt", false, "old"), entry("old/compare.py", true, "old", "old/compare.py"), entry("old/deep/b ä.txt", false, "old"), entry("old/link", false, "old"), entry("other/a.snap", false, "other/*.snap")},
	}
	if got := steps[0].(map[string]any)["golden"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("golden %v\nwant %v", got, want)
	}
	if _, sent := steps[1].(map[string]any)["golden"]; sent {
		t.Fatal("a step that could not run carries golden files")
	}
	wantText(t, errOut, "old/link is a symbolic link", "only when the step names it too")
	wantText(t, out, "Golden files: 4, compare scripts: 1", "2 changes since the baseline that no person confirmed",
		"changed: old/a.txt", "changed: old/compare.py (compare script)", "modernpath modernization golden --release-id 12 --step unit")

	// A step that names nothing is sent as before.
	s = newPSServer(t, map[string]psAnswer{"GET /proof-set": goldenSet(`"golden_files":[],"compare_scripts":[]`), "POST /modernization/test-runs": {201, stepRecordAnswer}})
	if _, _, err := s.run(t, repo.dir, "record", "--release-id", "12", "--file", file); err != nil {
		t.Fatal(err)
	}
	if _, sent := s.last(t).body["steps"].([]any)[0].(map[string]any)["golden"]; sent {
		t.Fatal("golden files were sent for a step that names none")
	}
	// The names cannot be read: nothing is recorded.
	s = newPSServer(t, map[string]psAnswer{"GET /proof-set": {503, `{"error":"unavailable","message":"Try again."}`}})
	_, _, err = s.run(t, repo.dir, "record", "--release-id", "12", "--file", file)
	wantError(t, err, "Try again.")
}

type goldenChange struct {
	Path      string         `json:"path"`
	Change    string         `json:"change"`
	From      string         `json:"from,omitempty"`
	To        string         `json:"to,omitempty"`
	Script    bool           `json:"script"`
	Confirmed map[string]any `json:"confirmed"`
}

func goldenAnswer(t *testing.T, base, run string, compared bool, changes []goldenChange) psAnswer {
	t.Helper()
	open := 0
	for _, c := range changes {
		if c.Confirmed == nil {
			open++
		}
	}
	body, err := json.Marshal(map[string]any{"data": map[string]any{"contract_version": 1, "step": "out", "run": map[string]any{"commit": run}, "against": map[string]any{"commit": base},
		"compared": compared, "page": 1, "page_size": 1000, "total": len(changes), "open": open, "changes": changes}})
	if err != nil {
		t.Fatal(err)
	}
	return psAnswer{200, string(body)}
}

const goldenPath = "GET /modernization/proof/steps/out/golden"

var goldenWord = []string{"--words", "The new version.", "--reason", "USER:2026-12-30: The new version.", "--agent", "claude-code", "--digest", "sha256:g1"}

// SR-5495 (criterion e81be37b), TestCase f532f78b-de94-457a-aa03-a482329dd0df.
func TestModernizationGolden(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	for n := 1; n <= 25; n++ {
		write(t, repo.dir, fmt.Sprintf("old/f%02d.txt", n), strings.Repeat("line\n", n)+"version 1\nend\n")
	}
	write(t, repo.dir, "old/wrong.txt", "version 1\ntotal 5\n")
	write(t, repo.dir, "old/order.txt", "x\ny\n")
	write(t, repo.dir, "old/image.bin", "a\x00b")
	write(t, repo.dir, "old/image2.bin", "a\x00b")
	write(t, repo.dir, "old/moved.txt", "same\n")
	write(t, repo.dir, "old/moved2.txt", "same\n")
	write(t, repo.dir, "old/gone.txt", "gone\n")
	write(t, repo.dir, "old/unnamed.txt", "unnamed\n")
	write(t, repo.dir, "compare.py", "version 1\n")
	write(t, repo.dir, "big.txt", strings.Repeat("1\n", 30))
	base := commitAll(t, repo.dir)
	for n := 1; n <= 25; n++ {
		write(t, repo.dir, fmt.Sprintf("old/f%02d.txt", n), strings.Repeat("line\n", n)+"version 2\nend\n")
	}
	write(t, repo.dir, "old/wrong.txt", "version 2\ntotal 6\n")
	write(t, repo.dir, "old/order.txt", "y\nx\n")
	write(t, repo.dir, "old/image.bin", "a\x00c")
	write(t, repo.dir, "old/image2.bin", "a\x00c")
	write(t, repo.dir, "compare.py", "version 2\n")
	write(t, repo.dir, "big.txt", strings.Repeat("2\n", 30))
	write(t, repo.dir, "new/moved.txt", "same\n")
	write(t, repo.dir, "new/moved2.txt", "same\n")
	write(t, repo.dir, "new/fresh.txt", "fresh\n")
	for _, file := range []string{"old/moved.txt", "old/moved2.txt", "old/gone.txt"} {
		if err := os.Remove(filepath.Join(repo.dir, file)); err != nil {
			t.Fatal(err)
		}
	}
	run := commitAll(t, repo.dir)

	id := func(commit, path string) string { return gitRun(t, repo.dir, "rev-parse", commit+":"+path) }
	change := func(kind, path string) goldenChange {
		c := goldenChange{Path: path, Change: kind, Script: path == "compare.py"}
		if kind != "added" {
			c.From = id(base, path)
		}
		if kind == "changed" || kind == "added" {
			c.To = id(run, path)
		}
		return c
	}
	confirmed := change("removed", "old/moved2.txt")
	confirmed.Confirmed = map[string]any{"id": "c1"}
	changes := []goldenChange{change("changed", "big.txt"), change("changed", "compare.py"), change("added", "new/fresh.txt"), change("added", "new/moved.txt"), change("added", "new/moved2.txt")}
	for n := 1; n <= 25; n++ {
		changes = append(changes, change("changed", fmt.Sprintf("old/f%02d.txt", n)))
	}
	changes = append(changes, change("removed", "old/gone.txt"), change("changed", "old/image.bin"), change("changed", "old/image2.bin"), change("removed", "old/moved.txt"), confirmed,
		change("changed", "old/order.txt"), change("left_out", "old/unnamed.txt"), change("changed", "old/wrong.txt"))

	s := newPSServer(t, map[string]psAnswer{goldenPath: goldenAnswer(t, base, run, true, changes)})
	list := []string{"golden", "--release-id", "12", "--step", "out"}
	with := func(more ...string) []string { return append(append([]string{}, list...), more...) }
	out, _, err := s.run(t, repo.dir, list...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "out at "+run+" against the baseline at "+base+": 37 changes that no person confirmed, in 11 groups",
		"1. 25 golden files with the same change", "old/f20.txt", "and 5 more", "    -version 1", "    +version 2",
		"One file whole: git diff "+base+" "+run+" -- ':(top)old/f01.txt'",
		"2. 2 moved files, with the same content", "old/moved.txt -> new/moved.txt", "old/moved2.txt -> new/moved2.txt",
		"3. 1 changed golden file", "and 40 more lines",
		"4. 1 changed compare script", "5. 1 added file", "new/fresh.txt",
		"6. 1 removed file", "old/gone.txt", "7. 1 changed golden file that is not text", "9. 1 changed golden file",
		"10. 1 file that no name of the step matches any more", "old/unnamed.txt", "11. 1 changed golden file", "    +total 6",
		"--group 1 --dry-run")
	if strings.Contains(out, "old/f21.txt") {
		t.Fatalf("more than 20 paths of a group are printed:\n%s", out)
	}

	out, _, err = s.run(t, repo.dir, with("--json")...)
	if err != nil {
		t.Fatal(err)
	}
	var read struct {
		Groups []struct {
			Number int
			Files  int
			Paths  []string
		}
	}
	if err := json.Unmarshal([]byte(out), &read); err != nil || len(read.Groups) != 11 || len(read.Groups[0].Paths) != 25 {
		t.Fatalf("%v: %s", err, out)
	}
	// The confirmed removal pairs its file and is not confirmed again.
	if got := read.Groups[1]; got.Files != 2 || !reflect.DeepEqual(got.Paths, []string{"new/moved.txt", "new/moved2.txt", "old/moved.txt"}) {
		t.Fatalf("moved %v", got)
	}

	answer := `{"data":{"dry_run":true,"release":{"id":12,"name":"M"},"step":"out","confirmation_id":null,"changes":[{"path":"old/gone.txt","change":"removed","from":"1","to":null,"script":false},{"path":"old/wrong.txt","change":"changed","from":"1","to":"2","script":false}],"left_open":35,"digest":"sha256:g1"}}`
	s.answers["POST /proof-set/golden-confirmations"] = psAnswer{200, answer}
	out, _, err = s.run(t, repo.dir, with("--group", "2", "--group", "6", "--path", "old/wrong.txt", "--dry-run")...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "out", "dry_run": true, "paths": []any{"new/moved.txt", "new/moved2.txt", "old/gone.txt", "old/moved.txt", "old/wrong.txt"}}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Dry run: nothing was written.", `Confirm 2 changes of the step out in Release 12 "M":`, "removed: old/gone.txt", "changed: old/wrong.txt",
		"35 other changes stay open.", "Digest: sha256:g1", "Only on their explicit word")

	s.answers["POST /proof-set/golden-confirmations"] = psAnswer{200, strings.Replace(answer, `"dry_run":true`, `"dry_run":false,"status":"not_up_to_date","red":0`, 1)}
	out, _, err = s.run(t, repo.dir, with(append([]string{"--path", "old/gone.txt"}, goldenWord...)...)...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "out", "paths": []any{"old/gone.txt"}, "words": goldenWord[1], "source": goldenWord[3], "agent": "claude-code", "digest": "sha256:g1"}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, "Confirmed 2 changes of the step out.", "The step is not up to date: 35 changes are not confirmed.")

	withdrawn := `{"data":{"dry_run":true,"release":{"id":12,"name":"M"},"step":"out","confirmation_id":"c1","changes":[{"path":"old/moved2.txt","change":"removed","from":"1","to":null,"script":false}],"left_open":1,"digest":"sha256:g1"}}`
	s.answers["POST /proof-set/golden-confirmations/withdraw"] = psAnswer{200, withdrawn}
	out, _, err = s.run(t, repo.dir, with("--withdraw", "c1", "--dry-run")...)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).body; !reflect.DeepEqual(got, map[string]any{"step": "out", "dry_run": true, "id": "c1"}) {
		t.Fatalf("sent %v", got)
	}
	wantText(t, out, `Withdraw the confirmation c1 of the step out in Release 12 "M". These changes are open again:`, "removed: old/moved2.txt")
	s.answers["POST /proof-set/golden-confirmations/withdraw"] = psAnswer{200, strings.NewReplacer(`"dry_run":true`, `"dry_run":false,"status":"green","red":0`, `"left_open":1`, `"left_open":0`).Replace(withdrawn)}
	out, _, _ = s.run(t, repo.dir, with(append([]string{"--withdraw", "c1"}, goldenWord...)...)...)
	wantText(t, out, "Withdrew the confirmation c1 of the step out.", "The step is green.")

	posts := func() (n int) {
		for _, r := range s.seen {
			if r.method == "POST" {
				n++
			}
		}
		return n
	}
	before := posts()
	for _, c := range []struct {
		args []string
		want string
	}{
		{with("--group", "12", "--dry-run"), "there is no group 12"},
		{with("--group", "0", "--dry-run"), "there is no group 0"},
		{with("--dry-run"), "--group"},
		{with(goldenWord...), "--group"},
		{with("--path", " ", "--dry-run"), "--path"},
		{with("--path", "a"), "--words"},
		{with("--group", "1"), "--words"},
		{with("--withdraw", "c1", "--path", "a", "--dry-run"), "--withdraw"},
		{with("--withdraw", "", "--dry-run"), "--withdraw"},
	} {
		_, _, err := s.run(t, repo.dir, c.args...)
		wantError(t, err, c.want)
	}
	if posts() != before {
		t.Fatal("a refused command reached the server")
	}
	s.answers["POST /proof-set/golden-confirmations"] = psAnswer{422, `{"error":"nothing_to_confirm","message":"a has no open change in the step out."}`}
	_, _, err = s.run(t, repo.dir, with("--path", "a", "--dry-run")...)
	wantError(t, err, "modernization golden refused (server 422)", "a has no open change")

	// Without one of the commits each changed file stands alone.
	missing := strings.Repeat("9", 40)
	s.answers[goldenPath] = goldenAnswer(t, missing, run, true, changes[:4])
	out, _, err = s.run(t, repo.dir, list...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "This checkout does not hold the commit "+missing, "git fetch origin "+missing, "in 3 groups")

	s.answers[goldenPath] = goldenAnswer(t, base, run, true, nil)
	out, _, _ = s.run(t, repo.dir, list...)
	wantText(t, out, "out has no golden file change that waits for a person.")
	s.answers[goldenPath] = goldenAnswer(t, base, run, false, nil)
	out, _, _ = s.run(t, repo.dir, list...)
	wantText(t, out, "was not compared with the current baseline", "Record the step again.")
	s.answers[goldenPath] = psAnswer{404, `{"error":{"code":"route_not_found","message":"Not Found"},"errors":{"detail":"Not Found"}}`}
	_, _, err = s.run(t, repo.dir, list...)
	wantError(t, err, "The server does not support golden files yet.")
}

// The list of a step comes in pages.
func TestModernizationGoldenReadsEveryPage(t *testing.T) {
	first := goldenAnswer(t, rvFull, rvFull, true, []goldenChange{{Path: "a", Change: "added", To: "1"}})
	first.body = strings.Replace(first.body, `"total":1`, `"total":1001`, 1)
	s := newPSServer(t, map[string]psAnswer{goldenPath: first})
	if _, _, err := s.run(t, t.TempDir(), "golden", "--release-id", "12", "--step", "out"); err != nil {
		t.Fatal(err)
	}
	if got := s.last(t).query; !strings.Contains(got, "page=2") {
		t.Fatalf("query %s", got)
	}
}

// SR-5453 (criteria d9095141 and c3c70721), SR-5495 (394bc4db and 1ab6dd4e).
// SR-5453 (criterion c3c70721), TestCase a24154c9-46fe-422e-8014-7a6630fc81b2.
func TestModernizationPrintsGoldenFiles(t *testing.T) {
	names := `"golden_files":["old","new/*.txt"],"compare_scripts":["compare.py"]`
	golden := `"golden":{"files":3,"scripts":1,"changes":2,"open":1,"confirmations":[{"id":"c1","files":2,"first_path":"old/a.txt","words":"The new version.","source":"USER:x","agent":"claude-code","confirmed_at":"2026-12-28T09:00:00Z","person":{"id":"p","name":"Ivan S."}}],"confirmations_total":3}`
	proof := strings.Replace(proofAnswer, `"key":"unit",`, `"key":"unit",`+golden+`,`, 1)
	preview := `"golden":{"files":3,"scripts":1,"changes":1,"open":1,"open_changes":[{"path":"old/a.txt","change":"changed","script":false}],"names_without_file":["moved"],"compared_with_nothing":{"total":30,"paths":["n/1","n/2"]},"names_gone":["gone"]},"warning":"This comparison step names no golden files. If they are saved again, nobody is told."`
	baseline := strings.Replace(strings.Replace(baselineAnswer, `"confirms":true`, `"confirms":false,`+preview, 1), `"refusals":[]`, `"refusals":[{"code":"baseline_not_green","step":"unit","message":"The step unit has 1 golden file changed."}]`, 1)
	s := newPSServer(t, map[string]psAnswer{"GET /proof-set": goldenSet(names), "GET /modernization/proof": {200, proof}, "PUT /proof-set/baseline": {200, baseline}})

	out, _, err := s.run(t, "", "proof-set", "show", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Golden files: old, new/*.txt", "Compare scripts: compare.py")

	out, _, err = s.run(t, "", "proof", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Golden files: 3, compare scripts: 1", "1 change since the baseline that no person confirmed",
		"modernpath modernization golden --release-id 12 --step unit",
		`Confirmed c1: 2 changes, first old/a.txt · 2026-12-28 09:00 UTC by Ivan S. through claude-code: "The new version."`, "and 2 more confirmations")

	out, _, err = s.run(t, "", "baseline", "--release-id", "12", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "not green", "Golden files: 3, compare scripts: 1", "changed: old/a.txt",
		"This comparison step names no golden files. If they are saved again, nobody is told.",
		"No committed file matches: moved",
		"30 files match only a new name and are compared with nothing: n/1, n/2 and 28 more",
		"The earlier baseline also named: gone. Keep a name until the files it held are confirmed as moved or removed.",
		"The step unit has 1 golden file changed.")
	if strings.Contains(out, "red  ") {
		t.Fatalf("a step without a red test reads red:\n%s", out)
	}
}

// Windows takes at most 32,767 characters on one command line. A git that
// refuses more stands in for it here.
func TestModernizationGoldenManyFilesFitOneCommandLine(t *testing.T) {
	pinGit(t)
	repo := newChainRepo(t)
	path := func(n int) string { return fmt.Sprintf("old/some/longer/folder/name/invoice-%04d.txt", n) }
	for n := range 900 {
		write(t, repo.dir, path(n), "version 1\n"+fmt.Sprint(n)+"\n")
	}
	base := commitAll(t, repo.dir)
	for n := range 900 {
		write(t, repo.dir, path(n), "version 2\n"+fmt.Sprint(n)+"\n")
	}
	run := commitAll(t, repo.dir)
	ids := func(commit string) map[string]string {
		found := map[string]string{}
		for _, line := range strings.Split(gitRun(t, repo.dir, "ls-tree", "-r", commit, "old/"), "\n") {
			entry, file, _ := strings.Cut(line, "\t")
			found[file] = strings.Fields(entry)[2]
		}
		return found
	}
	from, to := ids(base), ids(run)
	var changes []goldenChange
	for n := range 900 {
		changes = append(changes, goldenChange{Path: path(n), Change: "changed", From: from[path(n)], To: to[path(n)]})
	}

	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\nall=\"$*\"\nif [ ${#all} -gt 32000 ]; then echo 'command line too long' >&2; exit 1; fi\nexec '" + git + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	s := newPSServer(t, map[string]psAnswer{goldenPath: goldenAnswer(t, base, run, true, changes)})
	out, _, err := s.run(t, repo.dir, "golden", "--release-id", "12", "--step", "out")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "1. 900 golden files with the same change") {
		t.Fatalf("the files are not one group:\n%s", out)
	}
}
