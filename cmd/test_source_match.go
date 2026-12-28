package cmd

import (
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Epic 427: epics build record matches test results to the TestCases of the
// Epic's plan. The first rule that gives a TestCase wins: a test_case_id
// trait or property, a TestCase UUID in the test name, a TestCase UUID on the
// line above a test declaration at HEAD, the build handoff's tests list.

var fullUUIDPattern = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// fullUUIDs returns the lower-case full UUIDs in text. A UUID inside a longer
// run of hex digits and dashes is not a full UUID, and a shorter prefix never
// matches.
func fullUUIDs(text string) []string {
	var ids []string
	for _, at := range fullUUIDPattern.FindAllStringIndex(text, -1) {
		if at[0] > 0 && isUUIDRune(text[at[0]-1]) || at[1] < len(text) && isUUIDRune(text[at[1]]) {
			continue
		}
		ids = append(ids, strings.ToLower(text[at[0]:at[1]]))
	}
	return ids
}

func isUUIDRune(c byte) bool {
	return c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// headRepo reads files of the checkout's HEAD commit.
type headRepo struct {
	root, head string
	tracked    map[string]bool
	contents   map[string][]string
	// declaredUnits caches unitDeclaredAtHead.
	declaredUnits map[string]bool
}

func newHeadRepo(root, head string) (*headRepo, error) {
	out, err := exec.Command("git", "-C", root, "ls-tree", "-r", "-z", "--name-only", "--full-tree", head).Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s failed: %v", head, err)
	}
	repo := &headRepo{root: root, head: head, tracked: map[string]bool{}, contents: map[string][]string{}, declaredUnits: map[string]bool{}}
	for _, name := range strings.Split(string(out), "\x00") {
		if name != "" {
			repo.tracked[name] = true
		}
	}
	return repo, nil
}

func (r *headRepo) lines(file string) []string {
	if lines, ok := r.contents[file]; ok {
		return lines
	}
	out, err := exec.Command("git", "-C", r.root, "show", r.head+":"+file).Output()
	var lines []string
	if err == nil {
		lines = strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	}
	r.contents[file] = lines
	return lines
}

func (r *headRepo) text(file string) string { return strings.Join(r.lines(file), "\n") }

// testDeclaration is a test declared on the line below a TestCase UUID.
type testDeclaration struct {
	testCase, file, name string
	line                 int
}

// scanTestCaseLines finds every line at HEAD that carries one of ids: the
// files that carry each id, and the test each such line declares.
func (r *headRepo) scanTestCaseLines(ids []string) (map[string][]string, []testDeclaration, error) {
	carriers := map[string][]string{}
	if len(ids) == 0 {
		return carriers, nil, nil
	}
	args := []string{"-C", r.root, "grep", "-I", "-n", "-z", "-i", "-F"}
	for _, id := range ids {
		args = append(args, "-e", id)
	}
	args = append(args, r.head, "--")
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
			return nil, nil, fmt.Errorf("git grep for TestCase UUIDs failed: %v", err)
		}
	}
	wanted := map[string]bool{}
	for _, id := range ids {
		wanted[strings.ToLower(id)] = true
	}
	seen := map[string]bool{}
	var declarations []testDeclaration
	for _, record := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(record, "\x00", 3)
		if len(parts) != 3 {
			continue
		}
		file := strings.TrimPrefix(parts[0], r.head+":")
		lineNo, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}
		for _, id := range fullUUIDs(parts[2]) {
			if !wanted[id] {
				continue
			}
			if !seen[id+"\x00"+file] {
				seen[id+"\x00"+file] = true
				carriers[id] = append(carriers[id], file)
			}
			if name, at, ok := declarationBelow(r.lines(file), lineNo-1); ok {
				declarations = append(declarations, testDeclaration{testCase: id, file: file, name: name, line: at + 1})
			}
		}
	}
	for id := range carriers {
		sort.Strings(carriers[id])
	}
	return carriers, declarations, nil
}

