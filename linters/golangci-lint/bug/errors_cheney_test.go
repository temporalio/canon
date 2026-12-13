package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

type errorsCheneySuite struct {
	parallelsuite.Suite[*errorsCheneySuite]
}

func TestErrorsCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &errorsCheneySuite{})
}

func (s *errorsCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "errors"), bug.NewAnalyzers,
		ruletest.Case{Rule: "error-text-inspection", Patterns: []string{"errortext"}},
	)
}
