package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type ryerHttpSuite struct {
	parallelsuite.Suite[*ryerHttpSuite]
}

func TestRyerHttp(t *testing.T) {
	parallelsuite.Run(t, &ryerHttpSuite{})
}

func (s *ryerHttpSuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCasesIn(t, filepath.Join(analysistest.TestData(), "http"), design.NewAnalyzers,
		ruletest.Case{Rule: "http-server-constructor", Patterns: []string{"newserver/ok", "newserver/bad", "newserver/nohttp", "newserver/grpc", "newserver/foreign"}},
		ruletest.Case{Rule: "http-valid-method", Patterns: []string{"valid/app"}},
	)
}
