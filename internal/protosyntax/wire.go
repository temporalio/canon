package protosyntax

import (
	"go/ast"
)

// sameValue returns the variable whose value, or an element of it, expr
// is: x for x, x[i], *x or &x, or the expression itself otherwise.
func SameValue(expr ast.Expr) ast.Expr {
	switch node := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return SameValue(node.X)
	case *ast.StarExpr:
		return SameValue(node.X)
	case *ast.UnaryExpr:
		return SameValue(node.X)
	}
	return ast.Unparen(expr)
}
