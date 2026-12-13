package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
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
