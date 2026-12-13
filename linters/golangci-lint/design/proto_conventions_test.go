package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

type protoConventionsSuite struct {
	parallelsuite.Suite[*protoConventionsSuite]
}

func TestProtoConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &protoConventionsSuite{})
}

func (s *protoConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "proto"), design.NewAnalyzers,
		"proto-core-api",
		"proto-conversion-error",
		"proto-import-edge",
	)
}
