package idioms_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/idioms"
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
	ruletest.RunCases(t, idioms.NewAnalyzers,
		ruletest.Case{Rule: "line-of-sight", Patterns: []string{"sight/lib"}},
	)
}
