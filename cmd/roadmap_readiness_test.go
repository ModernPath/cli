package cmd

// Epic 338 (D4), test case 6fd3853c-134d-4044-b58b-02ae6f669be5: "D4 ·
// roadmap show prints a Modernization Release's readiness, what the ledger
// misses and the latest replays". Criterion 27d5ddca ("One read gives a
// Modernization Release's readiness the way the Heartbeat counts it, with
// built and accepted" at 7): roadmap show --readiness prints, for each
// Modernization Release, in the Release page's words, the proved figure of the
// kept or changed requirements with its percent; before the reference
// revision is set, that proof is read once it is set; when nothing is kept or
// changed, a sentence in place of the percent; drafted and not proved yet, not
// drafted yet, undecided and dropped; built of the kept or changed
// requirements, and accepted of the kept or changed user requirements; every
// file the ledger misses under its context; and the latest replays line, or
// that no replay has been captured. For a Release whose legacy system was
// deleted, its readiness block is that one sentence, and without --readiness
// the command prints none of this. Its help and the CLI guide say that the
// block's Built counts what Proved counts, while each context line's built
// counts over every decided row of the context (plan review 9, note 2).
//
// The test server serves the Roadmap read with the new fields, with or
// without the parameter. On the first slice, roadmap show takes --readiness,
// sends readiness=true and prints nothing more, so the assertions on the
// printed lines, the help and the guide fail. That the flag sends
// readiness=true, and that nothing of the readiness prints without it, hold on
// the slice and guard them. The test uses no new Go symbol.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// d4ReadinessServer answers the reachability probe and records every other
// request's method and URL, replying with body.
func d4ReadinessServer(t *testing.T, body string) (*httptest.Server, *[]*http.Request) {
	t.Helper()
	seen := []*http.Request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		seen = append(seen, r.Clone(r.Context()))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server, &seen
}

// The Roadmap read of System 1 as the server answers readiness=true, in the
// shape of builder A's Core.Roadmap.ReleaseReadiness, LedgerMisses and
// SuiteComparison.latest_against_previous/2 (Epic 338's RED commit c3d645c9be).
// Cutover replaces Legacy billing and has its reference revision: proved,
// built and accepted, files the ledger misses in Invoicing and two not placed
// in a context, one of them with no role under a migrations directory, and
// replays that changed, were captured once or not yet. Autumn is a Delivery
// Release. Renewal modernizes in place with no reference revision, a legacy
// system with no analysis and no captured replay. Quiet keeps or changes
// nothing. Sunset is closed and its legacy system was deleted.
const d4RoadmapReadinessReply = `{"data":{"system_id":1,"plan_state":"agreed",
"contexts":[{"code":"BILL","name":"Billing"},{"code":"INV","name":"Invoicing"}],
"releases":[
 {"id":21,"name":"Cutover","status":"active","planning_context":{},
  "release_type":"modernization","legacy_system_id":41,"legacy_system_name":"Legacy billing","in_place":false,
  "legacy_scope":["BILL","INV"],"legacy_reference_revision":"a1b2c3d4",
  "modernization":{
   "contexts":[
    {"code":"BILL","name":"Billing","in_scope":4,"undecided":3,"decided":1,"drafted":1,"built":1,
     "standing":{"proved":0,"drafted_not_proved":1,"proved_below":0,"proved_below_accepted":0,"drafted_not_proved_yet":1,"not_drafted":0,"undecided":3,"dropped":0,"kept_or_changed":1,"decided_elsewhere":0},
     "accepted":{"count":0,"of":1},"ledger_misses":0},
    {"code":"INV","name":"Invoicing","in_scope":4,"undecided":0,"decided":4,"drafted":3,"built":2,
     "standing":{"proved":1,"drafted_not_proved":1,"proved_below":1,"proved_below_accepted":1,"drafted_not_proved_yet":0,"not_drafted":1,"undecided":0,"dropped":1,"kept_or_changed":3,"decided_elsewhere":0},
     "accepted":{"count":1,"of":1},"ledger_misses":2}],
   "proof_waits_for_reference_revision":false,
   "standing":{"proved":1,"drafted_not_proved":2,"proved_below":1,"proved_below_accepted":1,"drafted_not_proved_yet":1,"not_drafted":1,"undecided":3,"dropped":1,"kept_or_changed":4,"decided_elsewhere":0},
   "readiness":{"proved":1,"of":4,"percent":25},
   "built":1,
   "accepted":{"count":1,"of":2},
   "ledger_misses":{"analysed":true,"message":null,"total":4,
    "contexts":[
     {"code":"BILL","name":"Billing","count":0,"files":[]},
     {"code":"INV","name":"Invoicing","count":2,"files":[
      {"path":"legacy/invoices/InvoiceView.tsx","role":"view","holds":["screen"],"repository":"legacy-billing"},
      {"path":"legacy/invoices/invoice_controller.rb","role":"controller","holds":["interface"],"repository":"legacy-billing"}]}],
    "not_placed":{"count":2,"files":[
     {"path":"legacy/db/migrations/README.md","role":null,"holds":["stored_data"],"repository":"legacy-billing"},
     {"path":"legacy/jobs/nightly_worker.rb","role":"worker","holds":["interface"],"repository":"legacy-billing"}]}},
   "replays":{"captured":true,"message":null,"replays":3,"with_result":2,"match":1,
    "newest":{"pass":1,"fail":1,"error":0,"skip":0,"inconclusive":0},
    "previous":{"pass":1,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "newest_capture_at":"2026-11-10T09:30:00.000000Z",
    "changed":[{"test_case_id":"44444444-4444-4444-8444-444444444441","title":"Invoice totals replay",
      "previous":{"outcome":"pass","commit":"1a2b3c4","captured_at":"2026-11-01T08:00:00.000000Z"},
      "newest":{"outcome":"fail","commit":"5d6e7f8","captured_at":"2026-11-10T09:30:00.000000Z"}}],
    "unchanged":[],
    "captured_once":[{"test_case_id":"44444444-4444-4444-8444-444444444442","title":"Credit note replay",
      "newest":{"outcome":"pass","commit":"5d6e7f8","captured_at":"2026-11-10T09:30:00.000000Z"}}],
    "not_captured":[{"test_case_id":"44444444-4444-4444-8444-444444444443","title":"Dunning replay"}]}},
  "initiatives":[
   {"id":"11111111-1111-4111-8111-111111111111","text":"Invoice runs","horizon":"now","context":"INV","context_name":"Invoicing","new_context":false,"work_kind":"replaces_legacy","release_id":21,"epic_ids":[51]}]},
 {"id":22,"name":"Autumn","status":"planned","planning_context":{},
  "release_type":"delivery","legacy_system_id":null,"legacy_system_name":null,"in_place":false,
  "legacy_scope":null,"legacy_reference_revision":null,"modernization":null,
  "initiatives":[
   {"id":"22222222-2222-4222-8222-222222222222","text":"Gift cards","horizon":"next","context":"BILL","context_name":"Billing","new_context":false,"work_kind":"new_work","release_id":22,"epic_ids":[]}]},
 {"id":23,"name":"Renewal","status":"planned","planning_context":{},
  "release_type":"modernization","legacy_system_id":1,"legacy_system_name":"T","in_place":true,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":{
   "contexts":[{"code":"BILL","name":"Billing","in_scope":5,"undecided":2,"decided":3,"drafted":2,"built":0,
    "standing":{"drafted_not_proved":2,"drafted_not_proved_yet":2,"not_drafted":1,"undecided":2,"dropped":0,"kept_or_changed":3,"decided_elsewhere":0},
    "accepted":{"count":0,"of":1},"ledger_misses":0}],
   "proof_waits_for_reference_revision":true,
   "standing":{"drafted_not_proved":2,"drafted_not_proved_yet":2,"not_drafted":1,"undecided":2,"dropped":0,"kept_or_changed":3,"decided_elsewhere":0},
   "readiness":null,
   "built":0,
   "accepted":{"count":0,"of":1},
   "ledger_misses":{"analysed":false,"reason":"not_analysed","message":"T has no analysed file yet.",
    "total":null,"contexts":[],"not_placed":null},
   "replays":{"captured":false,"message":"No replay has been captured in this Release yet.","replays":1,"with_result":0,"match":0,
    "newest":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "previous":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "newest_capture_at":null,"changed":[],"unchanged":[],"captured_once":[],
    "not_captured":[{"test_case_id":"55555555-5555-4555-8555-555555555551","title":"Partner feed replay"}]}},
  "initiatives":[]},
 {"id":24,"name":"Quiet","status":"planned","planning_context":{},
  "release_type":"modernization","legacy_system_id":42,"legacy_system_name":"Legacy ledger","in_place":false,
  "legacy_scope":["BILL"],"legacy_reference_revision":"9f8e7d6c",
  "modernization":{
   "contexts":[{"code":"BILL","name":"Billing","in_scope":2,"undecided":2,"decided":0,"drafted":0,"built":0,
    "standing":{"proved":0,"drafted_not_proved":0,"proved_below":0,"proved_below_accepted":0,"drafted_not_proved_yet":0,"not_drafted":0,"undecided":2,"dropped":0,"kept_or_changed":0,"decided_elsewhere":0},
    "accepted":{"count":0,"of":0},"ledger_misses":0}],
   "proof_waits_for_reference_revision":false,
   "standing":{"proved":0,"drafted_not_proved":0,"proved_below":0,"proved_below_accepted":0,"drafted_not_proved_yet":0,"not_drafted":0,"undecided":2,"dropped":0,"kept_or_changed":0,"decided_elsewhere":0},
   "readiness":{"proved":0,"of":0,"percent":null},
   "built":0,
   "accepted":{"count":0,"of":0},
   "ledger_misses":{"analysed":true,"message":null,"total":0,"contexts":[{"code":"BILL","name":"Billing","count":0,"files":[]}],
    "not_placed":{"count":0,"files":[]}},
   "replays":{"captured":false,"message":"No replay has been captured in this Release yet.","replays":0,"with_result":0,"match":0,
    "newest":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "previous":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "newest_capture_at":null,"changed":[],"unchanged":[],"captured_once":[],"not_captured":[]}},
  "initiatives":[]},
 {"id":25,"name":"Sunset","status":"closed","planning_context":{},
  "release_type":"modernization","legacy_system_id":null,"legacy_system_name":null,"in_place":false,
  "legacy_scope":["BILL"],"legacy_reference_revision":"77aa88bb",
  "modernization":{"contexts":[]},
  "initiatives":[
   {"id":"33333333-3333-4333-8333-333333333333","text":"Old ledger","horizon":"later","context":"BILL","context_name":"Billing","new_context":false,"work_kind":"replaces_legacy","release_id":25,"epic_ids":[61]}]}],
"no_release":{"now":[],"next":[],"later":[]}}}`

