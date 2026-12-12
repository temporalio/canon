package ruletest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// LoadTagged loads the cases' testdata packages once with the named build
// tags so files that build only with them are included. Dependencies come
// from export data, which the build cache keeps between runs.
func LoadTagged(t Reporter, tags string, cases ...TaggedCase) []*packages.Package {
	t.Helper()
	dir := analysistest.TestData()
	var patterns []string
	for _, c := range cases {
		patterns = append(patterns, c.Packages...)
	}
	return load(t, &packages.Config{
		Mode:  packages.LoadSyntax | packages.NeedModule,
		Dir:   dir,
		Tests: true,
		Env:   append(os.Environ(), "GOPATH="+dir, "GO111MODULE=off", "GOWORK=off", "GOFLAGS=-tags="+tags),
	}, patterns...)
}

// taggedExpectation is a diagnostic a test expects, keyed by file and line.
type taggedExpectation struct {
	location string
	pattern  *regexp.Regexp
}

// TaggedCase runs one analyzer over some testdata packages. Diagnostics are
// expected where the packages' files have "// want" comments and where
// Extra lists them as "file:line: message". A case without a name uses the
// default settings.
type TaggedCase struct {
	Name     string
	ID       string
	Settings string
	Packages []string
	Extra    []string
}

func (c TaggedCase) roots(pkgs []*packages.Package) []*packages.Package {
	var roots []*packages.Package
	for _, pkg := range pkgs {
		if slices.Contains(c.Packages, strings.TrimSuffix(pkg.PkgPath, "_test")) {
			roots = append(roots, pkg)
		}
	}
	return roots
}

func taggedLocation(filename string, line int) string {
	_, file, _ := strings.Cut(filepath.ToSlash(filename), "/testdata/src/")
	return fmt.Sprintf("%s:%d", file, line)
}

func taggedWants(t Reporter, roots []*packages.Package, extra []string) []taggedExpectation {
	t.Helper()
	var expected []taggedExpectation
	seen := map[string]bool{}
	for _, pkg := range roots {
		for _, file := range pkg.Syntax {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					position := pkg.Fset.Position(comment.Pos())
					text, ok := strings.CutPrefix(comment.Text, "// want ")
					if !ok || seen[position.String()] {
						continue
					}
					seen[position.String()] = true
					where := taggedLocation(position.Filename, position.Line)
					expected = append(expected, parseTaggedWant(t, where, text)...)
				}
			}
		}
	}
	for _, line := range extra {
		where, message, _ := strings.Cut(line, ": ")
		expected = append(expected, taggedExpectation{location: where, pattern: regexp.MustCompile("^" + regexp.QuoteMeta(message) + "$")})
	}
	return expected
}

// parseTaggedWant turns the quoted patterns of one want comment into
// expectations.
func parseTaggedWant(t Reporter, where, text string) []taggedExpectation {
	t.Helper()
	var expected []taggedExpectation
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		quoted, err := strconv.QuotedPrefix(text)
		if err != nil {
			t.Fatalf("%s: bad want comment %q", where, text)
		}
		text = text[len(quoted):]
		pattern, err := strconv.Unquote(quoted)
		if err != nil {
			t.Fatalf("%s: bad want pattern %q: %v", where, quoted, err)
		}
		expected = append(expected, taggedExpectation{location: where, pattern: regexp.MustCompile(pattern)})
	}
	return expected
}

// Run checks the diagnostics against the fixture comments and extra expectations
// across the loaded packages and their test variants.
func (c TaggedCase) Run(t Reporter, build Build, pkgs []*packages.Package) {
	t.Helper()
	roots := c.roots(pkgs)
	if len(roots) == 0 {
		t.Fatalf("no testdata packages match %v", c.Packages)
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{Analyzer(t, build, c.Settings, c.ID)}, roots, &checker.Options{})
	if err != nil {
		t.Fatalf("%v", err)
	}
	got := map[string][]string{}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			where := taggedLocation(position.Filename, position.Line)
			message := Message(diagnostic)
			if !slices.Contains(got[where], message) {
				got[where] = append(got[where], message)
			}
		}
	}
	expected := taggedWants(t, roots, c.Extra)
	for _, want := range expected {
		if !slices.ContainsFunc(got[want.location], want.pattern.MatchString) {
			t.Errorf("%s: no diagnostic matching %q; got %q", want.location, want.pattern, got[want.location])
		}
	}
	for where, messages := range got {
		for _, message := range messages {
			matched := slices.ContainsFunc(expected, func(want taggedExpectation) bool {
				return want.location == where && want.pattern.MatchString(message)
			})
			if !matched {
				t.Errorf("%s: unexpected diagnostic %q", where, message)
			}
		}
	}
}

// CheckInert checks that the analyzer produces no diagnostics for the case.
func (c TaggedCase) CheckInert(t Reporter, build Build, pkgs []*packages.Package) {
	t.Helper()
	graph, err := checker.Analyze([]*analysis.Analyzer{Analyzer(t, build, c.Settings, c.ID)}, c.roots(pkgs), &checker.Options{})
	if err != nil {
		t.Fatalf("%v", err)
	}
	for _, action := range graph.Roots {
		if len(action.Diagnostics) != 0 {
			t.Errorf("%s with default settings reported %d diagnostics in %s, want none", c.ID, len(action.Diagnostics), action.Package)
		}
	}
}
