package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type docsHygieneSuite struct {
	parallelsuite.Suite[*docsHygieneSuite]
}

func TestDocsHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &docsHygieneSuite{})
}

func (s *docsHygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "docs"), style.NewAnalyzers,
		ruletest.Case{Rule: "comment-markers", Patterns: []string{"markers"}},
	)
}
