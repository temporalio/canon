package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

type contextConventionsSuite struct {
	parallelsuite.Suite[*contextConventionsSuite]
}

func TestContextConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &contextConventionsSuite{})
}

func (s *contextConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "context"), design.NewAnalyzers,
		"lifecycle-constructor-ctx",
		"pebble-no-context-wrapper",
	)
}
