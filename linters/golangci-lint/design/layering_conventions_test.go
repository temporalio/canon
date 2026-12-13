package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type layeringConventionsSuite struct {
	parallelsuite.Suite[*layeringConventionsSuite]
}

func TestLayeringConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &layeringConventionsSuite{})
}

func (s *layeringConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "layering"), design.NewAnalyzers,
		"import-boundary",
		"import-component-cycles",
		"import-types-minimal",
	)
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *layeringConventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "import-boundary", packages: []string{"project/api/thing", "project/customapi/inner"}},
	}
	var patterns []string
	for _, test := range tests {
		patterns = append(patterns, test.packages...)
	}
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "layering"), patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *layeringConventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, design.NewAnalyzers, "", test.rule)
			if got := ruletest.ConventionsDiagnostics(t, analyzer, ruletest.SelectConventionsPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}
