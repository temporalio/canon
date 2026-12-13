package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type ryerProgramSuite struct {
	parallelsuite.Suite[*ryerProgramSuite]
}

func TestRyerProgram(t *testing.T) {
	parallelsuite.Run(t, &ryerProgramSuite{})
}

func (s *ryerProgramSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "program"), design.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Patterns: []string{
			"mainrun/ok", "mainrun/status", "mainrun/bad", "mainrun/norun", "mainrun/lib", "mainrun/nomain",
			"mainrun/noparams", "mainrun/tworesults", "mainrun/wrongresult",
			"mainrun/conv", "mainrun/logfatal", "mainrun/print", "mainrun/delegates", "mainrun/delegatesapp", "mainrun/delegateschain", "mainrun/delegatesconversion", "mainrun/delegatesindex", "mainrun/nodelegate/...",
		}},
		ruletest.Case{Rule: "global-os", Patterns: []string{"osglobals/lib", "osglobals/cmd"}},
	)
}

func (s *ryerProgramSuite) TestSettings() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "program"), design.NewAnalyzers,
		ruletest.Case{Rule: "main-calls-run", Settings: `{"function": "start"}`, Patterns: []string{"mainrun/custom"}},
	)
}

func (s *ryerProgramSuite) TestSharedFunctionFlag() {
	t := s.T()
	for _, ruleID := range []string{"main-calls-run"} {
		analyzer := ruletest.Analyzer(t, design.NewAnalyzers, "", ruleID)
		if f := analyzer.Flags.Lookup("function"); f == nil || f.DefValue != "run" {
			t.Errorf("%s: flag function = %v, want one defaulting to run", ruleID, f)
		}
	}
}
