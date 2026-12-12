package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
)

type concurrencyConventionsSuite struct {
	parallelsuite.Suite[*concurrencyConventionsSuite]
}

func TestConcurrencyConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &concurrencyConventionsSuite{})
}

func (s *concurrencyConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "concurrency"), style.NewAnalyzers,
		"locked-suffix-earned",
		"mutex-embedded-in-mu",
		"no-named-mutex",
		"unguarded-fields-outside-mu",
	)
}
