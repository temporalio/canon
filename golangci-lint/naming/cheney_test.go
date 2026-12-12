package naming_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/naming"
	"github.com/temporalio/lintx/internal/ruletest"
)

type cheneySuite struct {
	parallelsuite.Suite[*cheneySuite]
}

func TestCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &cheneySuite{})
}

func (s *cheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "no-type-in-name", Patterns: []string{"typeinname"}},
		ruletest.Case{Rule: "consistent-parameter-names", Patterns: []string{"consistentnames"}},
		ruletest.Case{Rule: "name-not-comment", Patterns: []string{"longvarcomment"}},
	)
}

func (s *cheneySuite) TestConsistentNamesInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(analysistest.TestData(), "modnames"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, topic.NewAnalyzers, "", "consistent-parameter-names"), "example.com/modnames/b")
}
