package cmd

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

// SR-5453 (Epic 632): the golden files and compare scripts of a step, by Git's
// own id of each committed file. Git does the matching and the CLI judges
// nothing: the server compares the ids with those of the baseline.

// goldenFile is one committed file that a name of a step matches.
type goldenFile struct {
	Path   string   `json:"path"`
	ID     string   `json:"id"`
	Script bool     `json:"script"`
	Names  []string `json:"names"`
	link   bool
}

// goldenSteps adds the golden files at commit to each step that ran and that
// names some in the current Proof Set. set is the answer of GET /proof-set.
func goldenSteps(set map[string]any, steps []any, dir, commit string, warn io.Writer) error {
	current, _ := set["proof_set"].(map[string]any)
	named := map[string]map[string]any{}
	for _, step := range objects(current["steps"]) {
		named[str(step, "key")] = step
	}
	for _, item := range steps {
		step, _ := item.(map[string]any)
		key := str(step, "step")
		golden, scripts := texts(named[key]["golden_files"]), texts(named[key]["compare_scripts"])
		if step["tests"] == nil || len(golden)+len(scripts) == 0 {
			continue
		}
		files, err := goldenFiles(dir, commit, golden, scripts)
		if err != nil {
			return fmt.Errorf("step %s: %w", terminalLine(key), err)
		}
		for _, file := range files {
			if file.link {
				fmt.Fprintf(warn, "step %s: %s is a symbolic link. Its target is watched only when the step names it too.\n", terminalLine(key), terminalLine(file.Path))
			}
		}
		step["golden"] = map[string]any{"golden_files": golden, "compare_scripts": scripts, "files": files}
	}
	return nil
}

func hasTests(steps any) bool {
	list, _ := steps.([]any)
	for _, item := range list {
		if step, _ := item.(map[string]any); step["tests"] != nil {
			return true
		}
	}
	return false
}

// texts gives the texts of a JSON list, never nil, so it is sent as a list.
func texts(value any) []string {
	list, _ := value.([]any)
	found := []string{}
	for _, item := range list {
		if text, ok := item.(string); ok {
			found = append(found, text)
		}
	}
	return found
}

// goldenFiles lists the committed files of commit that a name matches, by path.
// A name is a file, a folder with everything below it or a pattern, from the top
// of the repository. A name in both lists makes its files scripts.
func goldenFiles(dir, commit string, golden, scripts []string) ([]goldenFile, error) {
	empty, err := chainGit(dir, strings.NewReader(""), "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return nil, err
	}
	found := map[string]*goldenFile{}
	match := func(name string, script bool) error {
		// Against the empty tree every file of the commit is an added one, and
		// diff-tree takes the patterns that ls-tree does not know.
		out, err := chainGit(dir, nil, "diff-tree", "-r", "-z", "--no-renames", strings.TrimSpace(string(empty)), commit, "--", ":(top,glob)"+name)
		if err != nil {
			return fmt.Errorf("reading the files of %s: %w", terminalLine(name), err)
		}
		fields := strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
		for i := 0; i+1 < len(fields); i += 2 {
			// ":000000 <mode> <no id> <id> A" and the path.
			head, path := strings.Fields(fields[i]), fields[i+1]
			if len(head) != 5 {
				return fmt.Errorf("reading the files of %s: git answered %q", terminalLine(name), fields[i])
			}
			if !utf8.ValidString(path) {
				return fmt.Errorf("the path of the file %q is not UTF-8 text", path)
			}
			file := found[path]
			if file == nil {
				file = &goldenFile{Path: path, ID: head[3], link: head[1] == "120000"}
				found[path] = file
			}
			file.Script = file.Script || script
			if len(file.Names) == 0 || file.Names[len(file.Names)-1] != name {
				file.Names = append(file.Names, name)
			}
		}
		return nil
	}
	for _, name := range golden {
		if err := match(name, false); err != nil {
			return nil, err
		}
	}
	for _, name := range scripts {
		if err := match(name, true); err != nil {
			return nil, err
		}
	}
	files := make([]goldenFile, 0, len(found))
	for _, file := range found {
		files = append(files, *file)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// The most text of paths one git call gets. Windows takes at most 32,767
// characters on a whole command line.
const goldenArgBytes = 24_000

// goldenDiffs reads the removed and added lines of files changed between two
// commits, by "<old id> <new id>". A file that is not text has no entry.
func goldenDiffs(dir, base, run string, paths []string) (map[string][]string, error) {
	diffs := map[string][]string{}
	for start := 0; start < len(paths); {
		end, size := start, 0
		for end < len(paths) && (end == start || size+len(paths[end]) < goldenArgBytes) {
			size += len(paths[end]) + 20
			end++
		}
		args := []string{"diff-tree", "-r", "-p", "-U0", "--full-index", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", base, run, "--"}
		for _, path := range paths[start:end] {
			args = append(args, ":(top,literal)"+path)
		}
		out, err := chainGit(dir, nil, args...)
		if err != nil {
			return nil, err
		}
		readGoldenDiffs(out, diffs)
		start = end
	}
	return diffs, nil
}

// readGoldenDiffs reads git's patch text. Every line of a file's content starts
// with +, - or \, so the lines git adds are never taken for content.
func readGoldenDiffs(patch []byte, diffs map[string][]string) {
	ids, inHunk := "", false
	for _, raw := range bytes.Split(patch, []byte("\n")) {
		line := string(raw)
		switch {
		case strings.HasPrefix(line, "diff --git "):
			ids, inHunk = "", false
		case !inHunk && strings.HasPrefix(line, "index "):
			pair, _, _ := strings.Cut(strings.TrimPrefix(line, "index "), " ")
			ids = strings.Replace(pair, "..", " ", 1)
			delete(diffs, ids)
		case strings.HasPrefix(line, "@@ "):
			inHunk = true
		case inHunk && line != "":
			diffs[ids] = append(diffs[ids], line)
		}
	}
}
