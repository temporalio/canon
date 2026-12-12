package api_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"

	topic "github.com/temporalio/lintx/golangci-lint/api"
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
		"constructor-calls-validate",
		"constructor-rejects-malformed",
		"constructor-required",
		"critical-private-fields",
		"field-accessors-only",
		"validate-method",
		"validated-constructor-error",
	)
}

func (s *conventionsSuite) TestSettingsErrors() {
	t := s.T()
	tests := []struct {
		rule string
		raw  string
		want string
	}{
		{rule: "field-accessors-only", raw: `{"types": [{"bogus": 1}]}`, want: "flag field_accessors_only.types: "},
		{rule: "field-accessors-only", raw: `{"types": "not a list"}`, want: "flag field_accessors_only.types: "},
	}
	loaded := ruletest.LoadConventionsTestdata(t, "project/plainpkg")
	for _, test := range tests {
		s.Run(test.rule+" "+test.raw, func(s *conventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, test.raw, test.rule)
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
func (s *conventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "critical-private-fields", packages: []string{"project/critical"}},
		{rule: "field-accessors-only", packages: []string{"project/booking"}},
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
