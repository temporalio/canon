package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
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
		ruletest.Case{Rule: "no-test-frameworks", Patterns: []string{"notestframeworks"}},
	)
}
