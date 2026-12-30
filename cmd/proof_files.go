package cmd

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// SR-5455 (Epic 641): the proof files of a recorded step, from the run file to
// the server. A record collects them, packs each step's into one zip, asks for a
// dry run with their digests, sends the packs and then the record that claims them.

// proofRoles are the roles a file may have, as Core.Compliance.ProofSet.Packs
// has them.
var proofRoles = []string{"result", "log", "run", "report", "trace", "expected", "actual", "difference", "screen", "other"}

// What the project did not make as an output: how the step ran and what it said.
var proofNoOutput = []string{"result", "log", "run"}

// proofRunPath is where the run description lies in every pack.
const proofRunPath = "modernpath-run.json"

// proofTransferTimeout bounds one upload or download of proof files, which can
// take much longer than a usual call.
const proofTransferTimeout = 30 * time.Minute

// proofEntry is one file of a pack as its list gives it.
type proofEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Role   string `json:"role"`
	Test   string `json:"test,omitempty"`
	Format string `json:"format,omitempty"`
	Opens  string `json:"opens,omitempty"`

	// abs is the file on this computer; content is the run description's.
	abs     string
	content []byte
}

// proofDigest is the digest of a step's files, the same as the server's
// (Core.Compliance.ProofSet.Packs.digest/1): SHA-256 over path, content hash,
// role, test, format and opens of each, in the order of the paths' bytes, each
// value followed by a zero byte.
func proofDigest(entries []proofEntry) string {
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b proofEntry) int { return strings.Compare(a.Path, b.Path) })
	sum := sha256.New()
	for _, e := range sorted {
		for _, value := range []string{e.Path, e.SHA256, e.Role, e.Test, e.Format, e.Opens} {
			_, _ = io.WriteString(sum, value+"\x00")
		}
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// ---------------------------------------------------------------- collecting

// stepProof is what one step sends.
type stepProof struct {
	step    string
	raw     map[string]any
	entries []proofEntry
	// read are the result files and the log, searched for secrets.
	read []namedFile
	// notes name what is left out.
	notes  []string
	zip    *packedZip
	digest string
}

type namedFile struct{ name, abs string }

var errOutsideFolder = errors.New("it lies outside the folder of the run file")

// proofFiles collects the files of each step of a run file whose paths are
// relative to dir. It sends nothing.
func proofFiles(raw any, dir string) ([]*stepProof, error) {
	var proofs []*stepProof
	for _, step := range objects(raw) {
		p := &stepProof{step: str(step, "step"), raw: step}
		if err := p.collect(dir); err != nil {
			return nil, fmt.Errorf("step %s: %w", terminalLine(p.step), err)
		}
		proofs = append(proofs, p)
	}
	return proofs, nil
}

func (p *stepProof) collect(dir string) error {
	own := map[string]bool{}
	add := func(e proofEntry, given string) error {
		if own[e.Path] {
			return fmt.Errorf("%s is given twice", terminalLine(given))
		}
		own[e.Path] = true
		p.entries = append(p.entries, e)
		return nil
	}

	results := map[string]bool{}
	for _, result := range objects(p.raw["results"]) {
		given := str(result, "path")
		abs := given
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(dir, abs)
		}
		p.read = append(p.read, namedFile{given, abs})
		rel, _, err := proofPath(dir, given)
		// The tests of the file are recorded all the same.
		if err != nil {
			p.notes = append(p.notes, fmt.Sprintf("the result file %s is recorded and not stored: %v", terminalLine(given), err))
			continue
		}
		if results[rel] {
			continue
		}
		results[rel] = true
		if err := add(proofEntry{Path: rel, Role: "result", Format: str(result, "format"), abs: abs}, given); err != nil {
			return err
		}
	}

	if value, given := p.raw["log"]; given {
		name, _ := value.(string)
		if name == "" {
			return fmt.Errorf("log must be the path of one file")
		}
		rel, info, err := proofPath(dir, name)
		if err == nil && info.IsDir() {
			err = errors.New("it is a folder")
		}
		if err != nil {
			return fmt.Errorf("log %s: %w", terminalLine(name), err)
		}
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		p.read = append(p.read, namedFile{name, abs})
		if err := add(proofEntry{Path: rel, Role: "log", abs: abs}, name); err != nil {
			return err
		}
	}

	folders, err := p.files(dir, add)
	if err != nil {
		return err
	}
	// The innermost folder that is sent gives a file its role.
	depth := func(folder proofEntry) int {
		if folder.Path == "." {
			return 0
		}
		return len(folder.Path)
	}
	slices.SortStableFunc(folders, func(a, b proofEntry) int { return depth(b) - depth(a) })
	for _, folder := range folders {
		if err := p.folder(dir, folder, own); err != nil {
			return err
		}
	}
	if own[proofRunPath] {
		return fmt.Errorf("%s is the name of the run description that this command writes: give your file another name", proofRunPath)
	}
	return nil
}

