package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/risk"
	"github.com/temporalio/canon/internal/ruletest"
)

type bourgonSuite struct {
	parallelsuite.Suite[*bourgonSuite]
}

func TestBourgonRules(t *testing.T) {
	parallelsuite.Run(t, &bourgonSuite{})
}

func (s *bourgonSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "concurrency"), risk.NewAnalyzers,
		ruletest.Case{Rule: "goroutine-waited", Patterns: []string{"goroutinewaited"}},
	)
}
