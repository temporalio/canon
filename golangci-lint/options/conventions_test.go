package options_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/options"
	"github.com/temporalio/lintx/internal/ruletest"
)

type conventionsSuite struct {
	parallelsuite.Suite[*conventionsSuite]
}

func TestConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &conventionsSuite{})
}

func (s *conventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), topic.NewAnalyzers,
		"ensure-defaults-first",
		"options-ensure-defaults",
		"options-field-doc",
		"options-file",
		"options-pointer-tristate",
		"options-struct-name",
		"required-params-positional",
	)
}
