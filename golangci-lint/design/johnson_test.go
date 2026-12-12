package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

// johnsonAnalyzerFor returns a new analyzer for ruleID, configured with root when
// it is not empty.
func johnsonAnalyzerFor(t *testing.T, ruleID, root string) *analysis.Analyzer {
	t.Helper()
	settings := ""
	if root != "" {
		settings = `{"root":"` + root + `"}`
	}
	return ruletest.Analyzer(t, design.NewAnalyzers, settings, ruleID)
}

type johnsonSuite struct {
	parallelsuite.Suite[*johnsonSuite]
}

func TestJohnson(t *testing.T) {
	parallelsuite.Run(t, &johnsonSuite{})
}

func (s *johnsonSuite) TestAnalyzers() {
	tests := []struct {
		ruleID   string
		root     string
		patterns []string
	}{
		{ruleID: "root-stdlib-only", root: "example.com/app", patterns: []string{"example.com/app/..."}},
		{ruleID: "no-dependency-types-in-domain", root: "example.com/domain", patterns: []string{"example.com/domain/..."}},
	}
	for _, test := range tests {
		s.Run(test.ruleID, func(s *johnsonSuite) {
			t := s.T()
			analysistest.Run(t, filepath.Join(analysistest.TestData(), "layering"), johnsonAnalyzerFor(t, test.ruleID, test.root), test.patterns...)
		})
	}
}

func (s *johnsonSuite) TestAnalyzersWithoutRoot() {
	for _, ruleID := range johnsonRules {
		s.Run(ruleID, func(s *johnsonSuite) {
			t := s.T()
			results := analysistest.Run(t, filepath.Join(analysistest.TestData(), "layering"), johnsonAnalyzerFor(t, ruleID, ""), "example.com/unrooted")
			for _, result := range results {
				if len(result.Diagnostics) != 0 {
					t.Errorf("%s reported %d diagnostics without a root, want 0", ruleID, len(result.Diagnostics))
				}
			}
		})
	}
}

func (s *johnsonSuite) TestBadFlag() {
	for _, ruleID := range johnsonRules {
		s.Run(ruleID, func(s *johnsonSuite) {
			t := s.T()
			analyzer := johnsonAnalyzerFor(t, ruleID, "")
			if analyzer.Flags.Lookup("root") == nil {
				t.Fatalf("analyzer %s has no root flag", analyzer.Name)
			}
			if err := analyzer.Flags.Set("unknown", "1"); err == nil {
				t.Errorf("setting an unknown flag of %s: no error", analyzer.Name)
			}
		})
	}
}

var johnsonRules = []string{"root-stdlib-only", "no-dependency-types-in-domain"}

// TestModuleRoot checks that, without the root flag, the package at the
// module path is the root domain package, and only it is checked.
func (s *johnsonSuite) TestModuleRoot() {
	for ruleID, module := range map[string]string{"root-stdlib-only": "stdlibmod", "no-dependency-types-in-domain": "typesmod"} {
		s.Run(ruleID, func(s *johnsonSuite) {
			t := s.T()
			analysistest.Run(t, filepath.Join(filepath.Join(analysistest.TestData(), "layering"), module), ruletest.Analyzer(t, design.NewAnalyzers, "", ruleID), "./...")
		})
	}
}
