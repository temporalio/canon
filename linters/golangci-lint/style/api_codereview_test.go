package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

func TestApiCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "api"), "codereview", "src")
	ruletest.RunCodereviewCases(t, style.NewAnalyzers, dir,
		ruletest.Case{Rule: "interface-unused", Patterns: []string{"unusedinterface"}},
		ruletest.Case{Rule: "func-named-results", Patterns: []string{"namedresults"}},
		ruletest.Case{Rule: "func-small-pointer-param", Patterns: []string{"smallpointer"}},
	)
}
