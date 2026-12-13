package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type concurrencyCheneySuite struct {
	parallelsuite.Suite[*concurrencyCheneySuite]
}

func TestConcurrencyCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyCheneySuite{})
}

func (s *concurrencyCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "concurrency"), design.NewAnalyzers,
		ruletest.Case{Rule: "func-synchronous-api", Patterns: []string{"synchronousapi"}},
	)
}
