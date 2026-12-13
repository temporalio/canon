package entrypoint

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

// isConversion reports whether the call expression is a type conversion
// such as int(code), which calls nothing.
func IsConversion(pass *analysis.Pass, call *ast.CallExpr) bool {
	return pass.TypesInfo.Types[call.Fun].IsType()
}
