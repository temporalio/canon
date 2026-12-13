package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type apiCheneySuite struct {
	parallelsuite.Suite[*apiCheneySuite]
}

func TestApiCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &apiCheneySuite{})
}

func (s *apiCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "api"), design.NewAnalyzers,
		ruletest.Case{Rule: "func-distinct-params", Patterns: []string{"distinctparams", "distinctdep"}},
		ruletest.Case{Rule: "func-nil-arguments", Patterns: []string{"nilargs"}},
		ruletest.Case{Rule: "interface-narrow-params", Patterns: []string{"narrowparams"}},
		ruletest.Case{Rule: "type-useful-zero-value", Patterns: []string{"zerovalue"}},
	)
}
