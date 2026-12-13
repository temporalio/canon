package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/design"
	"github.com/temporalio/canon/internal/ruletest"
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
		ruletest.Case{Rule: "error-exported-sentinels", Patterns: []string{"exportedsentinels"}},
		ruletest.Case{Rule: "error-assert-behaviour", Patterns: []string{"assertbehaviour"}},
	)
}
