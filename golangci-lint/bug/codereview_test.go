package bug_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestConcurrencyCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "concurrency"), "codereview", "src")
	ruletest.RunCodereviewCases(t, bug.NewAnalyzers, dir,
		ruletest.Case{Rule: "copy-lock", Patterns: []string{"copylock"}},
	)
}
