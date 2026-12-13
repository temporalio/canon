package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

type errorsConventionsSuite struct {
	parallelsuite.Suite[*errorsConventionsSuite]
}

func TestErrorsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &errorsConventionsSuite{})
}

func (s *errorsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "errors"), bug.NewAnalyzers,
		"error-recoverable-return",
	)
}
