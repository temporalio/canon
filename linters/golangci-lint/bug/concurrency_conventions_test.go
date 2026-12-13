package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

type concurrencyConventionsSuite struct {
	parallelsuite.Suite[*concurrencyConventionsSuite]
}

func TestConcurrencyConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyConventionsSuite{})
}

func (s *concurrencyConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "concurrency"), bug.NewAnalyzers,
		"lock-guarded-fields",
		"lock-unlock-paired",
		"locked-caller-holds-lock",
		"locked-no-relock",
		"lock-mu-read",
		"lock-mu-write",
		"rlocked-caller-holds-lock",
	)
}
