package testing_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	linttesting "github.com/temporalio/lintx/golangci-lint/testing"
	"github.com/temporalio/lintx/internal/ruletest"
)

type specificerrorSuite struct {
	parallelsuite.Suite[*specificerrorSuite]
}

func TestSpecificError(t *testing.T) {
	parallelsuite.Run(t, &specificerrorSuite{})
}

func (s *specificerrorSuite) TestRejections() {
	analysistest.Run(s.T(), filepath.Join(analysistest.TestData(), "temporal-testx"), ruletest.Analyzer(s.T(), linttesting.NewAnalyzers, "", "specificerror"), "temporal-testx/rejections")
}
