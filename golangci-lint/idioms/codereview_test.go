package idioms_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/idioms"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(analysistest.TestData(), "codereview", "src")
	ruletest.RunCodereviewCases(t, topic.NewAnalyzers, dir,
		ruletest.Case{Rule: "empty-slice-literal", Patterns: []string{"emptyslice"}},
		ruletest.Case{Rule: "indent-error-flow", Patterns: []string{"indenterror"}},
	)
}
