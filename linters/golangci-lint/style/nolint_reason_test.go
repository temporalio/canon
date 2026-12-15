package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

func TestNolintReason(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "nolint_reason")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "nolint-reason")
	analysistest.Run(t, testdata, analyzer, "directives")
}
