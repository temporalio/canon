package style_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

func TestFileOrder(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "file_order")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "file-order")
	analysistest.Run(t, testdata, analyzer, "worked", "suite", "command", "clean", "negative", "references", "hidden", "dot")
}

func TestFileOrderFix(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "file_order")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "file-order")
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer, "worked", "reorder")

	// Load the fixed sources as a fresh package. This also type-checks them.
	fixed := t.TempDir()
	for _, name := range []string{"worked/cache.go", "reorder/ledger.go"} {
		golden, err := os.ReadFile(filepath.Join(testdata, "src", name+".golden"))
		require.NoError(t, err)
		destination := filepath.Join(fixed, "src", name)
		require.NoError(t, os.MkdirAll(filepath.Dir(destination), 0o755))
		clean := strings.ReplaceAll(string(golden), "// want", "// fixed")
		require.NoError(t, os.WriteFile(destination, []byte(clean), 0o644))
	}
	analysistest.Run(t, fixed, analyzer, "worked", "reorder")
}

func TestFileOrderFixSafety(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "file_order")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "file-order")
	for _, result := range analysistest.Run(t, testdata, analyzer, "initialization", "pinned") {
		require.NotEmpty(t, result.Diagnostics)
		for _, diagnostic := range result.Diagnostics {
			require.Empty(t, diagnostic.SuggestedFixes)
		}
	}
}
