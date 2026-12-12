package errors_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/errors"
	"github.com/temporalio/lintx/internal/ruletest"
)

type opaqueerrorsSuite struct {
	parallelsuite.Suite[*opaqueerrorsSuite]
}

func TestOpaqueErrors(t *testing.T) {
	parallelsuite.Run(t, &opaqueerrorsSuite{})
}

func (s *opaqueerrorsSuite) TestCancellationReplacement() {
	analysistest.Run(s.T(), analysistest.TestData(), ruletest.Analyzer(s.T(), errors.NewAnalyzers, "", "opaqueerrors"), "adapter")
}
