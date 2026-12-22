package kit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The connected directory can be a service within a larger Git worktree.
// The worktree can also own instructions or settings shared by a service.
func worktreeRoot(base string) string {
	out, err := exec.Command("git", "-C", base, "rev-parse", "--show-toplevel").Output()
	if err == nil {
		top, err := filepath.EvalSymlinks(strings.TrimRight(string(out), "\r\n"))
		if err == nil {
			if rel, err := filepath.Rel(top, base); err == nil && filepath.IsLocal(rel) {
				return top
			}
		}
	}
	return base
}

// ProjectFileDestination resolves a project's existing settings or ignore file
// before atomic replacement. Never follow a link into kit data or Git metadata.
// Protected paths are relative to the project and may be links themselves.
func ProjectFileDestination(root, name string, protectedPaths ...string) (string, error) {
	file, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	base, err = filepath.EvalSymlinks(base)
	if err != nil {
		return "", err
	}
	dest, err := resolveTarget(filepath.Dir(file), filepath.Base(file))
	if err != nil {
		return "", err
	}
	boundary := base
	rel, err := filepath.Rel(base, dest)
	if err != nil || !filepath.IsLocal(rel) || (len(protectedPaths) > 0 && file != dest) {
		boundary = worktreeRoot(base)
		rel, err = filepath.Rel(boundary, dest)
		if err != nil || !filepath.IsLocal(rel) {
			return "", fmt.Errorf("%s points outside the connected folder and its Git worktree", name)
		}
	}
	if len(protectedPaths) > 0 {
		if err := checkProjectFileAliases(base, boundary, name, dest, protectedPaths); err != nil {
			return "", err
		}
	}
	key := "/" + strings.ToLower(filepath.ToSlash(rel)) + "/"
	if protectedProjectDirectory(key) {
		return "", fmt.Errorf("%s points to protected path %s", name, rel)
	}
	for _, protected := range []string{"/agents.md/", "/claude.md/", "/copilot-instructions.md/"} {
		if strings.Contains(key, protected) {
			return "", fmt.Errorf("%s points to protected path %s", name, rel)
		}
	}
	if info, err := os.Stat(dest); err == nil {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("expected a regular file at %s", name)
		}
	} else if !os.IsNotExist(err) {
		return "", err
	} else if _, err := os.Lstat(file); err == nil {
		return "", fmt.Errorf("repair the broken link at %s", name)
	}
	return dest, nil
}

// The slash-delimited key may include a service path in a monorepo.
func protectedProjectDirectory(key string) bool {
	for _, dir := range []string{"/.git/", "/.modernpath/", "/.agents/skills/", "/.claude/skills/", "/.claude/rules/"} {
		if strings.Contains(key, dir) {
			return true
		}
	}
	return false
}

const PiManagedHeader = "// modernpath-managed"

// Only the generated header establishes ownership. A customer extension can
// quote the source or mention the marker in a comment.
func ManagedPiExtension(text string) bool {
	line, _, _ := strings.Cut(text, "\n")
	line = strings.TrimSuffix(line, "\r")
	return line == PiManagedHeader || strings.HasPrefix(line, PiManagedHeader+" — ")
}

// A sibling service can link its settings or Pi extension to a shared
// file with an arbitrary name. Check its contents without scanning siblings.
func LooksLikeHarnessConfig(data []byte) bool {
	return (bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) && json.Valid(data)) ||
		ManagedPiExtension(string(data))
}

// HarnessFiles lists settings and extensions the instruction and ignore
// writers must leave to hooks install and uninstall.
func HarnessFiles() []string {
	return []string{".claude/settings.json", ".cursor/hooks.json", ".codex/hooks.json", ".pi/settings.json", ".pi/extensions/modernpath.ts"}
}

// A service and the Git root can share a settings file. Inspect both paths
// up to their common worktree boundary without scanning unrelated projects.
func checkProjectFileAliases(base, boundary, name, dest string, protectedPaths []string) error {
	seen := make(map[string]bool)
	for _, start := range []string{base, filepath.Dir(dest)} {
		for dir := start; !seen[dir]; dir = filepath.Dir(dir) {
			seen[dir] = true
			for _, other := range protectedPaths {
				peer, err := resolveTarget(dir, other)
				if err == nil && strings.EqualFold(peer, dest) {
					return fmt.Errorf("%s shares a destination with %s: keep the files separate", name, filepath.Join(dir, other))
				}
			}
			if dir == boundary {
				break
			}
		}
	}
	return nil
}
