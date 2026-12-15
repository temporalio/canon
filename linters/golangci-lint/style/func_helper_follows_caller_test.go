package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type funcHelperFollowsCallerSuite struct {
	parallelsuite.Suite[*funcHelperFollowsCallerSuite]
}

func TestFuncHelperFollowsCaller(t *testing.T) {
	parallelsuite.Run(t, &funcHelperFollowsCallerSuite{})
}

func (s *funcHelperFollowsCallerSuite) TestHelperOrder() {
	testdata := filepath.Join(analysistest.TestData(), "func_helper_follows_caller")
	analyzer := ruletest.Analyzer(s.T(), style.NewAnalyzers, "", "func-helper-follows-caller")
	analysistest.Run(s.T(), testdata, analyzer, "order", "initializers")
}
