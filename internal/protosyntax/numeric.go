package protosyntax

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// appendBuiltin is the name of the built-in that extends a slice.
const AppendBuiltin = "append"

// isBuiltin reports whether expr names the builtin function name.
func IsBuiltin(pass *analysis.Pass, expr ast.Expr, name string) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || ident.Name != name {
		return false
	}
	_, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return builtin
}
