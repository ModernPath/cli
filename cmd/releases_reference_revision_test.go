package cmd

// Epic 572: modernpath releases set-reference-revision records the signed-in
// person's choice of a Modernization Release's reference revision, on their
// word, through PUT /api/compliance/releases/<id>/reference-revision/decision.
//
//   - TC-RV-C1 (criterion a06661ee, and the scenario c598466a): the command's
//     own refusals, before anything is sent, and the commit sent as a full id,
//     resolved with git in the folder it runs in for a Release in place and in
//     --legacy-checkout for one onto a new system.
//   - TC-RV-C2 (criterion 600d688e, and the scenario c598466a): what it sends
//     and what it prints for a dry run with its digest, a write with the
//     digest and a refusal, dry_run_outdated included.
//
// Epic 572, revision 5: every write carries the digest its dry run printed
// (--digest), and --confirm is no flag of the command.
//   - TC-RV-C3 (criterion 786c855c): its help, the CLI reference with its
//     refusal table and pass map, and its section of the CLI guide.
//   - TC-RV-K1 (criterion ad454e82): the CLI guide names the command where it
//     says who chooses the reference revision, and nowhere says that no
//     command chooses it.
//
// Small change after Epic 572: the dry run needs none of --words, --reason,
// --agent and --digest, as roadmap agree's does. Criteria de343311, 7b899785
// and fa77463b replace a06661ee, 600d688e and 786c855c, and the scenario
// 9344dc52 replaces c598466a.
//
// A test server answers the Release read and the route, and refuses a request
// without the bound System's id (4), as the server's routes do. Before the
// Epic the command does not exist, so every case fails on its assertion.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
)

type rvRequest struct {
	method, path, query string
	body                map[string]any
}

// rvServer answers the Release read of Release 12 (in_place as set) and the
// decision route (status and answer as set), each only with system_id=4.
type rvServer struct {
	server  *httptest.Server
	mu      sync.Mutex
	inPlace bool
	status  int
	answer  string
	seen    []rvRequest
}

func newRVServer(t *testing.T, inPlace bool, status int, answer string) *rvServer {
	t.Helper()
	s := &rvServer{inPlace: inPlace, status: status, answer: answer}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.mu.Lock()
		s.seen = append(s.seen, rvRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, body: body})
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("system_id") != "4" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":"not_found"}`)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/compliance/releases/12":
			fmt.Fprintf(w, `{"data":{"release":{"id":12,"name":"New orders in place","system_id":4,"in_place":%t,"legacy_reference_revision":null}}}`, s.inPlace)
		case r.Method == http.MethodPut && r.URL.Path == "/api/compliance/releases/12/reference-revision/decision":
			w.WriteHeader(s.status)
			_, _ = io.WriteString(w, s.answer)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":"not_found"}`)
		}
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *rvServer) requests() []rvRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]rvRequest(nil), s.seen...)
}

// puts are the decision route's requests.
func (s *rvServer) puts() []rvRequest {
	var out []rvRequest
	for _, r := range s.requests() {
		if r.method == http.MethodPut {
			out = append(out, r)
		}
	}
	return out
}

const (
	rvWords  = "Use the commit where every order test passed."
	rvReason = "USER:2026-12-08: Use the commit where every order test passed."
	// A digest of the form a dry run prints.
	rvDigest = "sha256:5f0c8e7a414b6e9c132e8f4a6b1d0700112233445566778899aabbccddeeff00"
)

// rvBase is a run of the command for Release 12 with commit, the person's
// words, the USER: source and --agent claude-code, then extra.
func rvBase(commit string, extra ...string) []string {
	return append([]string{"releases", "set-reference-revision", "--release-id", "12", "--commit", commit,
		"--words", rvWords, "--reason", rvReason, "--agent", "claude-code"}, extra...)
}

// rvArgs is a write of rvBase with the dry run's --digest, then extra.
func rvArgs(commit string, extra ...string) []string {
	return rvBase(commit, append([]string{"--digest", rvDigest}, extra...)...)
}

// rvDryArgs is a dry run of rvBase, without --digest, then extra.
func rvDryArgs(commit string, extra ...string) []string {
	return rvBase(commit, append([]string{"--dry-run"}, extra...)...)
}

// rvCheckoutHere makes the folder the test runs in a git checkout with commits.
func rvCheckoutHere(t *testing.T, commits int) *chainRepo {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	r := &chainRepo{dir: dir}
	gitRun(t, dir, "init", "--quiet", "--object-format=sha1")
	for i := 0; i < commits; i++ {
		// Other contents and messages than buildStraightRepo's, so the two
		// repositories hold no commit in common.
		r.commit(t, "f", fmt.Sprintf("here %d\n", i), fmt.Sprintf("here, commit %d", i))
	}
	return r
}

func rvDryRunAnswer(revision string) string {
	return fmt.Sprintf(`{"data":{"dry_run":true,"revision":%q,"old_revision":null,"in_place":true,`+
		`"results":{"recorded":2,"passed":2,"not_passed":[]},"digest":%q,`+
		`"message":"Reference revision of New orders in place: %s, chosen by Aino Virtanen. Legacy test results: 2 of 2 passed at %s. You can change it later. After a change, every proof reads history from the new commit."}}`,
		revision, rvDigest, revision, revision)
}

