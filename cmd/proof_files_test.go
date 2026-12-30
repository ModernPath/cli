package cmd

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

// Epic 641: the proof files of a step, sent, listed and saved.

// pfServer is a server that takes and serves proof files: it checks each pack
// against its list as Core does and keeps the order of what it was asked.
type pfServer struct {
	t       *testing.T
	server  *httptest.Server
	calls   []string
	packs   []pfPack
	records []map[string]any
	// answer gives the answer to record number n, from 0.
	answer func(n int, body map[string]any) (int, string)
	limits string
	// reads answers a GET below the Release by path and query.
	reads map[string]any
	// files are the bytes a download gives, by pack and path.
	files map[string]string
	// before answers a request instead of the server when it says so.
	before func(w http.ResponseWriter, r *http.Request) bool
}

type pfPack struct {
	entries map[string]map[string]any
	content map[string]string
	digest  string
}

const pfLimits = `{"request_bytes":90000000,"file_bytes":50000000,"unpacked_bytes":500000000,"files":10000}`

func newPFServer(t *testing.T) *pfServer {
	t.Helper()
	s := &pfServer{t: t, limits: pfLimits, reads: map[string]any{}, files: map[string]string{}}
	s.answer = func(_ int, body map[string]any) (int, string) {
		dry := body["dry_run"] == true
		return 201, strings.Replace(stepRecordAnswer, `"dry_run":false`, fmt.Sprintf(`"dry_run":%v`, dry), 1)
	}
	s.server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.server.Close)
	return s
}

func (s *pfServer) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/systems" {
		healthyProbe(w, r)
		return
	}
	if s.before != nil && s.before(w, r) {
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/compliance/releases/12")
	reply := func(status int, body string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
	switch {
	case path == "/api/import/capabilities":
		body := `{"upload_limit_bytes":90000000`
		if s.limits != "" {
			body += `,"proof_packs":` + s.limits
		}
		reply(200, body+"}")
	case r.Method == http.MethodGet && path == "":
		reply(200, `{"data":{"modernization":{"chain_stops":[]}}}`)
	case r.Method == http.MethodGet && path == "/proof-set":
		reply(200, `{"data":{"proof_set":null}}`)
	case r.Method == http.MethodPost && path == "/modernization/proof-packs":
		pack := readPack(s.t, r)
		s.packs = append(s.packs, pack)
		s.calls = append(s.calls, "pack")
		reply(201, fmt.Sprintf(`{"data":{"id":"pack-%d","digest":%q}}`, len(s.packs), pack.digest))
	case r.Method == http.MethodPost && path == "/modernization/test-runs":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.records = append(s.records, body)
		call := "record"
		if body["dry_run"] == true {
			call = "dry run"
		}
		s.calls = append(s.calls, call)
		reply(s.answer(len(s.records)-1, body))
	case strings.HasPrefix(path, "/modernization/proof-packs/"):
		id := strings.Split(path, "/")[3]
		name := r.URL.Query().Get("path")
		s.calls = append(s.calls, "file "+id+" "+name)
		content, ok := s.files[id+" "+name]
		if !ok {
			reply(404, `{"error":"not_found"}`)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, content)
	default:
		query := r.URL.Query()
		query.Del("system_id")
		answer, ok := s.reads[strings.TrimSuffix(path+"?"+query.Encode(), "?")]
		if !ok {
			s.t.Errorf("unexpected request %s %s", r.Method, r.URL)
			reply(404, `{"error":"not_found"}`)
			return
		}
		if text, plain := answer.(string); plain {
			reply(200, text)
			return
		}
		raw, _ := json.Marshal(map[string]any{"data": answer})
		reply(200, string(raw))
	}
}

func readPack(t *testing.T, r *http.Request) pfPack {
	t.Helper()
	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		t.Errorf("content type: %v", err)
		return pfPack{}
	}
	if r.ContentLength <= 0 {
		t.Errorf("an upload without its length")
	}
	pack := pfPack{entries: map[string]map[string]any{}, content: map[string]string{}}
	parts := multipart.NewReader(r.Body, params["boundary"])
	for {
		part, err := parts.NextPart()
		if err != nil {
			break
		}
		raw, _ := io.ReadAll(part)
		if part.FormName() == "entries" {
			var list []map[string]any
			_ = json.Unmarshal(raw, &list)
			for _, entry := range list {
				pack.entries[str(entry, "path")] = entry
			}
			pack.digest = digestOf(list)
			continue
		}
		archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			t.Errorf("zip: %v", err)
			return pack
		}
		for _, file := range archive.File {
			in, _ := file.Open()
			content, _ := io.ReadAll(in)
			pack.content[file.Name] = string(content)
		}
	}
	if len(pack.content) != len(pack.entries) {
		t.Errorf("the zip holds %d files and its list %d", len(pack.content), len(pack.entries))
	}
	for name, content := range pack.content {
		entry := pack.entries[name]
		if entry == nil || str(entry, "sha256") != sha(content) || entry["size"] != float64(len(content)) {
			t.Errorf("%s is not as its entry says: %v", name, entry)
		}
	}
	return pack
}

func sha(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func digestOf(list []map[string]any) string {
	var entries []proofEntry
	raw, _ := json.Marshal(list)
	_ = json.Unmarshal(raw, &entries)
	return proofDigest(entries)
}

func (s *pfServer) run(t *testing.T, dir string, args ...string) (string, string, error) {
	t.Helper()
	return (&psServer{server: s.server}).run(t, dir, args...)
}

// tree writes files by path below a new folder and gives it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func linkOrSkip(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Skipf("no links here: %v", err)
	}
}

const greenJunit = `<testsuite name="s"><testcase classname="c" name="a"/></testsuite>`

