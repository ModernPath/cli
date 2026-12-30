package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// SR-5495 (Epic 632): the changed golden files and compare scripts of a step in
// groups of the same change, and a person's confirmation of them.

const modernizationGoldenHelp = `List the golden files and compare scripts of one step that changed since the
baseline, and record a person's confirmation of them in their own words. A
golden file is a saved expected output that a step compares with. When it is
saved again with a wrong output, every test still passes. So a changed one keeps
the step from green until a person looked at it.

The Proof Set names the files of each step (golden_files and compare_scripts,
modernization proof-set set). The project decides where they are.

Without another flag the command lists the open changes in numbered groups, the
largest first. Changed text files are in one group when exactly the same lines
were removed and added, so a file that differs otherwise stands apart. Files
that moved are one group. The differences are read with git, so run it in a
checkout that holds the commits of the baseline and of the run. --json gives
every path.

--group and --path choose what to confirm; repeat them for more. A confirmation
holds for exactly these versions: a later edit asks again, and a file that is
again as at the baseline needs none. It accepts no red test (modernization
except). --withdraw takes back a whole confirmation by the id that modernization
proof prints.

--dry-run prints the first 20 changes, the number of the others and a digest;
with --json it gives every change. The write takes that digest and is
refused when a change is no longer as shown (dry_run_outdated).

Example: modernpath modernization golden --release-id 12 --step invoices
Example: modernpath modernization golden --release-id 12 --step invoices --group 1 --dry-run
Example: modernpath modernization golden --release-id 12 --step invoices --group 1 --words "The new version number is right." --reason "USER:2026-12-30: The new version number is right." --agent claude-code --digest sha256:<the digest the dry run printed>`

func newModernizationGolden(load func() (*cliEnv, error)) *cobra.Command {
	c := &cobra.Command{Use: "golden", Short: "List changed golden files, and record a person's confirmation of them (on their explicit word)", Long: modernizationGoldenHelp, Args: cobra.NoArgs}
	proofFlags(c)
	c.Flags().String("step", "", "the step of the Proof Set (required)")
	c.MarkFlagRequired("step")
	c.Flags().IntSlice("group", nil, "a group to confirm, by its number in the list (repeat for more)")
	c.Flags().StringArray("path", nil, "a file to confirm, by its path from the top of the repository (repeat for more)")
	c.Flags().String("withdraw", "", "take back the confirmation with this id")
	personWordFlags(c, "this decision", "the dry run printed", " (required without --dry-run)")
	c.Flags().String("agent", "", "the coding agent recording the person's decision, beside the signed-in person (required without --dry-run)")
	c.Flags().Bool("dry-run", false, "print the changes and a digest; write nothing")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		step, _ := cmd.Flags().GetString("step")
		groups, _ := cmd.Flags().GetIntSlice("group")
		paths, _ := cmd.Flags().GetStringArray("path")
		withdraw, _ := cmd.Flags().GetString("withdraw")
		changed := cmd.Flags().Changed
		decides := changed("dry-run") || changed("words") || changed("reason") || changed("digest") || changed("agent")
		switch {
		case changed("withdraw") && strings.TrimSpace(withdraw) == "":
			return fmt.Errorf("--withdraw is empty: give the id of a confirmation, as modernization proof prints it")
		case changed("withdraw") && len(groups)+len(paths) > 0:
			return fmt.Errorf("--withdraw takes back a whole confirmation: leave out --group and --path")
		case decides && !changed("withdraw") && len(groups)+len(paths) == 0:
			return fmt.Errorf("choose what to confirm with --group or --path; without them the command lists the changes")
		}
		for _, path := range paths {
			if strings.TrimSpace(path) == "" {
				return fmt.Errorf("--path is empty: give the path of a changed file")
			}
		}
		if !changed("withdraw") && len(groups)+len(paths) == 0 {
			listed, err := readGolden(cmd, load, step)
			if err != nil {
				return err
			}
			release, _ := cmd.Flags().GetInt("release-id")
			return proofPrint(cmd, listed.json(), func(out io.Writer) { listed.write(out, release) })
		}

		payload, err := personDecisionPayload(cmd, "modernization golden", "decision")
		if err != nil {
			return err
		}
		payload["step"] = step
		route := "/proof-set/golden-confirmations"
		if changed("withdraw") {
			route += "/withdraw"
			payload["id"] = withdraw
		} else {
			if len(groups) > 0 {
				listed, err := readGolden(cmd, load, step)
				if err != nil {
					return err
				}
				if paths, err = listed.choose(groups, paths); err != nil {
					return err
				}
			}
			payload["paths"] = uniqueSorted(paths)
		}
		data, err := proofRequest(cmd, load, http.MethodPost, route, "", payload)
		if err != nil {
			return goldenUnsupported(err)
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeGoldenDecision(out, data, changed("withdraw")) })
	}
	return c
}

