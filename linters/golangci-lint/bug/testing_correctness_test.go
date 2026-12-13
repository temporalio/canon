package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

// correctnessRules are the rules covered by the original correctness fixtures.
var testingCorrectnessRules = []string{
	"testify-proto-equal",
}

type testingCorrectnessSuite struct {
	parallelsuite.Suite[*testingCorrectnessSuite]
}

func TestTestingCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &testingCorrectnessSuite{})
}

// TestRules runs every rule over the testdata package named after it. The
// testdata is loaded once for all of them.
func (s *testingCorrectnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(testingCorrectnessRules))
	for _, entry := range testingCorrectnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	ruletest.RunCasesOnceIn(t, filepath.Join(filepath.Join(analysistest.TestData(), "testing"), "correctness"), bug.NewAnalyzers, cases...)
}
