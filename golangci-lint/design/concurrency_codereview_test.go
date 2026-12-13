package design_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/design"
	"github.com/temporalio/canon/internal/ruletest"
)

func TestConcurrencyCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "concurrency"), "codereview", "src")
	ruletest.RunCodereviewCases(t, design.NewAnalyzers, dir,
		ruletest.Case{Rule: "func-synchronous", Patterns: []string{"synchronous"}},
	)
}