func goldenUnsupported(err error) error {
	if strings.Contains(err.Error(), "it is older than this CLI") {
		return fmt.Errorf("The server does not support golden files yet. Nothing was stored.\n%w", err)
	}
	return err
}

func uniqueSorted(paths []string) []string {
	seen, found := map[string]bool{}, []string{}
	for _, path := range paths {
		if !seen[path] {
			seen[path] = true
			found = append(found, path)
		}
	}
	sort.Strings(found)
	return found
}

// goldenList is what the server and git say about the changed files of a step.
type goldenList struct {
	data      map[string]any
	base, run string
	open      int
	missing   []string
	groups    []goldenGroup
}

// goldenGroup is one group of the list. moved pairs an old and a new path. paths
// are the open ones, which a confirmation names.
type goldenGroup struct {
	kind  string
	files []map[string]any
	moved [][2]map[string]any
	diff  []string
}

func (g goldenGroup) size() int { return len(g.files) + len(g.moved) }

func (g goldenGroup) first() string {
	if len(g.moved) > 0 {
		return str(g.moved[0][0], "path")
	}
	return str(g.files[0], "path")
}

func (g goldenGroup) paths() []string {
	var paths []string
	for _, file := range g.files {
		paths = append(paths, str(file, "path"))
	}
	for _, pair := range g.moved {
		for _, file := range pair {
			if file["confirmed"] == nil {
				paths = append(paths, str(file, "path"))
			}
		}
	}
	return uniqueSorted(paths)
}

func readGolden(cmd *cobra.Command, load func() (*cliEnv, error), step string) (*goldenList, error) {
	path := "/modernization/proof/steps/" + url.PathEscape(step) + "/golden"
	list := &goldenList{}
	var changes []map[string]any
	for page := 1; ; page++ {
		data, err := proofRequest(cmd, load, http.MethodGet, path, fmt.Sprintf("&page=%d", page), nil)
		if err != nil {
			return nil, goldenUnsupported(err)
		}
		if list.data == nil {
			list.data = data
		}
		changes = append(changes, objects(data["changes"])...)
		if page*max(number(data, "page_size"), 1) >= number(data, "total") {
			break
		}
	}
	run, _ := list.data["run"].(map[string]any)
	against, _ := list.data["against"].(map[string]any)
	list.run, list.base = str(run, "commit"), str(against, "commit")
	for _, change := range changes {
		if change["confirmed"] == nil {
			list.open++
		}
	}
	return list, list.group(changes)
}

