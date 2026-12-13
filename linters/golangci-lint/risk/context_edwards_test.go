package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type contextEdwardsSuite struct {
	parallelsuite.Suite[*contextEdwardsSuite]
}

func TestContextEdwardsRules(t *testing.T) {
	parallelsuite.Run(t, &contextEdwardsSuite{})
}

func (s *contextEdwardsSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "context"), risk.NewAnalyzers,
		ruletest.Case{Rule: "context-db", Patterns: []string{"dbctx/app"}},
	)
}
