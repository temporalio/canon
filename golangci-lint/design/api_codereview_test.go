package design_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestApiCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "api"), "codereview", "src")
	ruletest.RunCodereviewCases(t, design.NewAnalyzers, dir,
		ruletest.Case{Rule: "func-concrete-result", Patterns: []string{"returnconcrete"}},
		ruletest.Case{Rule: "interface-for-mock", Patterns: []string{"interfacemock"}},
	)
}
