package cmd

// Epic 547: the ten states a folder can be in with respect to its binding
// (process/2026-11-29-findings-sprint/first-hour-a/CASES.md, S1 to S10). The
// tests of init's one-System refusal (TC-FH-1), the not-bound line (TC-FH-2)
// and import's lines (TC-FH-3 to TC-FH-5) run in each of them. Every state is
// built in temporary folders; HOME is a temporary folder too.

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatih/color"
)

// The not-bound words of criterion dfd062bf, from "not bound" to the closing
// parenthesis.
const (
	notBoundOwnWords    = "not bound (run 'modernpath init' to connect an existing System, or 'modernpath import' to upload this folder as a new System)"
	notBoundNestedWords = "not bound (run 'modernpath init')"
)

func notBoundBindingFolderWords(folder string) string {
	return "not bound (binding folder: " + folder + ")"
}

func notBoundInsideWords(folder string) string {
	return "not bound (inside the workspace at " + folder + ")"
}

// folderState is one of S1 to S10, entered as the current folder.
type folderState struct {
	name string
	cwd  string
	// own: the current folder is its own binding folder (criterion 32f7bfa3).
	own bool
	// nested: S2, the folder holds its own .modernpath/config.json below a
	// folder whose .modernpath holds one (decision 35).
	nested bool
	// from: the folder whose .modernpath the binding is read from, when that
	// is another folder (S5 to S9).
	from string
	// inside: S4, the nearest folder above that holds .modernpath/config.json.
	inside string
	// initRuns: init without --force passes the nested-workspace check.
	initRuns bool
	// namesSystem: the binding read can name a System (it reads a config.json).
	namesSystem bool
}

// folderStateOptions say what the state's files hold.
type folderStateOptions struct {
	apiURL string         // api_url of every config.json written
	system map[string]any // the System fields of the config.json the binding read reads; nil names none
	token  string         // the credential beside the binding read; "" writes none
	// extra fields of the config.json the binding read reads (docs_export, ...)
	extra map[string]any
}

var folderStateNames = []string{"S1", "S2", "S3", "S4", "S5", "S6", "S7", "S8", "S9", "S10"}

