package risk

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

func checkAtomicFunctions(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, _ []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := syntax.CalleeFunc(pass, call)
		if fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "sync/atomic" && fn.Signature().Recv() == nil {
			pass.Reportf(call.Pos(), "atomic.%s on a plain value lets other code access it non-atomically; use an atomic type such as atomic.Int64", fn.Name())
		}
	})
}
