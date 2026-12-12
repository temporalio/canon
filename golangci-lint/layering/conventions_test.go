package layering_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/layering"
	"github.com/temporalio/lintx/internal/ruletest"
)

type conventionsSuite struct {
	parallelsuite.Suite[*conventionsSuite]
}

func TestConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &conventionsSuite{})
}

func (s *conventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), topic.NewAnalyzers,
		"import-boundary",
		"no-component-cycles",
		"types-minimal-imports",
	)
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *conventionsSuite) TestInertByDefault() {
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
	loaded := ruletest.LoadConventionsTestdata(t, patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *conventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, "", test.rule)
			if got := ruletest.ConventionsDiagnostics(t, analyzer, ruletest.SelectConventionsPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}
