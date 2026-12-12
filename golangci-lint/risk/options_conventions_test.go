package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/risk"
	"github.com/temporalio/lintx/internal/ruletest"
)

type optionsConventionsSuite struct {
	parallelsuite.Suite[*optionsConventionsSuite]
}

func TestOptionsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &optionsConventionsSuite{})
}

func (s *optionsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "options"), risk.NewAnalyzers,
		"ensure-defaults-first",
	)
}
