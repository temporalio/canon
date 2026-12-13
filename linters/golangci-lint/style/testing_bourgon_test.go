package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type testingBourgonSuite struct {
	parallelsuite.Suite[*testingBourgonSuite]
}

func TestTestingBourgonRules(t *testing.T) {
	parallelsuite.Run(t, &testingBourgonSuite{})
}

func (s *testingBourgonSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(filepath.Join(analysistest.TestData(), "testing"), "bourgon"), style.NewAnalyzers,
		ruletest.Case{Rule: "test-frameworks", Patterns: []string{"notestframeworks"}},
	)
}
