package design

import (
	"go/ast"
)

// identOf returns expr if it is an identifier, or nil.
func identOf(expr ast.Expr) *ast.Ident {
	ident, _ := expr.(*ast.Ident)
	return ident
}
