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
var idiomsCorrectnessRules = []string{
	"defer-in-loop",
	"float-equality",
}

type idiomsCorrectnessSuite struct {
	parallelsuite.Suite[*idiomsCorrectnessSuite]
}

func TestIdiomsCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &idiomsCorrectnessSuite{})
}

// TestRules runs every rule over the testdata package named after it. The
// testdata is loaded once for all of them.
func (s *idiomsCorrectnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(idiomsCorrectnessRules))
	for _, entry := range idiomsCorrectnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "idioms"), bug.NewAnalyzers, cases...)
}