// group puts the open changes into groups, the largest first.
func (l *goldenList) group(changes []map[string]any) error {
	var changed []map[string]any
	gone, added := map[string][]map[string]any{}, []map[string]any{}
	for _, change := range changes {
		switch str(change, "change") {
		case "changed":
			if change["confirmed"] == nil {
				changed = append(changed, change)
			}
		case "added":
			added = append(added, change)
		default:
			gone[str(change, "from")] = append(gone[str(change, "from")], change)
		}
	}

	var moved [][2]map[string]any
	rest := map[string][]map[string]any{}
	leave := func(change map[string]any) {
		if change["confirmed"] == nil {
			rest[str(change, "change")] = append(rest[str(change, "change")], change)
		}
	}
	// The server gives the changes by path, so equal ids pair in that order,
	// also with a side a person confirmed already.
	for _, change := range added {
		from := gone[str(change, "to")]
		if len(from) == 0 {
			leave(change)
			continue
		}
		gone[str(change, "to")] = from[1:]
		if from[0]["confirmed"] == nil || change["confirmed"] == nil {
			moved = append(moved, [2]map[string]any{from[0], change})
		}
	}
	for _, change := range changes {
		if from := gone[str(change, "from")]; len(from) > 0 && str(from[0], "path") == str(change, "path") {
			gone[str(change, "from")] = from[1:]
			leave(change)
		}
	}

	if err := l.groupChanged(changed); err != nil {
		return err
	}
	if len(moved) > 0 {
		sort.SliceStable(moved, func(i, j int) bool { return str(moved[i][0], "path") < str(moved[j][0], "path") })
		l.groups = append(l.groups, goldenGroup{kind: "moved", moved: moved})
	}
	for _, kind := range []string{"added", "removed", "left_out"} {
		if len(rest[kind]) > 0 {
			l.groups = append(l.groups, goldenGroup{kind: kind, files: rest[kind]})
		}
	}
	sort.SliceStable(l.groups, func(i, j int) bool {
		a, b := l.groups[i], l.groups[j]
		if a.size() != b.size() {
			return a.size() > b.size()
		}
		return a.first() < b.first()
	})
	return nil
}

// groupChanged groups changed text files by their removed and added lines. A
// script, a file that is not text, and every file when a commit is not here
// stand alone.
func (l *goldenList) groupChanged(changed []map[string]any) error {
	if len(changed) == 0 {
		return nil
	}
	for _, commit := range []string{l.base, l.run} {
		if _, err := chainGit(".", nil, "cat-file", "-e", commit+"^{commit}"); err != nil {
			l.missing = append(l.missing, commit)
		}
	}
	diffs := map[string][]string{}
	if len(l.missing) == 0 {
		var paths []string
		for _, change := range changed {
			paths = append(paths, str(change, "path"))
		}
		var err error
		if diffs, err = goldenDiffs(".", l.base, l.run, paths); err != nil {
			return err
		}
	}
	at := map[string]int{}
	for _, change := range changed {
		diff := diffs[str(change, "from")+" "+str(change, "to")]
		script, _ := change["script"].(bool)
		group := goldenGroup{kind: "changed", files: []map[string]any{change}, diff: diff}
		switch {
		case script:
			group.kind = "script"
		case len(l.missing) > 0:
			group.kind = "unread"
		case len(diff) == 0:
			group.kind = "not_text"
		default:
			key := strings.Join(diff, "\n")
			if i, ok := at[key]; ok {
				l.groups[i].files = append(l.groups[i].files, change)
				continue
			}
			at[key] = len(l.groups)
		}
		l.groups = append(l.groups, group)
	}
	return nil
}

func (l *goldenList) choose(numbers []int, paths []string) ([]string, error) {
	for _, n := range numbers {
		if n < 1 || n > len(l.groups) {
			return nil, fmt.Errorf("there is no group %d: the step has %s now. List them again without --group", n, pluralCount(len(l.groups), "group", "groups"))
		}
		paths = append(paths, l.groups[n-1].paths()...)
	}
	return paths, nil
}

func (l *goldenList) json() map[string]any {
	groups := []any{}
	for i, group := range l.groups {
		var moved []any
		for _, pair := range group.moved {
			moved = append(moved, map[string]any{"from": pair[0]["path"], "to": pair[1]["path"]})
		}
		groups = append(groups, map[string]any{"number": i + 1, "kind": group.kind, "files": group.size(), "paths": group.paths(), "moved": moved, "difference": group.diff})
	}
	return map[string]any{"step": l.data["step"], "run": l.data["run"], "against": l.data["against"], "compared": l.data["compared"], "open": l.open, "missing_commits": l.missing, "groups": groups}
}

const goldenShown = 20

