package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

func TestTestingCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "testing"), "codereview", "src")
	ruletest.RunCodereviewCases(t, style.NewAnalyzers, dir,
		ruletest.Case{Rule: "test-failure-message", Patterns: []string{"failuremessage"}},
		ruletest.Case{Rule: "test-got-before-want", Patterns: []string{"gotbeforewant"}},
	)
}