// d4ReadinessLines are lines or sentences only the readiness block prints.
var d4ReadinessLines = []string{
	"Readiness",
	"Proved as agreed:",
	"Proved below the agreed level:",
	"Proof is read once the reference revision is set.",
	"Drafted, not proved yet:",
	"Not drafted yet:",
	"in no Initiative yet",
	"Built, their Epic complete:",
	"· accepted: ",
	"what the ledger misses",
	"legacy files with behaviour and no requirement",
	"Not placed in a context",
	"Latest replays",
	"No replay has been captured in this Release yet.",
	"The legacy system was deleted, so its readiness can no longer be read.",
}

// d4ReleaseBlocks cuts the output into each Release's block, from its heading
// to the next heading, and fails unless the Releases come in the served order.
func d4ReleaseBlocks(t *testing.T, out string) map[string]string {
	t.Helper()
	names := []string{"Cutover", "Autumn", "Renewal", "Quiet", "Sunset"}
	heads := make([]string, 0, len(names)+1)
	for _, name := range names {
		heads = append(heads, "Release "+name+" (")
	}
	heads = append(heads, "\nNo release")
	at := make([]int, len(heads))
	for i, head := range heads {
		at[i] = strings.Index(out, head)
		if at[i] < 0 || (i > 0 && at[i] < at[i-1]) {
			t.Fatalf("output lacks %q in the served order of the Releases:\n%s", head, out)
		}
	}
	blocks := map[string]string{}
	for i, name := range names {
		blocks[name] = out[at[i]:at[i+1]]
	}
	return blocks
}

