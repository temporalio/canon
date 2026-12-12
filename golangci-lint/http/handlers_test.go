package http_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/http"
	"github.com/temporalio/lintx/internal/ruletest"
)

type ryerHttpSuite struct {
	parallelsuite.Suite[*ryerHttpSuite]
}

func TestRyerHttp(t *testing.T) {
	parallelsuite.Run(t, &ryerHttpSuite{})
}

func (s *ryerHttpSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCases(t, http.NewAnalyzers,
		ruletest.Case{Rule: "new-server", Patterns: []string{"newserver/ok", "newserver/bad", "newserver/nohttp", "newserver/grpc", "newserver/foreign"}},
		ruletest.Case{Rule: "routes-file", Patterns: []string{"routes/app", "routes/single", "routes/pair"}},
		ruletest.Case{Rule: "middleware-shape", Patterns: []string{"middleware/app"}},
		ruletest.Case{Rule: "json-helpers", Patterns: []string{"jsonhelpers/app", "jsonhelpers/single", "jsonhelpers/pair"}},
		ruletest.Case{Rule: "valid-method", Patterns: []string{"valid/app"}},
	)
}

func (s *ryerHttpSuite) TestSettings() {
	t := s.T()
	ruletest.RunCases(t, http.NewAnalyzers,
		ruletest.Case{Rule: "routes-file", Settings: `{"file": "routing.go"}`, Patterns: []string{"routes/custom"}},
	)
}
