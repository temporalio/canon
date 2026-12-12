package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

type valsordaSuite struct {
	parallelsuite.Suite[*valsordaSuite]
}

func TestValsorda(t *testing.T) {
	parallelsuite.Run(t, &valsordaSuite{})
}

func (s *valsordaSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "security"), bug.NewAnalyzers,
		ruletest.Case{Rule: "constant-time-compare", Patterns: []string{"compare"}},
		ruletest.Case{Rule: "no-homemade-crypto", Patterns: []string{"homemade"}},
		ruletest.Case{Rule: "no-hand-seeded-rng", Patterns: []string{"seeded"}},
	)
}

func (s *valsordaSuite) TestHomemadeCryptoFlag() {
	t := s.T()
	analyzer := ruletest.Analyzer(t, bug.NewAnalyzers, "", "no-homemade-crypto")
	if got := analyzer.Flags.Lookup("allowed").DefValue; got != "filippo.io/**" {
		t.Errorf("allowed flag default = %q, want filippo.io/**", got)
	}
}
