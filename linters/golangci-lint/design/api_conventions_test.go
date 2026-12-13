package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type apiConventionsSuite struct {
	parallelsuite.Suite[*apiConventionsSuite]
}

func TestApiConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &apiConventionsSuite{})
}

func (s *apiConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "api"), design.NewAnalyzers,
		"constructor-calls-validate",
		"constructor-rejects-malformed",
		"constructor-required",
		"struct-critical-fields",
		"constructor-validate-method",
		"constructor-validation-error",
	)
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *apiConventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "struct-critical-fields", packages: []string{"project/critical"}},
	}
	var patterns []string
	for _, test := range tests {
		patterns = append(patterns, test.packages...)
	}
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "api"), patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *apiConventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, design.NewAnalyzers, "", test.rule)
			if got := ruletest.ConventionsDiagnostics(t, analyzer, ruletest.SelectConventionsPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}