// 6fd3853c-134d-4044-b58b-02ae6f669be5
func TestD4_6fd3853c_RoadmapShowReadinessPrintsEachModernizationReleasesReadiness(t *testing.T) {
	// Epic 563 (criterion a5080d26): the server also answers the close
	// readiness read, which --readiness sends for each open Modernization
	// Release, and the guard counts the Roadmap reads.
	server, seen := rbReadinessServer(t, d4RoadmapReadinessReply, nil)
	cobraWorkspace(t, server, 1)

	out, err := runRoot(t, "roadmap", "show", "--readiness")
	if err != nil {
		t.Fatalf("roadmap show --readiness: %v\n%s", err, out)
	}

	t.Run("the flag sends readiness=true (guard)", func(t *testing.T) {
		roadmap := []*http.Request{}
		for _, r := range *seen {
			if !strings.HasSuffix(r.URL.Path, "/close-readiness") {
				roadmap = append(roadmap, r)
			}
		}
		if len(roadmap) != 1 {
			t.Fatalf("requests = %d; want one GET of the Roadmap", len(roadmap))
		}
		got := roadmap[0]
		if got.Method != http.MethodGet || got.URL.Path != "/api/v1/systems/1/roadmap" {
			t.Fatalf("request = %s %s; want GET /api/v1/systems/1/roadmap", got.Method, got.URL.Path)
		}
		if query := got.URL.Query(); query.Get("readiness") != "true" || len(query) != 1 {
			t.Errorf("query = %q; want readiness=true and nothing else", got.URL.RawQuery)
		}
	})

	blocks := d4ReleaseBlocks(t, out)
	requireIn := func(t *testing.T, release string, phrases ...string) {
		t.Helper()
		for _, phrase := range phrases {
			if !strings.Contains(blocks[release], phrase) {
				t.Errorf("the block of Release %s lacks %q:\n%s", release, phrase, out)
			}
		}
	}
	forbidIn := func(t *testing.T, release string, phrases ...string) {
		t.Helper()
		for _, phrase := range phrases {
			if strings.Contains(blocks[release], phrase) {
				t.Errorf("the block of Release %s prints %q:\n%s", release, phrase, out)
			}
		}
	}

	t.Run("the four figures with the proved percent, in the Release page's words", func(t *testing.T) {
		requireIn(t, "Cutover",
			"Proved as agreed: 1 of 4 kept or changed, proved by runs captured after the change · 25%",
			"Drafted, not proved yet: 1 in a saved Epic plan",
			"Not drafted yet: 1 kept or changed, in no Epic yet",
			"Undecided: 3 in no Initiative yet, with 1 dropped")
	})

	t.Run("built, accepted and what the ledger misses on one line", func(t *testing.T) {
		requireIn(t, "Cutover",
			"Built, their Epic complete: 1 · accepted: 1 of 2 kept or changed user requirements · what the ledger misses: 4 legacy files with behaviour and no requirement, in Invoicing; 2 of them not placed in a context")
	})

	t.Run("every file the ledger misses under its context, then those not placed", func(t *testing.T) {
		requireIn(t, "Cutover",
			"Invoicing (INV): 2 files",
			"legacy/invoices/InvoiceView.tsx (view)",
			"legacy/invoices/invoice_controller.rb (controller)",
			"Not placed in a context: 2 files",
			"legacy/db/migrations/README.md (no role)",
			"legacy/jobs/nightly_worker.rb (worker)")
		forbidIn(t, "Cutover", "Billing (BILL): 0 files")
		block := blocks["Cutover"]
		if context, notPlaced := strings.Index(block, "Invoicing (INV): 2 files"), strings.Index(block, "Not placed in a context:"); context < 0 || notPlaced < 0 ||
			strings.Index(block, "legacy/invoices/InvoiceView.tsx") < context || strings.Index(block, "legacy/jobs/nightly_worker.rb") < notPlaced {
			t.Errorf("the missed files are not listed under their context and then under not placed:\n%s", block)
		}
	})

	t.Run("the latest replays line with the changed, the captured once and the not captured replays", func(t *testing.T) {
		requireIn(t, "Cutover",
			// Epic 543 (27d5ddca): the Progress box's counts: 2 of the 3 replays captured, 1 matches, 1 changed.
			"Latest replays, newest capture 2026-11-10: 2 of 3 replays captured, 1 matches · 1 changed since the capture before",
			"Invoice totals replay: passed at 1a2b3c4 on 2026-11-01, then failed at 5d6e7f8 on 2026-11-10",
			"Credit note replay: captured once, passed at 5d6e7f8 on 2026-11-10",
			"Dunning replay: not captured yet")
	})

	t.Run("before the reference revision is set: no proved figure, the other figures stay", func(t *testing.T) {
		requireIn(t, "Renewal",
			"Proof is read once the reference revision is set.",
			"Drafted, not proved yet: 2 in a saved Epic plan",
			"Not drafted yet: 1 kept or changed, in no Epic yet",
			"Undecided: 2 in no Initiative yet, with 0 dropped")
		forbidIn(t, "Renewal", "Proved as agreed:", "Proved below the agreed level:", "%")
	})

	t.Run("a legacy system with no analysis and a Release with no captured replay give their sentences, never a zero", func(t *testing.T) {
		requireIn(t, "Renewal",
			// Epic 460 (H3), SR-5 criterion 0: the read's message in place of
			// the sentence that the analysis has not run yet.
			"Built, their Epic complete: 0 · accepted: 0 of 1 kept or changed user requirement · T has no analysed file yet.",
			"No replay has been captured in this Release yet.",
			"Partner feed replay: not captured yet")
		forbidIn(t, "Renewal", "0 legacy files", "Latest replays")
	})

	t.Run("nothing kept or changed: a sentence in place of the percent", func(t *testing.T) {
		requireIn(t, "Quiet",
			"Proved as agreed: 0 of 0 kept or changed, proved by runs captured after the change. No legacy requirement is kept or changed yet, so there is no percent.")
		forbidIn(t, "Quiet", "%")
	})

	t.Run("a deleted legacy system: the one sentence and nothing more", func(t *testing.T) {
		requireIn(t, "Sunset", "The legacy system was deleted, so its readiness can no longer be read.")
		forbidIn(t, "Sunset", "Proved as agreed:", "Proved below the agreed level:", "Proof is read once", "Drafted, not proved yet:", "Built, their Epic complete:", "Latest replays", "No replay has been captured")
	})

	t.Run("a Delivery Release prints none of the readiness", func(t *testing.T) {
		forbidIn(t, "Autumn", d4ReadinessLines...)
	})
}

func TestD4_6fd3853c_RoadmapShowWithoutReadinessSendsNoParameterAndPrintsNoneOfIt(t *testing.T) {
	server, seen := d4ReadinessServer(t, d4RoadmapReadinessReply)
	cobraWorkspace(t, server, 1)

	out, err := runRoot(t, "roadmap", "show")
	if err != nil {
		t.Fatalf("roadmap show: %v\n%s", err, out)
	}
	if len(*seen) != 1 || (*seen)[0].URL.Path != "/api/v1/systems/1/roadmap" || (*seen)[0].URL.RawQuery != "" {
		t.Fatalf("requests = %v; want one GET /api/v1/systems/1/roadmap with no query", d4RequestURLs(*seen))
	}
	for _, line := range d4ReadinessLines {
		if strings.Contains(out, line) {
			t.Errorf("roadmap show without --readiness prints %q:\n%s", line, out)
		}
	}
	// The lines roadmap show prints today stay (guard).
	for _, want := range []string{"Modernization · replacing Legacy billing", "Reference revision: a1b2c3d4", "Invoicing (INV): 0 of 4 undecided, 4 decided, 3 drafted, 2 built"} {
		if !strings.Contains(out, want) {
			t.Errorf("roadmap show lacks %q:\n%s", want, out)
		}
	}
}

func d4RequestURLs(requests []*http.Request) []*url.URL {
	urls := make([]*url.URL, 0, len(requests))
	for _, r := range requests {
		urls = append(urls, r.URL)
	}
	return urls
}

// d4AcceptedSentence is what the help and the CLI guide say the block's accepted
// counts (Epic 540, criterion 27d5ddca): no person is named.
const d4AcceptedSentence = "how many kept or changed user requirements are accepted, every requirement that modernizes them passed in a signed-off acceptance report for the Release"

// d4BuiltSentence is what the help and the CLI guide say each built counts.
const d4BuiltSentence = "The block's Built counts the kept or changed requirements of the Initiatives shown under the Release, as Proved does, while the context lines' built counts over every decided row of the context."

// 6fd3853c-134d-4044-b58b-02ae6f669be5
func TestD4_6fd3853c_RoadmapShowHelpGivesReadinessAndWhatEachBuiltCounts(t *testing.T) {
	out, err := runRoot(t, "roadmap", "show", "--help")
	if err != nil {
		t.Fatalf("roadmap show --help: %v\n%s", err, out)
	}
	plain := strings.Join(strings.Fields(out), " ")
	// Epic 540 (27d5ddca): the help says how many are accepted and names no domain expert.
	for _, want := range []string{"--readiness", "readiness=true", d4BuiltSentence, d4AcceptedSentence} {
		if !strings.Contains(plain, want) {
			t.Errorf("the help of roadmap show does not say %q:\n%s", want, out)
		}
	}
	// Revision 14: the Release page has no Modernization panel since Epic 460,
	// and the read says why it cannot list the files in its own message.
	for _, stale := range []string{"Modernization panel", "has not been analysed yet", "domain expert"} {
		if strings.Contains(plain, stale) {
			t.Errorf("the help of roadmap show still says %q:\n%s", stale, out)
		}
	}
}

