package design_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

type protoConventionsSuite struct {
	parallelsuite.Suite[*protoConventionsSuite]
}

func TestProtoConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &protoConventionsSuite{})
}

func (s *protoConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "proto"), design.NewAnalyzers,
		"core-api-no-proto",
		"proto-conversion-error",
		"proto-import-edge",
	)
}
