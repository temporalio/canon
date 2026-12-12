package concurrency_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/concurrency"
	"github.com/temporalio/lintx/internal/ruletest"
)

type bourgonSuite struct {
	parallelsuite.Suite[*bourgonSuite]
}

func TestBourgonRules(t *testing.T) {
	parallelsuite.Run(t, &bourgonSuite{})
}

func (s *bourgonSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "goroutine-waited", Patterns: []string{"goroutinewaited"}},
	)
}
