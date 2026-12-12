package docs_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"

	topic "github.com/temporalio/lintx/golangci-lint/docs"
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
		"consider-format",
		"todo-format",
	)
}

func (s *conventionsSuite) TestSettingsErrors() {
	t := s.T()
	tests := []struct {
		rule string
		raw  string
		want string
	}{
		{rule: "todo-format", raw: `{"pattern": "["}`, want: "flag todo_format.pattern: error parsing regexp: missing closing ]"},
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

func (s *conventionsSuite) TestSettingsApply() {
	t := s.T()
	loaded := ruletest.LoadConventionsTestdata(t, "project/plainpkg")
	analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, `{"pattern": "https://example.com/[0-9]+"}`, "todo-format")
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, ruletest.SelectConventionsPackages(loaded, "project/plainpkg"), &checker.Options{Sequential: true})
	if err != nil {
		t.Fatalf("analyzing: %v", err)
	}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Errorf("%s: error = %v, want nil", action, action.Err)
		}
	}
}
