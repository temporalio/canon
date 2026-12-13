package design_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type bourgonSuite struct {
	parallelsuite.Suite[*bourgonSuite]
}

func TestBourgonRules(t *testing.T) {
	parallelsuite.Run(t, &bourgonSuite{})
}

func (s *bourgonSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "api"), design.NewAnalyzers,
		ruletest.Case{Rule: "interface-small-consumer", Patterns: []string{"smallinterfaces"}},
		ruletest.Case{Rule: "interface-small-consumer", Settings: `{"maxMethods": 1}`, Patterns: []string{"smallinterfacesconfig"}},
	)
}

func (s *bourgonSuite) TestBadFlag() {
	t := s.T()
	analyzer := ruletest.Analyzer(t, design.NewAnalyzers, `{"maxMethods": "many"}`, "interface-small-consumer")
	results := analysistest.Run(&bourgonIgnoreErrors{T: t}, filepath.Join(analysistest.TestData(), "api"), analyzer, "smallinterfacesconfig")
	if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag interface_small_consumer.maxMethods") {
		t.Errorf("results %v, want an error naming the flag", results)
	}
}

// bourgonIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type bourgonIgnoreErrors struct{ *testing.T }

func (*bourgonIgnoreErrors) Errorf(string, ...any) {}