// rvNextStep is the line a dry run prints after the digest. Small change
// after Epic 572 (criterion 7b899785): the write needs the words the dry run
// did not carry, as roadmap agree's next step says.
func rvNextStep(digest string) string {
	return "Show this to the person. Record their choice only on their explicit word: run it again without --dry-run, with --digest " + digest + ", their own words as --words and a USER: source with them as --reason."
}

// rvBareDry is a dry run with no --words, --reason, --agent or --digest, then extra.
func rvBareDry(commit string, extra ...string) []string {
	return append([]string{"releases", "set-reference-revision", "--release-id", "12", "--commit", commit, "--dry-run"}, extra...)
}

// rvAnswersPath is read before a test changes its folder.
var rvAnswersPath, _ = filepath.Abs("testdata/reference_revision_answers.json")

// rvAnswers are the server's answers recorded in
// testdata/reference_revision_answers.json, which TC-RV-A1 compares with the
// route's own answer: `dry_run` and `write`, each as the server's body.
func rvAnswers(t *testing.T) (dryRun, write string, revision, message, digest string) {
	t.Helper()
	raw, err := os.ReadFile(rvAnswersPath)
	if err != nil {
		t.Fatal(err)
	}
	var answers map[string]json.RawMessage
	if err := json.Unmarshal(raw, &answers); err != nil {
		t.Fatal(err)
	}
	var dry struct{ Revision, Message, Digest string }
	if err := json.Unmarshal(answers["dry_run"], &dry); err != nil {
		t.Fatal(err)
	}
	return `{"data":` + string(answers["dry_run"]) + `}`, `{"data":` + string(answers["write"]) + `}`, dry.Revision, dry.Message, dry.Digest
}

func rvWriteAnswer(revision, chosenBy, chosenAt string) string {
	return fmt.Sprintf(`{"data":{"release":{"id":12,"name":"New orders in place","legacy_reference_revision":%q},`+
		`"modernization":{"progress":{"reference_revision":{"state":"chosen","revision":%q,"chosen_by":%s,"chosen_at":%s,"taken_over_from":null,"taken_from":null}}}}}`,
		revision, revision, chosenBy, chosenAt)
}

const rvCommitRefusal = " is not a full commit id and cannot be resolved here: give the full 40- or 64-character commit id, or run the command in a checkout of the legacy repository that holds the commit (onto a new system, name that checkout with --legacy-checkout)."

