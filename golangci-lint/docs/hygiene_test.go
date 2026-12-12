package docs_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/docs"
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
		ruletest.Case{Rule: "marker-comments", Patterns: []string{"markers"}},
	)
}
