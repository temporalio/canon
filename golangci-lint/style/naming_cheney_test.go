package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
)

type namingCheneySuite struct {
	parallelsuite.Suite[*namingCheneySuite]
}

func TestNamingCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &namingCheneySuite{})
}

func (s *namingCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "naming"), style.NewAnalyzers,
		ruletest.Case{Rule: "no-type-in-name", Patterns: []string{"typeinname"}},
		ruletest.Case{Rule: "consistent-parameter-names", Patterns: []string{"consistentnames"}},
		ruletest.Case{Rule: "name-not-comment", Patterns: []string{"longvarcomment"}},
	)
}

func (s *namingCheneySuite) TestConsistentNamesInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(filepath.Join(analysistest.TestData(), "naming"), "modnames"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, style.NewAnalyzers, "", "consistent-parameter-names"), "example.com/modnames/b")
}