// c3811fef-8ea0-4d73-b4ae-cf050a1c8e97
func TestRV_C1_SetReferenceRevisionRefusesBeforeSendingAndSendsTheFullCommitID(t *testing.T) {
	full := strings.Repeat("ab12", 10)
	answer := rvWriteAnswer(full, `{"id":5,"name":"Aino Virtanen"}`, `"2026-12-08T10:15:00Z"`)

	t.Run("a missing or blank flag of the five, a bad --reason, --agent or --legacy-checkout: nothing is sent", func(t *testing.T) {
		pinGit(t)
		plain := t.TempDir()
		cases := map[string][]string{
			"no --release-id":         {"releases", "set-reference-revision", "--commit", full, "--words", rvWords, "--reason", rvReason, "--agent", "claude-code"},
			"--release-id 0":          rvArgs(full, "--release-id", "0"),
			"no --commit":             {"releases", "set-reference-revision", "--release-id", "12", "--words", rvWords, "--reason", rvReason, "--agent", "claude-code"},
			"blank --commit":          rvArgs("  "),
			"no --words":              {"releases", "set-reference-revision", "--release-id", "12", "--commit", full, "--reason", rvReason, "--agent", "claude-code"},
			"blank --words":           rvArgs(full, "--words", "   "),
			"no --reason":             {"releases", "set-reference-revision", "--release-id", "12", "--commit", full, "--words", rvWords, "--agent", "claude-code"},
			"blank --reason":          rvArgs(full, "--reason", " "),
			"no --agent":              {"releases", "set-reference-revision", "--release-id", "12", "--commit", full, "--words", rvWords, "--reason", rvReason},
			"blank --agent":           rvArgs(full, "--agent", " "),
			"--reason without USER":   rvArgs(full, "--reason", "Aino said yes"),
			"--reason USER: alone":    rvArgs(full, "--reason", "  USER:  "),
			"--reason in lower case":  rvArgs(full, "--reason", "user: yes"),
			"--agent with capitals":   rvArgs(full, "--agent", "Claude Code"),
			"--agent chat":            rvArgs(full, "--agent", "chat"),
			"--agent starting with -": rvArgs(full, "--agent", "-x"),
			"--agent of 64":           rvArgs(full, "--agent", strings.Repeat("a", 64)),
			"--legacy-checkout that is not a checkout": rvArgs(full, "--legacy-checkout", plain),
			// Epic 572, revision 5: a write without the dry run's digest, and
			// --confirm, which is no flag of the command.
			"a write with no --digest":    rvBase(full),
			"a write with blank --digest": rvBase(full, "--digest", "   "),
			"--confirm":                   rvArgs(full, "--confirm"),
			"--confirm with --dry-run":    rvDryArgs(full, "--confirm"),
		}
		for name, args := range cases {
			t.Run(name, func(t *testing.T) {
				server := newRVServer(t, true, http.StatusOK, answer)
				cobraWorkspace(t, server.server, 4)
				out, err := runRoot(t, args...)
				if err == nil {
					t.Fatalf("the command did not refuse:\n%s", out)
				}
				if got := server.requests(); len(got) != 0 {
					t.Errorf("the command sent %d requests before refusing: %v", len(got), got)
				}
			})
		}
	})

	t.Run("the refusals' words", func(t *testing.T) {
		pinGit(t)
		plain := t.TempDir()
		for _, c := range []struct {
			args []string
			want string
		}{
			{[]string{"releases", "set-reference-revision", "--commit", full, "--words", rvWords, "--reason", rvReason, "--agent", "claude-code"}, "--release-id must be a positive integer"},
			{[]string{"releases", "set-reference-revision", "--release-id", "12", "--words", rvWords, "--reason", rvReason, "--agent", "claude-code"}, "--commit is required"},
			{[]string{"releases", "set-reference-revision", "--release-id", "12", "--commit", full, "--reason", rvReason, "--agent", "claude-code"}, "--words is required: the person's own words for this choice"},
			{[]string{"releases", "set-reference-revision", "--release-id", "12", "--commit", full, "--words", rvWords, "--agent", "claude-code"}, "--reason is required: the human's answer, such as USER:<date>: <their words>"},
			{[]string{"releases", "set-reference-revision", "--release-id", "12", "--commit", full, "--words", rvWords, "--reason", rvReason}, "releases set-reference-revision needs --agent <name>: the coding agent that records the person's choice"},
			{rvArgs("  "), "--commit is required"},
			{rvArgs(full, "--words", "   "), "--words is required: the person's own words for this choice"},
			{rvArgs(full, "--reason", " "), "--reason is required: the human's answer, such as USER:<date>: <their words>"},
			{rvArgs(full, "--agent", " "), "releases set-reference-revision needs --agent <name>: the coding agent that records the person's choice"},
			{rvArgs(full, "--reason", "Aino said yes"), "--reason must be the human's decision beginning USER:, followed by the person's own words"},
			{rvArgs(full, "--agent", "Claude Code"), `--agent "Claude Code" is not an agent name: it must match ^[a-z0-9][a-z0-9._-]{0,62}$ (lowercase letters, digits, '.', '_' and '-', at most 63 characters)`},
			{rvArgs(full, "--agent", "chat"), `--agent "chat" is not an agent name: the name chat is reserved for Chat`},
			{rvArgs(full, "--legacy-checkout", plain), "--legacy-checkout " + plain + " is not a git checkout."},
			{rvBase(full), "--digest is required: the digest the dry run printed"},
			{rvBase(full, "--digest", " "), "--digest is required: the digest the dry run printed"},
		} {
			server := newRVServer(t, true, http.StatusOK, answer)
			cobraWorkspace(t, server.server, 4)
			_, err := runRoot(t, c.args...)
			if err == nil || err.Error() != c.want {
				t.Errorf("%v: error = %v; want %q", c.args[2:], err, c.want)
			}
		}
	})

	t.Run("--confirm ends with the unknown flag error and sends nothing, with or without --dry-run", func(t *testing.T) {
		pinGit(t)
		for _, args := range [][]string{rvArgs(full, "--confirm"), rvBase(full, "--confirm"), rvDryArgs(full, "--confirm")} {
			server := newRVServer(t, true, http.StatusOK, answer)
			cobraWorkspace(t, server.server, 4)
			_, err := runRoot(t, args...)
			if err == nil || !strings.Contains(err.Error(), "unknown flag: --confirm") {
				t.Errorf("%v: error = %v; want the unknown flag error", args[2:], err)
			}
			if got := server.requests(); len(got) != 0 {
				t.Errorf("%v: the command sent %d requests: %v", args[2:], len(got), got)
			}
		}
	})

	t.Run("an agent name of 63 characters is sent", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, answer)
		cobraWorkspace(t, server.server, 4)
		agent := strings.Repeat("a", 63)
		if out, err := runRoot(t, rvArgs(full, "--agent", agent)...); err != nil {
			t.Fatalf("set-reference-revision: %v\n%s", err, out)
		}
		if puts := server.puts(); len(puts) != 1 || puts[0].body["agent"] != agent {
			t.Errorf("the request = %v; want the agent %q", puts, agent)
		}
	})

	t.Run("a dry run needs no --digest", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
		cobraWorkspace(t, server.server, 4)
		if out, err := runRoot(t, rvDryArgs(full)...); err != nil {
			t.Fatalf("--dry-run without --digest: %v\n%s", err, out)
		}
		if puts := server.puts(); len(puts) != 1 || puts[0].body["dry_run"] != true {
			t.Errorf("the request = %v; want one dry run", puts)
		}
	})

	// Small change after Epic 572 (criterion de343311, which replaces a06661ee):
	// with --dry-run none of --words, --reason, --agent and --digest is needed,
	// --words and --reason are not checked, and a given --agent is.
	t.Run("with --dry-run none of --words, --reason, --agent and --digest is needed", func(t *testing.T) {
		pinGit(t)
		for name, args := range map[string][]string{
			"none of the four":                 rvBareDry(full),
			"blank --words and --reason":       rvBareDry(full, "--words", "  ", "--reason", " "),
			"a --reason without USER:":         rvBareDry(full, "--reason", "Aino said yes"),
			"an --agent within the rule":       rvBareDry(full, "--agent", "claude-code"),
			"--words and --reason, no --agent": rvBareDry(full, "--words", rvWords, "--reason", rvReason),
		} {
			server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
			cobraWorkspace(t, server.server, 4)
			if out, err := runRoot(t, args...); err != nil {
				t.Errorf("%s: %v\n%s", name, err, out)
				continue
			}
			if puts := server.puts(); len(puts) != 1 || puts[0].body["dry_run"] != true {
				t.Errorf("%s: the request = %v; want one dry run", name, puts)
			}
		}
		for _, c := range []struct {
			args []string
			want string
		}{
			{rvBareDry(full, "--agent", "chat"), `--agent "chat" is not an agent name: the name chat is reserved for Chat`},
			{rvBareDry(full, "--agent", "Claude Code"), `--agent "Claude Code" is not an agent name: it must match ^[a-z0-9][a-z0-9._-]{0,62}$ (lowercase letters, digits, '.', '_' and '-', at most 63 characters)`},
			{[]string{"releases", "set-reference-revision", "--commit", full, "--dry-run"}, "--release-id must be a positive integer"},
			{[]string{"releases", "set-reference-revision", "--release-id", "12", "--dry-run"}, "--commit is required"},
		} {
			server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
			cobraWorkspace(t, server.server, 4)
			_, err := runRoot(t, c.args...)
			if err == nil || err.Error() != c.want {
				t.Errorf("%v: error = %v; want %q", c.args[2:], err, c.want)
			}
			if got := server.requests(); len(got) != 0 {
				t.Errorf("%v: the command sent %d requests before refusing", c.args[2:], len(got))
			}
		}
	})

	// The scenario 9344dc52: in place, the dry run with the commit's short id
	// alone resolves it in the folder the command runs in.
	t.Run("in place, a dry run with a short id and none of the four sends the full id", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
		cobraWorkspace(t, server.server, 4)
		repo := rvCheckoutHere(t, 2)
		target := repo.commits[0]
		if out, err := runRoot(t, rvBareDry(target[:7])...); err != nil {
			t.Fatalf("--dry-run with a short id: %v\n%s", err, out)
		}
		if puts := server.puts(); len(puts) != 1 || puts[0].body["revision"] != target {
			t.Errorf("the request = %v; want the revision %q", puts, target)
		}
	})

	t.Run("a full 40- or 64-character id, in upper or lower case, is sent in lower case without git", func(t *testing.T) {
		pinGit(t)
		for _, given := range []string{strings.ToUpper(full), full, strings.Repeat("CD34", 16)} {
			server := newRVServer(t, true, http.StatusOK, answer)
			// The folder is no git checkout, and --legacy-checkout is not given.
			cobraWorkspace(t, server.server, 4)
			if out, err := runRoot(t, rvArgs(given)...); err != nil {
				t.Fatalf("set-reference-revision %s: %v\n%s", given, err, out)
			}
			puts := server.puts()
			if len(puts) != 1 || puts[0].body["revision"] != strings.ToLower(given) {
				t.Errorf("%s: the request = %v; want the revision %q", given, puts, strings.ToLower(given))
			}
		}
	})

	t.Run("in place, a short id, a branch or a tag is resolved in the folder the command runs in", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, answer)
		cobraWorkspace(t, server.server, 4)
		repo := rvCheckoutHere(t, 3)
		target := repo.commits[1]
		gitRun(t, repo.dir, "tag", "-a", "v1", "-m", "release v1", target)
		head := repo.commits[2]
		// A legacy checkout that holds other commits is not read in place.
		other := buildStraightRepo(t, 2)
		for given, want := range map[string]string{
			target[:7]:                   target,
			strings.ToUpper(target[:10]): target,
			"main":                       head,
			"v1":                         target,
		} {
			before := len(server.puts())
			if out, err := runRoot(t, rvArgs(given, "--legacy-checkout", other.dir)...); err != nil {
				t.Fatalf("set-reference-revision %s: %v\n%s", given, err, out)
			}
			puts := server.puts()
			if len(puts) != before+1 || puts[len(puts)-1].body["revision"] != want {
				t.Errorf("%s: the request = %v; want the revision %q", given, puts[before:], want)
			}
		}
		for _, r := range server.requests() {
			if !strings.Contains(r.query, "system_id=4") {
				t.Errorf("%s %s carries no system_id: %q", r.method, r.path, r.query)
			}
		}
	})

	t.Run("onto a new system, a short id is resolved in --legacy-checkout", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, false, http.StatusOK, answer)
		cobraWorkspace(t, server.server, 4)
		// The folder the command runs in is a checkout of the new system.
		rvCheckoutHere(t, 2)
		legacy := buildStraightRepo(t, 3)
		target := legacy.commits[0]
		if out, err := runRoot(t, rvArgs(target[:8], "--legacy-checkout", legacy.dir)...); err != nil {
			t.Fatalf("set-reference-revision: %v\n%s", err, out)
		}
		if puts := server.puts(); len(puts) != 1 || puts[0].body["revision"] != target {
			t.Errorf("the request = %v; want the revision %q", puts, target)
		}
	})

	t.Run("a commit it cannot resolve there is refused and no write is sent", func(t *testing.T) {
		pinGit(t)
		// The second commit: a straight repository of one commit holds only the first.
		legacy := buildStraightRepo(t, 2)
		held := legacy.commits[1][:9]
		for name, c := range map[string]struct {
			inPlace  bool
			checkout bool
			args     []string
		}{
			"onto a new system without --legacy-checkout, the commit held only here": {false, true, nil},
			"onto a new system, --legacy-checkout does not hold it":                  {false, false, []string{"--legacy-checkout", buildStraightRepo(t, 1).dir}},
			"in place, the commit held only in --legacy-checkout":                    {true, false, []string{"--legacy-checkout", legacy.dir}},
			"in place, the folder is no git checkout":                                {true, false, nil},
		} {
			t.Run(name, func(t *testing.T) {
				server := newRVServer(t, c.inPlace, http.StatusOK, answer)
				cobraWorkspace(t, server.server, 4)
				commit := held
				if c.checkout {
					here := rvCheckoutHere(t, 1)
					commit = here.commits[0][:9]
				}
				_, err := runRoot(t, rvArgs(commit, c.args...)...)
				if want := commit + rvCommitRefusal; err == nil || err.Error() != want {
					t.Errorf("error = %v; want %q", err, want)
				}
				if puts := server.puts(); len(puts) != 0 {
					t.Errorf("a write was sent: %v", puts)
				}
			})
		}
		t.Run("a commit that starts with - is not given to git", func(t *testing.T) {
			server := newRVServer(t, true, http.StatusOK, answer)
			cobraWorkspace(t, server.server, 4)
			rvCheckoutHere(t, 1)
			_, err := runRoot(t, rvArgs("--all")...)
			if want := "--all" + rvCommitRefusal; err == nil || err.Error() != want {
				t.Errorf("error = %v; want %q", err, want)
			}
			if puts := server.puts(); len(puts) != 0 {
				t.Errorf("a write was sent: %v", puts)
			}
		})
	})
}

