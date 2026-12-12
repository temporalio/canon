package ryer_test

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/ryer"
)

func (s *ryerSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCases(t, ryer.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Patterns: []string{
			"mainrun/ok", "mainrun/status", "mainrun/bad", "mainrun/norun", "mainrun/lib", "mainrun/nomain",
			"mainrun/noparams", "mainrun/tworesults", "mainrun/wrongresult",
			"mainrun/conv", "mainrun/logfatal", "mainrun/print", "mainrun/delegates", "mainrun/delegatesapp", "mainrun/delegateschain", "mainrun/delegatesconversion", "mainrun/delegatesindex", "mainrun/nodelegate/...",
		}},
		ruletest.Case{Rule: "no-os-globals", Patterns: []string{"osglobals/lib", "osglobals/cmd"}},
		ruletest.Case{Rule: "signal-notify-context", Patterns: []string{
			"notify/inmain", "notify/inrun", "notify/missing", "notify/norun", "notify/notify", "notify/nomain", "notify/lib",
			"notify/generator", "notify/server", "notify/twofiles", "notify/wrapper",
			"notify/discarded", "notify/reassigned", "notify/reachable", "notify/replaced", "notify/inline", "notify/async",
			"notify/incidental", "notify/bypass",
		}},
		ruletest.Case{Rule: "new-server", Patterns: []string{"newserver/ok", "newserver/bad", "newserver/nohttp", "newserver/grpc", "newserver/foreign"}},
		ruletest.Case{Rule: "routes-file", Patterns: []string{"routes/app", "routes/single", "routes/pair"}},
		ruletest.Case{Rule: "middleware-shape", Patterns: []string{"middleware/app"}},
		ruletest.Case{Rule: "json-helpers", Patterns: []string{"jsonhelpers/app", "jsonhelpers/single", "jsonhelpers/pair"}},
		ruletest.Case{Rule: "valid-method", Patterns: []string{"valid/app"}},
		ruletest.Case{Rule: "line-of-sight", Patterns: []string{"sight/lib"}},
	)
}

// TestTestThroughRun analyzes the package variants golangci-lint analyzes:
// a package with test files in its own package is analyzed with them, in
// place of the package alone, which analysistest would analyze as well.
func (s *ryerSuite) TestTestThroughRun() {
	t := s.T()
	loaded := ruletest.Load(t, ruletest.Environment(os.Environ()), analysistest.TestData(),
		"testrun/tested", "testrun/untested", "testrun/notests", "testrun/external", "testrun/tagged",
		"testrun/taggedother", "testrun/mixed", "testrun/norun", "testrun/lib")
	roots := lintedVariants(loaded)
	analyzer := ruletest.Analyzer(t, ryer.NewAnalyzers, "", "test-through-run")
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
			at := position(action.Package.Fset.Position(diagnostic.Pos).Filename, action.Package.Fset.Position(diagnostic.Pos).Line)
			got[at] = append(got[at], ruletest.Message(diagnostic))
		}
	}
	want := wants(t, roots)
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

// lintedVariants drops what golangci-lint drops: the generated test mains,
// and a package alone when it is also loaded with its in-package tests.
func lintedVariants(loaded []*packages.Package) []*packages.Package {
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

func position(filename string, line int) string { return filename + ":" + strconv.Itoa(line) }

// wants returns the patterns of the packages' want comments by position.
func wants(t *testing.T, pkgs []*packages.Package) map[string][]*regexp.Regexp {
	t.Helper()
	found := map[string][]*regexp.Regexp{}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					text, ok := strings.CutPrefix(strings.TrimSpace(strings.TrimPrefix(comment.Text, "//")), "want ")
					p := pkg.Fset.Position(comment.Pos())
					at := position(p.Filename, p.Line)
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

func (s *ryerSuite) TestSettings() {
	t := s.T()
	ruletest.RunCases(t, ryer.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Settings: `{"function": "start"}`, Patterns: []string{"mainrun/custom"}},
		ruletest.Case{Rule: "routes-file", Settings: `{"file": "routing.go"}`, Patterns: []string{"routes/custom"}},
	)
}

func (s *ryerSuite) TestSharedFunctionFlag() {
	t := s.T()
	for _, ruleID := range []string{"main-calls-run", "signal-notify-context", "test-through-run"} {
		analyzer := ruletest.Analyzer(t, ryer.NewAnalyzers, "", ruleID)
		if f := analyzer.Flags.Lookup("function"); f == nil || f.DefValue != "run" {
			t.Errorf("%s: flag function = %v, want one defaulting to run", ruleID, f)
		}
	}
}

func (s *ryerSuite) TestAnalyzersDocumented() {
	t := s.T()
	service, sight := `Mat Ryer, "How I write HTTP services in Go after 13 years"`, `Mat Ryer, "Code: Align the happy path to the left edge"`
	rules := []rule.Info{
		{ID: "main-calls-run", Source: service, Summary: "main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error"},
		{ID: "no-os-globals", Source: service, Summary: "outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values"},
		{ID: "signal-notify-context", Source: service, Summary: "handle termination with signal.NotifyContext in run"},
		{ID: "new-server", Source: service, Summary: "NewServer takes every dependency as an argument and returns an http.Handler"},
		{ID: "routes-file", Source: service, Summary: "all routes are registered in one routes.go file"},
		{ID: "middleware-shape", Source: service, Summary: "middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it"},
		{ID: "json-helpers", Source: service, Summary: "JSON is encoded and decoded through shared generic helpers, not inline in each handler"},
		{ID: "valid-method", Source: service, Summary: "a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one"},
		{ID: "line-of-sight", Source: sight, Summary: "line of sight: the happy path stays at the left margin"},
		{ID: "test-through-run", Source: service, Summary: "tests drive the program through run() end to end"},
	}
	ruletest.CheckAnalyzers(t, rules, ryer.Analyzers, "Mat Ryer")
}