// 6fd3853c-134d-4044-b58b-02ae6f669be5
func TestD4_6fd3853c_CLIGuideDescribesRoadmapShowReadiness(t *testing.T) {
	guide, err := os.ReadFile("../internal/kit/assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	section := d2GuideSection(string(guide), "roadmap show --readiness")
	if section == "" {
		t.Fatalf("the kit's CLI guide has no section that runs modernpath roadmap show --readiness")
	}
	plain := strings.Join(strings.Fields(strings.ReplaceAll(section, "`", "")), " ")
	for _, want := range []string{
		"readiness=true",
		"Proof is read once the reference revision is set.",
		"No legacy requirement is kept or changed yet, so there is no percent.",
		"what the ledger misses",
		"Latest replays",
		"The legacy system was deleted, so its readiness can no longer be read.",
		d4BuiltSentence,
		d4AcceptedSentence,
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("the CLI guide's Roadmap section does not say %q", want)
		}
	}
	// Epic 540 (27d5ddca): the readiness line names no one who accepted.
	if strings.Contains(plain, "accepted by a domain expert") {
		t.Errorf("the CLI guide's Roadmap section still says %q", "accepted by a domain expert")
	}
	// Revision 14: the Release page has no Modernization panel since Epic 460.
	if strings.Contains(plain, "Modernization panel") {
		t.Errorf("the CLI guide's Roadmap section still says %q", "Modernization panel")
	}
}

// Epic 459 (H2), SR "One set of status and proof words in the command line",
// criterion 2 (fb3285c0): roadmap show --readiness prints Proved as agreed with
// the percent, Proved below the agreed level with how many were accepted by
// name, Drafted, not proved yet from drafted_not_proved_yet (no longer
// drafted_not_proved, which also counts the rows proved below the agreed
// level), Not drafted yet and Undecided, in that order. While the Release has
// no reference revision the read gives no proved_below, and no such line
// prints. The served read is the core's after this Epic (contract §4).
//
// At the Epic's base the block prints "Proved:" with "proved as well as
// expected", no Proved below the agreed level line, and Drafted, not proved
// yet from drafted_not_proved (2 where 1 is served), so the assertions fail.
// The test uses no new Go symbol.

// 2bab0b76-1edc-4212-9f66-5b61d452d930
func TestRoadmapShowReadinessPrintsProvedAsAgreedApartFromProvedBelowTheAgreedLevel(t *testing.T) {
	server, _ := d4ReadinessServer(t, d4RoadmapReadinessReply)
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "show", "--readiness")
	if err != nil {
		t.Fatalf("roadmap show --readiness: %v\n%s", err, out)
	}
	blocks := d4ReleaseBlocks(t, out)

	t.Run("the five figures in order, with the rows below the agreed level apart", func(t *testing.T) {
		want := []string{
			"    Proved as agreed: 1 of 4 kept or changed, proved by runs captured after the change · 25%",
			"    Proved below the agreed level: 1 (1 accepted by name)",
			"    Drafted, not proved yet: 1 in a saved Epic plan",
			"    Not drafted yet: 1 kept or changed, in no Epic yet",
			"    Undecided: 3 in no Initiative yet, with 1 dropped",
		}
		block := blocks["Cutover"]
		at := -1
		for _, line := range want {
			next := strings.Index(block, line+"\n")
			if next < 0 {
				t.Errorf("the block of Cutover lacks the line %q:\n%s", line, block)
				continue
			}
			if next < at {
				t.Errorf("the line %q is out of order:\n%s", line, block)
			}
			at = next
		}
	})

	t.Run("no rows kept or changed: the count with none accepted", func(t *testing.T) {
		if !strings.Contains(blocks["Quiet"], "    Proved below the agreed level: 0 (0 accepted by name)\n") {
			t.Errorf("the block of Quiet lacks its Proved below the agreed level line:\n%s", blocks["Quiet"])
		}
	})

	t.Run("no reference revision: no proved figure of either kind, drafted from drafted_not_proved_yet", func(t *testing.T) {
		block := blocks["Renewal"]
		for _, absent := range []string{"Proved as agreed:", "Proved below the agreed level:"} {
			if strings.Contains(block, absent) {
				t.Errorf("the block of Renewal prints %q:\n%s", absent, block)
			}
		}
		if !strings.Contains(block, "    Drafted, not proved yet: 2 in a saved Epic plan\n") {
			t.Errorf("the block of Renewal lacks Drafted, not proved yet: 2:\n%s", block)
		}
	})

	for _, word := range []string{"as well as expected", "less well", "less than expected", "should reach", "Proved:"} {
		if strings.Contains(out, word) {
			t.Errorf("roadmap show --readiness says %q:\n%s", word, out)
		}
	}
}

// Epic 460 (H3), TestCase TC-H3-S9, SR-5 criterion 0: under a Modernization
// Release with no reference revision, roadmap show --readiness prints the
// step the reference revision waits for, from the read's
// modernization.progress.reference_revision.state: while no result is
// recorded (results_not_recorded), to record the legacy System's test results
// and then have a person choose; once results are recorded
// (waits_for_a_person), that a person chooses. Epic 572 (criterion bff89c15):
// each step also names modernpath releases set-reference-revision, with which
// an agent records the person's choice. A chosen revision, a read from
// an older server with no progress, and a Release whose legacy System was
// deleted print no Next line. In place of the sentence that the analysis has
// not run yet, the block prints the message of the read of what the ledger
// misses, which says why it cannot be read.
//
// Before the Epic the block prints no Next line and the fixed sentence for a
// ledger that is not analysed, so the assertions fail. The test uses no new Go
// symbol.

const h3NextRecord = "Next: record the legacy System's test results under this Release with modernpath modernization record (onto a new system with --legacy-checkout), then a person chooses the reference revision on the Release page's Modernization tab, or an agent records their choice with modernpath releases set-reference-revision."
const h3NextChoose = "Next: a person chooses the reference revision on the Release page's Modernization tab, or an agent records their choice with modernpath releases set-reference-revision."

// h3NextRecordInPlace is the step of an in-place Release with no result
// recorded (Epic 573, criterion bff89c15).
const h3NextRecordInPlace = "Next: record this System's test results under this Release with modernpath modernization record, run in a checkout of this System, then a person chooses the reference revision on the Release page's Modernization tab, or an agent records their choice with modernpath releases set-reference-revision."
const h3NoRepositoryMessage = "Legacy orders has no analysed source: no repository is linked to it. A hosted repository can be added with Add sources on its Administration tab; source from a local folder cannot be added to a System made in the web app yet."

// h3Modernization is a readiness block of the Roadmap read with nothing
// decided yet, the given ledger read and the given progress (raw JSON, or ""
// for a read without it).
func h3Modernization(ledger, progress string) string {
	body := `{"contexts":[],"proof_waits_for_reference_revision":true,
   "standing":{"drafted_not_proved":0,"drafted_not_proved_yet":0,"not_drafted":0,"undecided":2,"dropped":0,"kept_or_changed":0,"decided_elsewhere":0},
   "readiness":null,"built":0,"accepted":{"count":0,"of":0},
   "ledger_misses":` + ledger + `,
   "replays":{"captured":false,"message":"No replay has been captured in this Release yet.","replays":0,"with_result":0,"match":0,
    "newest":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},"previous":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "newest_capture_at":null,"changed":[],"unchanged":[],"captured_once":[],"not_captured":[]}`
	if progress != "" {
		body += `,"progress":` + progress
	}
	return body + "}"
}

