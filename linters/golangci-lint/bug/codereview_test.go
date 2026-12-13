package bug_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

func TestConcurrencyCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "concurrency"), "codereview", "src")
	ruletest.RunCodereviewCases(t, bug.NewAnalyzers, dir,
		ruletest.Case{Rule: "lock-copy", Patterns: []string{"copylock"}},
	)
}
