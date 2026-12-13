package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

type parsedBoundsSuite struct {
	parallelsuite.Suite[*parsedBoundsSuite]
}

func TestParsedBounds(t *testing.T) {
	parallelsuite.Run(t, &parsedBoundsSuite{})
}

func (s *parsedBoundsSuite) TestParsedSlices() {
	analysistest.Run(s.T(), filepath.Join(analysistest.TestData(), "idioms"), ruletest.Analyzer(s.T(), bug.NewAnalyzers, "", "slice-parsed-bounds"), "parsed")
}
