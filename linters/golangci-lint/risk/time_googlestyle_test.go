package risk_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type timeGooglestyleSuite struct {
	parallelsuite.Suite[*timeGooglestyleSuite]
}

func TestTimeGooglestyleRules(t *testing.T) {
	parallelsuite.Run(t, &timeGooglestyleSuite{})
}

// TestAnalyzers runs the Google style rules over the testdata packages under
// directories named after each rule. One load covers them all: a router
// analyzer runs the rule named by each testdata package’s directory.
func (s *timeGooglestyleSuite) TestAnalyzers() {
	t := s.T()
	byName := map[string]*analysis.Analyzer{}
	var facts []analysis.Fact
	var patterns []string
	for _, id := range []string{
		"time-duration-type",
	} {
		a := ruletest.Analyzer(t, risk.NewAnalyzers, "", id)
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
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "time"), router, patterns...)
}

func (s *timeGooglestyleSuite) TestTupleCalls() {
	for _, tc := range []struct{ name, rule, pattern string }{
		{"assert method", "time-duration-type", "tuple-duration/method"},
		{"require function", "time-duration-type", "tuple-duration/function"},
	} {
		s.Run(tc.name, func(s *timeGooglestyleSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, risk.NewAnalyzers, "", tc.rule)
			analysistest.Run(t, filepath.Join(analysistest.TestData(), "time"), analyzer, tc.pattern)
		})
	}
}
