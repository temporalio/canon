package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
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
