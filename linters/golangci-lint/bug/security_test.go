package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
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
		ruletest.Case{Rule: "crypto-constant-time", Patterns: []string{"compare"}},
		ruletest.Case{Rule: "crypto-homemade", Patterns: []string{"homemade"}},
		ruletest.Case{Rule: "crypto-manual-seed", Patterns: []string{"seeded"}},
	)
}

func (s *valsordaSuite) TestHomemadeCryptoFlag() {
	t := s.T()
	analyzer := ruletest.Analyzer(t, bug.NewAnalyzers, "", "crypto-homemade")
	if got := analyzer.Flags.Lookup("allowed").DefValue; got != "filippo.io/**" {
		t.Errorf("allowed flag default = %q, want filippo.io/**", got)
	}
}
