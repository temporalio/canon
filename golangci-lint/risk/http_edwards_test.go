package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/risk"
	"github.com/temporalio/lintx/internal/ruletest"
)

type httpEdwardsSuite struct {
	parallelsuite.Suite[*httpEdwardsSuite]
}

func TestHttpEdwardsRules(t *testing.T) {
	parallelsuite.Run(t, &httpEdwardsSuite{})
}

func (s *httpEdwardsSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "http"), risk.NewAnalyzers,
		ruletest.Case{Rule: "server-timeouts", Patterns: []string{"timeouts/app", "timeouts/plain"}},
		ruletest.Case{Rule: "no-listen-and-serve", Patterns: []string{"listen/app"}},
		ruletest.Case{Rule: "client-timeout", Patterns: []string{"client/app"}},
		ruletest.Case{Rule: "no-default-mux", Patterns: []string{"mux/app"}},
		ruletest.Case{Rule: "disallow-unknown-fields", Patterns: []string{"decoders/app"}},
		ruletest.Case{Rule: "trailing-json", Patterns: []string{"trailing/app"}},
		ruletest.Case{Rule: "server-error-helper", Patterns: []string{"errhelper/app", "errhelper/single", "errhelper/twohelpers"}},
		ruletest.Case{Rule: "server-timeouts", Settings: `{"fields": ["ReadTimeout"]}`, Patterns: []string{"timeouts/custom"}},
	)
}
