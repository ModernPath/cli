package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Epic 618: the CLI says which server operations it can use before an agent
// relies on them.

const (
	// The body of a 404 for a path no route matches: this Core's, and the
	// one servers before Epic 618 send (no error.code).
	routeNotFoundBodyNew = `{"errors":{"detail":"Not Found"},"error":{"code":"route_not_found","reason":"Not Found","message":"Not Found"},"request_id":"r1"}`
	routeNotFoundBodyOld = `{"errors":{"detail":"Not Found"},"error":{"reason":"Not Found","message":"Not Found"},"request_id":"r1","trace_id":"t1"}`
	featureMissingText   = "missing (the server is older than this CLI; update Core before relying on it)"
	grantsUnreadable     = "This server cannot read autopilot grants back, so the grant could not be checked. Nothing was recorded. Update Core first."
	grantProbePath       = "/api/work/autopilot-grants?limit=50&offset=0&system_id=9"
	briefingProbePath    = "/api/work/epics/2147483647/briefing?system_id=9"
)

// answer writes one status and body as JSON.
func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

// serverFeaturesWorkspace is a checkout bound to System 9, which the server
// lists, with the System's export on disk. The two probes get grants and
// briefing; the server records every request as "METHOD path?query".
func serverFeaturesWorkspace(t *testing.T, grants, briefing http.HandlerFunc) func() []string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		mu.Unlock()
		switch r.URL.Path {
		case "/api/work/autopilot-grants":
			grants(w, r)
		case "/api/work/epics/2147483647/briefing":
			briefing(w, r)
		case "/api/systems":
			_, _ = w.Write([]byte(`[{"id":9,"name":"Legacy orders","slug":"legacy-orders"}]`))
		case "/api/systems/9/documents":
			_, _ = w.Write([]byte(`{"data":{"documents":[],"next_cursor":null}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	root := t.TempDir()
	writeJSON(t, root, ".modernpath/config.json", map[string]any{"api_url": srv.URL, "system_id": 9, "system_name": "Legacy orders", "system_slug": "legacy-orders"})
	writeTestFile(t, root, ".modernpath/auth.json", `{"token":"test-token"}`)
	writeTestFile(t, root, ".modernpath/legacy-orders/docs_push_manifest.json", `{"generated_at":"2026-10-19T12:00:00Z"}`)
	t.Chdir(root)
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), seen...)
	}
}

// featuresLine is prepare's Server features: line.
func featuresLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Server features: ") {
			return line
		}
	}
	return ""
}

func features(report map[string]any) map[string]any {
	got, _ := report["server_features"].(map[string]any)
	return got
}

// UR 54297aa4 criterion 5209a214.
// TestCase e5c5f78e-fea8-4793-9e1e-a551a907fe6d
func TestAgainstAServerWithoutGrantReadsPrepareNamesThemAndAutopilotCreateSendsNoCreate(t *testing.T) {
	serverFeaturesWorkspace(t, answer(200, `{"data":{"items":[],"next_offset":null}}`), answer(404, `{"error":"Epic not found"}`))
	_, _, presentErr := preparedReport(t)

	seen := serverFeaturesWorkspace(t, answer(404, routeNotFoundBodyOld), answer(404, `{"error":"Epic not found"}`))
	text, report, err := preparedReport(t)
	want := "Server features: autopilot grant reads " + featureMissingText + ", Epic briefing present"
	if line := featuresLine(text); line != want {
		t.Fatalf("Server features line = %q, want %q:\n%s", line, want, text)
	}
	if got := features(report); got["autopilot_grant_reads"] != "missing" || got["epic_briefing"] != "present" {
		t.Fatalf("server_features = %v", report["server_features"])
	}
	// prepare exits as its other checks decide: as it does where grants read back.
	if fmt.Sprint(err) != fmt.Sprint(presentErr) {
		t.Fatalf("prepare exit = %v, want %v as with grant reads present", err, presentErr)
	}

	create := newAutopilotCommand(cliEnvLoad)
	create.SetArgs([]string{"create", "--file", "-", "--json"})
	create.SetIn(strings.NewReader(grantTestInput))
	var stdout, stderrBuf bytes.Buffer
	create.SetOut(&stdout)
	create.SetErr(&stderrBuf)
	createErr := create.Execute()
	stderr := stderrBuf.String()
	if createErr == nil {
		t.Fatalf("autopilot create succeeded against a server without grant reads: %q", stdout.String())
	}
	for _, request := range seen() {
		if strings.HasPrefix(request, "POST ") {
			t.Fatalf("the server received a create request: %v", seen())
		}
	}
	if !strings.Contains(createErr.Error()+stderr, grantsUnreadable) {
		t.Fatalf("autopilot create refusal = %v %q, want %q", createErr, stderr, grantsUnreadable)
	}
}

// SR c30652b1 criterion cf7284e4.
// TestCase 4d9186c6-4136-4f4c-8fbb-3574e23ff7e9
func TestPrepareReportsBothServerFeaturesPresentWhenTheirRoutesAnswer(t *testing.T) {
	for _, tc := range []struct {
		name             string
		grants, briefing http.HandlerFunc
	}{
		{"2xx answers", answer(200, `{"data":{"items":[],"next_offset":null}}`), answer(200, `{"data":{}}`)},
		{"controller 404s", answer(404, `{"error":{"code":"grant_not_found","message":"no grant"}}`), answer(404, `{"error":"Epic not found"}`)},
		{"raised 404 on an existing route", answer(404, `{"errors":{"detail":"Not Found"},"error":{"code":"not_found","reason":"Not Found","message":"Not Found"}}`), answer(204, ``)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seen := serverFeaturesWorkspace(t, tc.grants, tc.briefing)
			text, report, _ := preparedReport(t)
			if line := featuresLine(text); line != "Server features: autopilot grant reads present, Epic briefing present" {
				t.Fatalf("Server features line = %q:\n%s", line, text)
			}
			if got := features(report); fmt.Sprint(got) != "map[autopilot_grant_reads:present epic_briefing:present]" {
				t.Fatalf("server_features = %v", report["server_features"])
			}
			// One read probe per feature: the first page autopilot list reads,
			// and the briefing of an Epic id no Epic has.
			probes := map[string]int{}
			for _, request := range seen() {
				if strings.Contains(request, "autopilot-grants") || strings.Contains(request, "/briefing") {
					probes[request]++
				}
			}
			// preparedReport runs prepare twice: text and --json.
			if len(probes) != 2 || probes["GET "+grantProbePath] != 2 || probes["GET "+briefingProbePath] != 2 {
				t.Fatalf("probes = %v, want GET %s and GET %s once per run", probes, grantProbePath, briefingProbePath)
			}
		})
	}
}

// SR c30652b1 criterion c4f41415.
// TestCase b79898d3-9936-4554-8d11-d95f8abd02ef
func TestPrepareNamesAMissingServerFeatureWithoutANextLineAndKeepsItsExitStatus(t *testing.T) {
	serverFeaturesWorkspace(t, answer(200, `{"data":{"items":[],"next_offset":null}}`), answer(200, `{"data":{}}`))
	_, present, presentErr := preparedReport(t)
	for _, body := range []string{routeNotFoundBodyNew, routeNotFoundBodyOld} {
		serverFeaturesWorkspace(t, answer(404, body), answer(404, body))
		text, report, err := preparedReport(t)
		want := "Server features: autopilot grant reads " + featureMissingText + ", Epic briefing " + featureMissingText
		if line := featuresLine(text); line != want {
			t.Fatalf("%s: Server features line = %q, want %q", body, line, want)
		}
		if got := features(report); got["autopilot_grant_reads"] != "missing" || got["epic_briefing"] != "missing" {
			t.Fatalf("%s: server_features = %v", body, report["server_features"])
		}
		if fmt.Sprint(report["next_steps"]) != fmt.Sprint(present["next_steps"]) {
			t.Fatalf("%s: next steps = %v, want %v as with both features present", body, report["next_steps"], present["next_steps"])
		}
		if fmt.Sprint(err) != fmt.Sprint(presentErr) {
			t.Fatalf("%s: prepare exit = %v, want %v as with both features present", body, err, presentErr)
		}
	}
}

// SR c30652b1 criterion 8c6bfe22.
// TestCase 845d13ea-02c7-48c4-b144-64f013b1e688
func TestPrepareReadsAFeatureAsUnknownWhenItsProbeFailsOrTheSystemIsUnreachable(t *testing.T) {
	hangUp := func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}
	slow := func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}
	old := prepareReadTimeout
	prepareReadTimeout = 200 * time.Millisecond
	defer func() { prepareReadTimeout = old }()
	cases := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"network error", hangUp},
		{"timeout", slow},
		{"404 without a JSON body", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }},
		{"404 with an empty body", answer(404, ``)},
		{"404 JSON of neither shape", answer(404, `{"message":"no route"}`)},
		{"429", answer(429, `{"error":"slow down"}`)},
	}
	for _, status := range []int{400, 401, 403, 409, 422, 500, 503} {
		cases = append(cases, struct {
			name    string
			handler http.HandlerFunc
		}{fmt.Sprint(status), answer(status, `{"error":{"code":"x","message":"y"}}`)})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seen := serverFeaturesWorkspace(t, tc.handler, tc.handler)
			text, report, _ := preparedReport(t)
			if line := featuresLine(text); line != "Server features: autopilot grant reads unknown, Epic briefing unknown" {
				t.Fatalf("Server features line = %q:\n%s", line, text)
			}
			if got := features(report); fmt.Sprint(got) != "map[autopilot_grant_reads:unknown epic_briefing:unknown]" {
				t.Fatalf("server_features = %v", report["server_features"])
			}
			if tc.name == "429" {
				// A limited probe is not sent again: one per feature and run.
				count := 0
				for _, request := range seen() {
					if strings.Contains(request, "autopilot-grants") {
						count++
					}
				}
				if count != 2 {
					t.Fatalf("grant probe sent %d times over two runs, want 2: %v", count, seen())
				}
			}
		})
	}

	t.Run("System not reachable", func(t *testing.T) {
		var mu sync.Mutex
		var probes []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "autopilot-grants") || strings.Contains(r.URL.Path, "/briefing") {
				mu.Lock()
				probes = append(probes, r.URL.Path)
				mu.Unlock()
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":3,"name":"Other"}]`))
		}))
		defer srv.Close()
		cobraWorkspace(t, srv, 9)
		text, report, _ := preparedReport(t)
		if report["access"] != "unreachable" {
			t.Fatalf("fixture: access = %v", report["access"])
		}
		if line := featuresLine(text); line != "Server features: autopilot grant reads unknown, Epic briefing unknown" {
			t.Fatalf("Server features line = %q:\n%s", line, text)
		}
		if got := features(report); fmt.Sprint(got) != "map[autopilot_grant_reads:unknown epic_briefing:unknown]" {
			t.Fatalf("server_features = %v", report["server_features"])
		}
		mu.Lock()
		defer mu.Unlock()
		if len(probes) != 0 {
			t.Fatalf("probes sent to an unreachable System: %v", probes)
		}
	})
}

