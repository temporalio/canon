package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type httpEdwardsSuite struct {
	parallelsuite.Suite[*httpEdwardsSuite]
}

func TestHttpEdwardsRules(t *testing.T) {
	parallelsuite.Run(t, &httpEdwardsSuite{})
}

func (s *httpEdwardsSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "http"), design.NewAnalyzers,
		ruletest.Case{Rule: "global-dependencies", Patterns: []string{"globals/app"}},
		ruletest.Case{Rule: "global-dependencies", Settings: `{"immutableInitializers": ["globals/custom.newHandlers"]}`, Patterns: []string{"globals/custom"}},
	)
}
