package risk_test

import (
	"flag"
	"path/filepath"
	"slices"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type concurrencyConventionsSuite struct {
	parallelsuite.Suite[*concurrencyConventionsSuite]
}

func TestConcurrencyConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyConventionsSuite{})
}

func (s *concurrencyConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "concurrency"), risk.NewAnalyzers,
		"goroutine-lifecycle-ctx",
		"goroutine-owner-has-lifecycle",
		"goroutine-pool-arguments",
		"goroutine-bare",
	)
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *concurrencyConventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "goroutine-pool-arguments", packages: []string{"project/poolargs"}},
	}
	var patterns []string
	for _, test := range tests {
		patterns = append(patterns, test.packages...)
	}
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "concurrency"), patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *concurrencyConventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, risk.NewAnalyzers, "", test.rule)
			if got := ruletest.ConventionsDiagnostics(t, analyzer, ruletest.SelectConventionsPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}

func (s *concurrencyConventionsSuite) TestPoolRuleFlags() {
	t := s.T()
	want := map[string][]string{
		"goroutine_lifecycle_ctx":       {"package", "submit", "type"},
		"goroutine_owner_has_lifecycle": {"package", "submit", "type"},
		"goroutine_pool_arguments":      {"constructor", "package"},
	}
	for _, analyzer := range risk.Analyzers {
		names, ok := want[analyzer.Name]
		if !ok {
			continue
		}
		var got []string
		analyzer.Flags.VisitAll(func(f *flag.Flag) { got = append(got, f.Name) })
		if !slices.Equal(names, got) {
			t.Errorf("%s flags = %v, want %v", analyzer.Name, got, names)
		}
	}
}
