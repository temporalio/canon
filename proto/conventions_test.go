package proto_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/internal/ruletest"
	topic "github.com/temporalio/lintx/proto"
)

type conventionsSuite struct {
	parallelsuite.Suite[*conventionsSuite]
}

func TestConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &conventionsSuite{})
}

func (s *conventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), topic.NewAnalyzers,
		"core-api-no-proto",
		"proto-conversion-error",
		"proto-convert-location",
		"proto-import-edge",
		"proto-time-unix-nanos",
	)
}
