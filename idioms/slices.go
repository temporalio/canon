package idioms

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func checkEmptySlices(pass *analysis.Pass) {
	flag := func(values []ast.Expr) {
		for _, value := range values {
			literal, ok := ast.Unparen(value).(*ast.CompositeLit)
			if !ok || len(literal.Elts) > 0 {
				continue
			}
			if _, isSlice := pass.TypesInfo.TypeOf(literal).Underlying().(*types.Slice); isSlice {
				pass.Reportf(literal.Pos(), "declare an empty slice with var s []T; a literal makes it non-nil")
			}
		}
	}
	syntax.InspectSource(pass, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			if node.Tok == token.DEFINE {
				flag(node.Rhs)
			}
		case *ast.ValueSpec:
			flag(node.Values)
		}
		return true
	})
}
