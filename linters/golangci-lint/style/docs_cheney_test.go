package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type docsCheneySuite struct {
	parallelsuite.Suite[*docsCheneySuite]
}

func TestDocsCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &docsCheneySuite{})
}

func (s *docsCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "docs"), style.NewAnalyzers,
		ruletest.Case{Rule: "comment-why-not-what", Patterns: []string{"commentwhy"}},
		ruletest.Case{Rule: "comment-rewrite", Patterns: []string{"apology"}},
	)
}
