package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type specificErrorSuite struct {
	parallelsuite.Suite[*specificErrorSuite]
}

func TestSpecificError(t *testing.T) {
	parallelsuite.Run(t, &specificErrorSuite{})
}

func (s *specificErrorSuite) TestRejections() {
	analysistest.Run(s.T(), filepath.Join(filepath.Join(analysistest.TestData(), "testing"), "temporal-testx"), ruletest.Analyzer(s.T(), risk.NewAnalyzers, "", "test-specific-error"), "temporal-testx/rejections")
}
