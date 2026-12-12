package docs_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/docs"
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
		ruletest.Case{Rule: "comment-why-not-what", Patterns: []string{"commentwhy"}},
		ruletest.Case{Rule: "rewrite-not-apologize", Patterns: []string{"apology"}},
	)
}