// buildFolderState makes state name in temporary folders and enters its
// current folder.
func buildFolderState(t *testing.T, name string, o folderStateOptions) folderState {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	bindingConfig := func() map[string]any {
		c := map[string]any{"api_url": o.apiURL}
		for k, v := range o.system {
			c[k] = v
		}
		for k, v := range o.extra {
			c[k] = v
		}
		return c
	}
	// A binding above that is not the one the current folder reads (S2).
	workspaceRoot := map[string]any{"api_url": o.apiURL, "system_id": 900, "system_name": "Workspace root", "system_slug": "workspace-root"}
	writeAuth := func(dir string) {
		if o.token != "" {
			writeTestFile(t, dir, ".modernpath/auth.json", `{"token":"`+o.token+`"}`)
		}
	}
	mkdir := func(dir string) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// mainCheckout is a main checkout with a linked worktree's git folder and
	// the binding; linkedWorktree is that worktree, outside the main checkout.
	mainCheckout := func() (string, string) {
		main := t.TempDir()
		gitDir := filepath.Join(main, ".git", "worktrees", "wt")
		mkdir(gitDir)
		writeTestFile(t, gitDir, "commondir", "../..\n")
		writeJSON(t, main, ".modernpath/config.json", bindingConfig())
		writeAuth(main)
		return main, gitDir
	}
	linkedWorktree := func(gitDir string) string {
		wt := filepath.Join(t.TempDir(), "wt")
		mkdir(wt)
		writeTestFile(t, wt, ".git", "gitdir: "+gitDir+"\n")
		return wt
	}

	var s folderState
	switch name {
	case "S1": // own .modernpath/config.json, none above
		dir := t.TempDir()
		writeJSON(t, dir, ".modernpath/config.json", bindingConfig())
		writeAuth(dir)
		s = folderState{cwd: dir, own: true, initRuns: true, namesSystem: true}
	case "S2": // own .modernpath/config.json below a folder whose .modernpath holds one
		ws := t.TempDir()
		writeJSON(t, ws, ".modernpath/config.json", workspaceRoot)
		member := filepath.Join(ws, "member")
		writeJSON(t, member, ".modernpath/config.json", bindingConfig())
		writeAuth(member)
		s = folderState{cwd: member, nested: true, initRuns: true, namesSystem: true}
	case "S3": // own .modernpath without config.json, none above
		dir := t.TempDir()
		mkdir(filepath.Join(dir, ".modernpath"))
		writeAuth(dir)
		s = folderState{cwd: dir, own: true, initRuns: true}
	case "S4": // own .modernpath without config.json, a folder above holds one
		ws := t.TempDir()
		writeJSON(t, ws, ".modernpath/config.json", bindingConfig())
		member := filepath.Join(ws, "member")
		mkdir(filepath.Join(member, ".modernpath"))
		writeAuth(member)
		s = folderState{cwd: member, inside: ws}
	case "S5": // own .modernpath without config.json in a linked worktree of a bound main checkout
		main, gitDir := mainCheckout()
		wt := linkedWorktree(gitDir)
		mkdir(filepath.Join(wt, ".modernpath"))
		s = folderState{cwd: wt, from: main, namesSystem: true}
	case "S6": // no own .modernpath; the nearest above holds config.json
		ws := t.TempDir()
		writeJSON(t, ws, ".modernpath/config.json", bindingConfig())
		writeAuth(ws)
		sub := filepath.Join(ws, "sub")
		mkdir(sub)
		s = folderState{cwd: sub, from: ws, namesSystem: true}
	case "S7": // no own .modernpath; the nearest above holds none; a worktree of a bound main checkout
		main, gitDir := mainCheckout()
		wt := linkedWorktree(gitDir)
		mkdir(filepath.Join(wt, ".modernpath"))
		sub := filepath.Join(wt, "sub")
		mkdir(sub)
		s = folderState{cwd: sub, from: main, namesSystem: true}
	case "S8": // no own .modernpath; the nearest above holds no config.json
		ws := t.TempDir()
		mkdir(filepath.Join(ws, ".modernpath"))
		writeAuth(ws)
		sub := filepath.Join(ws, "sub")
		mkdir(sub)
		s = folderState{cwd: sub, from: ws, initRuns: true}
	case "S9": // no .modernpath at or above; a worktree outside its bound main checkout
		main, gitDir := mainCheckout()
		wt := linkedWorktree(gitDir)
		s = folderState{cwd: wt, from: main, namesSystem: true}
	case "S10": // no .modernpath at or above, not such a worktree
		s = folderState{cwd: t.TempDir(), own: true, initRuns: true}
	default:
		t.Fatalf("unknown folder state %q", name)
	}
	s.name = name
	t.Chdir(s.cwd)
	return s
}

// notBoundWords is what the line says in this state when its binding read
// names no System (criterion dfd062bf).
func (s folderState) notBoundWords() string {
	switch {
	case s.own:
		return notBoundOwnWords
	case s.nested:
		return notBoundNestedWords
	case s.from != "":
		return notBoundBindingFolderWords(s.from)
	default:
		return notBoundInsideWords(s.inside)
	}
}

// runCombined runs the CLI with stdout and stderr written to one pipe that is
// read while the command runs, so the output keeps the order of its lines.
func runCombined(t *testing.T, args ...string) (string, error) {
	t.Helper()
	resetTreeFlags(rootCmd)
	t.Cleanup(func() { resetTreeFlags(rootCmd) })
	rootCmd.SetArgs(args)
	defer rootCmd.SetArgs(nil)

	r, w, _ := os.Pipe()
	oldOut, oldErr, oldColorOut, oldColorErr := os.Stdout, os.Stderr, color.Output, color.Error
	os.Stdout, os.Stderr, color.Output, color.Error = w, w, w, w
	var out []byte
	done := make(chan struct{})
	go func() { out, _ = io.ReadAll(r); close(done) }()

	beginCommandRun(args)
	err := rootCmd.Execute()
	finishCommandRun(err)

	_ = w.Close()
	<-done
	os.Stdout, os.Stderr, color.Output, color.Error = oldOut, oldErr, oldColorOut, oldColorErr
	return string(out), err
}

// lastLine is the last line of out that is not blank.
func lastLine(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n "), "\n")
	return lines[len(lines)-1]
}

// readRawConfig is the config.json in dir's .modernpath as raw JSON fields,
// nil when there is none.
func readRawConfig(t *testing.T, dir string) map[string]any {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, ".modernpath", "config.json")); os.IsNotExist(err) {
		return nil
	}
	return readConfigFile(t, dir)
}
