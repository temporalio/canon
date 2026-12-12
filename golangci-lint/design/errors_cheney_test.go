package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

type errorsCheneySuite struct {
	parallelsuite.Suite[*errorsCheneySuite]
}

func TestErrorsCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &errorsCheneySuite{})
}

func (s *errorsCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "errors"), design.NewAnalyzers,
		ruletest.Case{Rule: "no-exported-sentinel-errors", Patterns: []string{"exportedsentinels"}},
		ruletest.Case{Rule: "assert-error-behaviour", Patterns: []string{"assertbehaviour"}},
	)
}
