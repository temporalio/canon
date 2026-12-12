package risk

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// calleeIs reports whether call calls the function or method name declared
// in the package with path packagePath.
func calleeIs(pass *analysis.Pass, call *ast.CallExpr, packagePath, name string) bool {
	callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return ok && callee.Pkg() != nil && callee.Pkg().Path() == packagePath && callee.Name() == name
}
