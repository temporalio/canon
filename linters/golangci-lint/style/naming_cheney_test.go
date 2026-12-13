package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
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
		ruletest.Case{Rule: "name-no-type", Patterns: []string{"typeinname"}},
		ruletest.Case{Rule: "name-consistent-params", Patterns: []string{"consistentnames"}},
		ruletest.Case{Rule: "name-not-comment", Patterns: []string{"longvarcomment"}},
	)
}

func (s *namingCheneySuite) TestConsistentNamesInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(filepath.Join(analysistest.TestData(), "naming"), "modnames"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, style.NewAnalyzers, "", "name-consistent-params"), "example.com/modnames/b")
}
