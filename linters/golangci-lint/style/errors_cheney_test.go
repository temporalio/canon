package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type errorsCheneySuite struct {
	parallelsuite.Suite[*errorsCheneySuite]
}

func TestErrorsCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &errorsCheneySuite{})
}

func (s *errorsCheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "errors"), style.NewAnalyzers,
		ruletest.Case{Rule: "error-handle-once", Patterns: []string{"handleonce", "handlebranch"}},
		ruletest.Case{Rule: "error-wrap", Patterns: []string{"wraperrors"}},
		ruletest.Case{Rule: "error-wrap", Settings: `{"extraIgnoreSigs": ["wrapdep.NewNotFound("]}`, Patterns: []string{"wrapextra"}},
		ruletest.Case{Rule: "error-wrap", Settings: `{"ignoreSigs": ["wrapdep.New"]}`, Patterns: []string{"wrapreplace"}},
	)
}

func (s *errorsCheneySuite) TestWrapErrorsInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(filepath.Join(analysistest.TestData(), "errors"), "modwrap"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, style.NewAnalyzers, "", "error-wrap"), "example.com/modwrap/b")
}
