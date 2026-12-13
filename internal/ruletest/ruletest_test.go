package ruletest

import (
	"errors"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/packages"

	"github.com/temporalio/canon/internal/rule"
)

// stop is the panic value recorder.Fatalf uses to end a run.
type stop struct{}

// recorder is a Reporter that records failures instead of failing.
type recorder struct {
	errors []string
	fatal  bool
}

func (*recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.Errorf(format, args...)
	r.fatal = true
	panic(stop{})
}

// record runs run with a recorder and returns it once run returns or calls
// Fatalf.
func record(run func(t Reporter)) *recorder {
	failures := &recorder{}
	func() {
		defer func() {
			if value := recover(); value != nil {
				if _, ok := value.(stop); !ok {
					panic(value)
				}
			}
		}()
		run(failures)
	}()
	return failures
}

// reporting returns an analyzer for ruleID that reports each function
// declaration in a hand-written file with the message format applied to its
// name.
func reporting(ruleID, format string) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(ruleID),
		Doc:  "reports functions\n\ndetails",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if ast.IsGenerated(file) {
					continue
				}
				for _, decl := range file.Decls {
					if fn, ok := decl.(*ast.FuncDecl); ok {
						pass.Reportf(fn.Name.Pos(), format, fn.Name.Name)
					}
				}
			}
			return nil, nil
		},
	}
}

// load loads testdata packages with a real test.
func loadSample(t *testing.T, paths ...string) []*packages.Package {
	t.Helper()
	return Load(t, Environment(os.Environ()), analysistest.TestData(), paths...)
}

func (s *ruletestSuite) TestRun() {
	t := s.T()
	Run(t, loadSample(t, "sample"), reporting("test-funcs", "func %s"), "sample")
}

// contains reports, for each wanted substring, whether some error has it.
func contains(errs []string, wanted ...string) []string {
	var missing []string
	for _, want := range wanted {
		found := false
		for _, err := range errs {
			found = found || strings.Contains(err, want)
		}
		if !found {
			missing = append(missing, want)
		}
	}
	return missing
}

func (s *ruletestSuite) TestRunFailures() {
	t := s.T()
	pkgs := loadSample(t, "sample", "bad")
	failing := reporting("test-failing", "func %s")
	failing.Run = func(*analysis.Pass) (any, error) { return nil, errors.New("analyzer exploded") }
	tests := []struct {
		name      string
		analyzer  *analysis.Analyzer
		paths     []string
		wantFatal bool
		want      []string
	}{
		{
			name:     "diagnostics differ",
			analyzer: reporting("test-other", "other %s"),
			paths:    []string{"sample"},
			want:     []string{"unexpected diagnostic: other A", `no diagnostic matching "func A"`},
		},
		{
			name:     "bad want comments",
			analyzer: reporting("test-silent", "func %s"),
			paths:    []string{"bad"},
			want:     []string{"bad want comment: line offset", "bad want comment: pattern", "bad want comment: unexpected"},
		},
		{name: "analyzer fails", analyzer: failing, paths: []string{"sample"}, want: []string{"analyzer exploded"}},
		{name: "no package", analyzer: failing, paths: []string{"absent"}, wantFatal: true, want: []string{"no loaded package matches"}},
		{name: "invalid analyzer", analyzer: &analysis.Analyzer{Name: "not valid"}, paths: []string{"sample"}, wantFatal: true, want: []string{"checker.Analyze"}},
	}
	for _, test := range tests {
		s.Run(test.name, func(s *ruletestSuite) {
			t := s.T()
			got := record(func(r Reporter) { Run(r, pkgs, test.analyzer, test.paths...) })
			if got.fatal != test.wantFatal {
				t.Errorf("fatal = %v, want %v; errors: %q", got.fatal, test.wantFatal, got.errors)
			}
			if missing := contains(got.errors, test.want...); len(missing) > 0 {
				t.Errorf("errors %q lack %q", got.errors, missing)
			}
		})
	}
}

func (s *ruletestSuite) TestLoadFailures() {
	t := s.T()
	dir := analysistest.TestData()
	broken := record(func(r Reporter) { Load(r, Environment(os.Environ()), dir, "broken") })
	if broken.fatal || len(contains(broken.errors, "loading broken")) > 0 {
		t.Errorf("loading a package that does not compile: fatal %v, errors %q", broken.fatal, broken.errors)
	}
	environment := Environment(append(os.Environ(), "GOFLAGS=-no-such-flag"))
	failed := record(func(r Reporter) { Load(r, environment, dir, "sample") })
	if !failed.fatal || len(contains(failed.errors, "packages.Load")) > 0 {
		t.Errorf("loading with a broken go command: fatal %v, errors %q", failed.fatal, failed.errors)
	}
}

func (s *ruletestSuite) TestLoadModule() {
	t := s.T()
	pkgs := LoadModule(t, filepath.Join(analysistest.TestData(), "mod"))
	s.NotEmpty(pkgs)
	s.NotNil(pkgs[0].Module)
	s.Equal("example.com/mod", pkgs[0].Module.Path)
}
