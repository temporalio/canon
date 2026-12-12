package http_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/http"
	"github.com/temporalio/lintx/internal/ruletest"
)

type edwardsSuite struct {
	parallelsuite.Suite[*edwardsSuite]
}

func TestEdwardsRules(t *testing.T) {
	parallelsuite.Run(t, &edwardsSuite{})
}

func (s *edwardsSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "server-timeouts", Patterns: []string{"timeouts/app", "timeouts/plain"}},
		ruletest.Case{Rule: "no-listen-and-serve", Patterns: []string{"listen/app"}},
		ruletest.Case{Rule: "client-timeout", Patterns: []string{"client/app"}},
		ruletest.Case{Rule: "no-default-mux", Patterns: []string{"mux/app"}},
		ruletest.Case{Rule: "disallow-unknown-fields", Patterns: []string{"decoders/app"}},
		ruletest.Case{Rule: "trailing-json", Patterns: []string{"trailing/app"}},
		ruletest.Case{Rule: "server-error-helper", Patterns: []string{"errhelper/app", "errhelper/single", "errhelper/twohelpers"}},
		ruletest.Case{Rule: "no-global-dependencies", Patterns: []string{"globals/app"}},
		ruletest.Case{Rule: "server-timeouts", Settings: `{"fields": ["ReadTimeout"]}`, Patterns: []string{"timeouts/custom"}},
		ruletest.Case{Rule: "no-global-dependencies", Settings: `{"immutableInitializers": ["globals/custom.newHandlers"]}`, Patterns: []string{"globals/custom"}},
	)
}
