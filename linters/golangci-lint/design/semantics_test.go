package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type kennedyAPISuite struct {
	parallelsuite.Suite[*kennedyAPISuite]
}

func TestKennedyAPI(t *testing.T) {
	parallelsuite.Run(t, &kennedyAPISuite{})
}

func (s *kennedyAPISuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "api"), design.NewAnalyzers,
		ruletest.Case{Rule: "type-consistent-semantics", Patterns: []string{"semantics"}},
	)
}