const h3LedgerAnalysed = `{"analysed":true,"message":null,"total":0,"contexts":[],"not_placed":{"count":0,"files":[]}}`

// h3RoadmapNextReply serves seven Modernization Releases: Orders with no
// result recorded and no repository linked to its legacy System, Payments
// with results recorded, Chosen with its reference revision, Older from a
// server that gives no progress, Reopened whose legacy System was deleted,
// and, in place (Epic 573), Own with no result recorded and Own chosen with
// results recorded.
var h3RoadmapNextReply = `{"data":{"system_id":1,"plan_state":"agreed","contexts":[],
"releases":[
 {"id":31,"name":"Orders","status":"active","planning_context":{},"release_type":"modernization","legacy_system_id":41,"legacy_system_name":"Legacy orders","in_place":false,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":` + h3Modernization(`{"analysed":false,"reason":"no_repository","message":"`+h3NoRepositoryMessage+`","total":null,"contexts":[],"not_placed":null}`,
	`{"reference_revision":{"state":"results_not_recorded","revision":null,"chosen_by":null,"chosen_at":null,"taken_over_from":null,"taken_from":null}}`) + `,
  "initiatives":[]},
 {"id":32,"name":"Payments","status":"planned","planning_context":{},"release_type":"modernization","legacy_system_id":42,"legacy_system_name":"Legacy payments","in_place":false,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":` + h3Modernization(h3LedgerAnalysed,
	`{"reference_revision":{"state":"waits_for_a_person","revision":null,"chosen_by":null,"chosen_at":null,"taken_over_from":null,"taken_from":null}}`) + `,
  "initiatives":[]},
 {"id":33,"name":"Chosen","status":"planned","planning_context":{},"release_type":"modernization","legacy_system_id":43,"legacy_system_name":"Legacy stock","in_place":false,
  "legacy_scope":null,"legacy_reference_revision":"9f8e7d6c",
  "modernization":` + h3Modernization(h3LedgerAnalysed,
	`{"reference_revision":{"state":"chosen","revision":"9f8e7d6c","chosen_by":{"id":5,"name":"Pia Planner"},"chosen_at":"2026-11-20T10:00:00Z","taken_over_from":null,"taken_from":null}}`) + `,
  "initiatives":[]},
 {"id":34,"name":"Older","status":"planned","planning_context":{},"release_type":"modernization","legacy_system_id":44,"legacy_system_name":"Legacy ledger","in_place":false,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":` + h3Modernization(h3LedgerAnalysed, "") + `,
  "initiatives":[]},
 {"id":35,"name":"Reopened","status":"active","planning_context":{},"release_type":"modernization","legacy_system_id":null,"legacy_system_name":null,"in_place":false,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":{"contexts":[],"progress":{"legacy_system_deleted":true}},
  "initiatives":[]},
 {"id":36,"name":"Own","status":"planned","planning_context":{},"release_type":"modernization","legacy_system_id":1,"legacy_system_name":"New orders","in_place":true,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":` + h3Modernization(h3LedgerAnalysed,
	`{"reference_revision":{"state":"results_not_recorded","revision":null,"chosen_by":null,"chosen_at":null,"taken_over_from":null,"taken_from":null}}`) + `,
  "initiatives":[]},
 {"id":37,"name":"Own chosen","status":"planned","planning_context":{},"release_type":"modernization","legacy_system_id":1,"legacy_system_name":"New orders","in_place":true,
  "legacy_scope":null,"legacy_reference_revision":null,
  "modernization":` + h3Modernization(h3LedgerAnalysed,
	`{"reference_revision":{"state":"waits_for_a_person","revision":null,"chosen_by":null,"chosen_at":null,"taken_over_from":null,"taken_from":null}}`) + `,
  "initiatives":[]}],
"no_release":{"now":[],"next":[],"later":[]}}}`

// h3ReleaseBlocks cuts the output into each named Release's block, from its
// heading to the next heading, in the served order.
func h3ReleaseBlocks(t *testing.T, out string, names ...string) map[string]string {
	t.Helper()
	heads := make([]string, 0, len(names)+1)
	for _, name := range names {
		heads = append(heads, "Release "+name+" (")
	}
	heads = append(heads, "\nNo release")
	at := make([]int, len(heads))
	for i, head := range heads {
		at[i] = strings.Index(out, head)
		if at[i] < 0 || (i > 0 && at[i] < at[i-1]) {
			t.Fatalf("output lacks %q in the served order of the Releases:\n%s", head, out)
		}
	}
	blocks := map[string]string{}
	for i, name := range names {
		blocks[name] = out[at[i]:at[i+1]]
	}
	return blocks
}

// a43c99c3-9c22-47f3-bde1-6972b200255a
func TestH3_RoadmapShowReadinessPrintsTheNextStepOfTheReferenceRevision(t *testing.T) {
	server, _ := d4ReadinessServer(t, h3RoadmapNextReply)
	cobraWorkspace(t, server, 1)
	out, err := runRoot(t, "roadmap", "show", "--readiness")
	if err != nil {
		t.Fatalf("roadmap show --readiness: %v\n%s", err, out)
	}
	blocks := h3ReleaseBlocks(t, out, "Orders", "Payments", "Chosen", "Older", "Reopened", "Own", "Own chosen")

	// Epic 573, criterion bff89c15: an in-place Release's step in in-place
	// words; once results are recorded, the same step as onto a new System.
	t.Run("in place, no result recorded: record this System's results in a checkout of this System", func(t *testing.T) {
		block := blocks["Own"]
		if !strings.Contains(block, "    "+h3NextRecordInPlace+"\n") {
			t.Errorf("the block of Own lacks the line %q:\n%s", h3NextRecordInPlace, block)
		}
		for _, word := range []string{"--legacy-checkout", "onto a new system", "the legacy System's test results"} {
			if strings.Contains(block, word) {
				t.Errorf("the block of Own, in place, says %q:\n%s", word, block)
			}
		}
		if strings.Contains(blocks["Orders"], h3NextRecordInPlace) {
			t.Errorf("the block of Orders, onto a new System, prints the in-place step:\n%s", blocks["Orders"])
		}
	})
	t.Run("in place, results recorded: a person chooses", func(t *testing.T) {
		block := blocks["Own chosen"]
		if !strings.Contains(block, "    "+h3NextChoose+"\n") {
			t.Errorf("the block of Own chosen lacks the line %q:\n%s", h3NextChoose, block)
		}
		if strings.Contains(block, "test results") {
			t.Errorf("the block of Own chosen still says to record the results:\n%s", block)
		}
	})

	t.Run("no result recorded: record the results, then a person chooses", func(t *testing.T) {
		block := blocks["Orders"]
		if !strings.Contains(block, "    "+h3NextRecord+"\n") {
			t.Errorf("the block of Orders lacks the line %q:\n%s", h3NextRecord, block)
		}
		if strings.Contains(block, h3NextChoose) {
			t.Errorf("the block of Orders prints the step once results are recorded:\n%s", block)
		}
		if strings.Index(block, "Readiness:") > strings.Index(block, "Next:") {
			t.Errorf("the Next line is not in the readiness block:\n%s", block)
		}
	})
	t.Run("results recorded: a person chooses", func(t *testing.T) {
		block := blocks["Payments"]
		if !strings.Contains(block, "    "+h3NextChoose+"\n") {
			t.Errorf("the block of Payments lacks the line %q:\n%s", h3NextChoose, block)
		}
		if strings.Contains(block, "record the legacy System's test results") {
			t.Errorf("the block of Payments still says to record the results:\n%s", block)
		}
	})
	t.Run("a chosen revision, an older server and a deleted legacy System print no Next line", func(t *testing.T) {
		for _, name := range []string{"Chosen", "Older", "Reopened"} {
			if strings.Contains(blocks[name], "Next:") {
				t.Errorf("the block of %s prints a Next line:\n%s", name, blocks[name])
			}
		}
	})
	t.Run("the ledger's message in place of the sentence that the analysis has not run yet", func(t *testing.T) {
		block := blocks["Orders"]
		want := "Built, their Epic complete: 0 · accepted: 0 of 0 kept or changed user requirements · " + h3NoRepositoryMessage + "\n"
		if !strings.Contains(block, want) {
			t.Errorf("the block of Orders lacks the line ending with the ledger's message %q:\n%s", want, block)
		}
		if strings.Contains(out, "which has not run yet") {
			t.Errorf("roadmap show --readiness still says the analysis has not run yet:\n%s", out)
		}
	})
}

