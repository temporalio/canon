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
var errorsCorrectnessRules = []string{
	"error-strconv",
	"error-unchecked-close",
	"error-string-concat",
}

type errorsCorrectnessSuite struct {
	parallelsuite.Suite[*errorsCorrectnessSuite]
}

func TestErrorsCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &errorsCorrectnessSuite{})
}

// TestRules runs every rule over the testdata package named after it. The
// testdata is loaded once for all of them.
func (s *errorsCorrectnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(errorsCorrectnessRules))
	for _, entry := range errorsCorrectnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "errors"), bug.NewAnalyzers, cases...)
}