func (l *goldenList) write(out io.Writer, release int) {
	step := terminalLine(str(l.data, "step"))
	if compared, _ := l.data["compared"].(bool); !compared && l.run != "" {
		fmt.Fprintf(out, "The run of %s at %s was not compared with the current baseline, or the step names no golden files. Record the step again.\n", step, l.run)
		return
	}
	if l.open == 0 {
		fmt.Fprintf(out, "%s has no golden file change that waits for a person.\n", step)
		return
	}
	fmt.Fprintf(out, "%s at %s against the baseline at %s: %s that no person confirmed, in %s\n", step, l.run, l.base,
		pluralCount(l.open, "change", "changes"), pluralCount(len(l.groups), "group", "groups"))
	for _, commit := range l.missing {
		fmt.Fprintf(out, "This checkout does not hold the commit %s, so each changed file stands alone. Fetch it: git fetch origin %s\n", commit, commit)
	}
	for i, group := range l.groups {
		fmt.Fprintf(out, "\n%d. %s\n", i+1, group.title())
		var lines []string
		for _, pair := range group.moved {
			lines = append(lines, str(pair[0], "path")+" -> "+str(pair[1], "path"))
		}
		for _, file := range group.files {
			lines = append(lines, str(file, "path"))
		}
		for _, line := range lines[:min(len(lines), goldenShown)] {
			fmt.Fprintf(out, "  %s\n", terminalLine(line))
		}
		if more := len(lines) - goldenShown; more > 0 {
			fmt.Fprintf(out, "  and %d more (--json lists every path)\n", more)
		}
		for _, line := range group.diff[:min(len(group.diff), goldenShown)] {
			fmt.Fprintf(out, "    %s\n", terminalLine(line))
		}
		if more := len(group.diff) - goldenShown; more > 0 {
			fmt.Fprintf(out, "    and %s\n", pluralCount(more, "more line", "more lines"))
		}
		if len(group.files) > 0 && str(group.files[0], "change") == "changed" {
			fmt.Fprintf(out, "  One file whole: git diff %s %s -- %s\n", l.base, l.run, shellQuoted(":(top)"+group.first()))
		}
	}
	fmt.Fprintf(out, "\nNext: show the groups to the person. To confirm one on their word, begin with: modernpath modernization golden --release-id %d --step %s --group 1 --dry-run\n", release, step)
}

func (g goldenGroup) title() string {
	n := g.size()
	switch g.kind {
	case "script":
		return "1 changed compare script"
	case "not_text":
		return "1 changed golden file that is not text"
	case "moved":
		return pluralCount(n, "moved file", "moved files") + ", with the same content"
	case "added":
		return pluralCount(n, "added file", "added files")
	case "removed":
		return pluralCount(n, "removed file", "removed files")
	case "left_out":
		return pluralCount(n, "file", "files") + " that no name of the step matches any more"
	}
	if n == 1 {
		return "1 changed golden file"
	}
	return fmt.Sprintf("%d golden files with the same change", n)
}

func shellQuoted(text string) string {
	return "'" + strings.ReplaceAll(terminalLine(text), "'", `'\''`) + "'"
}

func writeGoldenDecision(out io.Writer, data map[string]any, withdraw bool) {
	release, _ := data["release"].(map[string]any)
	changes := objects(data["changes"])
	step, left := terminalLine(str(data, "step")), number(data, "left_open")
	what := pluralCount(len(changes), "change", "changes")
	id := terminalLine(str(data, "confirmation_id"))
	if dry, _ := data["dry_run"].(bool); !dry {
		if withdraw {
			fmt.Fprintf(out, "Withdrew the confirmation %s of the step %s.\n", id, step)
		} else {
			fmt.Fprintf(out, "Confirmed %s of the step %s.\n", what, step)
		}
		status := terminalLine(strings.ReplaceAll(str(data, "status"), "_", " "))
		switch {
		case left == 0:
			fmt.Fprintf(out, "The step is %s.\n", status)
		case left == 1:
			fmt.Fprintf(out, "The step is %s: 1 change is not confirmed.\n", status)
		default:
			fmt.Fprintf(out, "The step is %s: %d changes are not confirmed.\n", status, left)
		}
		return
	}
	fmt.Fprintln(out, "Dry run: nothing was written.")
	switch {
	case !withdraw:
		fmt.Fprintf(out, "Confirm %s of the step %s in %s:\n", what, step, releaseTitle(release))
	case len(changes) == 0:
		fmt.Fprintf(out, "Withdraw the confirmation %s of the step %s in %s. No change is open again.\n", id, step, releaseTitle(release))
	default:
		fmt.Fprintf(out, "Withdraw the confirmation %s of the step %s in %s. These changes are open again:\n", id, step, releaseTitle(release))
	}
	writeGoldenChanges(out, changes, len(changes))
	if left > 0 && !withdraw {
		fmt.Fprintf(out, "%s open.\n", map[bool]string{true: "1 other change stays", false: fmt.Sprintf("%d other changes stay", left)}[left == 1])
	}
	writeNextWord(out, data)
}