// Epic 543, criterion 27d5ddca: after "Latest replays, newest capture <date>:"
// roadmap show --readiness prints the replay counts of the Modernization tab's
// Progress box: "<c> of <n> replays captured, <m> match", replay when n is 1
// and matches when m is 1, then "; no earlier capture to compare with yet"
// while each replay with a captured result was captured at one commit only,
// else " · <k> changed since the capture before". Cutover's replays in the
// served read are replaced by each case's. Before the build the line reads
// "<m> of <c> match · <k> changed since the capture before" in every case, and
// the help and the CLI guide do not give the counts.
// 6fd3853c-134d-4044-b58b-02ae6f669be5
func TestD4_6fd3853c_RoadmapShowReadinessGivesTheProgressBoxReplayCounts(t *testing.T) {
	start := strings.Index(d4RoadmapReadinessReply, `"replays":{"captured":true`)
	end := strings.Index(d4RoadmapReadinessReply, `"title":"Dunning replay"}]}`)
	if start < 0 || end < start {
		t.Fatalf("the served read has no captured replays for Cutover")
	}
	end += len(`"title":"Dunning replay"}]}`)
	once := func(id, outcome string) string {
		return `{"test_case_id":"` + id + `","title":"Replay ` + id + `","newest":{"outcome":"` + outcome + `","commit":"5d6e7f8","captured_at":"2026-11-10T09:30:00.000000Z"}}`
	}
	replays := func(n, c, m int, changed, unchanged, capturedOnce, notCaptured string) string {
		return fmt.Sprintf(`"replays":{"captured":true,"message":null,"replays":%d,"with_result":%d,"match":%d,`+
			`"newest":{},"previous":{},"newest_capture_at":"2026-11-10T09:30:00.000000Z",`+
			`"changed":[%s],"unchanged":[%s],"captured_once":[%s],"not_captured":[%s]}`, n, c, m, changed, unchanged, capturedOnce, notCaptured)
	}
	const line = "Latest replays, newest capture 2026-11-10: "
	for _, tc := range []struct {
		name, replays, want string
	}{
		{"one replay captured once that passed: replay and matches", replays(1, 1, 1, "", "", once("a", "pass"), ""),
			line + "1 of 1 replay captured, 1 matches; no earlier capture to compare with yet"},
		{"every replay counted, one captured once that failed", replays(2, 1, 0, "", "", once("a", "fail"), `{"test_case_id":"b","title":"Replay b"}`),
			line + "1 of 2 replays captured, 0 match; no earlier capture to compare with yet"},
		{"both compared and unchanged", replays(2, 2, 2, "", once("a", "pass")+","+once("b", "pass"), "", ""),
			line + "2 of 2 replays captured, 2 match · 0 changed since the capture before"},
		{"one captured once beside one compared", replays(3, 2, 1, "", once("a", "fail"), once("b", "pass"), `{"test_case_id":"c","title":"Replay c"}`),
			line + "2 of 3 replays captured, 1 matches · 0 changed since the capture before"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := d4ReadinessServer(t, d4RoadmapReadinessReply[:start]+tc.replays+d4RoadmapReadinessReply[end:])
			cobraWorkspace(t, server, 1)
			out, err := runRoot(t, "roadmap", "show", "--readiness")
			if err != nil {
				t.Fatalf("roadmap show --readiness: %v\n%s", err, out)
			}
			block := d4ReleaseBlocks(t, out)["Cutover"]
			if !strings.Contains(block, tc.want+"\n") {
				t.Errorf("the block of Release Cutover lacks the line %q:\n%s", tc.want, block)
			}
		})
	}

	t.Run("the help and the CLI guide give the counts", func(t *testing.T) {
		help, err := runRoot(t, "roadmap", "show", "--help")
		if err != nil {
			t.Fatalf("roadmap show --help: %v\n%s", err, help)
		}
		guide, err := os.ReadFile("../internal/kit/assets/cli-guide/cli.md")
		if err != nil {
			t.Fatal(err)
		}
		section := strings.Join(strings.Fields(strings.ReplaceAll(d2GuideSection(string(guide), "roadmap show --readiness"), "`", "")), " ")
		for where, text := range map[string]string{"the help of roadmap show": strings.Join(strings.Fields(help), " "), "the CLI guide's Roadmap section": section} {
			for _, want := range []string{"replays captured", "no earlier capture to compare with yet", "changed since the capture before"} {
				if !strings.Contains(text, want) {
					t.Errorf("%s does not say %q", where, want)
				}
			}
			if strings.Contains(text, "of 2 match ·") {
				t.Errorf("%s still gives the old count %q", where, "of 2 match ·")
			}
		}
	})
}

// Epic 563, SR "roadmap show --readiness says whether each open Modernization
// Release can close and what stops it", criterion a5080d26: with --readiness,
// roadmap show prints under each planned or active Modernization Release whose
// legacy System exists, after its Readiness block, the answer of the close
// readiness read: Can close, the count of blockers, and one line per blocker
// with its remedy; or, when that read is refused, fails or gives no
// can_close, that whether the Release can close could not be read. A closed or
// Delivery Release and one whose legacy System was deleted print none of it
// and get no request; --json prints the Roadmap read alone. Before the build
// roadmap show reads only the Roadmap, so the Can close lines and the
// requests are missing.

// rbAnswer is the close readiness read's status and body for one Release.
type rbAnswer struct {
	status int
	body   string
}

// rbReadinessServer answers the reachability probe, the Roadmap read with
// roadmap, and GET /api/compliance/releases/<id>/close-readiness with the
// answer for <id> (Can close: yes with no blocker for one not listed); it
// records every other request.
func rbReadinessServer(t *testing.T, roadmap string, answers map[int]rbAnswer) (*httptest.Server, *[]*http.Request) {
	t.Helper()
	seen := []*http.Request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/systems" {
			healthyProbe(w, r)
			return
		}
		seen = append(seen, r.Clone(r.Context()))
		w.Header().Set("Content-Type", "application/json")
		var id int
		if _, err := fmt.Sscanf(r.URL.Path, "/api/compliance/releases/%d/close-readiness", &id); err == nil {
			answer, ok := answers[id]
			if !ok {
				answer = rbAnswer{200, `{"data":{"can_close":true,"carries":0,"blockers":[],"initiatives":[]}}`}
			}
			w.WriteHeader(answer.status)
			_, _ = w.Write([]byte(answer.body))
			return
		}
		_, _ = w.Write([]byte(roadmap))
	}))
	t.Cleanup(server.Close)
	return server, &seen
}

