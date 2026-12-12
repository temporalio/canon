package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestApiCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "api"), "codereview", "src")
	ruletest.RunCodereviewCases(t, style.NewAnalyzers, dir,
		ruletest.Case{Rule: "unused-interface", Patterns: []string{"unusedinterface"}},
		ruletest.Case{Rule: "named-results", Patterns: []string{"namedresults"}},
		ruletest.Case{Rule: "pointer-to-small-value", Patterns: []string{"smallpointer"}},
	)
}
