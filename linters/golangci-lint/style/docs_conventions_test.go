package style_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type docsConventionsSuite struct {
	parallelsuite.Suite[*docsConventionsSuite]
}

func TestDocsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &docsConventionsSuite{})
}

func (s *docsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "docs"), style.NewAnalyzers,
		"comment-consider-format",
		"comment-todo-format",
	)
}

func (s *docsConventionsSuite) TestSettingsErrors() {
	t := s.T()
	tests := []struct {
		rule string
		raw  string
		want string
	}{
		{rule: "comment-todo-format", raw: `{"pattern": "["}`, want: "flag comment_todo_format.pattern: error parsing regexp: missing closing ]"},
	}
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "docs"), "project/plainpkg")
	for _, test := range tests {
		s.Run(test.rule+" "+test.raw, func(s *docsConventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, style.NewAnalyzers, test.raw, test.rule)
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

func (s *docsConventionsSuite) TestSettingsApply() {
	t := s.T()
	loaded := ruletest.LoadConventionsTestdata(t, filepath.Join(analysistest.TestData(), "docs"), "project/plainpkg")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, `{"pattern": "https://example.com/[0-9]+"}`, "comment-todo-format")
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
