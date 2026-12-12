package testing_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/testing"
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
		ruletest.Case{Rule: "black-box-tests", Patterns: []string{"whitebox", "testonly"}},
		ruletest.Case{Rule: "test-ports", Patterns: []string{"ports"}},
		ruletest.Case{Rule: "test-paths", Patterns: []string{"paths", "paths_old"}},
		ruletest.Case{Rule: "benchmark-loop", Patterns: []string{"benchmarks", "benchmarks_old"}},
	)
}
