package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Epic 617: an implementation reviewer reads the completion-review bundle
// (SR-5330), and the plan help keeps no check-ID rules (SR-4372-3).

const completionReviewBundle = "`epics gates review-bundle <id> --phase completion-review --json`"

// joinedWords joins wrapped text so a phrase split across lines still matches.
func joinedWords(text string) string { return strings.Join(strings.Fields(text), " ") }

func readKitFile(t *testing.T, parts ...string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(append([]string{"..", "internal", "kit", "assets"}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// TestCase 95c7b1f6 (criterion 49354833, SR-5330).
// TestCase 95c7b1f6-c920-4869-8fc9-28e9e2cf009a
func TestKitNamesTheCompletionReviewBundleForImplementationAndPullRequestReviewsAndNoKitFileReadsReviewBundlePhaseImplementation(t *testing.T) {
	complete := readKitFile(t, "rdd", "skills", "rdd-epic-complete", "SKILL.md")
	if !strings.Contains(complete, "Fetch and retain the authoritative implementation review bundle ("+completionReviewBundle+")") {
		t.Errorf("rdd-epic-complete does not fetch the implementation review bundle with %s", completionReviewBundle)
	}
	prReview := readKitFile(t, "rdd", "skills", "rdd-pr-review", "SKILL.md")
	if !strings.Contains(prReview, "and "+completionReviewBundle+".") {
		t.Errorf("rdd-pr-review's per-Epic reads do not name %s", completionReviewBundle)
	}
	loop := renderCLIReference(rootCmd)
	loop = loop[:strings.Index(loop, "## Global flags")]
	for _, prefix := range []string{"| Epic completion |", "| PR review |"} {
		if row := phaseRow(t, loop, prefix); !strings.Contains(row, completionReviewBundle) {
			t.Errorf("the %s row does not name %s", prefix, completionReviewBundle)
		}
	}

	// SR-5330: no command in the kit source reads the bundle with the entry
	// phase; `gates check --phase implementation` stays the approval read.
	entryBundle := regexp.MustCompile("review-bundle[^`\n]*--phase implementation")
	sources := map[string]string{"cmd/reference-loop.md": referenceLoop}
	root := filepath.Join("..", "internal", "kit", "assets")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		sources[path] = string(body)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for path, body := range sources {
		for n, line := range strings.Split(body, "\n") {
			if entryBundle.MatchString(line) {
				t.Errorf("%s:%d reads review-bundle with --phase implementation", path, n+1)
			}
		}
	}
}

// TestCase 3c7e939e (criterion b1aebaba, SR-5330).
// TestCase 3c7e939e-40f6-4e4c-bdea-564a6c054014
func TestKitGlossaryAndGeneratedCLIReferenceSayAnImplementationReviewReadsTheCompletionReviewBundle(t *testing.T) {
	glossary := ""
	for _, line := range strings.Split(readKitFile(t, "rdd", "AGENTS.md"), "\n") {
		if strings.HasPrefix(line, "| `Plan / Implementation review` |") {
			glossary = line
		}
	}
	for _, want := range []string{
		"`phase: implementation` (recorded at completion, and read with the completion-review bundle: " + completionReviewBundle + ")",
	} {
		if !strings.Contains(glossary, want) {
			t.Errorf("the glossary line for the implementation review lacks %q:\n%s", want, glossary)
		}
	}

	// The reference the installed binary writes is the one committed at the
	// workspace root (`modernpath install`; `install --check` reports drift).
	rendered := renderCLIReference(rootCmd)
	if !strings.Contains(rendered, completionReviewBundle) {
		t.Errorf("the generated CLI reference does not name %s", completionReviewBundle)
	}
	committed, err := os.ReadFile(filepath.Join("..", "..", "..", "..", cliReferenceTarget))
	if os.IsNotExist(err) {
		t.Skip("not the kit-owning workspace")
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(committed) != rendered {
		t.Errorf("%s differs from this build's reference; run modernpath install", cliReferenceTarget)
	}
}

// TestCase a06f17f3 (criterion 33694fc6, SR-5330).
// TestCase a06f17f3-a0fd-4a07-ad54-fda637506474
func TestReviewBundleHelpSaysWhichPhaseAnImplementationReviewReads(t *testing.T) {
	help, err := runRoot(t, "epics", "gates", "review-bundle", "--help")
	if err != nil {
		t.Fatal(err)
	}
	text := joinedWords(help)
	for _, want := range []string{
		"implementation is the entry readiness before implementation approval",
		"completion-review is the readiness an implementation review reads",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("review-bundle --help does not say %q:\n%s", want, help)
		}
	}
}

// TestCase 42689881 (criterion 5ed3311a, SR-5330; SR-4372-3).
// TestCase 42689881-10f1-48de-b5d6-1a4d66235c81
func TestPlanHelpAndTheCLIGuideDescribeProjectChecksWithoutCheckIDRules(t *testing.T) {
	help, err := runRoot(t, "epics", "plan", "--help")
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]string{"epics plan --help": help}
	for _, path := range []string{"../../../docs/cli.md", "../internal/kit/assets/cli-guide/cli.md"} {
		body, err := os.ReadFile(path)
		// docs/cli.md lies outside this module; its kit copy is always checked.
		if os.IsNotExist(err) && path == "../../../docs/cli.md" {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		docs[path] = string(body)
	}
	for name, text := range docs {
		normalized := strings.ToLower(joinedWords(text))
		if !strings.Contains(normalized, "a project check needs no id") {
			t.Errorf("%s does not say a project check needs no id", name)
		}
		for _, retired := range []string{
			"keeps its id by name", "new name gets a new id", "same trimmed name",
			"two checks with the same name", "repeated check id", "check id another check already has",
			"identified by its name",
		} {
			if strings.Contains(normalized, retired) {
				t.Errorf("%s still says %q", name, retired)
			}
		}
	}
}
