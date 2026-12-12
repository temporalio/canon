package context

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// pebbleSettings names Pebble's packages.
type pebbleSettings struct {
	// Packages are the import paths of Pebble's packages.
	Packages []string `json:"packages"`
}

func defaultPebble() *pebbleSettings {
	return &pebbleSettings{Packages: []string{"github.com/cockroachdb/pebble", "github.com/cockroachdb/pebble/v2"}}
}

func (p *pebbleSettings) method(pass *analysis.Pass, call *ast.CallExpr, names ...string) bool {
	callee := syntax.CallObject(pass, call)
	return callee != nil && callee.Pkg() != nil && slices.Contains(p.Packages, callee.Pkg().Path()) &&
		slices.Contains(names, callee.Name())
}

func checkPebbleIter(pass *analysis.Pass, pebble *pebbleSettings) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && pebble.method(pass, call, "NewIter") {
				pass.Reportf(call.Pos(), "use NewIterWithContext so the iteration honors the deadline")
			}
			return true
		})
	}
}

// contextPackage is the import path of the standard context package.
const contextPackage = "context"

func checkPebbleWrapper(pass *analysis.Pass, pebble *pebbleSettings) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		wraps := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			wraps = wraps || (ok && pebble.method(pass, call, "Get", "Set", "Delete", "SingleDelete", "DeleteRange", "Merge"))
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
