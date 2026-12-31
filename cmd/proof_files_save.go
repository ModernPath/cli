package cmd

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// SR-5458 (Epic 641): the stored proof files, listed and saved.

// proofRead is what modernization proof asks of the files.
type proofRead struct {
	step, run, test, role, saveTo string
	files, all                    bool
	page                          int
}

// readProofFlags gives the read of files the flags ask for, nil when they ask
// for the status or the differences.
func readProofFlags(cmd *cobra.Command) (*proofRead, error) {
	text := func(name string) string { value, _ := cmd.Flags().GetString(name); return value }
	r := &proofRead{step: text("step"), run: text("run"), test: text("test"), role: text("role"), saveTo: text("save-to")}
	r.files, _ = cmd.Flags().GetBool("files")
	r.all, _ = cmd.Flags().GetBool("all")
	r.page, _ = cmd.Flags().GetInt("page")
	saving := cmd.Flags().Changed("save-to")
	narrowed := cmd.Flags().Changed("run") || cmd.Flags().Changed("test") || cmd.Flags().Changed("role")
	covering := cmd.Flags().Changed("coverage") || cmd.Flags().Changed("uncovered")
	switch {
	case covering && (r.files || r.all || saving || narrowed):
		return nil, fmt.Errorf("--coverage and --uncovered list requirements: give them without the flags that read files")
	case saving && strings.TrimSpace(r.saveTo) == "":
		return nil, fmt.Errorf("--save-to names no folder or zip file")
	case r.all && (r.step != "" || narrowed):
		return nil, fmt.Errorf("--all is for every run of the Release: give it only --files or --save-to")
	case r.all && r.files && saving:
		return nil, fmt.Errorf("--all takes --files, which lists the runs, or --save-to, which saves their files, not both")
	case r.all && saving && cmd.Flags().Changed("page"):
		return nil, fmt.Errorf("--page is for a list: --save-to saves every page")
	case r.all && !saving && !r.files:
		return nil, fmt.Errorf("--all needs --save-to, the folder or .zip file to save in, or --files, the list of the runs")
	case r.all:
		return r, nil
	case (r.files || saving) && r.step == "":
		return nil, fmt.Errorf("--files and --save-to need --step, or --all for the whole Release")
	case narrowed && !r.files && !saving:
		return nil, fmt.Errorf("--run, --test and --role choose files: give --files or --save-to with them")
	case saving && cmd.Flags().Changed("page"):
		return nil, fmt.Errorf("--page is for a list: --save-to saves every page")
	case !r.files && !saving:
		return nil, nil
	}
	return r, nil
}

func runProofRead(cmd *cobra.Command, load func() (*cliEnv, error), r *proofRead) error {
	ask := func(path, query string) (map[string]any, error) {
		return proofRequest(cmd, load, http.MethodGet, path, query, nil)
	}
	if r.all && r.files {
		data, err := ask("/modernization/proof-packs", fmt.Sprintf("&page=%d", r.page))
		if err != nil {
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeRunsWithFiles(out, data) })
	}
	if r.saveTo == "" {
		data, err := ask(r.route(r.step), r.query(r.run, r.page))
		if err != nil {
			return err
		}
		return proofPrint(cmd, data, func(out io.Writer) { writeProofFiles(out, data) })
	}
	env, err := load()
	if err != nil {
		return err
	}
	releaseID, _ := cmd.Flags().GetInt("release-id")
	s, err := newProofSaver(env, releaseID, r.saveTo)
	if err != nil {
		return err
	}
	if r.all {
		err = s.everything(ask)
	} else {
		err = s.step(ask, r, r.step, r.run, "")
	}
	if err = s.finish(err); err != nil && (s.archive != nil || s.files+len(s.failed) == 0) {
		return err
	}
	report := map[string]any{"saved_to": r.saveTo, "files": s.files, "bytes": s.bytes, "already_there": s.there, "runs": s.runs, "not_saved": s.failed}
	// SR-5543: an older server names neither.
	for key, value := range s.removed {
		report[key] = value
	}
	if printErr := proofPrint(cmd, report, func(out io.Writer) { s.write(out, r.saveTo) }); printErr != nil {
		return printErr
	}
	return err
}

func (r *proofRead) route(step string) string {
	return "/modernization/proof/steps/" + url.PathEscape(step) + "/files"
}

func (r *proofRead) query(run string, page int) string {
	values := url.Values{"page": {fmt.Sprint(page)}}
	for name, value := range map[string]string{"run": run, "test": r.test, "role": r.role} {
		if value != "" {
			values.Set(name, value)
		}
	}
	return "&" + values.Encode()
}

// ---------------------------------------------------------------- the list