// files adds each entry of files that is one file, and gives those that are
// folders.
func (p *stepProof) files(dir string, add func(proofEntry, string) error) ([]proofEntry, error) {
	value, given := p.raw["files"]
	list, ok := value.([]any)
	if given && !ok {
		return nil, fmt.Errorf("files must be an array")
	}
	var folders []proofEntry
	for i, item := range list {
		file, _ := item.(map[string]any)
		name := str(file, "path")
		if name == "" {
			return nil, fmt.Errorf("files[%d] names no path", i)
		}
		at := func(format string, args ...any) error {
			return fmt.Errorf("files[%d] %s: "+format, append([]any{i, terminalLine(name)}, args...)...)
		}
		entry := proofEntry{Role: "other"}
		for key, value := range file {
			text, isText := value.(string)
			if !isText || text == "" || strings.Contains(text, "\x00") {
				return nil, at("%s must be a nonempty text", terminalLine(key))
			}
			switch key {
			case "path":
			case "role":
				entry.Role = text
			case "test":
				entry.Test = text
			case "opens":
				entry.Opens = text
			default:
				return nil, at("unsupported field %q", key)
			}
		}
		if !slices.Contains(proofRoles, entry.Role) {
			return nil, at("unknown role %q; a role is one of %s", entry.Role, strings.Join(proofRoles, ", "))
		}
		rel, info, err := proofPath(dir, name)
		if err != nil {
			return nil, at("%w", err)
		}
		entry.Path, entry.abs = rel, filepath.Join(dir, filepath.FromSlash(rel))
		switch isFolder := strings.HasSuffix(filepath.ToSlash(name), "/"); {
		case isFolder && !info.IsDir():
			return nil, at("it is no folder, so give it without the / at the end")
		case !isFolder && info.IsDir():
			return nil, at("it is a folder: end the path in / to send every file in it")
		case isFolder:
			if slices.ContainsFunc(folders, func(f proofEntry) bool { return f.Path == rel }) {
				return nil, fmt.Errorf("%s is given twice", terminalLine(name))
			}
			folders = append(folders, entry)
		case entry.Opens != "":
			return nil, at("opens names a file in a folder, and this is one file")
		default:
			if err := add(entry, name); err != nil {
				return nil, err
			}
		}
	}
	return folders, nil
}

// folder adds every file below the folder that has no entry yet. Links, .git and
// what is no plain file are left out and named.
func (p *stepProof) folder(dir string, folder proofEntry, own map[string]bool) error {
	opens := ""
	if folder.Opens != "" {
		rel, info, err := proofPath(folder.abs, folder.Opens)
		if err != nil || info.IsDir() {
			return fmt.Errorf("files %s/: opens %s is no file in it", terminalLine(folder.Path), terminalLine(folder.Opens))
		}
		opens = path.Join(folder.Path, rel)
	}
	return filepath.WalkDir(folder.abs, func(abs string, d fs.DirEntry, err error) error {
		rel := path.Join(folder.Path, relative(folder.abs, abs))
		if err != nil {
			return fmt.Errorf("%s cannot be read: %w", terminalLine(rel), unwrapPathError(err))
		}
		if abs == folder.abs {
			return nil
		}
		switch {
		case d.Name() == ".git":
			p.leftOut(rel, "it belongs to Git")
			if d.IsDir() {
				return filepath.SkipDir
			}
		case d.IsDir():
		case d.Type()&fs.ModeSymlink != 0:
			p.leftOut(rel, "it is a link")
		case !d.Type().IsRegular():
			p.leftOut(rel, "it is no plain file")
		case own[rel]:
		case !utf8.ValidString(rel):
			return fmt.Errorf("the name of a file in %s is not UTF-8: %q", terminalLine(folder.Path)+"/", rel)
		default:
			own[rel] = true
			p.entries = append(p.entries, proofEntry{Path: rel, Role: folder.Role, Test: folder.Test, Opens: opens, abs: abs})
		}
		return nil
	})
}

func (p *stepProof) leftOut(rel, why string) {
	note := fmt.Sprintf("%s is not sent: %s", terminalLine(rel), why)
	if !slices.Contains(p.notes, note) {
		p.notes = append(p.notes, note)
	}
}

