package context_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/context"
	"github.com/temporalio/lintx/internal/ruletest"
)

type edwardsSuite struct {
	parallelsuite.Suite[*edwardsSuite]
}

func TestEdwardsRules(t *testing.T) {
	parallelsuite.Run(t, &edwardsSuite{})
}

func (s *edwardsSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "db-context", Patterns: []string{"dbctx/app"}},
	)
}
