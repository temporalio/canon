package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
)

type loggingBourgonSuite struct {
	parallelsuite.Suite[*loggingBourgonSuite]
}

func TestLoggingBourgonRules(t *testing.T) {
	parallelsuite.Run(t, &loggingBourgonSuite{})
}

func (s *loggingBourgonSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(filepath.Join(analysistest.TestData(), "logging"), "bourgon"), style.NewAnalyzers,
		ruletest.Case{Rule: "actionable-logs", Patterns: []string{"actionablelogs", "actionablelogscli", "actionablelogsargs", "actionablelogsflag", "actionablelogsname", "actionablelogsindex"}},
	)
}
