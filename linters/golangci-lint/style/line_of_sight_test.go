package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type ryerIdiomsSuite struct {
	parallelsuite.Suite[*ryerIdiomsSuite]
}

func TestRyerIdioms(t *testing.T) {
	parallelsuite.Run(t, &ryerIdiomsSuite{})
}

func (s *ryerIdiomsSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "idioms"), style.NewAnalyzers,
		ruletest.Case{Rule: "func-line-of-sight", Patterns: []string{"sight/lib"}},
	)
}
