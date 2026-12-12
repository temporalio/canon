package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

type errorsConventionsSuite struct {
	parallelsuite.Suite[*errorsConventionsSuite]
}

func TestErrorsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &errorsConventionsSuite{})
}

func (s *errorsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "errors"), bug.NewAnalyzers,
		"recoverable-error-returned",
	)
}
