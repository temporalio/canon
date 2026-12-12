package errors_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/errors"
	"github.com/temporalio/lintx/internal/ruletest"
)

type cheneySuite struct {
	parallelsuite.Suite[*cheneySuite]
}

func TestCheneyRules(t *testing.T) {
	parallelsuite.Run(t, &cheneySuite{})
}

func (s *cheneySuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "handle-errors-once", Patterns: []string{"handleonce", "handlebranch"}},
		ruletest.Case{Rule: "wrap-errors", Patterns: []string{"wraperrors"}},
		ruletest.Case{Rule: "no-error-text-inspection", Patterns: []string{"errortext"}},
		ruletest.Case{Rule: "no-exported-sentinel-errors", Patterns: []string{"exportedsentinels"}},
		ruletest.Case{Rule: "assert-error-behaviour", Patterns: []string{"assertbehaviour"}},
		ruletest.Case{Rule: "wrap-errors", Settings: `{"extraIgnoreSigs": ["wrapdep.NewNotFound("]}`, Patterns: []string{"wrapextra"}},
		ruletest.Case{Rule: "wrap-errors", Settings: `{"ignoreSigs": ["wrapdep.New"]}`, Patterns: []string{"wrapreplace"}},
	)
}

func (s *cheneySuite) TestWrapErrorsInModule() {
	t := s.T()
	loaded := ruletest.LoadModule(t, filepath.Join(analysistest.TestData(), "modwrap"))
	ruletest.Run(t, loaded, ruletest.Analyzer(t, topic.NewAnalyzers, "", "wrap-errors"), "example.com/modwrap/b")
}
