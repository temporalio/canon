package api_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/api"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(analysistest.TestData(), "codereview", "src")
	ruletest.RunCodereviewCases(t, topic.NewAnalyzers, dir,
		ruletest.Case{Rule: "return-concrete-type", Patterns: []string{"returnconcrete"}},
		ruletest.Case{Rule: "unused-interface", Patterns: []string{"unusedinterface"}},
		ruletest.Case{Rule: "interface-for-mock", Patterns: []string{"interfacemock"}},
		ruletest.Case{Rule: "named-results", Patterns: []string{"namedresults"}},
		ruletest.Case{Rule: "pointer-to-small-value", Patterns: []string{"smallpointer"}},
	)
}
