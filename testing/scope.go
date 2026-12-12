package testing

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/testsyntax"
)

// The suffixes and tags that mark test code.
const testGoSuffix = "_test.go"

const testBuildTag = "test_dep"

const testingPackage = "testing"

// dot separates a package path from the names qualified by it.
const dot = "."

// testCodeFiles returns the package's hand-written test code: _test.go files
// and files that build only with the test_dep tag.
func testCodeFiles(pass *analysis.Pass) []testsyntax.SourceFile {
	return slices.DeleteFunc(testsyntax.SourceFiles(pass), func(source testsyntax.SourceFile) bool { return !source.TestCode() })
}

// calleePackage returns the import path of the package declaring the
// function or method a call invokes, or "" when there is none.
func calleePackage(info *types.Info, call *ast.CallExpr) string {
	if callee := testsyntax.CalleeOf(info, call); callee != nil {
		return testsyntax.PackageOf(callee)
	}
	return ""
}
