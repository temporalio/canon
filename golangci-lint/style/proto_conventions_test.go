package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/style"
	"github.com/temporalio/canon/internal/ruletest"
)

type protoConventionsSuite struct {
	parallelsuite.Suite[*protoConventionsSuite]
}

func TestProtoConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &protoConventionsSuite{})
}

func (s *protoConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "proto"), style.NewAnalyzers,
		"proto-convert-location",
	)
}