// 4e29a9c1-5088-42a9-ad6e-64c3c67c6276
func TestRV_C2_SetReferenceRevisionSendsThePersonsWordAndPrintsTheAnswer(t *testing.T) {
	full := strings.Repeat("ab12", 10)
	keys := func(body map[string]any) string {
		var names []string
		for key := range body {
			names = append(names, key)
		}
		sort.Strings(names)
		return strings.Join(names, ",")
	}

	t.Run("the scenario: in place, a short id, first --dry-run, then the write with the digest it printed", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, "")
		cobraWorkspace(t, server.server, 4)
		repo := rvCheckoutHere(t, 2)
		commit := repo.commits[0]
		// The route's answers as TC-RV-A1 records them, at this checkout's commit.
		dryAnswer, writeAnswer, recorded, message, digest := rvAnswers(t)
		if commit != recorded {
			t.Fatalf("guard: the checkout's first commit is %s; the recorded answers name %s", commit, recorded)
		}
		if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(digest) {
			t.Fatalf("guard: the recorded dry run's digest is %q", digest)
		}
		server.answer = dryAnswer
		// Small change after Epic 572 (scenario 9344dc52): the dry run carries the
		// commit alone; Aino's words, the source and the agent go with the write.
		out, err := runRoot(t, rvBareDry(commit[:7])...)
		if err != nil {
			t.Fatalf("--dry-run: %v\n%s", err, out)
		}
		// The dry run prints that nothing was written, the message, the digest and the next step.
		want := "Dry run: nothing was written.\n" + message + "\n" + "Digest: " + digest + "\n" + rvNextStep(digest) + "\n"
		if out != want {
			t.Errorf("the dry run printed:\n%s\nwant:\n%s", out, want)
		}
		puts := server.puts()
		if len(puts) != 1 {
			t.Fatalf("requests = %v; want one write", puts)
		}
		body := puts[0].body
		if keys(body) != "dry_run,revision" || body["revision"] != commit || body["dry_run"] != true {
			t.Errorf("the dry run sent %v", body)
		}
		if !strings.Contains(puts[0].query, "system_id=4") {
			t.Errorf("the write carries no system_id: %q", puts[0].query)
		}

		// Then, once Aino confirms what it showed, the write with the digest it printed, trimmed.
		server.answer = writeAnswer
		out, err = runRoot(t, rvBase(commit[:7], "--digest", "  "+digest+" ")...)
		if err != nil {
			t.Fatalf("the write with --digest: %v\n%s", err, out)
		}
		if want := "Reference revision of New orders in place: " + commit + "\nChosen by Aino Virtanen on 2026-12-08\n"; out != want {
			t.Errorf("the write printed:\n%s\nwant:\n%s", out, want)
		}
		puts = server.puts()
		if body := puts[len(puts)-1].body; keys(body) != "agent,digest,revision,source,words" || body["digest"] != digest {
			t.Errorf("the write sent %v; want the trimmed digest %q", body, digest)
		}
	})

	t.Run("a dry run with --digest sends no digest and still prints the answer's digest", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, rvDryArgs(full, "--digest", "sha256:"+strings.Repeat("0", 64))...)
		if err != nil {
			t.Fatalf("--dry-run --digest: %v\n%s", err, out)
		}
		if !strings.HasPrefix(out, "Dry run: nothing was written.\n") ||
			!strings.HasSuffix(out, "\nDigest: "+rvDigest+"\n"+rvNextStep(rvDigest)+"\n") || strings.Contains(out, "--confirm") {
			t.Errorf("the dry run printed:\n%s", out)
		}
		puts := server.puts()
		// Small change after Epic 572 (criterion 7b899785, which replaces
		// 600d688e): a dry run sends the agent when it is given, and no words,
		// source or digest, even when they are given.
		if body := puts[len(puts)-1].body; keys(body) != "agent,dry_run,revision" || body["dry_run"] != true || body["agent"] != "claude-code" {
			t.Errorf("--dry-run --digest sent %v", body)
		}
	})

	t.Run("a dry run with --words and --reason and no --agent sends the revision and dry_run alone", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, rvBareDry(full, "--words", rvWords, "--reason", rvReason)...)
		if err != nil {
			t.Fatalf("--dry-run: %v\n%s", err, out)
		}
		if !strings.HasSuffix(out, "\nDigest: "+rvDigest+"\n"+rvNextStep(rvDigest)+"\n") {
			t.Errorf("the dry run printed:\n%s", out)
		}
		if body := server.puts()[0].body; keys(body) != "dry_run,revision" || body["revision"] != full {
			t.Errorf("the dry run sent %v", body)
		}
	})

	t.Run("a write sends the digest and no dry_run or confirm; a former member; no chooser", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, false, http.StatusOK, rvWriteAnswer(full, `{"id":9,"name":null}`, `"2026-12-07T23:59:59"`))
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, rvArgs(full)...)
		if err != nil {
			t.Fatalf("write: %v\n%s", err, out)
		}
		if want := "Reference revision of New orders in place: " + full + "\nChosen by a former member on 2026-12-07\n"; out != want {
			t.Errorf("the write printed:\n%s\nwant:\n%s", out, want)
		}
		if body := server.puts()[0].body; keys(body) != "agent,digest,revision,source,words" || body["digest"] != rvDigest {
			t.Errorf("a write sent %v", body)
		}
		server.answer = rvWriteAnswer(full, "null", "null")
		out, err = runRoot(t, rvArgs(full)...)
		if err != nil {
			t.Fatalf("write: %v\n%s", err, out)
		}
		if want := "Reference revision of New orders in place: " + full + "\n"; out != want {
			t.Errorf("with no chooser the write printed:\n%s\nwant:\n%s", out, want)
		}
	})

	t.Run("any refusal prints the server's code and message and exits non-zero, digest_required and dry_run_outdated included", func(t *testing.T) {
		pinGit(t)
		for _, c := range []struct {
			status        int
			code, message string
		}{
			{http.StatusConflict, "dry_run_outdated", "What the dry run showed has changed since. Run the dry run again and show the person what it says now."},
			{http.StatusUnprocessableEntity, "digest_required", "Give the digest the dry run printed. Run the dry run first and show the person what it says."},
			{http.StatusConflict, "results_not_recorded", "No legacy test result of Legacy orders is recorded yet. Record the legacy test results with modernpath modernization record, then choose a commit at which they passed."},
			{http.StatusUnprocessableEntity, "source_too_long", "Keep the USER: source to 2,000 characters or fewer."},
			{http.StatusUnprocessableEntity, "human_source_required", "A reference revision chosen on a person's word needs a USER: source with their words: the person makes the call."},
		} {
			server := newRVServer(t, false, c.status, `{"error":"`+c.code+`","message":"`+c.message+`"}`)
			cobraWorkspace(t, server.server, 4)
			out, err := runRoot(t, rvArgs(full)...)
			if err == nil {
				t.Errorf("%s: the command exited 0:\n%s", c.code, out)
				continue
			}
			if !strings.Contains(err.Error(), c.code+" — "+c.message) {
				t.Errorf("%s: error = %q; want the code and the message", c.code, err)
			}
		}
	})

	t.Run("--json writes the server's answer", func(t *testing.T) {
		pinGit(t)
		server := newRVServer(t, true, http.StatusOK, rvDryRunAnswer(full))
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, rvDryArgs(full, "--json")...)
		if err != nil {
			t.Fatalf("--json: %v\n%s", err, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("--json printed no JSON: %v\n%s", err, out)
		}
		if got["dry_run"] != true || got["revision"] != full || got["digest"] != rvDigest {
			t.Errorf("--json printed %v", got)
		}

		// A refusal with --json prints the server's code and message as without
		// it (the CLI's error line, which under --json every command writes as
		// {"error": ...}), and no answer's data.
		refusal := newRVServer(t, true, http.StatusConflict, `{"error":"dry_run_outdated","message":"What the dry run showed has changed since. Run the dry run again and show the person what it says now."}`)
		cobraWorkspace(t, refusal.server, 4)
		out, err = runRoot(t, rvArgs(full, "--json")...)
		if err == nil || !strings.Contains(err.Error(), "dry_run_outdated — What the dry run showed has changed since.") ||
			strings.Contains(out, `"dry_run"`) || strings.Contains(out, `"release"`) {
			t.Errorf("a refusal with --json: error = %v, printed:\n%s", err, out)
		}
		cobraWorkspace(t, server.server, 4)

		// A write with --json writes the answer's data.
		_, writeAnswer, recorded, _, _ := rvAnswers(t)
		server.answer = writeAnswer
		out, err = runRoot(t, rvArgs(full, "--json")...)
		if err != nil {
			t.Fatalf("a write with --json: %v\n%s", err, out)
		}
		got = nil
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("a write with --json printed no JSON: %v\n%s", err, out)
		}
		release, _ := got["release"].(map[string]any)
		if release["name"] != "New orders in place" || release["legacy_reference_revision"] != recorded || got["modernization"] == nil {
			t.Errorf("a write with --json printed %v", got)
		}
	})
}

