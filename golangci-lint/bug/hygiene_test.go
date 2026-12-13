package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/bug"
	"github.com/temporalio/canon/internal/ruletest"
)

type testingHygieneSuite struct {
	parallelsuite.Suite[*testingHygieneSuite]
}

func TestTestingHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &testingHygieneSuite{})
}

func (s *testingHygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "testing"), bug.NewAnalyzers,
		ruletest.Case{Rule: "benchmark-loop", Patterns: []string{"benchmarks", "benchmarks_old"}},
	)
}