var (
	goTestDeclaration     = regexp.MustCompile(`^func\s+(Test\w*)\s*\(`)
	exunitTestDeclaration = regexp.MustCompile(`^test\s+"((?:[^"\\]|\\.)*)"`)
	jsTestDeclaration     = regexp.MustCompile(`^(?:it|test)\(\s*"((?:[^"\\]|\\.)*)"`)
	csharpMethod          = regexp.MustCompile(`^(?:[\w<>\[\],.?]+\s+)+(\w+)\s*(?:<[^>]*>)?\s*\(`)
	csharpTestAttribute   = regexp.MustCompile(`(?:^\[|,)\s*(?:[\w.]*\.)?(?:Fact|Theory|TestMethod|Test)(?:Attribute)?\s*(?:\(|\]|,)`)
	exunitTagLine         = regexp.MustCompile(`^@(?:tag|describetag)\b`)
)

func isAttributeLine(line string) bool {
	return strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]")
}

func isCommentLine(line string) bool {
	for _, prefix := range []string{"//", "#", "/*", "*"} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// declarationBelow is the test declared on the first line below lines[at]
// that is not blank, a comment, a C# attribute or an ExUnit @tag or
// @describetag line, and that line's index. Anything else there, such as a
// describe block, declares no test.
func declarationBelow(lines []string, at int) (string, int, bool) {
	if at < 0 || at >= len(lines) {
		return "", 0, false
	}
	testAttribute := false
	// Attributes directly above the UUID line belong to the same method.
	for j := at; j >= 0; j-- {
		line := strings.TrimSpace(lines[j])
		if isAttributeLine(line) {
			testAttribute = testAttribute || csharpTestAttribute.MatchString(line)
			continue
		}
		if j == at || isCommentLine(line) {
			continue
		}
		break
	}
	inBlock := false
	if open := strings.LastIndex(lines[at], "/*"); open >= 0 && !strings.Contains(lines[at][open+2:], "*/") {
		inBlock = true
	}
	for j := at + 1; j < len(lines); j++ {
		line := strings.TrimSpace(lines[j])
		if inBlock {
			inBlock = !strings.Contains(line, "*/")
			continue
		}
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "/*"):
			inBlock = !strings.Contains(line[2:], "*/")
			continue
		case isCommentLine(line):
			continue
		case isAttributeLine(line):
			testAttribute = testAttribute || csharpTestAttribute.MatchString(line)
			continue
		case exunitTagLine.MatchString(line):
			continue
		}
		for _, form := range []*regexp.Regexp{goTestDeclaration, exunitTestDeclaration, jsTestDeclaration} {
			if m := form.FindStringSubmatch(line); m != nil {
				return m[1], j, true
			}
		}
		if testAttribute {
			if m := csharpMethod.FindStringSubmatch(line); m != nil {
				return m[1], j, true
			}
		}
		return "", 0, false
	}
	return "", 0, false
}

// resultNamesDeclaration: the normalized result name equals the declared
// name or ends with a space or " > " followed by it.
func resultNamesDeclaration(normalized, declared string) bool {
	return normalized == declared || strings.HasSuffix(normalized, " "+declared) || strings.HasSuffix(normalized, " > "+declared)
}

// declarationName is the name under which result names the declaration, and
// whether it does. A TRX result that carries a method name names it only when
// that name equals the declared name, whatever its testName says: an xUnit
// DisplayName is free text (Epic 428). Any other result keeps the name rule.
func declarationName(result testResult, declared string) (string, bool) {
	if result.Format == "trx" && result.Method != "" {
		return result.Method, result.Method == declared
	}
	return result.Normalized, resultNamesDeclaration(result.Normalized, declared)
}

var (
	goModuleLine = regexp.MustCompile(`(?m)^\s*module\s+"?([^\s"]+)"?`)
	csNamespace  = regexp.MustCompile(`(?m)^\s*namespace\s+([\w.]+)`)
	csType       = regexp.MustCompile(`\b(?:class|struct|interface|record(?:\s+(?:class|struct))?)\s+(\w+)`)
	genericArity = regexp.MustCompile("`\\d+")
	elixirModule = regexp.MustCompile(`(?m)^\s*defmodule\s+([\w.]+)`)
	classDecl    = regexp.MustCompile(`\bclass\s+(\w+)`)
	packageDecl  = regexp.MustCompile(`(?m)^\s*(?:package|namespace)\s+([\w.]+)`)
)

