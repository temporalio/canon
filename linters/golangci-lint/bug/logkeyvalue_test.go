package bug_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

func TestLogKeyValue(t *testing.T) {
	t.Parallel()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "logging"), bug.NewAnalyzers,
		ruletest.Case{Rule: "log-key-value", Patterns: []string{"log-key-value"}},
	)
}
