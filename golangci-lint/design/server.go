package design

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/httpsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

const newServerName = "NewServer"

// returnsHandler reports whether the only result is an http.Handler.
func returnsHandler(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	results := syntax.FieldTypes(pass, fn.Type.Results)
	return len(results) == 1 && httpsyntax.HandlerType().Named(results[0])
}

func checkNewServer(pass *analysis.Pass) {
	for _, file := range httpsyntax.HttpFiles(pass) {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != newServerName || !usesHTTP(pass, fn) {
				continue
			}
			if !returnsHandler(pass, fn) {
				pass.Reportf(fn.Name.Pos(), "NewServer should return an http.Handler")
			}
			reportGlobalReads(pass, fn)
		}
	}
}

// usesHTTP reports whether the function's signature or body refers to
// anything from net/http: a NewServer that does not is a constructor of
// some other kind of server, not Ryer's HTTP service constructor.
func usesHTTP(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			obj := pass.TypesInfo.Uses[ident]
			found = found || obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == httpsyntax.NetHTTP
		}
		return !found
	})
	return found
}

// reportGlobalReads flags each package-level variable the function reads,
// of its own package or another, once. Variables of type error are
// sentinel values to compare with, not dependencies.
func reportGlobalReads(pass *analysis.Pass, fn *ast.FuncDecl) {
	reported := map[types.Object]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		variable, ok := pass.TypesInfo.Uses[ident].(*types.Var)
		if !ok || reported[variable] || !packageLevel(variable) || types.Identical(variable.Type(), syntax.ErrorType()) {
			return true
		}
		reported[variable] = true
		name := variable.Name()
		if variable.Pkg() != pass.Pkg {
			name = variable.Pkg().Name() + "." + name
		}
		pass.Reportf(ident.Pos(), "NewServer should take %s as an argument instead of reading a package-level variable", name)
		return true
	})
}

// packageLevel reports whether the variable is declared at package level.
func packageLevel(variable *types.Var) bool {
	return variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope()
}
