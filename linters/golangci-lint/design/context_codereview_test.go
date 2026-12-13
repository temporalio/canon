package design_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/design"
)

func TestContextCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "context"), "codereview", "src")
	ruletest.RunCodereviewCases(t, design.NewAnalyzers, dir,
		ruletest.Case{Rule: "context-in-struct", Patterns: []string{"contextstruct", "contextstructnone"}},
		ruletest.Case{Rule: "context-custom-type", Patterns: []string{"customcontext", "customcontextnone"}},
		ruletest.Case{Rule: "context-in-struct", Settings: `{"exemptFields": ["custom"]}`, Patterns: []string{"contextstructcustom"}},
	)
}
