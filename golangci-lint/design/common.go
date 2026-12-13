package design

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

// Strings the package's rules use in several places.
// testSuffix ends the name of every Go test file.
const testSuffix = "_test.go"

// testTail ends the names of external test packages and of test files
// without their extension.
const testTail = "_test"

// fileName returns the name of the file holding node.
func fileName(pass *analysis.Pass, node ast.Node) string {
	return pass.Fset.File(node.Pos()).Name()
}
