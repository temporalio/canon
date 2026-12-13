package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type optionsConventionsSuite struct {
	parallelsuite.Suite[*optionsConventionsSuite]
}

func TestOptionsConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &optionsConventionsSuite{})
}

func (s *optionsConventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), filepath.Join(analysistest.TestData(), "options"), style.NewAnalyzers,
		"options-field-doc",
		"options-file",
		"options-pointer-tristate",
		"options-struct-name",
	)
}
