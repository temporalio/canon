package program_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/program"
	"github.com/temporalio/lintx/internal/ruletest"
)

type ryerProgramSuite struct {
	parallelsuite.Suite[*ryerProgramSuite]
}

func TestRyerProgram(t *testing.T) {
	parallelsuite.Run(t, &ryerProgramSuite{})
}

func (s *ryerProgramSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCases(t, program.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Patterns: []string{
			"mainrun/ok", "mainrun/status", "mainrun/bad", "mainrun/norun", "mainrun/lib", "mainrun/nomain",
			"mainrun/noparams", "mainrun/tworesults", "mainrun/wrongresult",
			"mainrun/conv", "mainrun/logfatal", "mainrun/print", "mainrun/delegates", "mainrun/delegatesapp", "mainrun/delegateschain", "mainrun/delegatesconversion", "mainrun/delegatesindex", "mainrun/nodelegate/...",
		}},
		ruletest.Case{Rule: "no-os-globals", Patterns: []string{"osglobals/lib", "osglobals/cmd"}},
		ruletest.Case{Rule: "signal-notify-context", Patterns: []string{
			"notify/inmain", "notify/inrun", "notify/missing", "notify/norun", "notify/notify", "notify/nomain", "notify/lib",
			"notify/generator", "notify/server", "notify/twofiles", "notify/wrapper",
			"notify/discarded", "notify/reassigned", "notify/reachable", "notify/replaced", "notify/inline", "notify/async",
			"notify/incidental", "notify/bypass",
		}},
	)
}

func (s *ryerProgramSuite) TestSettings() {
	t := s.T()
	ruletest.RunCases(t, program.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Settings: `{"function": "start"}`, Patterns: []string{"mainrun/custom"}},
	)
}

func (s *ryerProgramSuite) TestSharedFunctionFlag() {
	t := s.T()
	for _, ruleID := range []string{"main-calls-run", "signal-notify-context"} {
		analyzer := ruletest.Analyzer(t, program.NewAnalyzers, "", ruleID)
		if f := analyzer.Flags.Lookup("function"); f == nil || f.DefValue != "run" {
			t.Errorf("%s: flag function = %v, want one defaulting to run", ruleID, f)
		}
	}
}