// writeGoldenChanges names the first changes; total is how many there are.
func writeGoldenChanges(out io.Writer, changes []map[string]any, total int) {
	for _, change := range changes[:min(len(changes), goldenShown)] {
		text := strings.ReplaceAll(str(change, "change"), "_", " ") + ": " + str(change, "path")
		if script, _ := change["script"].(bool); script {
			text += " (compare script)"
		}
		fmt.Fprintf(out, "  %s\n", terminalLine(text))
	}
	if more := total - min(len(changes), goldenShown); more > 0 {
		fmt.Fprintf(out, "  and %d more\n", more)
	}
}

// writeGoldenNumbers prints how many files a step watches and what is open. The
// command to look at the changes needs the Release.
func writeGoldenNumbers(out io.Writer, golden map[string]any, step string, release int) {
	if number(golden, "files")+number(golden, "scripts")+number(golden, "changes") == 0 {
		return
	}
	fmt.Fprintf(out, "  Golden files: %d, compare scripts: %d\n", number(golden, "files"), number(golden, "scripts"))
	open := number(golden, "open")
	if open == 0 {
		return
	}
	fmt.Fprintf(out, "  %s since the baseline that no person confirmed\n", pluralCount(open, "change", "changes"))
	writeGoldenChanges(out, objects(golden["open_changes"]), max(len(objects(golden["open_changes"])), openListed(golden, open)))
	fmt.Fprintf(out, "  Look at them: modernpath modernization golden --release-id %d --step %s\n", release, terminalLine(step))
}

// A read that names no change says only how many there are.
func openListed(golden map[string]any, open int) int {
	if golden["open_changes"] == nil {
		return 0
	}
	return open
}

// writeGoldenConfirmations prints each active confirmation with its id.
func writeGoldenConfirmations(out io.Writer, golden map[string]any) {
	confirmations := objects(golden["confirmations"])
	for _, c := range confirmations {
		text := fmt.Sprintf("Confirmed %s: %s, first %s · %s%s", str(c, "id"), pluralCount(number(c, "files"), "change", "changes"), str(c, "first_path"), proofTime(str(c, "confirmed_at")), proofBy(c["person"], str(c, "agent")))
		fmt.Fprintf(out, "  %s\n", terminalLine(text+fmt.Sprintf(": %q", str(c, "words"))))
	}
	if more := number(golden, "confirmations_total") - len(confirmations); more > 0 {
		fmt.Fprintf(out, "  and %s\n", pluralCount(more, "more confirmation", "more confirmations"))
	}
}

// writeGoldenPreview prints what a new baseline takes as its golden files.
func writeGoldenPreview(out io.Writer, golden map[string]any) {
	if names := texts(golden["names_without_file"]); len(names) > 0 {
		fmt.Fprintf(out, "  No committed file matches: %s\n", terminalLine(strings.Join(names, ", ")))
	}
	if alone, _ := golden["compared_with_nothing"].(map[string]any); number(alone, "total") > 0 {
		paths, total := texts(alone["paths"]), number(alone, "total")
		text := strings.Join(paths[:min(len(paths), goldenShown)], ", ")
		if more := total - min(len(paths), goldenShown); more > 0 {
			text += fmt.Sprintf(" and %d more", more)
		}
		verb := "files match only a new name and are"
		if total == 1 {
			verb = "file matches only a new name and is"
		}
		fmt.Fprintf(out, "  %d %s compared with nothing: %s\n", total, verb, terminalLine(text))
	}
	if gone := texts(golden["names_gone"]); len(gone) > 0 {
		fmt.Fprintf(out, "  The earlier baseline also named: %s. Keep a name until the files it held are confirmed as moved or removed.\n", terminalLine(strings.Join(gone, ", ")))
	}
}
