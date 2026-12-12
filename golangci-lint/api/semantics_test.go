package api_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/api"
	"github.com/temporalio/lintx/internal/ruletest"
)

type kennedyAPISuite struct {
	parallelsuite.Suite[*kennedyAPISuite]
}

func TestKennedyAPI(t *testing.T) {
	parallelsuite.Run(t, &kennedyAPISuite{})
}

func (s *kennedyAPISuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCases(t, api.NewAnalyzers,
		ruletest.Case{Rule: "consistent-semantics", Patterns: []string{"semantics"}},
	)
}
