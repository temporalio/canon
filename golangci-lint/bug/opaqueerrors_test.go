package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

type opaqueerrorsSuite struct {
	parallelsuite.Suite[*opaqueerrorsSuite]
}

func TestOpaqueErrors(t *testing.T) {
	parallelsuite.Run(t, &opaqueerrorsSuite{})
}

func (s *opaqueerrorsSuite) TestCancellationReplacement() {
	analysistest.Run(s.T(), filepath.Join(analysistest.TestData(), "errors"), ruletest.Analyzer(s.T(), bug.NewAnalyzers, "", "opaqueerrors"), "adapter")
}
