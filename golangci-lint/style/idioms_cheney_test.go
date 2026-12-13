package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
)

type idiomsCheneySuite struct {
	parallelsuite.Suite[*idiomsCheneySuite]
}

func TestIdiomsCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &idiomsCheneySuite{})
}

func (s *idiomsCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "idioms"), style.NewAnalyzers,
		ruletest.Case{Rule: "func-return-early", Patterns: []string{"earlyreturn"}},
	)
}
