package idioms_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/idioms"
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
	ruletest.RunCasesOnce(t, idioms.NewAnalyzers,
		ruletest.Case{Rule: "signature-layout", Patterns: []string{"signature"}},
	)
}
