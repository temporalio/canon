package concurrency_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/concurrency"
	"github.com/temporalio/lintx/internal/ruletest"
)

type hygieneSuite struct {
	parallelsuite.Suite[*hygieneSuite]
}

func TestHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &hygieneSuite{})
}

func (s *hygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "select-done", Patterns: []string{"selects"}},
		ruletest.Case{Rule: "goroutine-send", Patterns: []string{"sends"}},
		ruletest.Case{Rule: "lock-blocking", Patterns: []string{"locks"}},
		ruletest.Case{Rule: "lock-order", Patterns: []string{"lockorder"}},
	)
}
