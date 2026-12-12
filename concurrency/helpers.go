package concurrency

import (
	"go/ast"
)

// calledIdent returns the identifier a call calls, or nil.
func calledIdent(call *ast.CallExpr) *ast.Ident {
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return ident
}

// dot separates path elements and qualified names, and names a dot
// import.
const dot = "."

// identOf returns expr if it is an identifier, or nil.
func identOf(expr ast.Expr) *ast.Ident {
	ident, _ := expr.(*ast.Ident)
	return ident
}

// Import paths the rules look for.
const testingPath = "testing"

// newBuiltin is the name of the built-in function new.
const newBuiltin = "new"