// goImportPath is the import path of file's directory under the module
// path of the go.mod above it at HEAD.
func (r *headRepo) goImportPath(file string) (string, bool) {
	dir := path.Dir(file)
	for d := dir; ; d = path.Dir(d) {
		mod := path.Join(d, "go.mod")
		if r.tracked[mod] {
			m := goModuleLine.FindStringSubmatch(r.text(mod))
			if m == nil {
				return "", false
			}
			rel := ""
			if d != "." && dir != d {
				rel = strings.TrimPrefix(dir, d+"/")
			} else if d == "." && dir != "." {
				rel = dir
			}
			if rel == "" {
				return m[1], true
			}
			return m[1] + "/" + rel, true
		}
		if d == "." || d == "/" {
			return "", false
		}
	}
}

func submatches(pattern *regexp.Regexp, text string) []string {
	var out []string
	for _, m := range pattern.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

// declaresDotNetType: className's namespace and type, without generic arity
// and with the last nested type, is a type declared in file.
func (r *headRepo) declaresDotNetType(file, className string) bool {
	if className == "" {
		return false
	}
	className = genericArity.ReplaceAllString(className, "")
	outer, typeName := className, ""
	if nested := strings.Split(className, "+"); len(nested) > 1 {
		outer, typeName = nested[0], nested[len(nested)-1]
	}
	namespace := ""
	if i := strings.LastIndex(outer, "."); i >= 0 {
		namespace = outer[:i]
		if typeName == "" {
			typeName = outer[i+1:]
		}
	} else if typeName == "" {
		typeName = outer
	}
	text := r.text(file)
	namespaces := submatches(csNamespace, text)
	if namespace == "" && len(namespaces) > 0 || namespace != "" && !contains(namespaces, namespace) {
		return false
	}
	return contains(submatches(csType, text), typeName)
}

// declaresModule: name, without an Elixir. prefix, is a module or class
// declared in file.
func (r *headRepo) declaresModule(file, name string) bool {
	name = strings.TrimPrefix(name, "Elixir.")
	if name == "" {
		return false
	}
	text := r.text(file)
	if contains(submatches(elixirModule, text), name) {
		return true
	}
	prefix, last := "", name
	if i := strings.LastIndex(name, "."); i >= 0 {
		prefix, last = name[:i], name[i+1:]
	}
	if !contains(submatches(classDecl, text), last) {
		return false
	}
	return prefix == "" || contains(submatches(packageDecl, text), prefix)
}

// joinResultPath is p, a path a result file names, joined to the result
// entry's root and made repository-relative.
func (r *headRepo) joinResultPath(root, p string) string {
	p = filepath.ToSlash(p)
	if path.IsAbs(p) || filepath.IsAbs(p) {
		if rel, err := filepath.Rel(r.root, filepath.FromSlash(p)); err == nil {
			return filepath.ToSlash(rel)
		}
		return p
	}
	return path.Clean(path.Join(root, p))
}

// resultFromFile: the result comes from the declaring file's own unit.
func (r *headRepo) resultFromFile(result testResult, file string) bool {
	switch result.Format {
	case "go-test-json":
		importPath, ok := r.goImportPath(file)
		return ok && result.Unit == importPath
	case "trx":
		return r.declaresDotNetType(file, result.Unit)
	case "junit":
		if result.UnitFile != "" && r.joinResultPath(result.Root, result.UnitFile) == file {
			return true
		}
		if result.Unit != "" && r.joinResultPath(result.Root, result.Unit) == file {
			return true
		}
		return r.declaresModule(file, result.Unit)
	}
	return false
}

// sameNamedTests returns the lines of file, other than line, that declare a
// test that could have given result as well as the test name declared at line:
// one of the same name or, in ExUnit and JavaScript, of a longer name with the
// same ending. Of C# methods only those of another type count, since overloads
// share one result name, and none when the result's type is the declared one's.
func (r *headRepo) sameNamedTests(result testResult, file, name string, line int) []int {
	lines := r.lines(file)
	if line < 1 || line > len(lines) {
		return nil
	}
	quoted := regexp.QuoteMeta(name)
	at := strings.TrimSpace(lines[line-1])
	var form *regexp.Regexp
	csharp := false
	switch {
	case goTestDeclaration.MatchString(at):
		return nil // A Go package has one test of a name.
	case exunitTestDeclaration.MatchString(at):
		form = regexp.MustCompile(`^(?:test|property)\s+"((?:[^"]* )?` + quoted + `)"`)
	case jsTestDeclaration.MatchString(at):
		form = regexp.MustCompile(`^(?:it|test)(?:\.\w+)*\(\s*["'` + "`" + `]((?:[^"'` + "`" + `]* )?` + quoted + `)["'` + "`" + `]`)
	default:
		csharp = true
		form = regexp.MustCompile(`^(?:[\w<>\[\],.?]+\s+)+` + quoted + `\s*(?:<[^>]*>)?\s*\(`)
	}
	typeAbove := func(at int) string {
		for ; at >= 0; at-- {
			text := strings.TrimSpace(lines[at])
			if m := csType.FindStringSubmatch(text); m != nil && !isCommentLine(text) {
				return m[1]
			}
		}
		return ""
	}
	resultType := genericArity.ReplaceAllString(result.Unit, "")
	resultType = resultType[strings.LastIndexAny(resultType, ".+")+1:]
	if csharp && resultType == typeAbove(line-1) {
		return nil
	}
	var found []int
	for i, raw := range lines {
		if i == line-1 {
			continue
		}
		m := form.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil || !csharp && !resultNamesDeclaration(result.Normalized, m[1]) {
			continue
		}
		if csharp {
			attribute := false
			for j := i - 1; j >= 0; j-- {
				above := strings.TrimSpace(lines[j])
				if !isAttributeLine(above) && !isCommentLine(above) {
					break
				}
				attribute = attribute || csharpTestAttribute.MatchString(above)
			}
			if !attribute || typeAbove(i) == typeAbove(line-1) {
				continue
			}
		}
		found = append(found, i+1)
	}
	return found
}

// resultOrigin says whether a result comes from a file: it does, it comes
// from another one, or the result file does not tell.
type resultOrigin int

const (
	originUnknown resultOrigin = iota
	originFile
	originElsewhere
)

// origin is the resultOrigin of result for file, a tests entry's file.
func (r *headRepo) origin(result testResult, file string) resultOrigin {
	if file == "" {
		return originUnknown
	}
	if r.resultFromFile(result, file) {
		return originFile
	}
	if outer, _, nested := strings.Cut(result.Unit, "$"); nested && result.Format == "junit" && outer != "" {
		// A Java nested class is in its outer class's file.
		result.Unit = outer
		return r.origin(result, file)
	}
	switch result.Format {
	case "go-test-json":
		if _, ok := r.goImportPath(file); ok {
			return originElsewhere
		}
	case "trx":
		if r.unitDeclaredAtHead(result) {
			return originElsewhere
		}
	case "junit":
		for _, p := range []string{result.UnitFile, result.Unit} {
			if p != "" && r.tracked[r.joinResultPath(result.Root, p)] {
				return originElsewhere
			}
		}
		if module := r.pythonModuleFile(result); module != "" {
			if module == file {
				return originFile
			}
			return originElsewhere
		}
		// A bare name can be a describe block's; only a qualified one is
		// taken for a module or class.
		if strings.Contains(result.Unit, ".") && !strings.ContainsAny(result.Unit, "/\\ ") && r.unitDeclaredAtHead(result) {
			return originElsewhere
		}
	}
	return originUnknown
}

// pythonModuleFile is the tracked .py file that a pytest classname, a dotted
// module path with an optional class after it, names; empty when none.
func (r *headRepo) pythonModuleFile(result testResult) string {
	if result.Unit == "" || strings.ContainsAny(result.Unit, "/\\ ") {
		return ""
	}
	segments := strings.Split(result.Unit, ".")
	for n := len(segments); n > 0; n-- {
		if p := r.joinResultPath(result.Root, path.Join(segments[:n]...)+".py"); r.tracked[p] {
			return p
		}
	}
	return ""
}

// unitDeclaredAtHead: some file at HEAD declares the module, class or type a
// result names as its unit.
func (r *headRepo) unitDeclaredAtHead(result testResult) bool {
	key := result.Format + "\x00" + result.Unit
	if declared, ok := r.declaredUnits[key]; ok {
		return declared
	}
	declares := r.declaresModule
	if result.Format == "trx" {
		declares = r.declaresDotNetType
	}
	segments := strings.FieldsFunc(genericArity.ReplaceAllString(result.Unit, ""), func(c rune) bool { return c == '.' || c == '+' })
	declared := false
	if len(segments) > 0 {
		// Exit code 1 is no match; any other failure leaves the unit unknown.
		out, _ := exec.Command("git", "-C", r.root, "grep", "-I", "-l", "-z", "-w", "-F", "-e", segments[len(segments)-1], r.head, "--").Output()
		for _, name := range strings.Split(string(out), "\x00") {
			if file := strings.TrimPrefix(name, r.head+":"); file != "" && declares(file, result.Unit) {
				declared = true
				break
			}
		}
	}
	r.declaredUnits[key] = declared
	return declared
}

// testsOfName counts the tests of file that a tests entry's name can stand
// for, as far as the common forms show: 0 when none is recognized. A name
// that carries its type or suite needs no count.
func (r *headRepo) testsOfName(file, name string) int {
	leaf := name
	if i := strings.IndexAny(leaf, "(["); i > 0 {
		leaf = leaf[:i]
	}
	if file == "" || leaf == "" || strings.Contains(name, " > ") {
		return 0
	}
	quoted := regexp.QuoteMeta(leaf)
	python := regexp.MustCompile(`^(?:async\s+)?def\s+` + quoted + `\s*\(`)
	js := regexp.MustCompile(`^(?:it|test)(?:\.\w+)*\(\s*["'` + "`" + `]` + regexp.QuoteMeta(name) + `["'` + "`" + `]`)
	method := regexp.MustCompile(`^((?:@\w+(?:\([^)]*\))?\s+)*)(?:[\w<>\[\],.?]+\s+)+` + quoted + `\s*\(`)
	lines := r.lines(file)
	count := 0
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if python.MatchString(line) || js.MatchString(line) {
			count++
			continue
		}
		m := method.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		marked := testAnnotation.MatchString(m[1])
		for j := i - 1; j >= 0 && !marked; j-- {
			above := strings.TrimSpace(lines[j])
			if !strings.HasPrefix(above, "@") && !isAttributeLine(above) && !isCommentLine(above) {
				break
			}
			marked = testAnnotation.MatchString(above) || csharpTestAttribute.MatchString(above)
		}
		if marked {
			count++
		}
	}
	return count
}

