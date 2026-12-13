package design_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type ryerTestingSuite struct {
	parallelsuite.Suite[*ryerTestingSuite]
}

func TestRyerTesting(t *testing.T) {
	parallelsuite.Run(t, &ryerTestingSuite{})
}

// TestTestThroughRun analyzes the package variants golangci-lint analyzes:
// a package with test files in its own package is analyzed with them, in
// place of the package alone, which analysistest would analyze as well.
func (s *ryerTestingSuite) TestTestThroughRun() {
	t := s.T()
	loaded := ruletest.Load(t, ruletest.Environment(os.Environ()), filepath.Join(analysistest.TestData(), "testing"),
		"testrun/tested", "testrun/untested", "testrun/notests", "testrun/external", "testrun/tagged",
		"testrun/taggedother", "testrun/mixed", "testrun/norun", "testrun/lib")
	roots := ryerLintedVariants(loaded)
	analyzer := ruletest.Analyzer(t, design.NewAnalyzers, "", "test-through-run")
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, roots, &checker.Options{})
	if err != nil {
		t.Fatalf("checker.Analyze: %v", err)
	}
	got := map[string][]string{}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			at := ryerPosition(action.Package.Fset.Position(diagnostic.Pos).Filename, action.Package.Fset.Position(diagnostic.Pos).Line)
			got[at] = append(got[at], ruletest.Message(diagnostic))
		}
	}
	want := ryerWants(t, roots)
	for at, messages := range got {
		for _, message := range messages {
			if !slices.ContainsFunc(want[at], func(pattern *regexp.Regexp) bool { return pattern.MatchString(message) }) {
				t.Errorf("%s: unexpected diagnostic: %s", at, message)
			}
		}
	}
	for at, patterns := range want {
		for _, pattern := range patterns {
			if !slices.ContainsFunc(got[at], pattern.MatchString) {
				t.Errorf("%s: no diagnostic matching %q", at, pattern)
			}
		}
	}
}

// ryerLintedVariants drops what golangci-lint drops: the generated test mains,
// and a package alone when it is also loaded with its in-package tests.
func ryerLintedVariants(loaded []*packages.Package) []*packages.Package {
	ids := map[string]bool{}
	for _, pkg := range loaded {
		ids[pkg.ID] = true
	}
	var kept []*packages.Package
	for _, pkg := range loaded {
		if strings.HasSuffix(pkg.PkgPath, ".test") || ids[pkg.ID+" ["+pkg.PkgPath+".test]"] {
			continue
		}
		kept = append(kept, pkg)
	}
	return kept
}

func ryerPosition(filename string, line int) string { return filename + ":" + strconv.Itoa(line) }

// ryerWants returns the patterns of the packages' want comments by position.
func ryerWants(t *testing.T, pkgs []*packages.Package) map[string][]*regexp.Regexp {
	t.Helper()
	found := map[string][]*regexp.Regexp{}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					text, ok := strings.CutPrefix(strings.TrimSpace(strings.TrimPrefix(comment.Text, "//")), "want ")
					p := pkg.Fset.Position(comment.Pos())
					at := ryerPosition(p.Filename, p.Line)
					if !ok || seen[at+text] {
						continue
					}
					seen[at+text] = true
					pattern, err := strconv.Unquote(strings.TrimSpace(text))
					if err != nil {
						t.Fatalf("%s: want %s: %v", at, text, err)
					}
					found[at] = append(found[at], regexp.MustCompile(pattern))
				}
			}
		}
	}
	return found
}

func (s *ryerTestingSuite) TestSharedFunctionFlag() {
	t := s.T()
	for _, ruleID := range []string{"test-through-run"} {
		analyzer := ruletest.Analyzer(t, design.NewAnalyzers, "", ruleID)
		if f := analyzer.Flags.Lookup("function"); f == nil || f.DefValue != "run" {
			t.Errorf("%s: flag function = %v, want one defaulting to run", ruleID, f)
		}
	}
}
