package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
)

type ryerProgramSuite struct {
	parallelsuite.Suite[*ryerProgramSuite]
}

func TestRyerProgram(t *testing.T) {
	parallelsuite.Run(t, &ryerProgramSuite{})
}

func (s *ryerProgramSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "program"), risk.NewAnalyzers,
		ruletest.Case{Rule: "signal-notify-context", Patterns: []string{
			"notify/inmain", "notify/inrun", "notify/missing", "notify/norun", "notify/notify", "notify/nomain", "notify/lib",
			"notify/generator", "notify/server", "notify/twofiles", "notify/wrapper",
			"notify/discarded", "notify/reassigned", "notify/reachable", "notify/replaced", "notify/inline", "notify/async",
			"notify/incidental", "notify/bypass",
		}},
	)
}

func (s *ryerProgramSuite) TestSharedFunctionFlag() {
	t := s.T()
	for _, ruleID := range []string{"signal-notify-context"} {
		analyzer := ruletest.Analyzer(t, risk.NewAnalyzers, "", ruleID)
		if f := analyzer.Flags.Lookup("function"); f == nil || f.DefValue != "run" {
			t.Errorf("%s: flag function = %v, want one defaulting to run", ruleID, f)
		}
	}
}