func relative(dir, abs string) string {
	rel, err := filepath.Rel(dir, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(rel)
}

// proofPath gives name, relative to dir or absolute, as a path below dir with /,
// once each part of it is there and is no link and no .git.
func proofPath(dir, name string) (string, os.FileInfo, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, err
	}
	abs := filepath.FromSlash(name)
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, abs)
	}
	rel := relative(root, abs)
	if rel == ".." || strings.HasPrefix(rel, "../") || path.IsAbs(rel) || filepath.VolumeName(filepath.FromSlash(rel)) != "" {
		return "", nil, errOutsideFolder
	}
	if !utf8.ValidString(rel) {
		return "", nil, errors.New("its name is not UTF-8")
	}
	current := root
	info, err := os.Stat(root)
	if err != nil {
		return "", nil, unwrapPathError(err)
	}
	if rel == "." {
		return rel, info, nil
	}
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		if part == ".git" {
			return "", nil, errors.New("it lies in a .git folder")
		}
		current = filepath.Join(current, part)
		info, err = os.Lstat(current)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return "", nil, errors.New("it is missing")
		case err != nil:
			return "", nil, unwrapPathError(err)
		case info.Mode()&fs.ModeSymlink != 0:
			return "", nil, errors.New("it is a link or lies behind one")
		case !info.IsDir() && (i < len(parts)-1 || !info.Mode().IsRegular()):
			return "", nil, errors.New("it is no plain file")
		}
	}
	return rel, info, nil
}

// ---------------------------------------------------------------- warnings

// publicKeyToken is a part of every .NET assembly name and no secret.
var publicKeyToken = regexp.MustCompile(`(?i)PublicKeyToken\s*=\s*\w+`)

// warnings names what looks like a secret, and what holds the path of the home
// folder, in the result files, the log and the texts of the step. It never
// repeats the text (SR-5455, 555bb92d).
func (p *stepProof) warnings() []string {
	step := "Warning: step " + terminalLine(p.step) + ": "
	const readers = " Everyone in the workspace can read what is recorded."
	var found []string
	for _, field := range []string{"note", "script", "command", "environment"} {
		if looksLikeSecret(str(p.raw, field)) {
			found = append(found, step+field+" looks like it holds a secret."+readers)
		}
	}
	for _, file := range p.read {
		secrets, homes := searchFile(file.abs)
		name := terminalLine(file.name)
		switch {
		case len(secrets) == 1:
			found = append(found, fmt.Sprintf("%s%s: line %d looks like it holds a secret.%s", step, name, secrets[0], readers))
		case len(secrets) > 1:
			found = append(found, fmt.Sprintf("%s%s: lines %s look like they hold a secret.%s", step, name, lineNumbers(secrets), readers))
		}
		if homes > 0 {
			found = append(found, fmt.Sprintf("%s%s: %s the path of your home folder.", step, name, pluralCount(homes, "line holds", "lines hold")))
		}
	}
	return found
}

