package idioms_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/idioms"
	"github.com/temporalio/lintx/internal/ruletest"
)

type parsedboundsSuite struct {
	parallelsuite.Suite[*parsedboundsSuite]
}

func TestParsedBounds(t *testing.T) {
	parallelsuite.Run(t, &parsedboundsSuite{})
}

func (s *parsedboundsSuite) TestParsedSlices() {
	analysistest.Run(s.T(), analysistest.TestData(), ruletest.Analyzer(s.T(), idioms.NewAnalyzers, "", "parsedbounds"), "parsed")
}
