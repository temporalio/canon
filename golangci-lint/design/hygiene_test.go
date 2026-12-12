package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

type testingHygieneSuite struct {
	parallelsuite.Suite[*testingHygieneSuite]
}

func TestTestingHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &testingHygieneSuite{})
}

func (s *testingHygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "testing"), design.NewAnalyzers,
		ruletest.Case{Rule: "black-box-tests", Patterns: []string{"whitebox", "testonly"}},
	)
}