// The run file of one step, with `more` fields.
func runFile(t *testing.T, dir, commit, more string) string {
	t.Helper()
	path := filepath.Join(dir, "run.json")
	content := `{"sha":"` + commit + `","steps":[{"step":"unit",` + more + `}]}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const unitResult = `"results":[{"format":"junit","path":"out/junit.xml"}]`

func chainRepoHead(t *testing.T) (string, string) {
	t.Helper()
	pinGit(t)
	repo := newChainRepo(t)
	return repo.dir, repo.commit(t, "f", "a\n", "First")
}

func (s *pfServer) record(t *testing.T, repo, file string, args ...string) (string, string, error) {
	t.Helper()
	return s.run(t, repo, append([]string{"record", "--release-id", "12", "--file", file}, args...)...)
}

// roles gives the role of each path of the pack.
func (p pfPack) roles() map[string]string {
	roles := map[string]string{}
	for path, entry := range p.entries {
		roles[path] = str(entry, "role")
	}
	return roles
}

// SR-5454 (criterion 85728ff3), TestCase 801a48ff: one digest in CLI and server.
func TestProofDigest(t *testing.T) {
	raw, err := os.ReadFile("testdata/proof-pack-digest.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Digest  string       `json:"digest"`
		Entries []proofEntry `json:"entries"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if got := proofDigest(fixture.Entries); got != fixture.Digest {
		t.Fatalf("digest %s, want %s", got, fixture.Digest)
	}
}

// SR-5454 (criteria ca202e34, 85728ff3), TestCase 801a48ff: the dry run comes
// first, the files second and the record last.
func TestProofFilesOrder(t *testing.T) {
	repo, commit := chainRepoHead(t)
	dir := tree(t, map[string]string{"out/junit.xml": greenJunit, "out/a.png": "png"})
	file := runFile(t, dir, commit, unitResult+`,"files":[{"path":"out/a.png","role":"actual","test":"c a"}]`)
	pack := func(body map[string]any) map[string]any {
		return objects(body["steps"])[0]["pack"].(map[string]any)
	}

	t.Run("a record asks first, sends then and stores last", func(t *testing.T) {
		s := newPFServer(t)
		out, _, err := s.record(t, repo, file)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.calls, []string{"dry run", "pack", "record"}) {
			t.Fatalf("calls %v", s.calls)
		}
		digest := s.packs[0].digest
		if got := pack(s.records[0]); !reflect.DeepEqual(got, map[string]any{"digest": digest}) {
			t.Fatalf("dry run pack %v", got)
		}
		if got := pack(s.records[1]); !reflect.DeepEqual(got, map[string]any{"digest": digest, "id": "pack-1"}) {
			t.Fatalf("record pack %v", got)
		}
		if _, dry := s.records[1]["dry_run"]; dry {
			t.Fatal("the record is still a dry run")
		}
		if strings.Contains(out, "Dry run") {
			t.Fatalf("the first question shows:\n%s", out)
		}
	})

	t.Run("a dry run sends no file and shows what it would send", func(t *testing.T) {
		s := newPFServer(t)
		out, _, err := s.record(t, repo, file, "--dry-run")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.calls, []string{"dry run"}) {
			t.Fatalf("calls %v", s.calls)
		}
		wantText(t, out, "Dry run: nothing was written.", "Files: 3 (1 output file), ")
	})

	// Build note 1: the record is still sent, because it can repair a comparison.
	t.Run("a record that is stored already sends no file", func(t *testing.T) {
		s := newPFServer(t)
		s.answer = func(_ int, body map[string]any) (int, string) {
			return 200, strings.Replace(stepRecordAnswer, `"already_recorded":false`, `"already_recorded":true`, 1)
		}
		out, _, err := s.record(t, repo, file)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.calls, []string{"dry run", "record"}) {
			t.Fatalf("calls %v", s.calls)
		}
		if _, sent := pack(s.records[1])["id"]; sent {
			t.Fatal("a pack id without a pack")
		}
		wantText(t, out, "This record was stored before as run run-1.")
	})

	t.Run("a record that went away meanwhile is sent with its files", func(t *testing.T) {
		s := newPFServer(t)
		s.answer = func(n int, body map[string]any) (int, string) {
			switch n {
			case 0:
				return 200, strings.Replace(stepRecordAnswer, `"already_recorded":false`, `"already_recorded":true`, 1)
			case 1:
				return 422, `{"error":"proof_pack_missing","step":"unit","message":"Not there."}`
			default:
				return 201, stepRecordAnswer
			}
		}
		out, _, err := s.record(t, repo, file)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.calls, []string{"dry run", "record", "pack", "record"}) {
			t.Fatalf("calls %v", s.calls)
		}
		wantText(t, out, "Recorded run run-1.")
	})

	t.Run("a refused dry run sends nothing more", func(t *testing.T) {
		s := newPFServer(t)
		s.answer = func(int, map[string]any) (int, string) {
			return 422, `{"error":"unknown_step","step":"unit","message":"The Proof Set has no step unit."}`
		}
		_, _, err := s.record(t, repo, file)
		wantError(t, err, "unknown_step")
		if !reflect.DeepEqual(s.calls, []string{"dry run"}) {
			t.Fatalf("calls %v", s.calls)
		}
	})

	// SR-5454 (criterion c4df33f2), TestCase 64a92865.
	t.Run("a store that fails says so and nothing is recorded", func(t *testing.T) {
		s := newPFServer(t)
		s.before = func(w http.ResponseWriter, r *http.Request) bool {
			if !strings.HasSuffix(r.URL.Path, "/proof-packs") {
				return false
			}
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(503)
			_, _ = io.WriteString(w, `{"error":"proof_storage_unavailable","message":"The proof files cannot be stored now. Try again."}`)
			return true
		}
		_, _, err := s.record(t, repo, file)
		wantError(t, err, "step unit", "proof_storage_unavailable", "Try again", "Nothing was recorded")
		if !reflect.DeepEqual(s.calls, []string{"dry run"}) {
			t.Fatalf("calls %v", s.calls)
		}
	})

	// SR-5458 (criterion f4bcba9e): the server of an earlier release.
	t.Run("an older server gets the record without files and the person is told", func(t *testing.T) {
		s := newPFServer(t)
		s.limits = ""
		_, errOut, err := s.record(t, repo, file)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.calls, []string{"record"}) {
			t.Fatalf("calls %v", s.calls)
		}
		if _, sent := objects(s.records[0]["steps"])[0]["pack"]; sent {
			t.Fatal("an older server refuses the pack")
		}
		wantText(t, errOut, "takes no proof files yet", "without them")
	})

	// SR-5455 (criterion 4c074656), SR-5458 (criterion f4bcba9e): only a server
	// that says so is an older one. A question that failed loses no file.
	for name, answer := range map[string]func(w http.ResponseWriter){
		"a gateway error": func(w http.ResponseWriter) { w.WriteHeader(502) },
		"a connection that breaks": func(w http.ResponseWriter) {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
		},
		"no JSON":                func(w http.ResponseWriter) { _, _ = io.WriteString(w, "<html>") },
		"JSON that is no answer": func(w http.ResponseWriter) { _, _ = io.WriteString(w, "{}") },
		"limits it cannot read": func(w http.ResponseWriter) {
			_, _ = io.WriteString(w, `{"upload_limit_bytes":90000000,"proof_packs":"yes"}`)
		},
	} {
		for _, args := range [][]string{nil, {"--dry-run"}} {
			t.Run(strings.Join(append([]string{name + " to the question of files stores nothing"}, args...), " "), func(t *testing.T) {
				s := newPFServer(t)
				s.before = func(w http.ResponseWriter, r *http.Request) bool {
					if r.URL.Path != "/api/import/capabilities" {
						return false
					}
					answer(w)
					return true
				}
				_, errOut, err := s.record(t, repo, file, args...)
				wantError(t, err, "whether it takes proof files", "Nothing was recorded", "again")
				if len(s.calls) != 0 || strings.Contains(errOut, "without them") {
					t.Fatalf("calls %v, said %s", s.calls, errOut)
				}
			})
		}
	}
}