func lineNumbers(lines []int) string {
	const shown = 10
	var words []string
	for _, line := range lines[:min(len(lines), shown)] {
		words = append(words, fmt.Sprint(line))
	}
	text := strings.Join(words, ", ")
	if more := len(lines) - shown; more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// searchFile gives the lines of the file that look like they hold a secret and
// the number of lines with the home folder's path. A file that cannot be read is
// named when it is packed.
func searchFile(abs string) (secrets []int, homes int) {
	file, err := os.Open(abs)
	if err != nil {
		return nil, 0
	}
	defer file.Close()
	paths := homePaths()
	reader := bufio.NewReaderSize(file, 1<<16)
	line, secretAt, homeAt := 1, 0, 0
	for {
		// A line longer than the buffer comes in parts of one line.
		part, err := reader.ReadSlice('\n')
		// Without zero bytes, UTF-16 text of plain letters reads as such.
		text := string(bytes.ReplaceAll(part, []byte{0}, nil))
		if secretAt != line && looksLikeSecret(publicKeyToken.ReplaceAllString(text, "")) {
			secretAt = line
			secrets = append(secrets, line)
		}
		if homeAt != line && slices.ContainsFunc(paths, func(home string) bool { return strings.Contains(text, home) }) {
			homeAt = line
			homes++
		}
		switch {
		case err == nil:
			line++
		case !errors.Is(err, bufio.ErrBufferFull):
			return secrets, homes
		}
	}
}

// proofHome is the person's home folder; a variable so a test can name one.
var proofHome = os.UserHomeDir

// homePaths gives the home folder as tools write it: as it is, with /, and with
// the \ of a JSON text.
func homePaths() []string {
	home, err := proofHome()
	if err != nil || len(filepath.Clean(home)) < 4 {
		return nil
	}
	home = filepath.Clean(home)
	return []string{home, filepath.ToSlash(home), strings.ReplaceAll(home, `\`, `\\`)}
}

// ---------------------------------------------------------------- packing

// proofLimits are the server's limits of one step's files.
type proofLimits struct {
	Request  int64 `json:"request_bytes"`
	File     int64 `json:"file_bytes"`
	Unpacked int64 `json:"unpacked_bytes"`
	Files    int   `json:"files"`
}

// pack checks the files against the limits and writes them into one zip,
// hashing each as it is read, so that zip, list and digest say the same.
func (p *stepProof) pack(limits proofLimits, commit string) error {
	p.entries = append(p.entries, proofEntry{Path: proofRunPath, Role: "run", content: p.runDescription(commit)})
	if len(p.entries) > limits.Files {
		return fmt.Errorf("it sends %d files with the run description, and a step may send %d files", len(p.entries), limits.Files)
	}
	var total int64
	for _, e := range p.entries {
		size := int64(len(e.content))
		if e.abs != "" {
			info, err := os.Lstat(e.abs)
			if err != nil {
				return fmt.Errorf("%s cannot be read: %w", terminalLine(e.Path), unwrapPathError(err))
			}
			size = info.Size()
		}
		if err := limits.file(e.Path, size); err != nil {
			return err
		}
		total += size
	}
	if total > limits.Unpacked {
		return fmt.Errorf("its files take %s together, and a step may send %s", byteCount(total), byteCount(limits.Unpacked))
	}

	file, err := os.CreateTemp("", "modernpath-proof-*.zip")
	if err != nil {
		return fmt.Errorf("the zip of its files cannot be made: %w", err)
	}
	p.zip = &packedZip{file: file}
	archive := zip.NewWriter(file)
	for i := range p.entries {
		if err := p.entries[i].into(archive, limits); err != nil {
			return err
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("the zip of its files cannot be made: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("the zip of its files cannot be made: %w", err)
	}
	p.zip.size = info.Size()
	p.digest = proofDigest(p.entries)
	form, err := p.form()
	if err != nil {
		return err
	}
	if size := form.size(); size > limits.Request {
		return fmt.Errorf("its upload takes %s, and one upload may take %s", byteCount(size), byteCount(limits.Request))
	}
	return nil
}

func (l proofLimits) file(name string, size int64) error {
	if size > l.File {
		return fmt.Errorf("%s has %s, and a file may have %s", terminalLine(name), byteCount(size), byteCount(l.File))
	}
	return nil
}

func (e *proofEntry) into(archive *zip.Writer, limits proofLimits) error {
	var source io.Reader = bytes.NewReader(e.content)
	if e.abs != "" {
		file, err := os.Open(e.abs)
		if err != nil {
			return fmt.Errorf("%s cannot be read: %w", terminalLine(e.Path), unwrapPathError(err))
		}
		defer file.Close()
		source = file
	}
	out, err := archive.Create(e.Path)
	if err != nil {
		return fmt.Errorf("the zip of its files cannot be made: %w", err)
	}
	sum := sha256.New()
	// A file that still grows is stopped at one byte over the limit.
	e.Size, err = io.Copy(io.MultiWriter(out, sum), io.LimitReader(source, limits.File+1))
	if err != nil {
		return fmt.Errorf("%s cannot be read: %w", terminalLine(e.Path), unwrapPathError(err))
	}
	e.SHA256 = hex.EncodeToString(sum.Sum(nil))
	return limits.file(e.Path, e.Size)
}

// runDescription says how the step ran. It holds no time, so that the same run
// gives the same digest.
func (p *stepProof) runDescription(commit string) []byte {
	run := map[string]any{"step": p.step, "commit": commit}
	for _, key := range []string{"tool", "script", "command", "environment", "note"} {
		if value, given := p.raw[key]; given {
			run[key] = value
		}
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(run)
	return out.Bytes()
}

func (p *stepProof) form() (multipartForm, error) {
	list, err := json.Marshal(p.entries)
	if err != nil {
		return multipartForm{}, err
	}
	return sourceSend{form: [][2]string{{"entries", string(list)}}, sizes: uploadSizes{zip: p.zip}, fileName: "proof.zip"}.multipartForm()
}

func (p *stepProof) close() {
	if p.zip != nil {
		p.zip.Close()
		p.zip = nil
	}
}

// summary is what record prints for the step.
func (p *stepProof) summary() string {
	var bytes int64
	outputs := 0
	for _, e := range p.entries {
		bytes += e.Size
		if !slices.Contains(proofNoOutput, e.Role) {
			outputs++
		}
	}
	return proofFileCount(len(p.entries), outputs, bytes)
}

func proofFileCount(files, outputs int, bytes int64) string {
	output := pluralCount(outputs, "output file", "output files")
	if outputs == 0 {
		output = "no output file"
	}
	return fmt.Sprintf("Files: %d (%s), %s", files, output, byteCount(bytes))
}

// ---------------------------------------------------------------- sending

// sendProof sends the pack of one step and gives its id. The server's answer
// names the digest it computed; another one would never be claimed.
func (e *cliEnv) sendProof(releaseID int, p *stepProof) (string, error) {
	form, err := p.form()
	if err != nil {
		return "", err
	}
	route := fmt.Sprintf("/api/compliance/releases/%d/modernization/proof-packs?system_id=%d", releaseID, e.SystemID)
	client := &authenticatedClient{client: &http.Client{Timeout: proofTransferTimeout}, token: e.token, baseURL: e.APIURL}
	status, body, err := retryRateLimited(http.MethodPost, route, func() (int, map[string]any, error) {
		resp, err := client.PostLength(e.APIURL+route, form.contentType, form.body, form.size())
		if err != nil {
			return 0, nil, err
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return resp.StatusCode, nil, err
		}
		return resp.StatusCode, answerBody(raw), rateLimitError(resp, raw)
	})
	const stopped = " Nothing was recorded; run the command again."
	if err != nil {
		return "", fmt.Errorf("the files of the step %s were not sent: %w.%s", terminalLine(p.step), err, stopped)
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("%w%s", serverRefusal("the files of the step "+terminalLine(p.step)+" are refused", status, body), stopped)
	}
	data, _ := body["data"].(map[string]any)
	id := str(data, "id")
	if id == "" || str(data, "digest") != p.digest {
		return "", fmt.Errorf("the server stored other files than those of the step %s.%s", terminalLine(p.step), stopped)
	}
	return id, nil
}

func answerBody(raw []byte) map[string]any {
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil || body == nil {
		text := strings.TrimSpace(string(raw))
		if text == "" {
			text = "no body"
		}
		return map[string]any{"error": map[string]any{"reason": text}}
	}
	return body
}

// proofLimitsOf reads whether the server takes proof files, and its limits; nil
// for a server of an earlier release. A question that failed is no such answer:
// the record would lose its files.
func (e *cliEnv) proofLimitsOf() (*proofLimits, error) {
	caps, err := readUploadCapabilities(&authenticatedClient{client: &http.Client{Timeout: 30 * time.Second}, token: e.token, baseURL: e.APIURL})
	if err != nil {
		return nil, err
	}
	if caps.unread != nil {
		return nil, fmt.Errorf("the server did not say whether it takes proof files (%w). Nothing was recorded. Run the same command again", caps.unread)
	}
	return caps.proof, nil
}

// recordProof sends the record of payload with the files of its steps, by post,
// which sends one body: first a dry run with the digests, so that a refused
// record and one that is stored already send no file, then the packs, then the
// record that claims them. With dryRun it stops after the first.
func (e *cliEnv) recordProof(releaseID int, payload map[string]any, proofs []*stepProof, dryRun bool, post func(map[string]any) (int, map[string]any, error)) (int, map[string]any, error) {
	steps, _ := payload["steps"].([]any)
	for i, p := range proofs {
		steps[i].(map[string]any)["pack"] = map[string]any{"digest": p.digest}
	}
	payload["dry_run"] = true
	status, body, err := post(payload)
	if err != nil || status < 200 || status >= 300 || dryRun {
		return status, body, err
	}
	delete(payload, "dry_run")
	data, _ := body["data"].(map[string]any)
	if already, _ := data["already_recorded"].(bool); already {
		// Still sent: a record that is there can get its comparison with the
		// baseline repaired. Only one that went away meanwhile needs its files.
		status, body, err = post(payload)
		if err != nil || str(body, "error") != "proof_pack_missing" {
			return status, body, err
		}
	}
	for i, p := range proofs {
		id, err := e.sendProof(releaseID, p)
		if err != nil {
			return 0, nil, err
		}
		steps[i].(map[string]any)["pack"] = map[string]any{"digest": p.digest, "id": id}
	}
	return post(payload)
}