func writeProofFiles(out io.Writer, data map[string]any) {
	step, _ := data["step"].(map[string]any)
	head := terminalLine(str(step, "key"))
	if run, ok := data["run"].(map[string]any); ok {
		head += fmt.Sprintf(", run %s at %s, %s%s", str(run, "id"), str(run, "commit"), proofTime(str(run, "recorded_at")), proofBy(run["person"], str(run, "agent")))
	}
	fmt.Fprintln(out, head)
	if removed := filesRemoved(data["removed"]); removed != "" {
		fmt.Fprintln(out, removed)
	} else if message := str(data, "message"); message != "" {
		fmt.Fprintln(out, terminalLine(message))
	}
	for _, file := range objects(data["files"]) {
		line := fmt.Sprintf("  %-10s  %s  %s", str(file, "role"), terminalLine(str(file, "path")), byteCount(int64(number(file, "size"))))
		if test := str(file, "test"); test != "" {
			line += "  test " + terminalLine(test)
		}
		fmt.Fprintln(out, line)
	}
	writePage(out, data)
	runs := objects(data["runs"])
	if len(runs) == 0 {
		return
	}
	fmt.Fprintln(out, "Kept runs, the newest first; choose one with --run and its id, baseline, newest or closing:")
	for _, run := range runs {
		fmt.Fprintf(out, "  %s\n", runWithFiles(run, ""))
	}
	if more := number(data, "runs_total") - len(runs); more > 0 {
		fmt.Fprintf(out, "  and %d more\n", more)
	}
}

func writePage(out io.Writer, data map[string]any) {
	page, size, total := number(data, "page"), max(number(data, "page_size"), 1), number(data, "total")
	pages := (total + size - 1) / size
	if pages <= 1 {
		return
	}
	fmt.Fprintf(out, "Page %d of %d", page, pages)
	if page < pages {
		fmt.Fprintf(out, "; read the next one with --page %d", page+1)
	}
	fmt.Fprintln(out)
}

// writeProofData prints what is stored for a run: its files and size, and that
// output files or all files are missing. A server of an earlier release says
// only that nothing is stored.
func writeProofData(out io.Writer, run map[string]any) {
	stored, _ := run["proof_data"].(map[string]any)
	if removed := filesRemoved(stored["removed"]); removed != "" {
		fmt.Fprintf(out, "  %s\n", removed)
		return
	}
	var parts []string
	if files := number(stored, "files"); files > 0 {
		parts = append(parts, proofFileCount(files, number(stored, "output_files"), int64(number(stored, "bytes"))))
	}
	if message := str(stored, "message"); message != "" {
		parts = append(parts, terminalLine(message))
	}
	if len(parts) > 0 {
		fmt.Fprintf(out, "  %s\n", strings.Join(parts, ". "))
	}
}

// ---------------------------------------------------------------- saving

type proofSaver struct {
	env       *cliEnv
	releaseID int
	folder    string
	// archive is the zip of --save-to, nil for a folder. Its file has a name of
	// its own until the zip is whole.
	archive *zip.Writer
	file    *os.File

	files, there, runs int
	bytes              int64
	failed             []string
	run                string
	// removed is what the server says of files that a person removed: removed of
	// one run, or runs_removed of the whole Release.
	removed map[string]any
	// broken counts the downloads that broke off, or that the server failed to
	// give, since the last answer.
	broken int
}

// errStopSaving is a failure that every later file would meet too.
var errStopSaving = errors.New("stopped here")

// After as many downloads that broke off one after another the server is gone.
const maxBrokenDownloads = 3

func newProofSaver(env *cliEnv, releaseID int, target string) (*proofSaver, error) {
	transfer := *env
	transfer.callTimeout = proofTransferTimeout
	s := &proofSaver{env: &transfer, releaseID: releaseID, folder: target, failed: []string{}, removed: map[string]any{}}
	if !strings.EqualFold(filepath.Ext(target), ".zip") {
		return s, nil
	}
	if err := freeName(target); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(fmt.Sprintf("%s.%d.part", target, os.Getpid()), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be made: %w", target, unwrapPathError(err))
	}
	s.file, s.archive = file, zip.NewWriter(file)
	return s, nil
}

func freeName(target string) error {
	if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
		if err != nil {
			return fmt.Errorf("%s cannot be made: %w", target, unwrapPathError(err))
		}
		return fmt.Errorf("%s is there already and is not overwritten: give another name", target)
	}
	return nil
}

