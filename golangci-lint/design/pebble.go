package design

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/contextsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

func checkPebbleWrapper(pass *analysis.Pass, pebble *contextsyntax.PebbleSettings) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		wraps := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			wraps = wraps || (ok && pebble.Method(pass, call, "Get", "Set", "Delete", "SingleDelete", "DeleteRange", "Merge"))
			return true
		})
		if !wraps {
			continue
		}
		for _, field := range fn.Type.Params.List {
			if !syntax.IsContext(pass.TypesInfo.TypeOf(field.Type)) {
				continue
			}
			for _, name := range field.Names {
				object := pass.TypesInfo.Defs[name]
				if !syntax.Mentions(fn.Body, func(ident *ast.Ident) bool { return pass.TypesInfo.Uses[ident] == object }) {
					pass.Reportf(name.Pos(), "Pebble get, set and delete take no context; drop %s", name.Name)
				}
			}
		}
	}
}
