package style_test

import (
	"os"
	"os/exec"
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
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer, "worked", "reorder", "carriage", "constructors", "siblings")

	// Load the fixed sources as a fresh package. This also type-checks them.
	fixed := t.TempDir()
	for _, name := range []string{"worked/cache.go", "reorder/ledger.go", "carriage/item.go", "constructors/widget.go", "siblings/jobs.go"} {
		golden, err := os.ReadFile(filepath.Join(testdata, "src", name+".golden"))
		require.NoError(t, err)
		destination := filepath.Join(fixed, "src", name)
		require.NoError(t, os.MkdirAll(filepath.Dir(destination), 0o755))
		clean := strings.ReplaceAll(string(golden), "// want", "// fixed")
		require.NoError(t, os.WriteFile(destination, []byte(clean), 0o644))
	}
	analysistest.Run(t, fixed, analyzer, "worked", "reorder", "carriage", "constructors", "siblings")
}

func TestFileOrderFixSafety(t *testing.T) {
	t.Parallel()
	testdata := filepath.Join(analysistest.TestData(), "file_order")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "file-order")
	for _, pkg := range []string{"initialization", "pinned", "merge_doc", "same_line", "footer"} {
		t.Run(pkg, func(t *testing.T) {
			for _, result := range analysistest.Run(t, testdata, analyzer, pkg) {
				require.NotEmpty(t, result.Diagnostics)
				for _, diagnostic := range result.Diagnostics {
					require.Empty(t, diagnostic.SuggestedFixes)
				}
			}
		})
	}
}

func TestFileOrderCgo(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "env", "CGO_ENABLED")
	enabled, err := cmd.Output()
	require.NoError(t, err)
	if strings.TrimSpace(string(enabled)) != "1" {
		t.Skip("cgo is disabled")
	}
	testdata := filepath.Join(analysistest.TestData(), "file_order")
	analyzer := ruletest.Analyzer(t, style.NewAnalyzers, "", "file-order")
	analysistest.Run(t, testdata, analyzer, "cgo_order")
}
