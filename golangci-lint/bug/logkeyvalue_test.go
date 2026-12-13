package bug_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/bug"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestLogKeyValue(t *testing.T) {
	t.Parallel()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "logging"), bug.NewAnalyzers,
		ruletest.Case{Rule: "log-key-value", Patterns: []string{"log-key-value"}},
	)
}