// grantServer answers the grant list with list and a create with a saved
// grant, and records each request as "METHOD path".
func grantServer(t *testing.T, list http.HandlerFunc) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var seen []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		mu.Unlock()
		if r.Method == http.MethodGet {
			list(w, r)
			return
		}
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		b["id"] = grantTestID
		b["granted_by_id"] = 5
		b["inserted_at"] = "2026-11-17T12:00:00Z"
		_ = json.NewEncoder(w).Encode(map[string]any{"data": b})
	}))
	t.Cleanup(s.Close)
	return s, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), seen...)
	}
}

func runGrantCreate(t *testing.T, s *httptest.Server) (string, error) {
	t.Helper()
	cmd := newAutopilotCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, s, 4), nil })
	cmd.SetArgs([]string{"create", "--file", "-", "--json"})
	cmd.SetIn(strings.NewReader(grantTestInput))
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	err := cmd.Execute()
	return out.String(), err
}

// SR 6bd4f9d1 criterion 15c2e2fe.
// TestCase d24e2a73-b482-4517-b248-68afc3bbd8f0
func TestAutopilotCreateSendsNoCreateWhenTheGrantListCannotBeRead(t *testing.T) {
	for _, body := range []string{routeNotFoundBodyNew, routeNotFoundBodyOld} {
		s, seen := grantServer(t, answer(404, body))
		out, err := runGrantCreate(t, s)
		if err == nil || err.Error() != grantsUnreadable {
			t.Fatalf("route-not-found: err = %v, want exactly %q", err, grantsUnreadable)
		}
		if got := seen(); len(got) != 1 || got[0] != "GET /api/work/autopilot-grants?limit=50&offset=0&system_id=4" || out != "" {
			t.Fatalf("route-not-found: requests = %v, out = %q; want only the list read", got, out)
		}
	}
	for name, list := range map[string]http.HandlerFunc{
		"refused":          answer(403, `{"error":{"code":"forbidden","message":"no"}}`),
		"server fault":     answer(500, `{"error":{"reason":"boom"}}`),
		"edge 404":         func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) },
		"invalid list":     answer(200, `{"data":{"next_offset":null}}`),
		"network hang-up":  func(w http.ResponseWriter, _ *http.Request) { c, _, _ := w.(http.Hijacker).Hijack(); _ = c.Close() },
		"controller 404":   answer(404, `{"error":{"code":"system_not_found","message":"no System"}}`),
		"undecodable 2xx ": answer(200, `<html>`),
	} {
		t.Run(name, func(t *testing.T) {
			s, seen := grantServer(t, list)
			out, err := runGrantCreate(t, s)
			if err == nil || !strings.HasPrefix(err.Error(), grantsUnreadable) || out != "" {
				t.Fatalf("err = %v, out = %q; want the refusal %q", err, out, grantsUnreadable)
			}
			for _, request := range seen() {
				if strings.HasPrefix(request, "POST ") {
					t.Fatalf("the server received a create request: %v", seen())
				}
			}
		})
	}
}

