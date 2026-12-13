package risk_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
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
		ruletest.Case{Rule: "http-server-timeouts", Patterns: []string{"timeouts/app", "timeouts/plain"}},
		ruletest.Case{Rule: "http-listen-and-serve", Patterns: []string{"listen/app"}},
		ruletest.Case{Rule: "http-client-timeout", Patterns: []string{"client/app"}},
		ruletest.Case{Rule: "http-default-mux", Patterns: []string{"mux/app"}},
		ruletest.Case{Rule: "http-json-unknown-fields", Patterns: []string{"decoders/app"}},
		ruletest.Case{Rule: "http-json-trailing", Patterns: []string{"trailing/app"}},
		ruletest.Case{Rule: "http-server-error-helper", Patterns: []string{"errhelper/app", "errhelper/single", "errhelper/twohelpers"}},
		ruletest.Case{Rule: "http-server-timeouts", Settings: `{"fields": ["ReadTimeout"]}`, Patterns: []string{"timeouts/custom"}},
	)
}