// SR-5455 (criterion 4c074656), TestCase d4954979.
func TestProofFilesSent(t *testing.T) {
	repo, commit := chainRepoHead(t)

	send := func(t *testing.T, files map[string]string, more string) (pfPack, string, error) {
		t.Helper()
		s := newPFServer(t)
		_, errOut, err := s.record(t, repo, runFile(t, tree(t, files), commit, more))
		if len(s.packs) == 0 {
			return pfPack{}, errOut, err
		}
		return s.packs[0], errOut, err
	}

	t.Run("each file a step names, a folder with its hidden files, and how it ran", func(t *testing.T) {
		pack, _, err := send(t, map[string]string{
			"out/junit.xml": greenJunit, "out/run.log": "ok\n", "out/a.png": "\x89PNG\x00", "out/empty.txt": "",
			"report/index.html": "<html>", "report/.data/x.json": "{}", "report/deep/pic.png": "p", "report/deep/more/z": "z",
			"out/not-named.txt": "no",
		}, unitResult+`,"tool":{"name":"jest","version":"29"},"command":"./test.sh","note":"Clean clone.","log":"out/run.log","files":[
			{"path":"out/a.png","role":"actual","test":"c a"},{"path":"out/empty.txt"},
			{"path":"report/","role":"report","opens":"index.html"},
			{"path":"report/deep/","role":"screen"},{"path":"report/deep/pic.png","role":"difference"}]`)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]string{
			"modernpath-run.json": "run", "out/junit.xml": "result", "out/run.log": "log", "out/a.png": "actual", "out/empty.txt": "other",
			"report/index.html": "report", "report/.data/x.json": "report", "report/deep/pic.png": "difference", "report/deep/more/z": "screen",
		}
		if got := pack.roles(); !reflect.DeepEqual(got, want) {
			t.Fatalf("roles %v", got)
		}
		if pack.content["out/a.png"] != "\x89PNG\x00" {
			t.Fatal("the bytes changed")
		}
		if str(pack.entries["out/a.png"], "test") != "c a" || str(pack.entries["out/junit.xml"], "format") != "junit" {
			t.Fatalf("entries %v", pack.entries)
		}
		for _, path := range []string{"report/index.html", "report/.data/x.json"} {
			if str(pack.entries[path], "opens") != "report/index.html" {
				t.Fatalf("%s opens %v", path, pack.entries[path])
			}
		}
		var run map[string]any
		if err := json.Unmarshal([]byte(pack.content["modernpath-run.json"]), &run); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(run, map[string]any{"step": "unit", "commit": commit, "command": "./test.sh", "note": "Clean clone.", "tool": map[string]any{"name": "jest", "version": "29"}}) {
			t.Fatalf("run description %v", run)
		}
	})

	t.Run("a folder with a short name is more exact than the run file's own folder", func(t *testing.T) {
		pack, _, err := send(t, map[string]string{"out/junit.xml": greenJunit, "a/pic.png": "p", "top.txt": "t"},
			unitResult+`,"files":[{"path":"./","role":"other"},{"path":"a/","role":"expected"}]`)
		if err != nil {
			t.Fatal(err)
		}
		if got := pack.roles(); got["a/pic.png"] != "expected" || got["top.txt"] != "other" {
			t.Fatalf("roles %v", got)
		}
	})

	t.Run("a step that could not run sends its log", func(t *testing.T) {
		pack, _, err := send(t, map[string]string{"out/run.log": "no SDK\n"}, `"could_not_run":"No SDK.","log":"out/run.log"`)
		if err != nil {
			t.Fatal(err)
		}
		if got := pack.roles(); !reflect.DeepEqual(got, map[string]string{"modernpath-run.json": "run", "out/run.log": "log"}) {
			t.Fatalf("roles %v", got)
		}
	})

	t.Run("a red step sends the same as a green one", func(t *testing.T) {
		red := strings.Replace(greenJunit, `name="a"/>`, `name="a"><failure message="x"/></testcase>`, 1)
		pack, _, err := send(t, map[string]string{"out/junit.xml": red, "out/a.png": "a"}, unitResult+`,"files":[{"path":"out/a.png","role":"actual"}]`)
		if err != nil || len(pack.entries) != 3 {
			t.Fatalf("%v: %v", err, pack.entries)
		}
	})

	t.Run("what is no file of the step is refused by name", func(t *testing.T) {
		files := map[string]string{"out/junit.xml": greenJunit, "out/a.png": "a", "out/.git/config": "x", "modernpath-run.json": "{}", "out/dir/b": "b"}
		for more, want := range map[string][]string{
			`,"log":"out/none.log"`:                                              {"out/none.log", "missing"},
			`,"files":[{"path":"out/none/"}]`:                                    {"out/none/", "missing"},
			`,"files":[{"path":"../outside.txt"}]`:                               {"../outside.txt", "outside"},
			`,"files":[{"path":"out/.git/config"}]`:                              {"out/.git/config", ".git"},
			`,"files":[{"path":"out/.git/"}]`:                                    {"out/.git/", ".git"},
			`,"files":[{"path":"modernpath-run.json"}]`:                          {"modernpath-run.json", "run description"},
			`,"files":[{"path":"./"}]`:                                           {"modernpath-run.json", "run description"},
			`,"files":[{"path":"out/dir"}]`:                                      {"out/dir", "folder", "/"},
			`,"files":[{"path":"out/a.png/"}]`:                                   {"out/a.png/", "no folder"},
			`,"files":[{"role":"actual"}]`:                                       {"files[0]", "path"},
			`,"files":[{"path":"out/a.png","role":"x"}]`:                         {"out/a.png", `"x"`, "expected", "other"},
			`,"files":[{"path":"out/a.png","kind":"x"}]`:                         {`"kind"`},
			`,"files":[{"path":"out/a.png","test":3}]`:                           {"out/a.png", "test"},
			`,"files":"out/a.png"`:                                               {"files", "array"},
			`,"log":["out/a.png"]`:                                               {"log"},
			`,"files":[{"path":"out/a.png","opens":"b"}]`:                        {"out/a.png", "opens"},
			`,"files":[{"path":"out/dir/","opens":"c"}]`:                         {"out/dir/", "opens", "c"},
			`,"log":"out/a.png","files":[{"path":"out/a.png"}]`:                  {"out/a.png", "twice"},
			`,"files":[{"path":"out/a.png"},{"path":"out/../out/a.png"}]`:        {"out/a.png", "twice"},
			`,"files":[{"path":"out/dir/"},{"path":"out/dir/","role":"report"}]`: {"out/dir/", "twice"},
		} {
			s := newPFServer(t)
			_, _, err := s.record(t, repo, runFile(t, tree(t, files), commit, unitResult+more))
			if err == nil {
				t.Fatalf("%s is taken", more)
			}
			wantText(t, err.Error(), append(want, "step unit")...)
			if len(s.calls) != 0 {
				t.Fatalf("%s: the server received %v", more, s.calls)
			}
		}
	})

	t.Run("a link is refused, and left out of a folder by name", func(t *testing.T) {
		secret := filepath.Join(tree(t, map[string]string{"id_rsa": "private"}), "id_rsa")
		dir := tree(t, map[string]string{"out/junit.xml": greenJunit, "rep/a": "a", "rep/.git/config": "x", "rep/sub/.git": "gitdir"})
		linkOrSkip(t, secret, filepath.Join(dir, "rep", "link"))
		linkOrSkip(t, filepath.Dir(secret), filepath.Join(dir, "rep", "folder"))
		for _, path := range []string{"rep/link", "rep/folder/id_rsa", "rep/folder/"} {
			s := newPFServer(t)
			_, _, err := s.record(t, repo, runFile(t, dir, commit, unitResult+`,"files":[{"path":"`+path+`"}]`))
			wantError(t, err, path, "link")
		}
		s := newPFServer(t)
		_, errOut, err := s.record(t, repo, runFile(t, dir, commit, unitResult+`,"files":[{"path":"rep/"}]`))
		if err != nil {
			t.Fatal(err)
		}
		if got := s.packs[0].roles(); len(got) != 3 || got["rep/a"] != "other" {
			t.Fatalf("roles %v", got)
		}
		wantText(t, errOut, "rep/link", "rep/folder", "rep/.git", "rep/sub/.git", "not sent")
	})

	t.Run("a result file outside the folder is recorded, not stored, and named", func(t *testing.T) {
		outside := filepath.Join(tree(t, map[string]string{"junit.xml": greenJunit}), "junit.xml")
		path, _ := json.Marshal(outside)
		pack, errOut, err := send(t, nil, `"results":[{"format":"junit","path":`+string(path)+`}]`)
		if err != nil {
			t.Fatal(err)
		}
		if got := pack.roles(); !reflect.DeepEqual(got, map[string]string{"modernpath-run.json": "run"}) {
			t.Fatalf("roles %v", got)
		}
		wantText(t, errOut, terminalLine(outside), "not stored")
	})

	t.Run("a name that no server path can hold is refused", func(t *testing.T) {
		if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
			t.Skip("this file system keeps no such name")
		}
		dir := tree(t, map[string]string{"out/junit.xml": greenJunit, "rep/\xff": "a"})
		s := newPFServer(t)
		_, _, err := s.record(t, repo, runFile(t, dir, commit, unitResult+`,"files":[{"path":"rep/"}]`))
		wantError(t, err, "rep/", "UTF-8")
	})
}

