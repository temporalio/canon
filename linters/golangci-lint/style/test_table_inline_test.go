package style_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

func TestTestTableInline(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "test_table_inline")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "test-table-inline")
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer, "tables")
}
