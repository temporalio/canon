package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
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
		ruletest.Case{Rule: "test-black-box", Patterns: []string{"whitebox", "testonly"}},
	)
}
