package risk

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/contextsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

func checkPebbleIter(pass *analysis.Pass, pebble *contextsyntax.PebbleSettings) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && pebble.Method(pass, call, "NewIter") {
				pass.Reportf(call.Pos(), "use NewIterWithContext so the iteration honors the deadline")
			}
			return true
		})
	}
}
