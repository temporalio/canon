package errorsyntax

import (
	"go/ast"
	"go/token"
)

// isAddressOf reports whether the expression is an &-expression.
func IsAddressOf(expr ast.Expr) bool {
	unary, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	return unary != nil && unary.Op == token.AND
}
