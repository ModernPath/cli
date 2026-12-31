package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomerDocumentationOmitsRepositoryInternals(t *testing.T) {
	for _, upgrade := range []bool{false, true} {
		name := "fresh"
		if upgrade {
			name = "upgrade"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			const customerInstructions = "# Customer instructions\n\nRun make check.\n"
			if upgrade {
				legacy := customerInstructions + "\n" + BeginMarker + "\nModernPath/modernpath-v1 internal/kit/assets/rdd/\n" + EndMarker + "\n"
				for _, target := range []string{"AGENTS.md", "CLAUDE.md"} {
					if err := os.WriteFile(filepath.Join(root, target), []byte(legacy), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			result, err := Install(root)
			if err != nil {
				t.Fatal(err)
			}
			files := append(result.Written, result.Created...)
			files = append(files, result.Merged...)
			for _, file := range files {
				body, err := os.ReadFile(filepath.Join(root, file))
				if err != nil {
					t.Fatal(err)
				}
				assertCustomerDocumentation(t, file, string(body))
			}
			if upgrade {
				for _, target := range []string{"AGENTS.md", "CLAUDE.md"} {
					body, err := os.ReadFile(filepath.Join(root, target))
					if err != nil || !strings.HasPrefix(string(body), customerInstructions) {
						t.Fatalf("customer instructions changed in %s: %v", target, err)
					}
				}
			}
		})
	}
}

// Copybara publishes the canonical guide as docs/cli.md in the standalone CLI.
func TestCLIGuideOmitsRepositoryInternals(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "cli.md")
	root := repoRoot(t)
	if root != "" {
		path = filepath.Join(root, "modernpath-core", "docs", "cli.md")
	}
	guide, err := os.ReadFile(path)
	if os.IsNotExist(err) && root == "" {
		t.Skip("isolated module without the exported guide")
	}
	if err != nil {
		t.Fatal(err)
	}
	assertCustomerDocumentation(t, path, string(guide))
	// Epic 604, 36b2ff11.
	for _, term := range []string{"Planning", "Ready to build", "Being built", "Waiting on someone", "Done", "Deferred", "Backlog items not routed", "3 of 11 Epics done · 3 planning · 1 ready to build · 2 being built · 2 waiting on someone · 1 deferred"} {
		if !strings.Contains(strings.Join(strings.Fields(string(guide)), " "), term) {
			t.Errorf("guide missing %q", term)
		}
	}
}

func assertCustomerDocumentation(t *testing.T, name, body string) {
	t.Helper()
	for _, internal := range []string{
		"ModernPath/modernpath-v1", "req-driven-dev", "modernpath-core/",
		"tools/modernpath/", "internal/kit/", "apps/core/",
		"Contributor commands:", "../../docs/features/",
	} {
		if strings.Contains(body, internal) {
			t.Errorf("%s exposes repository internals: %q", name, internal)
		}
	}
}
