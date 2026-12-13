package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type concurrencyHygieneSuite struct {
	parallelsuite.Suite[*concurrencyHygieneSuite]
}

func TestConcurrencyHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyHygieneSuite{})
}

func (s *concurrencyHygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "concurrency"), risk.NewAnalyzers,
		ruletest.Case{Rule: "select-done", Patterns: []string{"selects"}},
		ruletest.Case{Rule: "goroutine-send", Patterns: []string{"sends"}},
		ruletest.Case{Rule: "lock-blocking", Patterns: []string{"locks"}},
		ruletest.Case{Rule: "lock-order", Patterns: []string{"lockorder"}},
	)
}
