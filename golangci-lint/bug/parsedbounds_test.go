package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

type parsedboundsSuite struct {
	parallelsuite.Suite[*parsedboundsSuite]
}

func TestParsedBounds(t *testing.T) {
	parallelsuite.Run(t, &parsedboundsSuite{})
}

func (s *parsedboundsSuite) TestParsedSlices() {
	analysistest.Run(s.T(), filepath.Join(analysistest.TestData(), "idioms"), ruletest.Analyzer(s.T(), bug.NewAnalyzers, "", "parsedbounds"), "parsed")
}
