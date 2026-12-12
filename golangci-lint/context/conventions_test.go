package context_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/context"
	"github.com/temporalio/lintx/internal/ruletest"
)

type conventionsSuite struct {
	parallelsuite.Suite[*conventionsSuite]
}

func TestConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &conventionsSuite{})
}

func (s *conventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), topic.NewAnalyzers,
		"lifecycle-constructor-ctx",
		"pebble-iter-context",
		"pebble-no-context-wrapper",
	)
}
