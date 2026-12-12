package errors_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/errors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

type googlestyleSuite struct {
	parallelsuite.Suite[*googlestyleSuite]
}

func TestGooglestyleRules(t *testing.T) {
	parallelsuite.Run(t, &googlestyleSuite{})
}

// TestAnalyzers runs the Google style rules over the testdata packages under
// directories named after each rule. One load covers them all: a router
// analyzer runs the rule named by each testdata package’s directory.
func (s *googlestyleSuite) TestAnalyzers() {
	t := s.T()
	byName := map[string]*analysis.Analyzer{}
	var facts []analysis.Fact
	var patterns []string
	for _, id := range []string{
		"errorf-wrap-last",
		"error-compare-is",
		"error-typed-nil",
		"must-functions",
		"no-library-panic",
	} {
		a := ruletest.Analyzer(t, topic.NewAnalyzers, "", id)
		byName[a.Name] = a
		facts = append(facts, a.FactTypes...)
		patterns = append(patterns, id+"/...")
	}
	router := &analysis.Analyzer{
		Name: "router",
		Doc:  "runs the rule each testdata package exercises",
		// The rules' facts, so that a rule's facts flow from a testdata
		// package to the testdata packages that import it.
		FactTypes: facts,
		Run: func(pass *analysis.Pass) (any, error) {
			path := strings.TrimSuffix(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "_test")
			directory, _, _ := strings.Cut(path, "/")
			analyzer, ok := byName[rule.AnalyzerName(directory)]
			if !ok {
				return nil, nil // a package the testdata packages import
			}
			return analyzer.Run(pass)
		},
	}
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "googlestyle"), router, patterns...)
}

func (s *googlestyleSuite) TestTupleCalls() {
	for _, tc := range []struct{ name, rule, pattern string }{
		{"require guard", "error-typed-nil", "tuple-typed-nil"},
	} {
		s.Run(tc.name, func(s *googlestyleSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, "", tc.rule)
			analysistest.Run(t, filepath.Join(analysistest.TestData(), "googlestyle"), analyzer, tc.pattern)
		})
	}
}
