package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/types"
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
	callee := calleeFunc(pass, call)
	return callee != nil && callee.Pkg() != nil && slices.Contains(p.Packages, callee.Pkg().Path()) &&
		slices.Contains(names, callee.Name())
}

func pebbleRules() []goRule {
	iterPebble, wrapperPebble := defaultPebble(), defaultPebble()
	return []goRule{
		{
			info:    rule.Info{ID: "pebble-iter-context", Source: conventionSource, Class: rule.Risk, Family: "context", Summary: "Pebble iteration uses NewIterWithContext"},
			doc:     "Flags calls to Pebble's NewIter. Settings: packages, Pebble's import paths.",
			options: iterPebble,
			check:   func(pass *analysis.Pass) { checkPebbleIter(pass, iterPebble) },
		},
		{
			info: rule.Info{ID: "pebble-no-context-wrapper", Source: conventionSource, Class: rule.Design, Family: "context", Summary: "wrappers around Pebble get, set and delete take no context"},
			doc: "Flags a context.Context parameter of a function that calls Pebble's Get, Set, Delete, " +
				"SingleDelete, DeleteRange or Merge and uses the context nowhere. Settings: packages.",
			options: wrapperPebble,
			check:   func(pass *analysis.Pass) { checkPebbleWrapper(pass, wrapperPebble) },
		},
	}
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

func isContext(t types.Type) bool {
	named := syntax.NamedOf(t)
	return named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == contextPackage && named.Obj().Name() == "Context"
}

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
			if !isContext(pass.TypesInfo.TypeOf(field.Type)) {
				continue
			}
			for _, name := range field.Names {
				object := pass.TypesInfo.Defs[name]
				if !mentions(fn.Body, func(ident *ast.Ident) bool { return pass.TypesInfo.Uses[ident] == object }) {
					pass.Reportf(name.Pos(), "Pebble get, set and delete take no context; drop %s", name.Name)
				}
			}
		}
	}
}
