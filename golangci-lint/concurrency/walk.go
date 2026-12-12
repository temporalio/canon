package concurrency

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// testFileSuffix marks a test file.
const testFileSuffix = "_test.go"

// qualifierSeparator separates a package path from a name, and a type name from a method.
const qualifierSeparator = "."

// visitProduction is visit restricted to files that are not tests.
func visitProduction(pass *analysis.Pass, inspect func(node ast.Node, stack []ast.Node)) {
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		if !strings.HasSuffix(pass.Fset.Position(node.Pos()).Filename, testFileSuffix) {
			inspect(node, stack)
		}
	})
}
