package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/style"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestDocsCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "docs"), "codereview", "src")
	ruletest.RunCodereviewCases(t, style.NewAnalyzers, dir,
		ruletest.Case{Rule: "doc-comment-sentence", Patterns: []string{"docsentence", "docsentencepkg", "docsentencemain", "pkggen"}},
	)
}