// SR 6bd4f9d1 criterion 4d7230dd.
// TestCase 2a2c6abf-dd9c-4ece-870e-915dd5c7cd91
func TestAutopilotCreateRecordsTheGrantAfterASuccessfulGrantListRead(t *testing.T) {
	s, seen := grantServer(t, answer(200, `{"data":{"items":[],"next_offset":null}}`))
	out, err := runGrantCreate(t, s)
	if err != nil {
		t.Fatal(err)
	}
	got := seen()
	if len(got) != 2 || got[0] != "GET /api/work/autopilot-grants?limit=50&offset=0&system_id=4" || got[1] != "POST /api/work/autopilot-grants" {
		t.Fatalf("requests = %v; want the list read, then one create", got)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("output is not the saved grant: %v: %q", err, out)
	}
	if printed["id"] != grantTestID || printed["granted_by_id"] != float64(5) || printed["system_id"] != float64(4) {
		t.Fatalf("printed grant = %v", printed)
	}
}

// SR-5333 criterion bb19e4b8: create accepts exactly the grant pages list accepts.
// TestCase 43cd8abb-4c19-48f3-bdef-e78fbd822cb0
func TestAutopilotCreateValidatesTheGrantPageAsListDoes(t *testing.T) {
	const grant = `{"id":"` + grantTestID + `","system_id":%d,"granted_by_id":5,"inserted_at":"2026-11-17T12:00:00Z","expires_at":"2099-11-17T13:00:00Z","expired":false,"epic_ids":[7]}`
	for name, page := range map[string]string{
		"malformed grant entry":          `{"data":{"items":[{}],"next_offset":null}}`,
		"grant that is not an object":    `{"data":{"items":[7],"next_offset":null}}`,
		"next_offset missing":            `{"data":{"items":[]}}`,
		"next_offset not a whole number": `{"data":{"items":[],"next_offset":1.5}}`,
		"next_offset a string":           `{"data":{"items":[],"next_offset":"50"}}`,
		"grant of another System":        `{"data":{"items":[` + fmt.Sprintf(grant, 9) + `],"next_offset":null}}`,
		"grant without a deadline":       `{"data":{"items":[{"id":"` + grantTestID + `","system_id":4,"granted_by_id":5,"inserted_at":"2026-11-17T12:00:00Z","expired":false,"epic_ids":[7]}],"next_offset":null}}`,
		"grant with invalid Epic scope":  `{"data":{"items":[{"id":"` + grantTestID + `","system_id":4,"granted_by_id":5,"inserted_at":"2026-11-17T12:00:00Z","expires_at":"2099-11-17T13:00:00Z","expired":false,"epic_ids":[]}],"next_offset":null}}`,
	} {
		t.Run(name, func(t *testing.T) {
			s, seen := grantServer(t, answer(200, page))
			out, err := runGrantCreate(t, s)
			if err == nil || !strings.HasPrefix(strings.ToLower(err.Error()), strings.ToLower(grantsUnreadable+"\nautopilot ")) || out != "" {
				t.Fatalf("err = %v, out = %q; want the refusal %q and the reason", err, out, grantsUnreadable)
			}
			for _, request := range seen() {
				if strings.HasPrefix(request, "POST ") {
					t.Fatalf("the server received a create request: %v", seen())
				}
			}
		})
	}
	t.Run("valid page still creates", func(t *testing.T) {
		s, seen := grantServer(t, answer(200, `{"data":{"items":[`+fmt.Sprintf(grant, 4)+`],"next_offset":null}}`))
		if _, err := runGrantCreate(t, s); err != nil {
			t.Fatal(err)
		}
		if got := seen(); len(got) != 2 || !strings.HasPrefix(got[0], "GET ") || got[1] != "POST /api/work/autopilot-grants" {
			t.Fatalf("requests = %v; want the list read, then one create", got)
		}
	})
}

