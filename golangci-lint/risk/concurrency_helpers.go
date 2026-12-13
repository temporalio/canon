package risk

import (
	"go/ast"
)

// calledIdent returns the identifier a call calls, or nil.
func calledIdent(call *ast.CallExpr) *ast.Ident {
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return ident
}

// Import paths the rules look for.
const concurrencyTestingPath = "testing"