// rvFolded is text with its backquotes dropped and its white space folded.
func rvFolded(text string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "`", "")), " ")
}

// rvGuideSection is the guide's section under the heading, up to the next
// heading of the same level or above.
func rvGuideSection(guide, heading string) string {
	lines := strings.Split(guide, "\n")
	level := strings.Index(heading, " ")
	for i, line := range lines {
		if line != heading {
			continue
		}
		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			if m := regexp.MustCompile(`^(#{1,6})\s`).FindStringSubmatch(lines[j]); m != nil && len(m[1]) <= level {
				end = j
				break
			}
		}
		return strings.Join(lines[i:end], "\n")
	}
	return ""
}

func rvGuides(t *testing.T) map[string]string {
	t.Helper()
	guides := map[string]string{}
	for name, path := range map[string]string{
		"modernpath-core/docs/cli.md": "../../../docs/cli.md",
		"the kit's copy of the guide": "../internal/kit/assets/cli-guide/cli.md",
	} {
		data, err := os.ReadFile(filepath.Clean(path))
		// docs/cli.md lies outside this module; the core image tests the
		// module alone. Its identical kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		guides[name] = string(data)
	}
	return guides
}

const rvGuideHeading = "### Set the reference revision on a person's word"

// 08c9796c-fdf2-4c22-b299-72f90b3aadcb
func TestRV_C3_SetReferenceRevisionHelpReferenceAndGuide(t *testing.T) {
	help, err := runRoot(t, "releases", "set-reference-revision", "--help")
	if err != nil {
		t.Fatalf("releases set-reference-revision --help: %v\n%s", err, help)
	}
	if !strings.Contains(help, "modernpath releases set-reference-revision") {
		t.Fatalf("there is no command releases set-reference-revision:\n%s", help)
	}
	places := map[string]string{
		"the help":                    help,
		"the CLI reference's section": referenceSection(t, renderCLIReference(rootCmd), "modernpath releases set-reference-revision"),
	}
	for name, guide := range rvGuides(t) {
		places[name+"'s section"] = rvGuideSection(guide, rvGuideHeading)
	}
	for place, text := range places {
		folded := rvFolded(text)
		if folded == "" {
			t.Errorf("%s is empty", place)
			continue
		}
		for _, want := range []string{
			"records only the choice of the person signed in to modernpath",
			"An agent runs it only on that person's explicit word",
			"with the person's own words as --words and in the USER: source",
			"never from a template",
			"first with --dry-run, whose output it shows the person",
			// Small change after Epic 572 (criterion fa77463b, which replaces
			// 786c855c): in the words of roadmap agree's help.
			"With --dry-run none of --words, --reason, --agent and --digest is needed",
			"it sends --agent when it is given and refuses one outside that rule in the same way",
			// Epic 572, revision 5: every write carries the dry run's digest.
			"only when the person confirms what it showed, it runs it without --dry-run with the --digest the dry run printed, which every write needs",
			"When the server answers dry_run_outdated",
			"the agent runs the dry run again and shows the person what it says now",
			"digest_required",
			// How the commit is given in full.
			"a 40- or 64-character commit id, in upper or lower case, is sent in lower case",
			"resolved with git to the full id of the one commit it names, in lower case",
			"in the folder the command runs in",
			"--legacy-checkout",
			// Assumed default: what the agent does when the dry run finds no result at the commit.
			"When the dry run says that no legacy test result is recorded at the commit, the agent does not confirm",
			"capture matches the reference revision only as the same text",
			"recorded again at the full lower-case id",
			"source_too_long",
		} {
			if !strings.Contains(folded, want) {
				t.Errorf("%s does not say %q", place, want)
			}
		}
		// Nowhere that an in-place reference revision cannot be changed, and no --confirm.
		for _, banned := range []string{"cannot be changed once it is set", "set once", "never changes", "reference_revision_fixed", "--confirm", "confirmation_required"} {
			if strings.Contains(strings.ToLower(folded), banned) {
				t.Errorf("%s still says %q", place, banned)
			}
		}
	}

	// The releases group's summary says that it records a person's reference revision choice.
	group, err := runRoot(t, "releases", "--help")
	if err != nil {
		t.Fatalf("releases --help: %v\n%s", err, group)
	}
	if !strings.Contains(group, "record a person's reference revision choice") {
		t.Errorf("the releases group's summary does not say it records a person's reference revision choice:\n%s", group)
	}

	loop := renderedLoop()
	cells := func(key string) []string {
		return strings.Split(strings.Trim(glossaryRow(t, loop, key), "| "), " | ")
	}
	for key, origin := range map[string]string{
		"words_required":        "server 422",
		"words_too_long":        "server 422",
		"human_source_required": "server 422",
		"source_too_long":       "server 422",
		"invalid_dry_run":       "server 422",
		"results_not_recorded":  "server 409",
		"dry_run_outdated":      "server 409",
		"digest_required":       "server 422",
		"is not a full commit id and cannot be resolved here": "cli",
	} {
		row := cells(key)
		if len(row) != 4 || !strings.Contains(row[1], origin) || row[2] == "" || row[3] == "" {
			t.Errorf("the %s row must give origin %s, what happened and what clears it: %q", key, origin, row)
			continue
		}
		if !strings.Contains(row[2], "`releases set-reference-revision`") {
			t.Errorf("the %s row does not name releases set-reference-revision: %q", key, row[2])
		}
	}
	// The shared rows of the person's words name roadmap accept-lower-level too.
	for _, key := range []string{"words_required", "words_too_long", "human_source_required"} {
		if row := cells(key); len(row) == 4 && !strings.Contains(row[2], "`roadmap accept-lower-level`") {
			t.Errorf("the %s row does not name roadmap accept-lower-level: %q", key, row[2])
		}
	}
	// Epic 572, revision 5: no confirmation_required row; digest_required keeps
	// naming roadmap agree; dry_run_outdated tells to run the dry run again.
	for _, line := range strings.Split(loop, "\n") {
		if strings.HasPrefix(line, "| `confirmation_required`") {
			t.Errorf("the refusal table still has a confirmation_required row: %s", line)
		}
	}
	if row := cells("digest_required"); len(row) == 4 && !strings.Contains(row[2], "`roadmap agree`") {
		t.Errorf("the digest_required row no longer names roadmap agree: %q", row[2])
	}
	if row := cells("dry_run_outdated"); len(row) == 4 &&
		(!strings.Contains(row[3], "dry run again") || !strings.Contains(row[3], "show the person what it says now")) {
		t.Errorf("the dry_run_outdated row does not say to run the dry run again and show the person: %q", row[3])
	}
	// reference_revision_fixed names only roadmap apply's update_release and no
	// longer says that the revision never changes.
	if row := cells("reference_revision_fixed"); len(row) != 4 || !strings.Contains(row[2], "`update_release`") ||
		strings.Contains(glossaryRow(t, loop, "reference_revision_fixed"), "set-reference-revision") ||
		strings.Contains(glossaryRow(t, loop, "reference_revision_fixed"), "never changes") {
		t.Errorf("the reference_revision_fixed row must name only update_release and not say the revision never changes: %q", row)
	}
	for _, key := range []string{"is not an agent name", "reference_revision_required"} {
		if row := glossaryRow(t, loop, key); !strings.Contains(row, "`releases set-reference-revision") {
			t.Errorf("the %s row does not name releases set-reference-revision: %s", key, row)
		}
	}
	if row := phaseRow(t, loop, "| Modernize a legacy system |"); !strings.Contains(row, "`releases set-reference-revision") {
		t.Errorf("the pass map's Modernize a legacy system row does not name releases set-reference-revision: %s", row)
	}
	// The pass map's row names --digest with the command, and no --confirm.
	if row := phaseRow(t, loop, "| Modernize a legacy system |"); !strings.Contains(row, "without `--dry-run` with `--digest <the digest the dry run printed>`") ||
		strings.Contains(row, "--confirm") {
		t.Errorf("the pass map's Modernize a legacy system row must give the write with --digest and no --confirm: %s", row)
	}
}

// e1f6e1b3-fe99-4370-b5e8-67ee9956284a
func TestRV_K1_CLIGuideNamesTheCommandWhereItSaysWhoChooses(t *testing.T) {
	noCommand := regexp.MustCompile(`(?i)no\s+command\s+(can\s+)?chooses?\b`)
	for name, guide := range rvGuides(t) {
		if found := noCommand.FindString(guide); found != "" {
			t.Errorf("%s still says %q", name, found)
		}
		roadmapShow := rvFolded(d2GuideSection(guide, "roadmap show --readiness"))
		if !strings.Contains(roadmapShow, "a person chooses the reference revision on the Release page's Modernization tab, or an agent records their choice with modernpath releases set-reference-revision") {
			t.Errorf("%s: the roadmap show section does not name the command where it says who chooses the reference revision", name)
		}
		section := rvFolded(rvGuideSection(guide, rvGuideHeading))
		if !strings.Contains(section, "modernpath releases set-reference-revision") {
			t.Errorf("%s has no section %q that names the command", name, rvGuideHeading)
		}
	}
}
