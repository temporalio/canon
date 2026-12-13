package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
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
		"lock-named-mutex",
		"lock-unguarded-fields",
	)
}
