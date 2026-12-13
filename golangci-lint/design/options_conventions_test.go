package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/design"
	"github.com/temporalio/canon/internal/ruletest"
)

type optionsConventionsSuite struct {
	parallelsuite.Suite[*optionsConventionsSuite]
}

func TestOptionsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &optionsConventionsSuite{})
}

func (s *optionsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "options"), design.NewAnalyzers,
		"options-ensure-defaults",
		"option-required-params",
	)
}
