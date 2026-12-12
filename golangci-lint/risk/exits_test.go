package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/risk"
	"github.com/temporalio/lintx/internal/ruletest"
)

type kennedyProgramSuite struct {
	parallelsuite.Suite[*kennedyProgramSuite]
}

func TestKennedyProgram(t *testing.T) {
	parallelsuite.Run(t, &kennedyProgramSuite{})
}

func (s *kennedyProgramSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "program"), risk.NewAnalyzers,
		ruletest.Case{Rule: "func-main-exits", Patterns: []string{"exits/...", "exitsdefault"}},
		ruletest.Case{Rule: "func-main-exits", Settings: `{"logging": ["customlog"]}`, Patterns: []string{"exitslog"}},
	)
}
