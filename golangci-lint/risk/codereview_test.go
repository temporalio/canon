package risk_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/golangci-lint/risk"
	"github.com/temporalio/canon/internal/ruletest"
)

func TestContextCodereviewRules(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(filepath.Join(analysistest.TestData(), "context"), "codereview", "src")
	ruletest.RunCodereviewCases(t, risk.NewAnalyzers, dir,
		ruletest.Case{Rule: "context-key-type", Patterns: []string{"contextkey"}},
	)
}
