package bug

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

// dot separates a package path from a name, and a type name from a method.
const idiomsDot = "."

// isConstant reports whether expr is a constant expression.
func isConstant(pass *analysis.Pass, expr ast.Expr) bool {
	return pass.TypesInfo.Types[expr].Value != nil
}
