package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

func TestFileOrder(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "file_order")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "file-order")
	analysistest.Run(t, testdata, analyzer, "worked", "suite", "command", "clean", "negative")
}
