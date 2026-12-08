package kit

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Policy has one home; the workflow skills retain executable safeguards.
func TestProcessSeparatesContractsFromProcedures(t *testing.T) {
	entry := speedRuleText(t, "assets/rdd/AGENTS.md")
	for _, phrase := range []string{
		"## Instruction ownership",
		"## Authority and CLI",
		"## Items and lifecycle",
		"## Workflows and skills",
	} {
		if !strings.Contains(entry, phrase) {
			t.Errorf("AGENTS.md missing %q", phrase)
		}
	}
	for _, recipe := range []string{"modernpath epics", "epics gates start-execution", "{\"items\":[...]}", "For each clause: 1."} {
		if strings.Contains(entry, recipe) {
			t.Errorf("AGENTS.md contains CLI syntax or a procedural recipe: %s", recipe)
		}
	}
	for _, skill := range []string{"rdd-start", "rdd-epic-plan", "rdd-epic-build"} {
		body := speedRuleText(t, "assets/rdd/skills/"+skill+"/SKILL.md")
		if !strings.Contains(strings.ToLower(body), "return to planning") {
			t.Errorf("%s must preserve the return-to-planning route", skill)
		}
	}
	reverse := speedRuleText(t, "assets/rdd/skills/rdd-reverse-engineer/SKILL.md")
	if !strings.Contains(reverse, "return to `rdd-start`") || strings.Contains(reverse, "use the ordinary Epic lifecycle instead") {
		t.Error("reverse engineering must route changed behavior/tests to rdd-start")
	}
	smallChange := speedRuleText(t, "assets/rdd/skills/rdd-small-change/SKILL.md")
	if !strings.Contains(smallChange, "without an Epic") {
		t.Error("small-change skill must state the standalone non-Epic boundary")
	}
}

// Any section sign in the kit must name a packaged Markdown document immediately
// before it and resolve to a heading in that document.
func TestPackagedSectionReferencesResolve(t *testing.T) {
	document := regexp.MustCompile("\x60([^\x60\\s]+\\.md)\x60\\s*$")
	section := regexp.MustCompile("§")
	heading := regexp.MustCompile("(?m)^#{1,6} (.+)$")
	var files []string
	err := fs.WalkDir(assets, "assets/rdd", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		body, err := assets.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, offset := range section.FindAllIndex(body, -1) {
			match := document.FindSubmatch(body[:offset[0]])
			if match == nil {
				t.Errorf("%s: bare section sign without a named .md target: %.60s", path, string(body[offset[1]:]))
				continue
			}
			name := strings.TrimPrefix(string(match[1]), ".modernpath/rdd/")
			target := "assets/rdd/" + name
			content, err := assets.ReadFile(target)
			if err != nil {
				t.Errorf("%s: %v", path, err)
				continue
			}
			ref := strings.Join(strings.Fields(string(body[offset[1]:])), " ")
			found := false
			for _, match := range heading.FindAllSubmatch(content, -1) {
				title := string(match[1])
				rest, ok := strings.CutPrefix(ref, title)
				if ok && (rest == "" || strings.ContainsAny(rest[:1], " .,;:)")) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: unresolved section in %s: %.60s", path, target, ref)
			}
		}
	}
}

func TestSmallChangeAndEpicApprovalBoundaries(t *testing.T) {
	entry := speedRuleText(t, "assets/rdd/AGENTS.md")
	small := speedRuleText(t, "assets/rdd/skills/rdd-small-change/SKILL.md")
	complete := speedRuleText(t, "assets/rdd/skills/rdd-epic-complete/SKILL.md")
	for _, tc := range []struct{ name, text, rule string }{
		{"rdd-small-change", small, "may cover several eligible unowned requirements"},
		{"rdd-small-change", small, "Obtain explicit human completion for each requirement"},
		{"rdd-small-change", small, "independent review is optional for standalone completion"},
		{"AGENTS.md", entry, "Only the person's explicit completion decision publishes accepted content"},
		{"rdd-epic-complete", complete, "plan, implementation approval, ownership, and retirement target statuses retained"},
	} {
		if !strings.Contains(tc.text, tc.rule) {
			t.Errorf("%s missing rule %q", tc.name, tc.rule)
		}
	}
}

// Generic Epic lifecycle skills must stay independent of modernization, sprint,
// autopilot, and small-change lanes while all four lanes reference shared gates.
func TestLanesReferenceGenericEpicSkillsWithoutReverseCoupling(t *testing.T) {
	shared := speedRuleText(t, "assets/rdd/references/shared-gates.md")
	for _, want := range []string{
		"Delivery lane",
		"Modernization lane",
		"Autopilot lane",
		"Small change lane",
		"## Shared verification and evidence rules",
		"## Shared gates, constraints, and record closure",
	} {
		if !strings.Contains(shared, want) {
			t.Errorf("shared-gates.md missing %q", want)
		}
	}

	for _, skill := range []string{
		"rdd-start", "rdd-epic-plan", "rdd-epic-build",
		"rdd-epic-complete", "rdd-modernize", "rdd-autopilot", "rdd-small-change",
	} {
		body := speedRuleText(t, "assets/rdd/skills/"+skill+"/SKILL.md")
		if !strings.Contains(body, "references/shared-gates.md") {
			t.Errorf("%s must reference .modernpath/rdd/references/shared-gates.md", skill)
		}
	}

	epicFiles := []string{
		"assets/rdd/skills/rdd-epic-plan/SKILL.md",
		"assets/rdd/skills/rdd-epic-plan/references/initiative-rounds.md",
		"assets/rdd/skills/rdd-epic-plan/references/retirement.md",
		"assets/rdd/skills/rdd-epic-plan/references/review-of-the-change.md",
		"assets/rdd/skills/rdd-epic-build/SKILL.md",
		"assets/rdd/skills/rdd-epic-complete/SKILL.md",
	}
	forbidden := regexp.MustCompile(`(?i)\b(moderniz\w*|sprint|autopilot|small[- ]change|assumed_defaults?|kept_touched|completion_reads|suite_comparison)\b`)
	for _, path := range epicFiles {
		text := speedRuleText(t, path)
		if m := forbidden.FindString(text); m != "" {
			t.Errorf("%s still contains lane-specific term %q; keep generic Epic skills lane-agnostic", path, m)
		}
	}
}