// SR-5455 (criterion d05e677f), TestCase 8d7f2073.
func TestProofFilesLimits(t *testing.T) {
	repo, commit := chainRepoHead(t)
	// Of random bytes, which no zip makes smaller.
	noise := make([]byte, 5000)
	for i := range noise {
		noise[i] = byte(sha256.Sum256([]byte(fmt.Sprint(i)))[0])
	}
	files := map[string]string{"out/junit.xml": greenJunit, "out/a.bin": string(noise), "out/b.txt": ""}
	more := unitResult + `,"files":[{"path":"out/a.bin"},{"path":"out/b.txt"}]`
	limits := func(request, file, unpacked, count int) string {
		return fmt.Sprintf(`{"request_bytes":%d,"file_bytes":%d,"unpacked_bytes":%d,"files":%d}`, request, file, unpacked, count)
	}
	unpacked := len(noise) + len(greenJunit)

	for name, c := range map[string]struct {
		limits string
		want   []string
	}{
		"file":     {limits(90_000_000, 4999, 1<<30, 100), []string{"out/a.bin", "5,000 bytes", "4,999 bytes"}},
		"unpacked": {limits(90_000_000, 5000, unpacked, 100), []string{"together", groupDigits(int64(unpacked)) + " bytes"}},
		"files":    {limits(90_000_000, 5000, 1<<30, 3), []string{"4 files", "3 files"}},
		"request":  {limits(5000, 5000, 1<<30, 100), []string{"upload", "5,000 bytes"}},
	} {
		for _, args := range [][]string{nil, {"--dry-run"}} {
			s := newPFServer(t)
			s.limits = c.limits
			_, _, err := s.record(t, repo, runFile(t, tree(t, files), commit, more), args...)
			if err == nil {
				t.Fatalf("%s %v: no refusal", name, args)
			}
			wantText(t, err.Error(), append(c.want, "step unit")...)
			if len(s.calls) != 0 {
				t.Fatalf("%s: the server received %v", name, s.calls)
			}
		}
	}

	// Exactly the limit, and an empty file.
	s := newPFServer(t)
	s.limits = limits(90_000_000, 5000, 1<<30, 4)
	if _, _, err := s.record(t, repo, runFile(t, tree(t, files), commit, more)); err != nil {
		t.Fatal(err)
	}
	if got := s.packs[0].content; len(got["out/a.bin"]) != 5000 || got["out/b.txt"] != "" {
		t.Fatal("the files changed")
	}

	// The real limits are those the server names; a proxy before it may be lower.
	s = newPFServer(t)
	s.before = func(w http.ResponseWriter, r *http.Request) bool {
		if !strings.HasSuffix(r.URL.Path, "/proof-packs") {
			return false
		}
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(413)
		_, _ = io.WriteString(w, `{"error":"body_too_large","limit_bytes":1000,"message":"The request is larger than 1,000 bytes."}`)
		return true
	}
	_, _, err := s.record(t, repo, runFile(t, tree(t, files), commit, more))
	wantError(t, err, "step unit", "body_too_large", "Nothing was recorded")
}

