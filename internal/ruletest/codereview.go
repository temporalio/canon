package ruletest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// codereviewExpectation is one regular expression from a want comment.
type codereviewExpectation struct {
	position string
	pattern  *regexp.Regexp
	matched  bool
}

// codereviewTestdata is the testdata module, loaded once, with the expectations its
// want comments state.
type codereviewTestdata struct {
	dir          string
	pkgs         []*packages.Package
	expectations map[string][]*codereviewExpectation
}

func loadCodereviewTestdata(t *testing.T, dir string) codereviewTestdata {
	t.Helper()
	config := &packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: dir, Tests: true, Context: t.Context()}
	pkgs, err := packages.Load(config, "./...")
	if err != nil {
		t.Fatalf("packages.Load() error = %v", err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, problem := range pkg.Errors {
			t.Errorf("loading %s: %v", pkg.ID, problem)
		}
	})
	loaded := codereviewTestdata{dir: dir, pkgs: pkgs, expectations: map[string][]*codereviewExpectation{}}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			name := pkg.Fset.File(file.Pos()).Name()
			if seen[name] {
				continue
			}
			seen[name] = true
			for _, group := range file.Comments {
				for _, comment := range group.List {
					position := pkg.Fset.Position(comment.Slash)
					key := fmt.Sprintf("%s:%d", position.Filename, position.Line)
					loaded.expectations[filepath.Dir(name)] = append(loaded.expectations[filepath.Dir(name)], codereviewWants(t, key, comment.Text)...)
				}
			}
		}
	}
	return loaded
}

// codereviewWants parses a comment of the form // want "pattern" `pattern`.
func codereviewWants(t *testing.T, position, comment string) []*codereviewExpectation {
	t.Helper()
	if rest, ok := strings.CutPrefix(comment, "// want "); ok {
		return parseWants(t, position, comment, rest)
	}
	return nil
}

// parseWants parses the quoted patterns of a want comment.
func parseWants(t *testing.T, position, comment, rest string) []*codereviewExpectation {
	t.Helper()
	var found []*codereviewExpectation
	for rest = strings.TrimSpace(rest); rest != ""; rest = strings.TrimSpace(rest) {
		literal, err := strconv.QuotedPrefix(rest)
		if err != nil {
			t.Fatalf("%s: malformed want comment %q: %v", position, comment, err)
		}
		pattern, err := strconv.Unquote(literal)
		if err != nil {
			t.Fatalf("%s: malformed want comment %q: %v", position, comment, err)
		}
		found = append(found, &codereviewExpectation{position: position, pattern: regexp.MustCompile(pattern)})
		rest = rest[len(literal):]
	}
	return found
}

// check runs the analyzer over the given testdata packages and compares the
// union of its diagnostics across package variants with the expectations.
func (d codereviewTestdata) check(t *testing.T, analyzer *analysis.Analyzer, names ...string) {
	t.Helper()
	dirs := codereviewTestdataDirs(d.dir, names...)
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, d.roots(dirs), &checker.Options{})
	if err != nil {
		t.Fatalf("checker.Analyze() error = %v", err)
	}
	expectations := d.expectationsIn(dirs)
	matchDiagnostics(t, graph, expectations)
	for _, want := range expectations {
		if !want.matched {
			t.Errorf("%s: no diagnostic matched %q", want.position, want.pattern)
		}
	}
}

// codereviewTestdataDirs returns the directories of the named testdata packages.
func codereviewTestdataDirs(dir string, names ...string) map[string]bool {
	dirs := map[string]bool{}
	for _, name := range names {
		dirs[filepath.Join(dir, name)] = true
	}
	return dirs
}

// roots returns the loaded package variants whose files are in dirs.
func (d codereviewTestdata) roots(dirs map[string]bool) []*packages.Package {
	var roots []*packages.Package
	for _, pkg := range d.pkgs {
		if len(pkg.GoFiles) > 0 && dirs[filepath.Dir(pkg.GoFiles[0])] {
			roots = append(roots, pkg)
		}
	}
	return roots
}

// expectationsIn returns fresh copies of the expectations written in dirs, so
// each test can mark its own matches.
func (d codereviewTestdata) expectationsIn(dirs map[string]bool) []*codereviewExpectation {
	var expectations []*codereviewExpectation
	for dir := range dirs {
		for _, want := range d.expectations[dir] {
			copied := *want
			expectations = append(expectations, &copied)
		}
	}
	return expectations
}

// matchDiagnostics marks the expectation each distinct diagnostic matches and
// reports diagnostics that match none.
func matchDiagnostics(t *testing.T, graph *checker.Graph, expectations []*codereviewExpectation) {
	t.Helper()
	reported := map[string]bool{}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Errorf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			line := fmt.Sprintf("%s:%d", position.Filename, position.Line)
			key := fmt.Sprintf("%s:%d: %s", line, position.Column, Message(diagnostic))
			if reported[key] {
				continue
			}
			reported[key] = true
			index := slices.IndexFunc(expectations, func(want *codereviewExpectation) bool {
				return !want.matched && want.position == line && want.pattern.MatchString(Message(diagnostic))
			})
			if index < 0 {
				t.Errorf("%s: unexpected diagnostic %q", line, Message(diagnostic))
				continue
			}
			expectations[index].matched = true
		}
	}
}

// RunCodereviewCases loads a fixture module once and checks each rule against
// the union of its diagnostics across package variants.
func RunCodereviewCases(t *testing.T, build Build, dir string, cases ...Case) {
	t.Helper()
	loaded := loadCodereviewTestdata(t, dir)
	for _, test := range cases {
		t.Run(test.Rule, func(t *testing.T) {
			t.Parallel()
			loaded.check(t, Analyzer(t, build, test.Settings, test.Rule), test.Patterns...)
		})
	}
}
