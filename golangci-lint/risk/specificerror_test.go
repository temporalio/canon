package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/risk"
	"github.com/temporalio/lintx/internal/ruletest"
)

type specificerrorSuite struct {
	parallelsuite.Suite[*specificerrorSuite]
}

func TestSpecificError(t *testing.T) {
	parallelsuite.Run(t, &specificerrorSuite{})
}

func (s *specificerrorSuite) TestRejections() {
	analysistest.Run(s.T(), filepath.Join(filepath.Join(analysistest.TestData(), "testing"), "temporal-testx"), ruletest.Analyzer(s.T(), risk.NewAnalyzers, "", "specificerror"), "temporal-testx/rejections")
}
