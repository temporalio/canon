package style_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type idiomsGooglestyleSuite struct {
	parallelsuite.Suite[*idiomsGooglestyleSuite]
}

func TestIdiomsGooglestyleRules(t *testing.T) {
	parallelsuite.Run(t, &idiomsGooglestyleSuite{})
}

// TestAnalyzers runs the Google style rules over the testdata packages under
// directories named after each rule. One load covers them all: a router
// analyzer runs the rule named by each testdata package’s directory.
func (s *idiomsGooglestyleSuite) TestAnalyzers() {
	t := s.T()
	byName := map[string]*analysis.Analyzer{}
	var facts []analysis.Fact
	var patterns []string
	for _, id := range []string{
		"init-only-for-setup",
		"format-quote-verb",
	} {
		a := ruletest.Analyzer(t, style.NewAnalyzers, "", id)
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
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "idioms"), router, patterns...)
}
