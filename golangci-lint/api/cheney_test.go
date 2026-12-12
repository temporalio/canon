package api_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/api"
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
		ruletest.Case{Rule: "distinct-adjacent-parameters", Patterns: []string{"distinctparams", "distinctdep"}},
		ruletest.Case{Rule: "no-nil-arguments", Patterns: []string{"nilargs"}},
		ruletest.Case{Rule: "variadic-parameters", Patterns: []string{"variadic", "variadicmain", "variadictested"}},
		ruletest.Case{Rule: "narrow-parameters", Patterns: []string{"narrowparams"}},
		ruletest.Case{Rule: "useful-zero-value", Patterns: []string{"zerovalue"}},
	)
}