var testAnnotation = regexp.MustCompile(`@(?:\w+\.)*(?:Test|ParameterizedTest|RepeatedTest)\b`)

func resultUnitKey(result testResult) string {
	if result.UnitFile != "" {
		return result.Unit + " (file " + result.UnitFile + ")"
	}
	return result.Unit
}

// handoffTestEntry is the build handoff's tests list entry.
type handoffTestEntry struct {
	TestCaseID    string   `json:"test_case_id"`
	RepositoryKey string   `json:"repository_key,omitempty"`
	File          string   `json:"file"`
	Names         []string `json:"names"`
}

// resultMatch is the TestCases each result matched and the files whose
// declarations the source rule matched, per TestCase.
type resultMatch struct {
	testCases     [][]string
	declaredFiles map[string][]string
	// nameOnly are matches by the tests list that the result file does not
	// confirm; refused are those it contradicts or leaves ambiguous: every one
	// of a TestCase in withheld, else only results other than a pass.
	nameOnly, refused []listMatch
	withheld          map[string]bool
}

// listMatch is one result a tests entry names.
type listMatch struct {
	result           int
	testCase, reason string
}

// matchResults gives each result its TestCases. A result proves only the test
// it comes from (Tooling 1878): one that several tests of different TestCases
// could have given is refused, and the tests list gives a result only to the
// TestCase whose file it comes from. The tests list covers the results that
// nothing else matched, and those the source rule matched only to further
// TestCases: a UUID comment of a further TestCase must not take a result from
// the TestCase the handoff names for it. An unused TestCase, of which nothing
// is sent, still marks its results as matched, but its comment refuses nothing.
func matchResults(repo *headRepo, results []testResult, declarations []testDeclaration, tests []handoffTestEntry, further map[string]bool, unused func(string) bool) (resultMatch, error) {
	match := resultMatch{testCases: make([][]string, len(results)), declaredFiles: map[string][]string{}, withheld: map[string]bool{}}
	for i, result := range results {
		if ids := fullUUIDs(result.TestCaseID); len(ids) > 0 {
			match.testCases[i] = []string{ids[0]}
		} else if ids := fullUUIDs(result.Name); len(ids) > 0 {
			match.testCases[i] = []string{ids[0]}
		}
	}
	early := make([]bool, len(results))
	for i := range results {
		early[i] = match.testCases[i] != nil
	}
	type place struct {
		file string
		line int
	}
	declaredAt := map[place][]string{}
	for _, declaration := range declarations {
		at := place{declaration.file, declaration.line}
		declaredAt[at] = append(declaredAt[at], declaration.testCase)
	}
	ambiguous := func(result testResult, one, other testDeclaration) error {
		otherCase := "a test without a TestCase of this build"
		if other.testCase != "" {
			otherCase = "TestCase " + other.testCase
		}
		return fmt.Errorf("TestCase %s: the result %q in %s can come from the test %q declared at %s:%d or from the one at %s:%d (%s); put the TestCase UUID in the test name or a test_case_id trait; nothing was sent",
			one.testCase, result.Name, resultUnitKey(result), one.name, one.file, one.line, other.file, other.line, otherCase)
	}
	matchedBy := map[int][]testDeclaration{}
	for _, declaration := range declarations {
		var matched []int
		units := map[string][]string{}
		var unitOrder []string
		for i, result := range results {
			if early[i] {
				continue
			}
			name, names := declarationName(result, declaration.name)
			if !names || !repo.resultFromFile(result, declaration.file) {
				continue
			}
			matched = append(matched, i)
			key := resultUnitKey(result)
			if _, ok := units[key]; !ok {
				unitOrder = append(unitOrder, key)
			}
			if !contains(units[key], name) {
				units[key] = append(units[key], name)
			}
		}
		if len(matched) == 0 {
			continue
		}
		if !unused(declaration.testCase) && (len(unitOrder) > 1 || len(units[unitOrder[0]]) > 1) {
			var named []string
			for _, unit := range unitOrder {
				for _, name := range units[unit] {
					named = append(named, fmt.Sprintf("%q in %s", name, unit))
				}
			}
			return resultMatch{}, fmt.Errorf("TestCase %s: the test %q declared at %s:%d matches more than one result unit or name: %s; put the TestCase UUID in the test name or a test_case_id trait; nothing was sent",
				declaration.testCase, declaration.name, declaration.file, declaration.line, strings.Join(named, ", "))
		}
		if !unused(declaration.testCase) {
			for _, i := range matched {
				for _, line := range repo.sameNamedTests(results[i], declaration.file, declaration.name, declaration.line) {
					others := declaredAt[place{declaration.file, line}]
					if contains(others, declaration.testCase) {
						continue
					}
					other := testDeclaration{file: declaration.file, line: line}
					if len(others) > 0 {
						other.testCase = others[0]
					}
					return resultMatch{}, ambiguous(results[i], declaration, other)
				}
			}
		}
		for _, i := range matched {
			for _, other := range matchedBy[i] {
				samePlace := other.file == declaration.file && other.line == declaration.line
				// Nothing of an unused one is sent, and the other's own
				// file was searched above.
				oneUnused := unused(other.testCase) || unused(declaration.testCase)
				if !samePlace && !oneUnused && other.testCase != declaration.testCase {
					return resultMatch{}, ambiguous(results[i], other, declaration)
				}
			}
			matchedBy[i] = append(matchedBy[i], declaration)
			if !contains(match.testCases[i], declaration.testCase) {
				match.testCases[i] = append(match.testCases[i], declaration.testCase)
			}
		}
		if !contains(match.declaredFiles[declaration.testCase], declaration.file) {
			match.declaredFiles[declaration.testCase] = append(match.declaredFiles[declaration.testCase], declaration.file)
		}
	}
	matchTestsList(repo, results, tests, further, early, &match)
	return match, nil
}

