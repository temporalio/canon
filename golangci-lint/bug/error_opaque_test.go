package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/bug"
	"github.com/temporalio/canon/internal/ruletest"
)

type opaqueErrorSuite struct {
	parallelsuite.Suite[*opaqueErrorSuite]
}

func TestOpaqueErrors(t *testing.T) {
	parallelsuite.Run(t, &opaqueErrorSuite{})
}

func (s *opaqueErrorSuite) TestCancellationReplacement() {
	analysistest.Run(s.T(), filepath.Join(analysistest.TestData(), "errors"), ruletest.Analyzer(s.T(), bug.NewAnalyzers, "", "error-opaque"), "adapter")
}