// SR-5455 (criterion 555bb92d), TestCase 1e4e3be9.
func TestProofFilesSecretWarning(t *testing.T) {
	repo, commit := chainRepoHead(t)
	home := t.TempDir()
	original := proofHome
	t.Cleanup(func() { proofHome = original })
	proofHome = func() (string, error) { return home, nil }
	junit := strings.Replace(greenJunit, `name="a"/>`, `name="a"><system-out>
token=hunter2 PublicKeyToken=b77a5c561934e089
</system-out></testcase>`, 1)
	log := "start\nPassword: hunter3\nPublicKeyToken=b77a5c561934e089\nat " + filepath.Join(home, "x") + "\nat " + filepath.Join(home, "y") + "\nPassword: $env:DB\nhttps://bob:hunter4@db.example.com\n"
	utf16 := []byte{0xff, 0xfe}
	for _, c := range []byte("ok\r\nsecret = hunter5\r\n") {
		utf16 = append(utf16, c, 0)
	}
	dir := tree(t, map[string]string{"out/junit.xml": junit, "out/run.log": log, "out/other.txt": "password=hunter6", "out/ps.log": string(utf16)})
	step := unitResult + `,"note":"The key = hunter7","command":"./test.sh --token=$TOKEN","log":"%s","files":[{"path":"out/other.txt"}]`

	for _, args := range [][]string{nil, {"--dry-run"}} {
		s := newPFServer(t)
		asked := false
		s.before = func(_ http.ResponseWriter, _ *http.Request) bool { asked = true; return false }
		out, errOut, err := s.record(t, repo, runFile(t, dir, commit, fmt.Sprintf(step, "out/run.log")), args...)
		if err != nil {
			t.Fatal(err)
		}
		if !asked {
			t.Fatal("the warning stopped the record")
		}
		wantText(t, errOut, "step unit: out/junit.xml: line 2 looks like it holds a secret",
			"step unit: out/run.log: lines 2, 7 look like they hold a secret",
			"step unit: note looks like it holds a secret",
			"step unit: out/run.log: 2 lines hold the path of your home folder")
		for _, never := range []string{"hunter", home, "other.txt", "step unit: command"} {
			if strings.Contains(out+errOut, never) {
				t.Fatalf("%q shows in:\n%s", never, out+errOut)
			}
		}
	}

	// What PowerShell writes with > is UTF-16.
	s := newPFServer(t)
	_, errOut, err := s.record(t, repo, runFile(t, dir, commit, fmt.Sprintf(step, "out/ps.log")))
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, errOut, "out/ps.log: line 2 looks like it holds a secret")
	help, _, _ := s.run(t, "", "record", "--help")
	wantText(t, strings.Join(strings.Fields(help), " "), "Other files are not searched")
}

// ---------------------------------------------------------------- reads

const pfRun = "11111111-2222-3333-4444-555555555555"

func pfFile(path, role, content string, more map[string]any) map[string]any {
	file := map[string]any{"path": path, "role": role, "test": nil, "format": nil, "opens": nil, "type": "text/plain", "size": len(content), "sha256": sha(content)}
	for key, value := range more {
		file[key] = value
	}
	return file
}

func pfList(files []any, page, total int) map[string]any {
	return map[string]any{
		"contract_version": 1, "step": map[string]any{"key": "unit", "kind": "tests"},
		"run":  map[string]any{"id": pfRun, "commit": rvFull, "recorded_at": "2026-12-23T07:10:00Z", "person": map[string]any{"id": "p", "name": "Ivan S."}, "agent": "claude-code"},
		"pack": "pk", "message": nil, "page": page, "page_size": 200, "total": total, "files": files, "runs_total": 52,
		"runs": []any{
			map[string]any{"id": pfRun, "commit": rvFull, "recorded_at": "2026-12-23T07:10:00Z", "files": 3, "bytes": 1234, "baseline": false, "closing": true},
			map[string]any{"id": "99999999-2222-3333-4444-555555555555", "commit": rvFull, "recorded_at": "2026-12-22T07:10:00Z", "files": 0, "bytes": 0, "baseline": true, "closing": false},
		},
	}
}

const filesPath = "/modernization/proof/steps/unit/files"

