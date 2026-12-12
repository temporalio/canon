package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/risk"
	"github.com/temporalio/lintx/internal/ruletest"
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
		ruletest.Case{Rule: "db-context", Patterns: []string{"dbctx/app"}},
	)
}