// matchTestsList applies the tests list. A pass needs proof: it is given only
// when the result comes from the entry's file and every test of that name in
// the file has a result. When the result file does not tell the file, the name
// decides if no other test can claim it. A result other than a pass that may
// be the TestCase's own still counts against it. withheld names the TestCases
// for which a listed name has results and none counted: their other results
// make no pass.
func matchTestsList(repo *headRepo, results []testResult, tests []handoffTestEntry, further map[string]bool, early []bool, match *resultMatch) {
	sourceMatched := make([]bool, len(results))
	settled := make([]bool, len(results))
	for i := range results {
		sourceMatched[i], settled[i] = match.testCases[i] != nil, early[i]
		for _, tc := range match.testCases[i] {
			settled[i] = settled[i] || !further[tc]
		}
	}
	file := func(entry handoffTestEntry) string {
		if entry.File == "" {
			return ""
		}
		return repoPath(entry.File)
	}
	type listed struct{ testCase, name string }
	counted := map[listed]bool{}
	var refused []listMatch
	for _, entry := range tests {
		id := strings.ToLower(entry.TestCaseID)
		for n, name := range entry.Names {
			if contains(entry.Names[:n], name) {
				continue
			}
			count := func(i int) {
				counted[listed{id, name}] = true
				if !contains(match.testCases[i], id) {
					match.testCases[i] = append(match.testCases[i], id)
				}
			}
			refuse := func(i int, reason string) {
				refused = append(refused, listMatch{result: i, testCase: id, reason: fmt.Sprintf("the tests list names it for %s, but %s", orDash(entry.File), reason)})
			}
			var confirmed, unknown []int
			for i, result := range results {
				if result.Name != name {
					continue
				}
				if contains(match.testCases[i], id) {
					counted[listed{id, name}] = true // By its UUID, comment or another entry.
					continue
				}
				if settled[i] {
					// Another TestCase's test: its failure still counts here.
					if result.Outcome != "pass" && repo.origin(result, file(entry)) == originFile {
						count(i)
					}
					continue
				}
				switch repo.origin(result, file(entry)) {
				case originFile:
					confirmed = append(confirmed, i)
				case originElsewhere:
					refuse(i, "it comes from "+resultUnitKey(result)+"; name the file of that package, type or module if the test runs there")
				default:
					unknown = append(unknown, i)
				}
			}
			own := confirmed
			if len(own) == 0 {
				own = unknown
			}
			if len(own) == 0 {
				continue
			}
			units := map[string]bool{}
			// ran is how many tests of the name the results cover: per unit,
			// the most that one result file reports.
			ran, perUnit, perFile := 0, map[string]int{}, map[string]int{}
			for _, i := range own {
				unit := resultUnitKey(results[i])
				units[unit] = true
				perFile[unit+"\x00"+results[i].File]++
				if n := perFile[unit+"\x00"+results[i].File]; n > perUnit[unit] {
					perUnit[unit] = n
					ran++
				}
			}
			if len(confirmed) > 0 {
				for _, i := range unknown {
					if results[i].Outcome != "pass" && !(sourceMatched[i] && further[id]) {
						count(i)
					}
				}
			}
			declared := repo.testsOfName(file(entry), name)
			for _, i := range own {
				reason := ""
				if ran < declared {
					reason = fmt.Sprintf("%d tests in that file have this name and the results cover %d", declared, ran)
				} else if len(confirmed) == 0 {
					claimed := sourceMatched[i] && further[id] || len(units) > max(declared, 1)
					for _, other := range tests {
						claimed = claimed || strings.ToLower(other.TestCaseID) != id && file(other) != file(entry) &&
							contains(other.Names, name) && repo.origin(results[i], file(other)) != originElsewhere
					}
					if claimed {
						reason = "the result file does not say which file it comes from and another test can have that name"
					}
				}
				mayBeOwn := !(sourceMatched[i] && further[id] && len(confirmed) == 0)
				if reason != "" && (results[i].Outcome == "pass" || !mayBeOwn) {
					refuse(i, reason+"; put the TestCase UUID in the test name or a test_case_id trait")
					continue
				}
				count(i)
				if len(confirmed) == 0 {
					match.nameOnly = append(match.nameOnly, listMatch{result: i, testCase: id})
				}
			}
		}
	}
	for _, r := range refused {
		isCounted := counted[listed{r.testCase, results[r.result].Name}]
		if !isCounted {
			match.withheld[r.testCase] = true
		}
		if !isCounted || results[r.result].Outcome != "pass" {
			match.refused = append(match.refused, r)
		}
	}
}

// outcomeRank orders outcomes: several results of one TestCase give the
// first present of error, fail, inconclusive, skip and pass.
var outcomeRank = map[string]int{"error": 5, "fail": 4, "inconclusive": 3, "skip": 2, "pass": 1}

func worseOutcome(current, next string) string {
	if outcomeRank[next] > outcomeRank[current] {
		return next
	}
	return current
}
