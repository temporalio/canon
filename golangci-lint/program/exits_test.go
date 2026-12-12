package program_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/program"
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
	ruletest.RunCases(t, program.NewAnalyzers,
		ruletest.Case{Rule: "only-main-exits", Patterns: []string{"exits/...", "exitsdefault"}},
		ruletest.Case{Rule: "only-main-exits", Settings: `{"logging": ["customlog"]}`, Patterns: []string{"exitslog"}},
	)
}
