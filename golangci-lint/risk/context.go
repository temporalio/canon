package risk

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/contextsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

func checkContextKeys(pass *analysis.Pass) {
	syntax.InspectSource(pass, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 || !syntax.IsFunc(syntax.CalledFunc(pass.TypesInfo, call), contextsyntax.StdContextPath, "WithValue") {
			return true
		}
		key := convertedFrom(pass.TypesInfo, call.Args[1])
		if !types.IsInterface(pass.TypesInfo.TypeOf(key)) && !unexportedNamed(pass.TypesInfo.TypeOf(key)) {
			pass.Reportf(key.Pos(), "context key should have an unexported named type, not %s", syntax.TypeString(pass, pass.TypesInfo.TypeOf(key)))
		}
		return true
	})
}

// convertedFrom returns the operand of conversions to interface types, such
// as any(x), and expr itself otherwise.
func convertedFrom(info *types.Info, expr ast.Expr) ast.Expr {
	for {
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() || !types.IsInterface(info.TypeOf(call.Fun)) {
			return expr
		}
		expr = call.Args[0]
	}
}

func unexportedNamed(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && !named.Obj().Exported()
}
