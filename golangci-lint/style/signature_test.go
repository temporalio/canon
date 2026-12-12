package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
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
