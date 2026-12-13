package risk_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type apiConventionsSuite struct {
	parallelsuite.Suite[*apiConventionsSuite]
}

func TestApiConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &apiConventionsSuite{})
}

func (s *apiConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "api"), risk.NewAnalyzers,
		"struct-field-accessors",
	)
}

func (s *apiConventionsSuite) TestSettingsErrors() {
	t := s.T()
	tests := []struct {
		rule string
		raw  string
		want string
	}{
		{rule: "struct-field-accessors", raw: `{"types": [{"bogus": 1}]}`, want: "flag struct_field_accessors.types: "},
		{rule: "struct-field-accessors", raw: `{"types": "not a list"}`, want: "flag struct_field_accessors.types: "},
	}
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "api"), "project/plainpkg")
	for _, test := range tests {
		s.Run(test.rule+" "+test.raw, func(s *apiConventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, risk.NewAnalyzers, test.raw, test.rule)
			graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, ruletest.SelectConventionsPackages(loaded, "project/plainpkg"), &checker.Options{Sequential: true})
			if err != nil {
				t.Fatalf("analyzing: %v", err)
			}
			for _, action := range graph.Roots {
				if action.Err == nil || !strings.Contains(action.Err.Error(), test.want) {
					t.Errorf("%s: error = %v, want one containing %q", action, action.Err, test.want)
				}
			}
		})
	}
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *apiConventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "struct-field-accessors", packages: []string{"project/booking"}},
	}
	var patterns []string
	for _, test := range tests {
		patterns = append(patterns, test.packages...)
	}
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "api"), patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *apiConventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, risk.NewAnalyzers, "", test.rule)
			if got := ruletest.ConventionsDiagnostics(t, analyzer, ruletest.SelectConventionsPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}
