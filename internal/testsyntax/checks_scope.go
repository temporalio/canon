package testsyntax

import (
	"go/ast"
	"go/types"
)

// Dot separates a package path from the names qualified by it.
const Dot = "."

// CalleePackage returns the import path of the package declaring the
// function or method a call invokes, or "" when there is none.
func CalleePackage(info *types.Info, call *ast.CallExpr) string {
	if callee := CalleeOf(info, call); callee != nil {
		return PackageOf(callee)
	}
	return ""
}