// rbReleaseJSON is one Release of the Roadmap read with the readiness keys
// (a Readiness block); legacy 0 serves a deleted legacy System.
func rbReleaseJSON(id int, name, status, kind string, legacy int) string {
	legacyID, legacyName := "null", "null"
	if legacy > 0 {
		legacyID, legacyName = fmt.Sprint(legacy), `"Legacy orders"`
	}
	modernization := `null`
	if kind == "modernization" {
		modernization = `{"contexts":[{"code":"ORD","name":"Orders","in_scope":2,"undecided":0,"decided":2,"drafted":1,"built":1}],
   "proof_waits_for_reference_revision":false,
   "standing":{"proved":1,"drafted_not_proved":0,"proved_below":0,"proved_below_accepted":0,"drafted_not_proved_yet":0,"not_drafted":1,"undecided":0,"dropped":0,"kept_or_changed":2,"decided_elsewhere":0},
   "readiness":{"proved":1,"of":2,"percent":50},"built":1,"accepted":{"count":0,"of":1},
   "ledger_misses":{"analysed":true,"message":null,"total":0,"contexts":[],"not_placed":{"count":0,"files":[]}},
   "replays":{"captured":false,"message":"No replay has been captured in this Release yet.","replays":0,"with_result":0,"match":0,
    "newest":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},"previous":{"pass":0,"fail":0,"error":0,"skip":0,"inconclusive":0},
    "newest_capture_at":null,"changed":[],"unchanged":[],"captured_once":[],"not_captured":[]}}`
	}
	return fmt.Sprintf(`{"id":%d,"name":%q,"status":%q,"planning_context":{},"release_type":%q,"legacy_system_id":%s,"legacy_system_name":%s,
  "in_place":false,"legacy_scope":null,"legacy_reference_revision":"a1b2c3d4","modernization":%s,"initiatives":[]}`,
		id, name, status, kind, legacyID, legacyName, modernization)
}

// Spring (active) and Summer (planned) replace Legacy orders; Autumn is a
// Delivery Release; Orphan's legacy System was deleted; Winter is released.
var rbRoadmapReply = `{"data":{"system_id":1,"plan_state":"agreed","contexts":[{"code":"ORD","name":"Orders"}],"releases":[` +
	strings.Join([]string{
		rbReleaseJSON(31, "Spring", "active", "modernization", 41),
		rbReleaseJSON(32, "Summer", "planned", "modernization", 41),
		rbReleaseJSON(33, "Autumn", "planned", "delivery", 0),
		rbReleaseJSON(34, "Orphan", "active", "modernization", 0),
		rbReleaseJSON(35, "Winter", "released", "modernization", 41),
	}, ",") + `],"no_release":{"now":[],"next":[],"later":[]}}}`

// rbBlock is the Release's block of the output, from its heading to the next.
func rbBlock(t *testing.T, out, name string) string {
	t.Helper()
	start := strings.Index(out, "Release "+name+" (")
	if start < 0 {
		t.Fatalf("output lacks Release %s:\n%s", name, out)
	}
	rest := out[start+1:]
	end := strings.Index(rest, "\nRelease ")
	if next := strings.Index(rest, "\nNo release"); end < 0 || (next >= 0 && next < end) {
		end = next
	}
	return out[start : start+1+end]
}

// rbReadinessPaths are the close readiness reads the command sent, in order.
func rbReadinessPaths(seen []*http.Request) []string {
	paths := []string{}
	for _, r := range seen {
		if strings.HasSuffix(r.URL.Path, "/close-readiness") {
			paths = append(paths, r.URL.Path+"?"+r.URL.RawQuery)
		}
	}
	return paths
}

// rbNothingToClose is the line of an answer with nothing to close (Epic 573).
const rbNothingToClose = "Nothing to close yet · This Release holds no Epic."

const rbBlockerJSON = `{"code":"approved_epic_placement_locked","message":"Epic 7 \"Order export\" is in progress and no other open Release can take it.","remedy":"Create the next Modernization Release, or return it to planning, before this Release can close.","section":"work","epic_ids":[7],"initiative_id":null}`
const rbSecondJSON = `{"code":"no_continuation_release","message":"Replace orders has decisions that are neither proved as agreed nor accepted at a lower level (2), and no open Release can take them.","remedy":null,"section":"work","epic_ids":[],"initiative_id":"line-1"}`

