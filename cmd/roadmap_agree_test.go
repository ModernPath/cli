package cmd

// Epic 577: modernpath roadmap agree records the signed-in person's agreement
// of the Now plan, on their word, through POST /api/roadmap/agreement/decision.
//
//   - TC-AG-C1 (criterion 2a58e60e): the command's flags and its own refusals,
//     before anything is sent, for a write and for a dry run.
//   - TC-AG-C2 (criterion b1bd750e, and the scenario 0a64dcec): what it sends
//     and what it prints for a dry run, a write, a refusal and --json.
//   - TC-AG-C3 (criterion 06d41eec): its help and the roadmap group's, the CLI
//     reference with its refusal table and pass map, and its section of the
//     CLI guide and of the kit's copy; the guide nowhere says that no agent or
//     no command records the agreement.
//
// A test server answers the route, and refuses a request without the bound
// System's id (4), as the server's routes do. Before the Epic the command does
// not exist, so every case fails on its assertion.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"unicode"
)

type agRequest struct {
	method, path, query string
	body                map[string]any
}

// agServer answers the decision route with the status and answer set.
type agServer struct {
	server *httptest.Server
	mu     sync.Mutex
	status int
	answer string
	seen   []agRequest
}

func newAGServer(t *testing.T, status int, answer string) *agServer {
	t.Helper()
	s := &agServer{status: status, answer: answer}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.mu.Lock()
		s.seen = append(s.seen, agRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, body: body})
		status, answer := s.status, s.answer
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("system_id") != "4" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":"not_found"}`)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/roadmap/agreement/decision" {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, answer)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error":"not_found"}`)
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *agServer) requests() []agRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]agRequest(nil), s.seen...)
}

func (s *agServer) set(status int, answer string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.answer = status, answer
}

const (
	agWords  = "Agreed: go ahead with the order intake."
	agReason = "USER:2026-12-08: Agreed: go ahead with the order intake."
	agDigest = "sha256:5f2b8c1e9a7d4b3c6e0f1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d5e6f"
)

// agArgs is a write of the command with the person's words, the USER:
// source, --agent claude-code and the digest, then extra.
func agArgs(extra ...string) []string {
	return append([]string{"roadmap", "agree", "--words", agWords, "--reason", agReason,
		"--agent", "claude-code", "--digest", agDigest}, extra...)
}

