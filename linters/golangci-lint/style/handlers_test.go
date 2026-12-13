package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type ryerHttpSuite struct {
	parallelsuite.Suite[*ryerHttpSuite]
}

func TestRyerHttp(t *testing.T) {
	parallelsuite.Run(t, &ryerHttpSuite{})
}

func (s *ryerHttpSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "http"), style.NewAnalyzers,
		ruletest.Case{Rule: "http-routes-file", Patterns: []string{"routes/app", "routes/single", "routes/pair"}},
		ruletest.Case{Rule: "http-middleware-shape", Patterns: []string{"middleware/app"}},
		ruletest.Case{Rule: "http-json-helpers", Patterns: []string{"jsonhelpers/app", "jsonhelpers/single", "jsonhelpers/pair"}},
	)
}

func (s *ryerHttpSuite) TestSettings() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "http"), style.NewAnalyzers,
		ruletest.Case{Rule: "http-routes-file", Settings: `{"file": "routing.go"}`, Patterns: []string{"routes/custom"}},
	)
}
