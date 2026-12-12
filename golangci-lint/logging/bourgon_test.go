package logging_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/logging"
	"github.com/temporalio/lintx/internal/ruletest"
)

type bourgonSuite struct {
	parallelsuite.Suite[*bourgonSuite]
}

func TestBourgonRules(t *testing.T) {
	parallelsuite.Run(t, &bourgonSuite{})
}

func (s *bourgonSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "bourgon"), topic.NewAnalyzers,
		ruletest.Case{Rule: "actionable-logs", Patterns: []string{"actionablelogs", "actionablelogscli", "actionablelogsargs", "actionablelogsflag", "actionablelogsname", "actionablelogsindex"}},
	)
}
