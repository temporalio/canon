package concurrency_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/concurrency"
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
		ruletest.Case{Rule: "goroutine-exit", Patterns: []string{"goroutinestops", "goroutineexit"}},
		ruletest.Case{Rule: "synchronous-api", Patterns: []string{"synchronousapi"}},
		ruletest.Case{Rule: "no-self-wait", Patterns: []string{"selfwait"}},
		ruletest.Case{Rule: "no-nil-channel", Patterns: []string{"nilchannel"}},
		ruletest.Case{Rule: "sender-closes", Patterns: []string{"sendercloses"}},
	)
}
