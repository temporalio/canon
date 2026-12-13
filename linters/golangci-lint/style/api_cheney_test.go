package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type apiCheneySuite struct {
	parallelsuite.Suite[*apiCheneySuite]
}

func TestApiCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &apiCheneySuite{})
}

func (s *apiCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "api"), style.NewAnalyzers,
		ruletest.Case{Rule: "func-variadic-params", Patterns: []string{"variadic", "variadicmain", "variadictested"}},
	)
}