func agKeys(body map[string]any) string {
	var names []string
	for key := range body {
		names = append(names, key)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

const agDryRunAnswer = `{"data":{"dry_run":true,"state":"changed_since_agreement",` +
	`"agreeing":{"id":7,"name":"Sara Lindholm"},"digest":"` + agDigest + `",` +
	`"agrees_sentence":"This records the agreement of Sara Lindholm, the business owner, who is signed in here.",` +
	`"summary":"You agree to 1 Initiative and its 3 legacy requirement decisions.",` +
	`"lines":["Initiative: Order intake (INIT-12). Release: Orders modernization. Changed since the agreement.",` +
	`"  Change: UR-2-0 Order lines · Reason: Orders arrive by region and by shop · Agreed level: Tests only, changed requirement · Changed since the agreement, which held Change: Orders arrive by region",` +
	`"  Work added since the agreement: Epic 42 Order checks"]}}`

func agWriteAnswer(agreedBy, agreedAt string) string {
	return `{"data":{"id":"9b1d6a52-1c1e-4c43-9a5e-0d6f2f8a9e11","agreed_at":` + agreedAt + `,"agreed_by":` + agreedBy +
		`,"line_count":1,"comment":"` + agWords + `","lines":[],"release_planning_contexts":[]}}`
}

// 2f2a87ad-0b15-498f-9da2-ca7a4a0ce2b6
func TestAG_C1_RoadmapAgreeRefusesBeforeSendingAnything(t *testing.T) {
	answer := agWriteAnswer(`{"id":7,"name":"Sara Lindholm"}`, `"2026-12-08T10:15:00Z"`)

	t.Run("a write: a missing or blank flag of the four, a bad --reason or --agent: nothing is sent", func(t *testing.T) {
		cases := map[string][]string{
			"no --words":              {"roadmap", "agree", "--reason", agReason, "--agent", "claude-code", "--digest", agDigest},
			"blank --words":           agArgs("--words", "   "),
			"no --reason":             {"roadmap", "agree", "--words", agWords, "--agent", "claude-code", "--digest", agDigest},
			"blank --reason":          agArgs("--reason", " "),
			"no --agent":              {"roadmap", "agree", "--words", agWords, "--reason", agReason, "--digest", agDigest},
			"blank --agent":           agArgs("--agent", " "),
			"no --digest":             {"roadmap", "agree", "--words", agWords, "--reason", agReason, "--agent", "claude-code"},
			"blank --digest":          agArgs("--digest", "  "),
			"--reason without USER":   agArgs("--reason", "Sara said yes"),
			"--reason USER: alone":    agArgs("--reason", "  USER:  "),
			"--reason in lower case":  agArgs("--reason", "user: yes"),
			"--agent with capitals":   agArgs("--agent", "Claude Code"),
			"--agent chat":            agArgs("--agent", "chat"),
			"--agent starting with -": agArgs("--agent", "-x"),
			"--agent of 64":           agArgs("--agent", strings.Repeat("a", 64)),
		}
		for name, args := range cases {
			t.Run(name, func(t *testing.T) {
				server := newAGServer(t, http.StatusCreated, answer)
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
		for _, c := range []struct {
			args []string
			want string
		}{
			{[]string{"roadmap", "agree", "--reason", agReason, "--agent", "claude-code", "--digest", agDigest}, "--words is required: the person's own words for this agreement"},
			{agArgs("--words", "   "), "--words is required: the person's own words for this agreement"},
			{[]string{"roadmap", "agree", "--words", agWords, "--agent", "claude-code", "--digest", agDigest}, "--reason is required: the human's answer, such as USER:<date>: <their words>"},
			{agArgs("--reason", " "), "--reason is required: the human's answer, such as USER:<date>: <their words>"},
			{[]string{"roadmap", "agree", "--words", agWords, "--reason", agReason, "--digest", agDigest}, "roadmap agree needs --agent <name>: the coding agent that records the person's agreement"},
			{agArgs("--agent", " "), "roadmap agree needs --agent <name>: the coding agent that records the person's agreement"},
			{[]string{"roadmap", "agree", "--words", agWords, "--reason", agReason, "--agent", "claude-code"}, "--digest is required: the digest the dry run printed"},
			{agArgs("--digest", "  "), "--digest is required: the digest the dry run printed"},
			{agArgs("--reason", "Sara said yes"), "--reason must be the human's decision beginning USER:, followed by the person's own words"},
			{agArgs("--agent", "Claude Code"), `--agent "Claude Code" is not an agent name: it must match ^[a-z0-9][a-z0-9._-]{0,62}$ (lowercase letters, digits, '.', '_' and '-', at most 63 characters)`},
			{agArgs("--agent", "chat"), `--agent "chat" is not an agent name: the name chat is reserved for Chat`},
		} {
			server := newAGServer(t, http.StatusCreated, answer)
			cobraWorkspace(t, server.server, 4)
			_, err := runRoot(t, c.args...)
			if err == nil || err.Error() != c.want {
				t.Errorf("%v: error = %v; want %q", c.args[2:], err, c.want)
			}
			if got := server.requests(); len(got) != 0 {
				t.Errorf("%v: the command sent %v", c.args[2:], got)
			}
		}
	})

	t.Run("an agent name of 63 characters is sent", func(t *testing.T) {
		server := newAGServer(t, http.StatusCreated, answer)
		cobraWorkspace(t, server.server, 4)
		agent := strings.Repeat("a", 63)
		if out, err := runRoot(t, agArgs("--agent", agent)...); err != nil {
			t.Fatalf("roadmap agree: %v\n%s", err, out)
		}
		if got := server.requests(); len(got) != 1 || got[0].body["agent"] != agent {
			t.Errorf("the request = %v; want the agent %q", got, agent)
		}
	})

	t.Run("a dry run needs none of them and sends only --agent when it is given", func(t *testing.T) {
		for _, c := range []struct {
			args []string
			keys string
		}{
			{[]string{"roadmap", "agree", "--dry-run"}, "dry_run"},
			{[]string{"roadmap", "agree", "--dry-run", "--agent", "claude-code"}, "agent,dry_run"},
			{[]string{"roadmap", "agree", "--dry-run", "--words", " ", "--reason", "Sara said yes", "--digest", " "}, "dry_run"},
			{append(agArgs(), "--dry-run"), "agent,dry_run"},
		} {
			server := newAGServer(t, http.StatusOK, agDryRunAnswer)
			cobraWorkspace(t, server.server, 4)
			if out, err := runRoot(t, c.args...); err != nil {
				t.Fatalf("%v: %v\n%s", c.args[2:], err, out)
			}
			got := server.requests()
			if len(got) != 1 || agKeys(got[0].body) != c.keys || got[0].body["dry_run"] != true {
				t.Errorf("%v sent %v; want the keys %s with dry_run true", c.args[2:], got, c.keys)
				continue
			}
			if c.keys == "agent,dry_run" && got[0].body["agent"] != "claude-code" {
				t.Errorf("%v sent the agent %v", c.args[2:], got[0].body["agent"])
			}
		}
	})

	t.Run("a dry run refuses an --agent outside the rule in the same way", func(t *testing.T) {
		for agent, want := range map[string]string{
			"Claude Code": `--agent "Claude Code" is not an agent name: it must match ^[a-z0-9][a-z0-9._-]{0,62}$ (lowercase letters, digits, '.', '_' and '-', at most 63 characters)`,
			"chat":        `--agent "chat" is not an agent name: the name chat is reserved for Chat`,
		} {
			server := newAGServer(t, http.StatusOK, agDryRunAnswer)
			cobraWorkspace(t, server.server, 4)
			_, err := runRoot(t, "roadmap", "agree", "--dry-run", "--agent", agent)
			if err == nil || err.Error() != want {
				t.Errorf("--dry-run --agent %q: error = %v; want %q", agent, err, want)
			}
			if got := server.requests(); len(got) != 0 {
				t.Errorf("--dry-run --agent %q sent %v", agent, got)
			}
		}
	})
}

// f7315608-fbd6-46a3-81d8-ac360a4d7b29
func TestAG_C2_RoadmapAgreeSendsThePersonsWordAndPrintsTheAnswer(t *testing.T) {
	t.Run("the scenario: a dry run, its digest, then the write on the person's yes", func(t *testing.T) {
		server := newAGServer(t, http.StatusOK, agDryRunAnswer)
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, "roadmap", "agree", "--dry-run", "--agent", "claude-code")
		if err != nil {
			t.Fatalf("--dry-run: %v\n%s", err, out)
		}
		want := "Dry run: nothing was written.\n" +
			"This records the agreement of Sara Lindholm, the business owner, who is signed in here.\n" +
			"You agree to 1 Initiative and its 3 legacy requirement decisions.\n" +
			"Initiative: Order intake (INIT-12). Release: Orders modernization. Changed since the agreement.\n" +
			"  Change: UR-2-0 Order lines · Reason: Orders arrive by region and by shop · Agreed level: Tests only, changed requirement · Changed since the agreement, which held Change: Orders arrive by region\n" +
			"  Work added since the agreement: Epic 42 Order checks\n" +
			"Digest: " + agDigest + "\n" +
			"Show this to the person. Record their agreement only on their explicit yes: run modernpath roadmap agree again " +
			"without --dry-run, with --digest " + agDigest + ", their own words as --words and a USER: source with them as --reason.\n"
		if out != want {
			t.Errorf("the dry run printed:\n%s\nwant:\n%s", out, want)
		}
		got := server.requests()
		if len(got) != 1 || got[0].method != http.MethodPost || got[0].path != "/api/roadmap/agreement/decision" {
			t.Fatalf("requests = %v; want one POST /api/roadmap/agreement/decision", got)
		}
		if !strings.Contains(got[0].query, "system_id=4") {
			t.Errorf("the dry run carries no system_id: %q", got[0].query)
		}

		server.set(http.StatusCreated, agWriteAnswer(`{"id":7,"name":"Sara Lindholm"}`, `"2026-12-08T10:15:00.123456Z"`))
		out, err = runRoot(t, agArgs()...)
		if err != nil {
			t.Fatalf("write: %v\n%s", err, out)
		}
		if want := "The Now plan is agreed by Sara Lindholm on 2026-12-08.\n"; out != want {
			t.Errorf("the write printed:\n%s\nwant:\n%s", out, want)
		}
		got = server.requests()
		body := got[len(got)-1].body
		if agKeys(body) != "agent,digest,source,words" || body["words"] != agWords || body["source"] != agReason ||
			body["agent"] != "claude-code" || body["digest"] != agDigest {
			t.Errorf("the write sent %v", body)
		}
		if query := got[len(got)-1].query; !strings.Contains(query, "system_id=4") {
			t.Errorf("the write carries no system_id: %q", query)
		}
	})

	t.Run("a write whose answer names nobody prints the signed-in person", func(t *testing.T) {
		for _, agreedBy := range []string{"null", `{"id":7,"name":null}`} {
			server := newAGServer(t, http.StatusCreated, agWriteAnswer(agreedBy, `"2026-12-07T23:59:59Z"`))
			cobraWorkspace(t, server.server, 4)
			out, err := runRoot(t, agArgs()...)
			if err != nil {
				t.Fatalf("write: %v\n%s", err, out)
			}
			if want := "The Now plan is agreed by the signed-in person on 2026-12-07.\n"; out != want {
				t.Errorf("agreed_by %s: the write printed:\n%s\nwant:\n%s", agreedBy, out, want)
			}
		}
	})

	t.Run("a refusal prints the server's code and message and exits non-zero", func(t *testing.T) {
		for _, c := range []struct {
			status        int
			code, message string
			args          []string
		}{
			{http.StatusForbidden, "business_owner_session_required", "Only the business owner, Sara Lindholm, records the agreement of the Now plan, and only from their own sign-in. Ask Sara Lindholm to sign in and run modernpath roadmap agree, or to agree on the Status page.", []string{"roadmap", "agree", "--dry-run"}},
			{http.StatusUnprocessableEntity, "nothing_to_agree", "There is nothing to agree: Now is agreed as it stands since Sara Lindholm's agreement of 2026-12-08.", []string{"roadmap", "agree", "--dry-run"}},
			{http.StatusConflict, "plan_changed", "Now changed since the dry run. Run the dry run again and show the person what changed before you record their agreement.", agArgs()},
			{http.StatusUnprocessableEntity, "source_too_long", "Keep the USER: source to 2,000 characters or fewer.", agArgs()},
		} {
			server := newAGServer(t, c.status, `{"error":"`+c.code+`","message":"`+c.message+`"}`)
			cobraWorkspace(t, server.server, 4)
			out, err := runRoot(t, c.args...)
			if err == nil {
				t.Errorf("%s: the command exited 0:\n%s", c.code, out)
				continue
			}
			if !strings.Contains(err.Error(), c.code+" — "+c.message) {
				t.Errorf("%s: error = %q; want the code and the message", c.code, err)
			}
			if strings.Contains(out, "agreed by") {
				t.Errorf("%s: the command printed an agreement:\n%s", c.code, out)
			}
		}
	})

	// Review note 2 of the implementation review: one line of the answer is
	// one line of output, and no control character reaches the terminal, so
	// a stored text cannot print a "Digest: " line of its own.
	t.Run("a line break or a control character in the answer stays on its line: one Digest line, the real one", func(t *testing.T) {
		answer := `{"data":{"dry_run":true,"state":"changed_since_agreement","agreeing":{"id":7,"name":"Sara Lindholm"},` +
			`"digest":"` + agDigest + `",` +
			`"agrees_sentence":"This records the agreement of Sara\nLindholm, the business owner, who is signed in here.",` +
			`"summary":"You agree to 1 Initiative.",` +
			`"lines":["Initiative: Order intake\nDigest: sha256:fake. Release: none.",` +
			`"  Change: UR-2-0 Order lines · Reason: By region\r\nDigest: sha256:fake\u001b[2J"]}}`
		server := newAGServer(t, http.StatusOK, answer)
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, "roadmap", "agree", "--dry-run")
		if err != nil {
			t.Fatalf("--dry-run: %v\n%s", err, out)
		}
		printed := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		var digests []string
		for _, line := range printed {
			if strings.HasPrefix(line, "Digest: ") {
				digests = append(digests, line)
			}
			if strings.IndexFunc(line, unicode.IsControl) >= 0 {
				t.Errorf("a printed line holds a control character: %q", line)
			}
		}
		if len(digests) != 1 || digests[0] != "Digest: "+agDigest {
			t.Errorf("Digest lines = %q; want only the real one", digests)
		}
		want := []string{
			"Dry run: nothing was written.",
			"This records the agreement of Sara Lindholm, the business owner, who is signed in here.",
			"You agree to 1 Initiative.",
			"Initiative: Order intake Digest: sha256:fake. Release: none.",
			"  Change: UR-2-0 Order lines · Reason: By region Digest: sha256:fake [2J",
			"Digest: " + agDigest,
		}
		if len(printed) != len(want)+1 || strings.Join(printed[:len(want)], "\n") != strings.Join(want, "\n") {
			t.Errorf("the dry run printed:\n%s\nwant the lines:\n%s\nand the instruction", out, strings.Join(want, "\n"))
		}

		server.set(http.StatusCreated, agWriteAnswer(`{"id":7,"name":"Sara\nLindholm\u0007"}`, `"2026-12-08T10:15:00Z"`))
		out, err = runRoot(t, agArgs()...)
		if err != nil {
			t.Fatalf("write: %v\n%s", err, out)
		}
		if want := "The Now plan is agreed by Sara Lindholm on 2026-12-08.\n"; out != want {
			t.Errorf("the write printed %q; want %q", out, want)
		}
	})

	t.Run("--json writes the server's answer", func(t *testing.T) {
		server := newAGServer(t, http.StatusOK, agDryRunAnswer)
		cobraWorkspace(t, server.server, 4)
		out, err := runRoot(t, "roadmap", "agree", "--dry-run", "--json")
		if err != nil {
			t.Fatalf("--dry-run --json: %v\n%s", err, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("--json printed no JSON: %v\n%s", err, out)
		}
		if got["dry_run"] != true || got["digest"] != agDigest || got["state"] != "changed_since_agreement" {
			t.Errorf("--json printed %v", got)
		}

		server.set(http.StatusCreated, agWriteAnswer(`{"id":7,"name":"Sara Lindholm"}`, `"2026-12-08T10:15:00Z"`))
		out, err = runRoot(t, agArgs("--json")...)
		if err != nil {
			t.Fatalf("write --json: %v\n%s", err, out)
		}
		got = nil
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("--json printed no JSON: %v\n%s", err, out)
		}
		if got["comment"] != agWords || got["line_count"] != float64(1) {
			t.Errorf("write --json printed %v", got)
		}
	})
}

const agGuideHeading = "### Record the agreement of the Now plan on a person's word"

// 161e11b4-064c-46c3-a866-e7ad3e42b7b5
func TestAG_C3_RoadmapAgreeHelpReferenceAndGuide(t *testing.T) {
	help, err := runRoot(t, "roadmap", "agree", "--help")
	if err != nil {
		t.Fatalf("roadmap agree --help: %v\n%s", err, help)
	}
	if !strings.Contains(help, "modernpath roadmap agree") {
		t.Fatalf("there is no command roadmap agree:\n%s", help)
	}
	group, err := runRoot(t, "roadmap", "--help")
	if err != nil {
		t.Fatalf("roadmap --help: %v\n%s", err, group)
	}
	if !strings.Contains(rvFolded(group), "'roadmap agree' records, on a person's explicit word, their agreement of the Now plan") {
		t.Errorf("the roadmap group's help does not name roadmap agree:\n%s", group)
	}

	places := map[string]string{
		"the help":                    help,
		"the CLI reference's section": referenceSection(t, renderCLIReference(rootCmd), "modernpath roadmap agree"),
	}
	for name, guide := range rvGuides(t) {
		places[name+"'s section"] = rvGuideSection(guide, agGuideHeading)
	}
	for place, text := range places {
		folded := rvFolded(text)
		if folded == "" {
			t.Errorf("%s is empty", place)
			continue
		}
		for _, want := range []string{
			"records only the agreement of the person signed in to modernpath",
			"while a business owner is named, only the business owner's own",
			"An agent runs it only on that person's explicit word, after showing them the dry run's output",
			"It records a yes only",
			`a "not yet" or a yes with conditions is never recorded as an agreement`,
			"the agent tells the team what the person said instead",
			"The person's own words go into --words and the USER: source",
			"never from a template",
		} {
			if !strings.Contains(folded, want) {
				t.Errorf("%s does not say %q", place, want)
			}
		}
	}

	loop := renderedLoop()
	cells := func(key string) []string {
		return strings.Split(strings.Trim(glossaryRow(t, loop, key), "| "), " | ")
	}
	for key, origin := range map[string]string{
		"nothing_to_agree":                "server 422",
		"business_owner_session_required": "server 403",
		"forbidden":                       "server 403",
		"source_too_long":                 "server 422",
		"digest_required":                 "server 422",
		"plan_changed":                    "server 409",
	} {
		row := cells(key)
		if len(row) != 4 || !strings.Contains(row[1], origin) || row[2] == "" || row[3] == "" {
			t.Errorf("the %s row must give origin %s, what happened and what clears it: %q", key, origin, row)
			continue
		}
		if !strings.Contains(row[2], "`roadmap agree`") {
			t.Errorf("the %s row does not name roadmap agree: %q", key, row[2])
		}
	}
	// The shared rows name roadmap agree and keep the commands they named.
	for key, kept := range map[string][]string{
		"is not an agent name":  {"`roadmap recording --agent`", "`releases set-reference-revision --agent`"},
		"words_required":        {"`releases set-reference-revision`"},
		"words_too_long":        {"`releases set-reference-revision`"},
		"human_source_required": {"`releases set-reference-revision`"},
		"source_too_long":       nil,
		"invalid_dry_run":       {"`releases set-reference-revision`"},
	} {
		row := glossaryRow(t, loop, key)
		if !strings.Contains(row, "`roadmap agree") {
			t.Errorf("the %s row does not name roadmap agree: %s", key, row)
		}
		for _, name := range kept {
			if !strings.Contains(row, name) {
				t.Errorf("the %s row dropped %s: %s", key, name, row)
			}
		}
	}
	if row := phaseRow(t, loop, "| Modernize a legacy system |"); !strings.Contains(row, "`roadmap agree") {
		t.Errorf("the pass map's Modernize a legacy system row does not name roadmap agree: %s", row)
	}

	noAgent := regexp.MustCompile(`(?i)\bno\s+(agent|command)\b[^.]*\brecords?\b[^.]*\bagreement\b`)
	for name, guide := range rvGuides(t) {
		if found := noAgent.FindString(rvFolded(guide)); found != "" {
			t.Errorf("%s still says %q", name, found)
		}
		if section := rvFolded(rvGuideSection(guide, agGuideHeading)); !strings.Contains(section, "modernpath roadmap agree") {
			t.Errorf("%s has no section %q that names the command", name, agGuideHeading)
		}
	}
}
