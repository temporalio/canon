package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type contextConventionsSuite struct {
	parallelsuite.Suite[*contextConventionsSuite]
}

func TestContextConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &contextConventionsSuite{})
}

func (s *contextConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "context"), design.NewAnalyzers,
		"constructor-lifecycle-ctx",
		"context-pebble-wrapper",
	)
}
