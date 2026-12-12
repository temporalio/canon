package context_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/context"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(analysistest.TestData(), "codereview", "src")
	ruletest.RunCodereviewCases(t, topic.NewAnalyzers, dir,
		ruletest.Case{Rule: "context-in-struct", Patterns: []string{"contextstruct", "contextstructnone"}},
		ruletest.Case{Rule: "custom-context-type", Patterns: []string{"customcontext", "customcontextnone"}},
		ruletest.Case{Rule: "context-key-type", Patterns: []string{"contextkey"}},
		ruletest.Case{Rule: "context-in-struct", Settings: `{"exemptFields": ["custom"]}`, Patterns: []string{"contextstructcustom"}},
	)
}