// SR-5458 (criterion f4bcba9e), TestCase d7da8902.
func TestProofFilesListed(t *testing.T) {
	s := newPFServer(t)
	s.reads[filesPath+"?page=1&role=actual&run=baseline&test=c+a"] = pfList([]any{
		pfFile("out/a.png", "actual", "abc", map[string]any{"test": "c a\u001b[2J"}),
		pfFile("out/run.log", "log", "", nil),
	}, 1, 201)
	args := []string{"proof", "--release-id", "12", "--step", "unit", "--files", "--run", "baseline", "--test", "c a", "--role", "actual"}
	out, _, err := s.run(t, "", args...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "unit", "run "+pfRun, "at "+rvFull, "2026-12-23 07:10 UTC", "by Ivan S. through claude-code",
		"actual", "out/a.png", "3 bytes", "c a", "log", "out/run.log", "0 bytes", "Page 1 of 2; read the next one with --page 2",
		"Kept runs", "1,234 bytes", "closing", "baseline", "50 more")
	if strings.Contains(out, "\u001b") {
		t.Fatal("a name reaches the terminal with its control characters")
	}
	out, _, err = s.run(t, "", append(args, "--json")...)
	var answer map[string]any
	if err != nil || json.Unmarshal([]byte(out), &answer) != nil || answer["pack"] != "pk" {
		t.Fatalf("%v: %s", err, out)
	}

	empty := pfList([]any{}, 1, 0)
	empty["message"], empty["pack"] = "No proof data is stored for this run.", nil
	s.reads[filesPath+"?page=1"] = empty
	out, _, err = s.run(t, "", "proof", "--release-id", "12", "--step", "unit", "--files")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "No proof data is stored for this run.", "Kept runs")

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--files"}, "--step"},
		{[]string{"--step", "unit", "--run", "baseline"}, "--files"},
		{[]string{"--step", "unit", "--role", "log"}, "--files"},
		{[]string{"--save-to", "x"}, "--step"},
		{[]string{"--all"}, "--save-to"},
		{[]string{"--step", "unit", "--files", "--coverage"}, "--coverage"},
		{[]string{"--all", "--save-to", "x", "--coverage"}, "--coverage"},
		{[]string{"--step", "unit", "--files", "--uncovered"}, "--coverage"},
		{[]string{"--all", "--save-to", "x", "--step", "unit"}, "--all"},
		{[]string{"--all", "--save-to", "x", "--run", "newest"}, "--all"},
	} {
		_, _, err := s.run(t, "", append([]string{"proof", "--release-id", "12"}, c.args...)...)
		wantError(t, err, c.want)
	}
}

// SR-5458 (criterion f4bcba9e), TestCase d7da8902, and the CLI side of
// 2877e003 (SR-5447) and bc94cf5f (SR-5448): sizes and gaps.
func TestProofFilesGapsShown(t *testing.T) {
	stored := `"proof_data":{"stored":true,"files":3,"output_files":0,"bytes":1234,"message":"No output files are stored."},"agent_note":"Linux."`
	answer := strings.Replace(proofAnswer, `"agent_note":"Linux."`, stored, 1)
	answer = strings.Replace(answer, `"message":null}}`, `"message":null,"proof_storage":{"bytes":5678,"runs":4}}}`, 1)
	s := newPSServer(t, map[string]psAnswer{"GET /modernization/proof": {200, answer}})
	out, _, err := s.run(t, "", "proof", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Files: 3 (no output file), 1,234 bytes. No output files are stored.", "Proof files of this Release: 5,678 bytes in 4 runs")

	s = newPSServer(t, map[string]psAnswer{"GET /modernization/proof": {200, strings.Replace(proofAnswer, `"agent_note":"Linux."`, `"proof_data":{"stored":false,"files":0,"output_files":0,"bytes":0,"message":"No proof data is stored."}`, 1)}})
	out, _, err = s.run(t, "", "proof", "--release-id", "12")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "  No proof data is stored.")

	var ready bytes.Buffer
	command := &cobra.Command{}
	command.SetOut(&ready)
	writeRoadmapCanClose(command, map[string]any{"status": "active", "close_readiness": map[string]any{"can_close": true, "blockers": []any{}, "notes": []any{
		map[string]any{"code": "no_output_files", "step": "unit", "message": "The step unit is green. No output files are stored with its run."},
	}}}, nil, "")
	wantText(t, ready.String(), "Can close: yes · No blocker.", "Note: The step unit is green. No output files are stored with its run.")
}

