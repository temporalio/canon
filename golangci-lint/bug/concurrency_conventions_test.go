package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

type concurrencyConventionsSuite struct {
	parallelsuite.Suite[*concurrencyConventionsSuite]
}

func TestConcurrencyConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyConventionsSuite{})
}

func (s *concurrencyConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "concurrency"), bug.NewAnalyzers,
		"guarded-fields-in-mu",
		"lock-unlock-paired",
		"locked-caller-holds-lock",
		"locked-no-relock",
		"mu-read-needs-lock",
		"mu-write-needs-lock",
		"rlocked-caller-holds-lock",
	)
}