// everything saves every run of the Release that has files, each in a folder of
// its own. The list is read whole first; a run recorded meanwhile moves it.
func (s *proofSaver) everything(ask func(string, string) (map[string]any, error)) error {
	var runs []map[string]any
	seen := map[string]bool{}
	for page, read, more := 1, 0, true; more; page++ {
		data, err := ask("/modernization/proof-packs", fmt.Sprintf("&page=%d", page))
		if err != nil {
			return err
		}
		if count, told := data["runs_removed"]; told {
			s.removed["runs_removed"] = count
		}
		found := objects(data["runs"])
		for _, run := range found {
			if pack := str(run, "pack"); !seen[pack] {
				seen[pack] = true
				runs = append(runs, run)
			}
		}
		read += len(found)
		more = len(found) > 0 && read < number(data, "total")
	}
	for _, run := range runs {
		step := str(run, "step")
		if err := s.step(ask, &proofRead{}, step, str(run, "id"), proofRunFolder(run)); err != nil {
			return err
		}
	}
	return nil
}

// proofRunFolder names the folder of a run by step, time without a colon,
// commit and a part of its id: Windows takes it, and no two runs share it.
func proofRunFolder(run map[string]any) string {
	at := str(run, "recorded_at")
	if parsed, err := time.Parse(time.RFC3339Nano, at); err == nil {
		at = parsed.UTC().Format("2006-01-02T150405Z")
	}
	return fmt.Sprintf("%s_%s_%.12s_%.8s", str(run, "step"), at, str(run, "commit"), str(run, "id"))
}

// step saves the chosen files of one run of a step, one after another.
func (s *proofSaver) step(ask func(string, string) (map[string]any, error), r *proofRead, step, run, below string) error {
	for page, read, more := 1, 0, true; more; page++ {
		data, err := ask(r.route(step), r.query(run, page))
		if err != nil {
			return err
		}
		if page == 1 {
			chosen, _ := data["run"].(map[string]any)
			s.run = str(chosen, "id")
			if removed, told := data["removed"]; told && below == "" {
				s.removed["removed"] = removed
			}
			if s.run != "" {
				// Every page is of this run, also when a newer one comes.
				run = s.run
				s.runs++
			}
		}
		files := objects(data["files"])
		if len(files) > 0 && s.archive == nil {
			if err := os.MkdirAll(s.folder, 0o755); err != nil {
				return fmt.Errorf("the folder %s cannot be made: %w", s.folder, unwrapPathError(err))
			}
		}
		for _, file := range files {
			err := s.save(str(data, "pack"), file, below)
			switch {
			case err == nil:
				s.files++
				s.bytes += int64(number(file, "size"))
			case s.archive != nil || errors.Is(err, errStopSaving):
				return fmt.Errorf("%s: %w", terminalLine(str(file, "path")), err)
			default:
				s.failed = append(s.failed, fmt.Sprintf("%s: %v", terminalLine(path.Join(below, str(file, "path"))), err))
			}
		}
		read = page * max(number(data, "page_size"), 1)
		more = len(files) > 0 && read < number(data, "total")
	}
	return nil
}

func (s *proofSaver) save(pack string, file map[string]any, below string) error {
	name := str(file, "path")
	if s.archive != nil {
		// The names of a zip are checked as those of a folder are, for whoever
		// unpacks it.
		if err := insideFolder(below, name); err != nil {
			return err
		}
		content, err := s.fetch(pack, file)
		if err != nil {
			return err
		}
		out, err := s.archive.Create(path.Join(below, name))
		if err == nil {
			_, err = out.Write(content)
		}
		return err
	}

	target, err := savePath(s.folder, below, name)
	if err != nil {
		return err
	}
	if info, err := os.Lstat(target); err == nil {
		if info.Mode().IsRegular() && info.Size() == int64(number(file, "size")) && fileSHA256(target) == str(file, "sha256") {
			s.there++
			return nil
		}
		return errors.New("a file of this name is there already and is not overwritten")
	}
	content, err := s.fetch(pack, file)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return unwrapPathError(err)
	}
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return unwrapPathError(err)
	}
	_, err = out.Write(content)
	if err = errors.Join(err, out.Close()); err != nil {
		_ = os.Remove(target)
		return unwrapPathError(err)
	}
	return nil
}

// insideFolder refuses a recorded path that leaves the folder of its run, and a
// folder of a run that leaves the one of --save-to.
func insideFolder(below, name string) error {
	_, err := systemDocOutputPath("x", name)
	if err == nil && below != "" {
		_, err = systemDocOutputPath("x", below)
	}
	if err != nil {
		return errors.New("its path leaves the folder")
	}
	return nil
}

