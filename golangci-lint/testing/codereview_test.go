package testing_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/testing"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(analysistest.TestData(), "codereview", "src")
	ruletest.RunCodereviewCases(t, topic.NewAnalyzers, dir,
		ruletest.Case{Rule: "test-failure-message", Patterns: []string{"failuremessage"}},
		ruletest.Case{Rule: "got-before-want", Patterns: []string{"gotbeforewant"}},
	)
}