// SR-5458 (criterion 071692ce), TestCase 6b1d2ad9.
func TestProofFilesSaved(t *testing.T) {
	save := []string{"proof", "--release-id", "12", "--step", "unit", "--save-to"}
	png := "\x89PNG\r\n\x00\xff"

	serve := func(t *testing.T, files ...map[string]any) *pfServer {
		s := newPFServer(t)
		var first, second []any
		for i, file := range files {
			if i < 2 {
				first = append(first, file)
			} else {
				second = append(second, file)
			}
		}
		total := len(files)
		if len(second) > 0 {
			// The second page, as the server pages by 200.
			total = 200 + len(second)
			s.reads[filesPath+"?page=2"] = pfList(second, 2, total)
			s.reads[filesPath+"?page=2&run="+pfRun] = pfList(second, 2, total)
		}
		s.reads[filesPath+"?page=1"] = pfList(first, 1, total)
		return s
	}

	t.Run("every page, with the bytes as they were, below a folder that it makes", func(t *testing.T) {
		s := serve(t, pfFile("out/a.png", "actual", png, nil), pfFile("out/määrä.trace", "trace", "t", nil), pfFile("rep/empty", "report", "", nil))
		s.files = map[string]string{"pk out/a.png": png, "pk out/määrä.trace": "t", "pk rep/empty": ""}
		target := filepath.Join(t.TempDir(), "new", "old-run")
		out, _, err := s.run(t, "", append(save, target)...)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]string{"out/a.png": png, "out/määrä.trace": "t", "rep/empty": ""} {
			got, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(name)))
			if err != nil || string(got) != want {
				t.Fatalf("%s: %q %v", name, got, err)
			}
		}
		wantText(t, out, "Saved 3 files, 9 bytes", pfRun)
		// One after another, in the order of the list.
		if want := []string{"file pk out/a.png", "file pk out/määrä.trace", "file pk rep/empty"}; !reflect.DeepEqual(s.calls, want) {
			t.Fatalf("calls %v", s.calls)
		}
		// Again: nothing changes and each file counts, without a download.
		s.calls = nil
		if _, _, err := s.run(t, "", append(save, target)...); err != nil || len(s.calls) != 0 {
			t.Fatalf("%v %v", err, s.calls)
		}
	})

	t.Run("a file that cannot be saved is named and the others are saved", func(t *testing.T) {
		outside := t.TempDir()
		target := tree(t, map[string]string{"mine.txt": "my own"})
		files := []map[string]any{pfFile("mine.txt", "other", "theirs", nil), pfFile("wrong.txt", "other", "right", nil)}
		files = append(files, pfFile("../escape.txt", "other", "e", nil), pfFile("/abs.txt", "other", "e", nil), pfFile("gone.txt", "other", "g", nil), pfFile("ok.txt", "other", "ok", nil))
		linked := os.Symlink(outside, filepath.Join(target, "link")) == nil
		if linked {
			files = append(files, pfFile("link/in.txt", "other", "e", nil))
		}
		s := serve(t, files...)
		s.files = map[string]string{"pk mine.txt": "theirs", "pk wrong.txt": "wrong", "pk ../escape.txt": "e", "pk /abs.txt": "e", "pk ok.txt": "ok", "pk link/in.txt": "e"}
		out, _, err := s.run(t, "", append(save, target)...)
		wantError(t, err, "mine.txt", "is there already", "wrong.txt", "SHA-256", "../escape.txt", "/abs.txt", "gone.txt", "not_found")
		if linked {
			wantText(t, err.Error(), "link/in.txt")
		}
		wantText(t, out, "Saved 1 file, 2 bytes")
		if got, _ := os.ReadFile(filepath.Join(target, "mine.txt")); string(got) != "my own" {
			t.Fatalf("overwritten: %q", got)
		}
		for _, name := range []string{filepath.Join(target, "wrong.txt"), filepath.Join(target, "gone.txt"), filepath.Join(filepath.Dir(target), "escape.txt"), filepath.Join(outside, "in.txt")} {
			if _, err := os.Lstat(name); err == nil {
				t.Fatalf("%s is there", name)
			}
		}
	})

	t.Run("a broken download leaves no partial file", func(t *testing.T) {
		s := serve(t, pfFile("a.txt", "other", "whole", nil))
		s.before = func(w http.ResponseWriter, r *http.Request) bool {
			if !strings.HasSuffix(r.URL.Path, "/file") {
				return false
			}
			w.Header().Set("Content-Length", "5")
			_, _ = io.WriteString(w, "wh")
			return true
		}
		target := t.TempDir()
		_, _, err := s.run(t, "", append(save, target)...)
		wantError(t, err, "a.txt")
		if left, _ := os.ReadDir(target); len(left) != 0 {
			t.Fatalf("left %v", left)
		}
	})

	// Build note 5: the edge limits requests, and the CLI waits.
	t.Run("a limited request waits, and one that stays limited stops the command", func(t *testing.T) {
		original := limitSleep
		t.Cleanup(func() { limitSleep = original })
		var waits []time.Duration
		limitSleep = func(wait time.Duration) { waits = append(waits, wait) }
		s := serve(t, pfFile("a.txt", "other", "a", nil), pfFile("b.txt", "other", "b", nil), pfFile("c.txt", "other", "c", nil))
		s.files = map[string]string{"pk a.txt": "a", "pk b.txt": "b", "pk c.txt": "c"}
		limited := 1
		s.before = func(w http.ResponseWriter, r *http.Request) bool {
			if r.URL.Query().Get("path") != "b.txt" || limited == 0 {
				return false
			}
			limited--
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return true
		}
		out, _, err := s.run(t, "", append(save, t.TempDir())...)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, out, "Saved 3 files")
		if !reflect.DeepEqual(waits, []time.Duration{7 * time.Second}) {
			t.Fatalf("waits %v", waits)
		}

		limited, s.calls = 1000, nil
		_, _, err = s.run(t, "", append(save, t.TempDir())...)
		wantError(t, err, "limiting", "b.txt")
		if slices.Contains(s.calls, "file pk c.txt") {
			t.Fatalf("it went on: %v", s.calls)
		}
	})

	t.Run("a name that ends in .zip takes one new zip, whole or not at all", func(t *testing.T) {
		s := serve(t, pfFile("out/a.png", "actual", png, nil), pfFile("b.txt", "other", "b", nil))
		s.files = map[string]string{"pk out/a.png": png, "pk b.txt": "b"}
		target := filepath.Join(t.TempDir(), "proof.zip")
		if _, _, err := s.run(t, "", append(save, target)...); err != nil {
			t.Fatal(err)
		}
		if got := unzipped(t, target); !reflect.DeepEqual(got, map[string]string{"out/a.png": png, "b.txt": "b"}) {
			t.Fatalf("zip %v", got)
		}
		_, _, err := s.run(t, "", append(save, target)...)
		wantError(t, err, "proof.zip", "is there already")
		broken := filepath.Join(t.TempDir(), "broken.ZIP")
		s.files["pk b.txt"] = "x"
		_, _, err = s.run(t, "", append(save, broken)...)
		wantError(t, err, "b.txt", "removed")
		if _, err := os.Lstat(broken); err == nil {
			t.Fatal("the incomplete zip is there")
		}

		// A command that is stopped halfway leaves no zip under this name.
		s.files["pk b.txt"] = "b"
		halfway := filepath.Join(t.TempDir(), "halfway.zip")
		s.before = func(_ http.ResponseWriter, r *http.Request) bool {
			if strings.HasSuffix(r.URL.Path, "/file") {
				if _, err := os.Lstat(halfway); err == nil {
					t.Error("the zip has its name before it is whole")
				}
			}
			return false
		}
		if _, _, err := s.run(t, "", append(save, halfway)...); err != nil {
			t.Fatal(err)
		}
		if left, _ := os.ReadDir(filepath.Dir(halfway)); len(left) != 1 || len(unzipped(t, halfway)) != 2 {
			t.Fatalf("left %v", left)
		}
	})

	t.Run("a refusal, and a run without files, leave nothing behind", func(t *testing.T) {
		empty := pfList([]any{}, 1, 0)
		empty["pack"] = nil
		dir := t.TempDir()
		for _, name := range []string{"folder", "all.zip"} {
			s := newPFServer(t)
			s.reads[filesPath+"?page=1"] = empty
			out, _, err := s.run(t, "", append(save, filepath.Join(dir, name))...)
			if err != nil {
				t.Fatal(err)
			}
			wantText(t, out, "Nothing is stored to save")
			s.before = func(w http.ResponseWriter, r *http.Request) bool {
				if !strings.HasSuffix(r.URL.Path, "/files") {
					return false
				}
				w.WriteHeader(422)
				_, _ = io.WriteString(w, `{"error":"no_closing_run","message":"The Release has not been closed."}`)
				return true
			}
			out, _, err = s.run(t, "", append(save, filepath.Join(dir, name), "--run", "closing")...)
			wantError(t, err, "no_closing_run", "has not been closed")
			if out != "" {
				t.Fatalf("it reports a save:\n%s", out)
			}
		}
		if left, _ := os.ReadDir(dir); len(left) != 0 {
			t.Fatalf("left %v", left)
		}
	})

	t.Run("a server that is gone is not asked for every file", func(t *testing.T) {
		var files []map[string]any
		for i := range 2 {
			files = append(files, pfFile(fmt.Sprintf("a%d", i), "other", "x", nil))
		}
		for i := range 8 {
			files = append(files, pfFile(fmt.Sprintf("b%d", i), "other", "x", nil))
		}
		s := serve(t, files...)
		asked, failing := 0, false
		s.before = func(w http.ResponseWriter, r *http.Request) bool {
			if !strings.HasSuffix(r.URL.Path, "/file") {
				return false
			}
			asked++
			if failing {
				w.WriteHeader(503)
				_, _ = io.WriteString(w, `{"error":"proof_storage_unavailable","message":"Try again."}`)
				return true
			}
			w.Header().Set("Content-Length", "9")
			_, _ = io.WriteString(w, "x")
			return true
		}
		for _, failing = range []bool{false, true} {
			asked = 0
			_, _, err := s.run(t, "", append(save, t.TempDir())...)
			wantError(t, err, "a0", "a1", "b0", "stopped")
			if asked != 3 {
				t.Fatalf("asked %d times, failing %v", asked, failing)
			}
		}
	})

	t.Run("nothing is written without --save-to", func(t *testing.T) {
		s := serve(t, pfFile("a.txt", "other", "a", nil))
		dir := t.TempDir()
		if _, _, err := s.run(t, dir, "proof", "--release-id", "12", "--step", "unit", "--files"); err != nil {
			t.Fatal(err)
		}
		if left, _ := os.ReadDir(dir); len(left) != 0 || len(s.calls) != 0 {
			t.Fatalf("left %v, calls %v", left, s.calls)
		}
	})
}