// savePath is where the recorded path name lies below folder, refused when it
// leaves it, also through a link, or when this computer has no such name.
func savePath(folder, below, name string) (string, error) {
	if err := insideFolder(below, name); err != nil {
		return "", err
	}
	local := filepath.FromSlash(name)
	if !filepath.IsLocal(local) {
		return "", errors.New("this computer does not allow its name")
	}
	if runtime.GOOS == "windows" {
		for _, part := range strings.Split(name, "/") {
			// Windows drops these without a word and stores another name.
			if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
				return "", errors.New("this computer does not allow its name")
			}
		}
	}
	target := filepath.Join(folder, filepath.FromSlash(below), local)
	if err := rejectOutputSymlinkComponents(folder, target); err != nil {
		return "", errors.New("its path goes through a link")
	}
	return target, nil
}

// fetch gives the content of the file, once it is what was recorded. It is held
// whole, so that a download that breaks leaves nothing on the disk.
func (s *proofSaver) fetch(pack string, file map[string]any) ([]byte, error) {
	route := fmt.Sprintf("/api/compliance/releases/%d/modernization/proof-packs/%s/file?system_id=%d&path=%s",
		s.releaseID, url.PathEscape(pack), s.env.SystemID, url.QueryEscape(str(file, "path")))
	// The notice of a slow or limited call does not repeat the path.
	shown := "/api/compliance/releases/…/modernization/proof-packs/…/file"
	status, raw, err := retryRateLimited(http.MethodGet, shown, func() (int, []byte, error) {
		resp, err := s.env.sendHTTP(http.MethodGet, route, nil, "application/json", nil)
		if err != nil {
			return 0, nil, err
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(io.LimitReader(resp.Body, int64(number(file, "size"))+1<<16))
		if err != nil {
			return resp.StatusCode, nil, fmt.Errorf("the download broke off: %w", err)
		}
		return resp.StatusCode, raw, rateLimitError(resp, raw)
	})
	if err == nil && status < http.StatusInternalServerError {
		s.broken = 0
	}
	var limited serverLimitingError
	switch {
	case errors.As(err, &limited):
		return nil, fmt.Errorf("%w: %w", errStopSaving, err)
	case err != nil || status >= http.StatusInternalServerError:
		if err == nil {
			err = serverRefusal("", status, answerBody(raw))
		}
		if s.broken++; s.broken >= maxBrokenDownloads {
			return nil, fmt.Errorf("%w: %w", errStopSaving, err)
		}
		return nil, err
	case status == http.StatusUnauthorized:
		return nil, fmt.Errorf("%w: %w", errStopSaving, s.env.credentialRejected())
	case status != http.StatusOK:
		return nil, serverRefusal("", status, answerBody(raw))
	}
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != str(file, "sha256") {
		return nil, errors.New("what came is not what was recorded: its SHA-256 differs")
	}
	return raw, nil
}

func fileSHA256(name string) string {
	file, err := os.Open(name)
	if err != nil {
		return ""
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return ""
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// finish closes the zip, or removes one that is not whole, and gives the error
// the command ends with.
func (s *proofSaver) finish(err error) error {
	if s.archive != nil {
		err = errors.Join(err, s.archive.Close(), s.file.Close())
		if err == nil && s.files == 0 {
			return os.Remove(s.file.Name())
		}
		if err == nil {
			if err = freeName(s.folder); err == nil {
				err = os.Rename(s.file.Name(), s.folder)
			}
		}
		if err != nil {
			_ = os.Remove(s.file.Name())
			return fmt.Errorf("%w\nThe zip is not whole, so it was removed.", err)
		}
		return nil
	}
	if err != nil && len(s.failed) == 0 {
		return err
	}
	if len(s.failed) > 0 {
		const shown = 50
		lines := s.failed
		if len(lines) > shown {
			lines = append(lines[:shown:shown], fmt.Sprintf("and %d more", len(s.failed)-shown))
		}
		return errors.Join(fmt.Errorf("%s not saved:\n  %s", pluralCount(len(s.failed), "file was", "files were"), strings.Join(lines, "\n  ")), err)
	}
	return nil
}

func (s *proofSaver) write(out io.Writer, target string) {
	if removed := filesRemoved(s.removed["removed"]); removed != "" {
		fmt.Fprintln(out, removed)
		return
	}
	line := fmt.Sprintf("Saved %s, %s, of ", pluralCount(s.files, "file", "files"), byteCount(s.bytes))
	switch {
	case s.files+len(s.failed) == 0:
		line = "Nothing is stored to save"
	case s.runs == 1:
		line += "run " + s.run + " in " + target
	default:
		line += fmt.Sprintf("%d runs in %s", s.runs, target)
	}
	if s.there > 0 {
		line += fmt.Sprintf("; %d were there already", s.there)
	}
	fmt.Fprintln(out, line+".")
	if count := number(s.removed, "runs_removed"); count > 0 {
		fmt.Fprintln(out, runsRemoved(count))
	}
}
