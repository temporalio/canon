package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type repoConventionsIdiomsSuite struct {
	parallelsuite.Suite[*repoConventionsIdiomsSuite]
}

func TestRepoConventionsIdioms(t *testing.T) {
	parallelsuite.Run(t, &repoConventionsIdiomsSuite{})
}

func (s *repoConventionsIdiomsSuite) TestSourceRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "idioms"), style.NewAnalyzers,
		ruletest.Case{Rule: "signature-layout", Patterns: []string{"signature"}},
	)
}
