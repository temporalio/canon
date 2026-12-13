package risk

import (
	"go/ast"
	"go/build/constraint"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/errorsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// testBuildTag is the build tag the convention gives test utility files and
// test-only types "to exclude them from production builds".
const testBuildTag = "test_dep"

// requiresTag reports whether the file's //go:build constraint is false
// without tag, both when every other tag is set and when none is: the file
// is built only with tag.
func requiresTag(file *ast.File, tag string) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if expr, err := constraint.Parse(comment.Text); err == nil {
				return !expr.Eval(func(other string) bool { return other != tag }) &&
					!expr.Eval(func(string) bool { return false })
			}
		}
	}
	return false
}

// crashMethods are the logger methods the convention's invariant table uses in
// place of panic: Fatal for data corruption, DPanic for a bug that must not
// crash production.
func crashMethods() []string { return []string{"Fatal", "DPanic"} }

// isLogger reports whether t is a logger that can stand in for panic: its
// named type ends in Logger and has a Fatal or DPanic method. A logger with
// neither leaves panic as the convention's only way to stop on a broken
// invariant.
func isLogger(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil || !strings.HasSuffix(named.Obj().Name(), "Logger") {
		return false
	}
	return slices.ContainsFunc(crashMethods(), func(name string) bool {
		method, _, _ := types.LookupFieldOrMethod(named, true, nil, name)
		_, isMethod := method.(*types.Func)
		return isMethod
	})
}

func hasLogger(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	for _, param := range fn.Type.Params.List {
		if isLogger(pass.TypesInfo.TypeOf(param.Type)) {
			return true
		}
	}
	structType := syntax.StructOf(syntax.ReceiverType(pass, fn))
	if structType == nil {
		return false
	}
	for field := range structType.Fields() {
		if isLogger(field.Type()) {
			return true
		}
	}
	return false
}

func checkPanicWithLogger(pass *analysis.Pass) {
	if syntax.IsTestSupport(pass) {
		return
	}
	production := slices.DeleteFunc(syntax.Production(pass.Fset, pass.Files), func(file *ast.File) bool {
		return requiresTag(file, testBuildTag)
	})
	for _, fn := range syntax.FuncDecls(production) {
		if !hasLogger(pass, fn) {
			continue
		}
		recovered := priorRecoverResults(pass, fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !syntax.IsBuiltin(pass, call, errorsyntax.BuiltinPanic) {
				return true
			}
			if len(call.Args) == 1 && (isRecoverCall(pass, call.Args[0]) || syntax.NamesOneOf(pass, call.Args[0], recovered)) {
				return true
			}
			pass.Reportf(call.Pos(), "use the logger instead of panic")
			return true
		})
	}
}

// isRecoverCall reports whether expr is a call of the builtin recover.
func isRecoverCall(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	return ok && syntax.IsBuiltin(pass, call, "recover")
}

// priorRecoverResults returns the variables body assigns the result of
// recover() to.
func priorRecoverResults(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	recovered := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return true
		}
		for i, rhs := range assign.Rhs {
			ident, ok := assign.Lhs[i].(*ast.Ident)
			if object := pass.TypesInfo.ObjectOf(ident); ok && object != nil && isRecoverCall(pass, rhs) {
				recovered[object] = true
			}
		}
		return true
	})
	return recovered
}