func unzipped(t *testing.T, path string) map[string]string {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	found := map[string]string{}
	for _, file := range archive.File {
		in, _ := file.Open()
		content, _ := io.ReadAll(in)
		found[file.Name] = string(content)
	}
	return found
}

// SR-5458 (criterion 071692ce), TestCase 6b1d2ad9: the whole Release.
func TestProofFilesSavedWhole(t *testing.T) {
	s := newPFServer(t)
	const other = "aaaaaaaa-2222-3333-4444-555555555555"
	run := func(step, id, pack, at string) map[string]any {
		return map[string]any{"step": step, "id": id, "commit": rvFull, "recorded_at": at, "pack": pack, "files": 1, "bytes": 1, "baseline": false, "closing": false}
	}
	s.reads["/modernization/proof-packs?page=1"] = map[string]any{"contract_version": 1, "page": 1, "page_size": 2, "total": 3, "bytes": 3,
		"runs": []any{run("unit", pfRun, "p1", "2026-12-23T07:10:59Z"), run("unit", other, "p2", "2026-12-23T07:10:59Z")}}
	s.reads["/modernization/proof-packs?page=2"] = map[string]any{"contract_version": 1, "page": 2, "page_size": 2, "total": 3, "bytes": 3,
		// A run recorded meanwhile moved p2 to this page: it is saved once.
		"runs": []any{run("unit", other, "p2", "2026-12-23T07:10:59Z"), run("removed", pfRun, "p3", "2026-12-23T07:10:59Z")}}
	list := func(pack string) map[string]any {
		answer := pfList([]any{pfFile("out/a.txt", "actual", pack, nil)}, 1, 1)
		answer["pack"] = pack
		return answer
	}
	s.reads[filesPath+"?page=1&run="+pfRun] = list("p1")
	s.reads[filesPath+"?page=1&run="+other] = list("p2")
	s.reads["/modernization/proof/steps/removed/files?page=1&run="+pfRun] = list("p3")
	s.files = map[string]string{"p1 out/a.txt": "p1", "p2 out/a.txt": "p2", "p3 out/a.txt": "p3"}

	folder := func(step, id string) string {
		return step + "_2026-12-23T071059Z_" + rvFull[:12] + "_" + id[:8]
	}
	want := map[string]string{
		folder("unit", pfRun) + "/out/a.txt": "p1", folder("unit", other) + "/out/a.txt": "p2", folder("removed", pfRun) + "/out/a.txt": "p3",
	}
	target := filepath.Join(t.TempDir(), "proof")
	all := []string{"proof", "--release-id", "12", "--all", "--save-to"}
	out, _, err := s.run(t, "", append(all, target)...)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, out, "Saved 3 files, 6 bytes, of 3 runs")
	for name, content := range want {
		if got, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(name))); err != nil || string(got) != content {
			t.Fatalf("%s: %q %v", name, got, err)
		}
	}

	// A download that broke off starts again and takes only what is missing.
	missing := folder("unit", other) + "/out/a.txt"
	if err := os.Remove(filepath.Join(target, filepath.FromSlash(missing))); err != nil {
		t.Fatal(err)
	}
	s.calls = nil
	out, _, err = s.run(t, "", append(all, target)...)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.calls, []string{"file p2 out/a.txt"}) {
		t.Fatalf("calls %v", s.calls)
	}
	wantText(t, out, "Saved 3 files, 6 bytes, of 3 runs", "2 were there already")

	archive := filepath.Join(t.TempDir(), "all.zip")
	if _, _, err := s.run(t, "", append(all, archive)...); err != nil {
		t.Fatal(err)
	}
	if got := unzipped(t, archive); !reflect.DeepEqual(got, want) {
		t.Fatalf("zip %v", got)
	}
}