// 016cb784-a84c-4bbf-8084-d04f88ec20fa
func TestRB_016cb784_RoadmapShowReadinessSaysWhetherEachModernizationReleaseCanClose(t *testing.T) {
	run := func(t *testing.T, answers map[int]rbAnswer, args ...string) (string, []*http.Request) {
		t.Helper()
		server, seen := rbReadinessServer(t, rbRoadmapReply, answers)
		cobraWorkspace(t, server, 1)
		out, err := runRoot(t, append([]string{"roadmap", "show"}, args...)...)
		if err != nil {
			t.Fatalf("roadmap show %v: %v\n%s", args, err, out)
		}
		return out, *seen
	}
	requireLines := func(t *testing.T, block string, lines ...string) {
		t.Helper()
		at := -1
		for _, line := range lines {
			next := strings.Index(block, line)
			if next < 0 {
				t.Fatalf("the block lacks %q:\n%s", line, block)
			}
			if next < at {
				t.Fatalf("%q is out of order:\n%s", line, block)
			}
			at = next
		}
	}

	t.Run("yes, planned, closed, delivery, deleted-legacy: a read for each planned or active Modernization Release whose legacy System exists, after its Readiness block", func(t *testing.T) {
		out, seen := run(t, nil, "--readiness")
		if got, want := rbReadinessPaths(seen), []string{
			"/api/compliance/releases/31/close-readiness?system_id=1",
			"/api/compliance/releases/32/close-readiness?system_id=1",
		}; strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatalf("close readiness reads = %v; want %v", got, want)
		}
		for _, name := range []string{"Spring", "Summer"} {
			requireLines(t, rbBlock(t, out, name), "Readiness:", "Built, their Epic complete:", "No replay has been captured in this Release yet.", "Can close: yes · No blocker.")
		}
		for _, name := range []string{"Autumn", "Orphan", "Winter"} {
			if block := rbBlock(t, out, name); strings.Contains(block, "Can close") || strings.Contains(block, "can close") {
				t.Errorf("Release %s prints a verdict:\n%s", name, block)
			}
		}
		requireLines(t, rbBlock(t, out, "Orphan"), "The legacy system was deleted, so its readiness can no longer be read.")
	})

	t.Run("yes-one-carry and yes-carries", func(t *testing.T) {
		out, _ := run(t, map[int]rbAnswer{
			31: {200, `{"data":{"can_close":true,"carries":1,"blockers":[],"initiatives":[]}}`},
			32: {200, `{"data":{"can_close":true,"carries":2,"blockers":[],"initiatives":[]}}`},
		}, "--readiness")
		requireLines(t, rbBlock(t, out, "Spring"), "Can close: yes, with 1 carry · No blocker.")
		requireLines(t, rbBlock(t, out, "Summer"), "Can close: yes, with 2 carries · No blocker.")
	})

	// Epic 573, criterion a5080d26: an answer with can_close and
	// nothing_to_close true prints the one line, and nothing after it; an
	// answer with nothing_to_close false, or one that cannot close, prints the
	// Can close line.
	t.Run("nothing-to-close: the one line; nothing_to_close false or can_close false: the Can close line", func(t *testing.T) {
		out, _ := run(t, map[int]rbAnswer{
			31: {200, `{"data":{"can_close":true,"carries":0,"epic_count":0,"nothing_to_close":true,"blockers":[],"initiatives":[]}}`},
			32: {200, `{"data":{"can_close":true,"carries":0,"epic_count":0,"nothing_to_close":false,"blockers":[],"initiatives":[]}}`},
		}, "--readiness")
		spring := rbBlock(t, out, "Spring")
		requireLines(t, spring, "Readiness:", "No replay has been captured in this Release yet.", "  "+rbNothingToClose)
		if strings.Contains(spring, "Can close") || strings.Contains(spring, "blocker") {
			t.Errorf("an answer with nothing to close prints more than its one line:\n%s", spring)
		}
		// The one line stands for the verdict and the blockers: no blocker line
		// (indented under it) follows; the Release's Initiatives do.
		after := strings.TrimPrefix(spring[strings.Index(spring, rbNothingToClose)+len(rbNothingToClose):], "\n")
		if next := strings.SplitN(after, "\n", 2)[0]; strings.HasPrefix(next, "    ") {
			t.Errorf("a blocker line follows the one line of an answer with nothing to close: %q", next)
		}
		summer := rbBlock(t, out, "Summer")
		requireLines(t, summer, "Can close: yes · No blocker.")
		if strings.Contains(summer, "Nothing to close yet") {
			t.Errorf("an answer with nothing_to_close false prints the line of nothing to close:\n%s", summer)
		}
		out, _ = run(t, map[int]rbAnswer{
			31: {200, `{"data":{"can_close":false,"carries":0,"epic_count":0,"nothing_to_close":true,"blockers":[` + rbBlockerJSON + `],"initiatives":[]}}`},
		}, "--readiness")
		blocked := rbBlock(t, out, "Spring")
		requireLines(t, blocked, "Can close: no · 1 blocker stops the close.")
		if strings.Contains(blocked, "Nothing to close yet") {
			t.Errorf("an answer that cannot close prints the line of nothing to close:\n%s", blocked)
		}
	})

	t.Run("no-one and no-two: the count, then one line per blocker in the read's order, its remedy after a space", func(t *testing.T) {
		out, _ := run(t, map[int]rbAnswer{
			31: {200, `{"data":{"can_close":false,"carries":0,"blockers":[` + rbBlockerJSON + `],"initiatives":[]}}`},
			32: {200, `{"data":{"can_close":false,"carries":1,"blockers":[` + rbBlockerJSON + `,` + rbSecondJSON + `],"initiatives":[]}}`},
		}, "--readiness")
		one := `Epic 7 "Order export" is in progress and no other open Release can take it. Create the next Modernization Release, or return it to planning, before this Release can close.`
		second := "Replace orders has decisions that are neither proved as agreed nor accepted at a lower level (2), and no open Release can take them."
		requireLines(t, rbBlock(t, out, "Spring"), "Can close: no · 1 blocker stops the close.", one)
		summer := rbBlock(t, out, "Summer")
		requireLines(t, summer, "Can close: no · 2 blockers stop the close.", one, second)
		if strings.Contains(summer, second+" ") {
			t.Errorf("a blocker with no remedy prints more than its message:\n%s", summer)
		}
	})

	t.Run("refused and no-can-close: whether the Release can close could not be read, with the reason", func(t *testing.T) {
		out, _ := run(t, map[int]rbAnswer{
			31: {422, `{"error":"release_not_open","message":"Spring is not open."}`},
			32: {200, `{"data":{"carries":0,"blockers":[]}}`},
		}, "--readiness")
		spring := rbBlock(t, out, "Spring")
		requireLines(t, spring, "Whether Spring can close could not be read: ", "release_not_open")
		requireLines(t, rbBlock(t, out, "Summer"), "Whether Summer can close could not be read: ")
		if strings.Contains(spring, "Can close:") || strings.Contains(rbBlock(t, out, "Summer"), "Can close:") {
			t.Errorf("a read that failed prints a verdict:\n%s", out)
		}
		out, _ = run(t, map[int]rbAnswer{31: {500, `{"error":"internal"}`}}, "--readiness")
		requireLines(t, rbBlock(t, out, "Spring"), "Whether Spring can close could not be read: ")
	})

	t.Run("json and no-flag: no close readiness read, nothing of it printed", func(t *testing.T) {
		out, seen := run(t, nil, "--json", "--readiness")
		if paths := rbReadinessPaths(seen); len(paths) != 0 || strings.Contains(out, "Can close") {
			t.Fatalf("--json reads %v and prints:\n%s", paths, out)
		}
		out, seen = run(t, nil)
		if paths := rbReadinessPaths(seen); len(paths) != 0 || strings.Contains(out, "Can close") {
			t.Fatalf("without --readiness: reads %v and prints:\n%s", paths, out)
		}
	})
}

// Epic 573, SR-5164 criterion a5080d26: the help of roadmap show and the CLI
// guide's section name the line an answer with nothing to close prints.
// b1dfa129-d4f9-40cd-ad1d-9e910b3c6bd8
func TestRW_b1dfa129_RoadmapShowHelpAndGuideNameTheNothingToCloseLine(t *testing.T) {
	help, err := runRoot(t, "roadmap", "show", "--help")
	if err != nil {
		t.Fatalf("roadmap show --help: %v\n%s", err, help)
	}
	guide, err := os.ReadFile("../internal/kit/assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	section := d2GuideSection(string(guide), "roadmap show --readiness")
	if section == "" {
		t.Fatalf("the kit's CLI guide has no section that runs modernpath roadmap show --readiness")
	}
	for place, text := range map[string]string{"the help of roadmap show": help, "the CLI guide's Roadmap section": section} {
		plain := strings.Join(strings.Fields(strings.ReplaceAll(text, "`", "")), " ")
		if !strings.Contains(plain, rbNothingToClose) {
			t.Errorf("%s does not name the line %q", place, rbNothingToClose)
		}
	}
}

// Epic 573, SR-4996 criterion bff89c15: the CLI guide gives an in-place
// Release's step in in-place words, beside the step onto a new System.
// 5b5de46d-dacb-419a-bda3-5f529343b076
func TestRW_5b5de46d_CLIGuideGivesTheInPlaceNextStep(t *testing.T) {
	guide, err := os.ReadFile("../internal/kit/assets/cli-guide/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	section := d2GuideSection(string(guide), "roadmap show --readiness")
	if section == "" {
		t.Fatalf("the kit's CLI guide has no section that runs modernpath roadmap show --readiness")
	}
	plain := strings.Join(strings.Fields(strings.ReplaceAll(section, "`", "")), " ")
	for _, want := range []string{h3NextRecordInPlace, h3NextRecord, h3NextChoose} {
		if !strings.Contains(plain, want) {
			t.Errorf("the CLI guide's Roadmap section does not say %q", want)
		}
	}
}