// SR 42b8c3af criterion cd6a0abe.
// TestCase fb1ed259-1a04-45d7-9a55-284851871a2a
func TestTheCLIReportsARouteNotFound404AsAnOlderServerAndKeepsOther404Messages(t *testing.T) {
	const hint = "Run 'modernpath status' to check the System binding."
	older := func(method, path string) string {
		return "The server has no " + method + " " + path + " route; it is older than this CLI. Update Core or use an older CLI."
	}
	for _, body := range []string{routeNotFoundBodyNew, routeNotFoundBodyOld} {
		s := httptest.NewServer(answer(404, body))
		env := nativeCLIEnv(t, s, 4)

		// serverRefusal and withBindingHint, with the method and path the
		// transport sent and without the query string.
		status, response, err := env.get("/api/work/things/7?system_id=4")
		if err != nil {
			t.Fatal(err)
		}
		if msg := serverRefusal("thing", status, response).Error(); !strings.HasSuffix(msg, "\n"+older("GET", "/api/work/things/7")) || strings.Contains(msg, hint) {
			t.Errorf("%s: serverRefusal = %q", body, msg)
		}
		status, response, err = env.write(http.MethodPost, "/api/work/releases?x=1", map[string]any{})
		if err != nil {
			t.Fatal(err)
		}
		if msg := releaseFailure(status, response).Error(); !strings.HasSuffix(msg, "\n"+older("POST", "/api/work/releases")) || strings.Contains(msg, hint) {
			t.Errorf("%s: withBindingHint = %q", body, msg)
		}
		if msg := buildRecordRefusal(status, response).Error(); !strings.HasSuffix(msg, "\n"+older("POST", "/api/work/releases")) || strings.Contains(msg, hint) {
			t.Errorf("%s: buildRecordRefusal = %q", body, msg)
		}

		// The planning image path classifies with the same helper.
		_, err = planningImageRequest(env, http.MethodGet, "/api/work/epics/7/planning-images?system_id=4", nil, "application/json", 1<<20, http.StatusOK)
		if err == nil || !strings.HasSuffix(err.Error(), "\n"+older("GET", "/api/work/epics/7/planning-images")) || strings.Contains(err.Error(), hint) {
			t.Errorf("%s: planning image request = %v", body, err)
		}

		// The Epic briefing and autopilot grant get, list and check.
		for _, tc := range []struct {
			args []string
			path string
		}{
			{[]string{"epics", "briefing", "476"}, "/api/work/epics/476/briefing"},
			{[]string{"autopilot", "get", grantTestID}, "/api/work/autopilot-grants/" + grantTestID},
			{[]string{"autopilot", "list"}, "/api/work/autopilot-grants"},
			{[]string{"autopilot", "check", grantTestID, "--epic", "7"}, "/api/work/autopilot-grants/" + grantTestID + "/check"},
		} {
			_, err := runRoot(t, tc.args...)
			// SR-5342: the briefing names its replacing reads after the sentence.
			msg := ""
			if err != nil {
				msg, _, _ = strings.Cut(err.Error(), "\nRead the briefing's records")
			}
			if err == nil || !strings.HasSuffix(msg, "\n"+older("GET", tc.path)) || strings.Contains(msg, hint) || strings.Contains(msg, "Core version") || strings.Contains(msg, "newer Core") {
				t.Errorf("%s: %v: err = %v", body, tc.args, err)
			}
		}
		s.Close()
	}

	// Any other 404 prints what it prints today.
	for _, body := range []string{
		`{"error":{"code":"grant_not_found","message":"no grant"}}`,
		`{"error":"Epic not found"}`,
		`{"errors":{"detail":"Not Found"},"error":{"code":"not_found","reason":"Not Found","message":"Not Found"}}`,
		`{"errors":{"detail":"Not Found"},"error":"Not Found"}`,
		`{"errors":{"detail":"Gone"}}`,
	} {
		s := httptest.NewServer(answer(404, body))
		env := nativeCLIEnv(t, s, 4)
		status, response, err := env.get("/api/work/things/7")
		if err != nil {
			t.Fatal(err)
		}
		if msg := serverRefusal("thing", status, response).Error(); !strings.HasSuffix(msg, "\n"+hint) || strings.Contains(msg, "older than this CLI") {
			t.Errorf("%s: serverRefusal = %q", body, msg)
		}
		if msg := releaseFailure(status, response).Error(); !strings.HasSuffix(msg, "\n"+hint) || strings.Contains(msg, "older than this CLI") {
			t.Errorf("%s: withBindingHint = %q", body, msg)
		}
		s.Close()
	}
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	env := nativeCLIEnv(t, s, 4)
	if _, err := planningImageRequest(env, http.MethodGet, "/api/x", nil, "application/json", 1<<20, http.StatusOK); err == nil || !strings.HasSuffix(err.Error(), "\n"+hint) {
		t.Errorf("planning image edge 404 = %v", err)
	}
	if _, err := runRoot(t, "epics", "briefing", "476"); err == nil || !strings.Contains(err.Error(), "this server has no Epic briefing read") {
		t.Errorf("briefing edge 404 = %v", err)
	}
}
