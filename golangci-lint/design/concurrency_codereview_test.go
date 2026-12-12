package design_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/design"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestConcurrencyCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "concurrency"), "codereview", "src")
	ruletest.RunCodereviewCases(t, design.NewAnalyzers, dir,
		ruletest.Case{Rule: "synchronous-functions", Patterns: []string{"synchronous"}},
	)
}
