package errors_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/errors"
	"github.com/temporalio/lintx/internal/ruletest"
)

// correctnessRules are the rules covered by the original correctness fixtures.
var correctnessRules = []string{
	"strconv-error",
	"unchecked-close",
	"error-string-concat",
}

type correctnessSuite struct {
	parallelsuite.Suite[*correctnessSuite]
}

func TestCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &correctnessSuite{})
}

// TestRules runs every rule over the testdata package named after it. The
// testdata is loaded once for all of them.
func (s *correctnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(correctnessRules))
	for _, entry := range correctnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	ruletest.RunCasesOnce(t, topic.NewAnalyzers, cases...)
}
