package risk

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// mutableGlobalsDoc explains what mutable-globals flags.
const mutableGlobalsDoc = "Flags a package-level variable, declared in a non-generated file, that some function or function " +
	"literal assigns to, increments, decrements or takes the address of, directly or through a field, index or " +
	"dereference. Package initialization runs once and is not a run-time change: package-level initializers, such " +
	"as one that takes a variable's address in another variable's initializer, and the bodies of init functions, " +
	"which the language runs as part of package initialization, are not followed, so a variable that only an init " +
	"function assigns is not flagged. Function literals in an init function are followed, since they may run " +
	"later. Calls of pointer methods are not followed."

func checkMutableGlobals(pass *analysis.Pass) {
	globals := map[types.Object]*ast.Ident{}
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			gen, _ := decl.(*ast.GenDecl)
			if gen == nil || gen.Tok != token.VAR {
				continue
			}
			for _, name := range syntax.SpecNames(gen) {
				if object := pass.TypesInfo.Defs[name]; object != nil {
					globals[object] = name
				}
			}
		}
	}
	reported := map[types.Object]bool{}
	report := func(expr ast.Expr) {
		object := syntax.IdentObject(pass, syntax.RootOf(expr))
		if name, ok := globals[object]; ok && !reported[object] {
			reported[object] = true
			pass.Reportf(name.Pos(), "package-level variable %s is modified at run time", name.Name)
		}
	}
	for _, file := range pass.Files {
		eachFunctionBody(file, func(body *ast.BlockStmt) { syntax.ModifiedTargets(body, report) })
	}
}

// eachFunctionBody calls visit for the body of each outermost function
// declaration or function literal in the file, leaving out package-level
// initializers and the bodies of init functions, which run once at package
// initialization. Function literals in an init function are visited, since
// they may run later.
func eachFunctionBody(file *ast.File, visit func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(node ast.Node) bool {
		switch fn := node.(type) {
		case *ast.FuncDecl:
			if fn.Recv == nil && fn.Name.Name == syntax.InitName {
				return true
			}
			if fn.Body != nil {
				visit(fn.Body)
			}
			return false
		case *ast.FuncLit:
			visit(fn.Body)
			return false
		}
		return true
	})
}
