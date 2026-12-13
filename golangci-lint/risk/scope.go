package risk

import (
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/testsyntax"
)

const testingPackage = "testing"

// testCodeFiles returns the package's hand-written test code: _test.go files
// and files that build only with the test_dep tag.
func testCodeFiles(pass *analysis.Pass) []testsyntax.SourceFile {
	return slices.DeleteFunc(testsyntax.SourceFiles(pass), func(source testsyntax.SourceFile) bool { return !source.TestCode() })
}
