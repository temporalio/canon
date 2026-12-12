package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

// correctnessRules are the rules covered by the original correctness fixtures.
var concurrencyCorrectnessRules = []string{
	"empty-select",
	"spin-loop",
}

type concurrencyCorrectnessSuite struct {
	parallelsuite.Suite[*concurrencyCorrectnessSuite]
}

func TestConcurrencyCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyCorrectnessSuite{})
}

// TestRules runs every rule over the testdata package named after it. The
// testdata is loaded once for all of them.
func (s *concurrencyCorrectnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(concurrencyCorrectnessRules))
	for _, entry := range concurrencyCorrectnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "concurrency"), bug.NewAnalyzers, cases...)
}
