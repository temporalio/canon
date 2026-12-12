package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/risk"
	"github.com/temporalio/lintx/internal/ruletest"
)

type errorsConventionsSuite struct {
	parallelsuite.Suite[*errorsConventionsSuite]
}

func TestErrorsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &errorsConventionsSuite{})
}

func (s *errorsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "errors"), risk.NewAnalyzers,
		"no-panic-with-logger",
	)
}
