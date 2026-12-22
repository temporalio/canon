package design

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/contextsyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
)

const coreNoContextID = "core-no-context"

func coreNoContextRule() syntax.Definition {
	info := rule.Info{
		ID:      coreNoContextID,
		Family:  "core",
		Source:  "Functional core, imperative shell",
		Class:   rule.Design,
		Summary: "core packages take no context; return effects for the shell to perform",
	}
	return syntax.Definition{Info: info, Build: func() *analysis.Analyzer {
		analyzer := syntax.NewAnalyzer(info,
			"Checks uses of objects from context in production code in packages matching core-dirs (default internal/domain). "+
				"Set allow-context-parameters to allow context in signatures and direct forwarding to other core functions.", nil)
		settings := setting.PlainFlags(analyzer, coreNoContextSettings{coreDirs: defaultCoreDirs()}, nil)
		analyzer.Run = setting.Run(settings, checkCoreNoContext)
		return analyzer
	}}
}

func checkCoreNoContext(pass *analysis.Pass, settings coreNoContextSettings) {
	pkg := pass.Pkg.Path()
	module := syntax.ModulePath(pass)
	if module == "" || !settings.isCore(rule.ImportPath(pkg).Within(module)) {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if settings.AllowContextParameters {
			checkCoreContextForwarding(pass, file, settings.coreDirs, module)
			continue
		}
		for node := range ast.Preorder(file) {
			id, ok := node.(*ast.Ident)
			if !ok {
				continue
			}
			obj := pass.TypesInfo.Uses[id]
			if isContextObject(obj) {
				pass.Reportf(id.Pos(), "core package %s uses context.%s; let the shell handle cancellation and return effects for it to perform (core_no_context)", pkg, obj.Name())
			}
		}
	}
}

func checkCoreContextForwarding(pass *analysis.Pass, file *ast.File, dirs coreDirs, module string) {
	inCore := func(pkg *types.Package) bool {
		return pkg != nil && dirs.isCore(rule.ImportPath(pkg.Path()).Within(module))
	}
	info := pass.TypesInfo
	isCoreCall := func(call *ast.CallExpr) bool {
		fn, ok := typeutil.Callee(info, call).(*types.Func)
		if !ok || isContextObject(fn) {
			return false
		}
		if inCore(fn.Pkg()) {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || info.Selections[sel] == nil {
			return false
		}
		// An embedded interface can supply a method declared in another package.
		recv, ok := types.Unalias(info.Selections[sel].Recv()).(*types.Named)
		return ok && types.IsInterface(recv) && inCore(recv.Obj().Pkg())
	}
	syntax.InspectWithStack(file, func(node ast.Node, stack []ast.Node) {
		expr, ok := node.(ast.Expr)
		if !ok {
			return
		}
		if use := coreContextUse(info, expr, stack, isCoreCall); use != "" {
			pass.Reportf(expr.Pos(), "core package %s consumes a context (%s); a core function may accept a context only to pass it to another core function (core_no_context)", pass.Pkg.Path(), use)
		}
	})
}

func isContextObject(obj types.Object) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == contextsyntax.StdContextPath
}

func isContextType(typ types.Type) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	return ok && named.Obj().Name() == "Context" && isContextObject(named.Obj())
}

func coreContextUse(info *types.Info, expr ast.Expr, stack []ast.Node, isCoreCall func(*ast.CallExpr) bool) string {
	parent := syntax.ParentOf(stack)
	if sel, ok := parent.(*ast.SelectorExpr); ok && sel.Sel == expr {
		return ""
	}
	if _, ok := expr.(*ast.ParenExpr); ok {
		return ""
	}
	// Keep the parentheses for matching against the enclosing use.
	var value ast.Expr = expr
	for {
		paren, ok := parent.(*ast.ParenExpr)
		if !ok {
			break
		}
		value = paren
		stack = stack[:len(stack)-1]
		parent = syntax.ParentOf(stack)
	}

	tv, ok := info.Types[expr]
	if !ok {
		return ""
	}
	if tv.IsType() && isContextType(tv.Type) && isContextSignatureType(stack) {
		return ""
	}
	if sel, ok := parent.(*ast.SelectorExpr); ok && isContextObject(info.Uses[sel.Sel]) {
		return "" // Report the selector itself.
	}
	obj := coreContextObject(info, expr)
	if isContextObject(obj) {
		return types.ExprString(expr)
	}
	if !isContextType(tv.Type) && !contextInResults(tv.Type) {
		return ""
	}

	call, fromCall := expr.(*ast.CallExpr)
	if fromCall && isContextObject(typeutil.Callee(info, call)) {
		return "" // The context function or method is already reported.
	}
	forwarded := fromCall && isCoreCall(call)
	switch parent := parent.(type) {
	case *ast.CallExpr:
		if slices.Contains(parent.Args, value) && isCoreCall(parent) {
			if variable, ok := obj.(*types.Var); ok && !variable.IsField() {
				return coreContextCapture(variable, stack, parent)
			}
			if forwarded {
				return ""
			}
		}
		if fromCall {
			return "result of " + types.ExprString(call.Fun) + " passed to " + types.ExprString(parent.Fun)
		}
		return "argument to " + types.ExprString(parent.Fun)
	case *ast.ReturnStmt:
		if forwarded {
			return ""
		}
		return "return " + types.ExprString(expr)
	case *ast.SelectorExpr:
		return types.ExprString(parent)
	case *ast.AssignStmt, *ast.ValueSpec:
		return "assignment of " + types.ExprString(expr)
	case *ast.SendStmt:
		return "send of " + types.ExprString(expr)
	case *ast.CompositeLit, *ast.KeyValueExpr:
		return "composite literal containing " + types.ExprString(expr)
	default:
		return types.ExprString(expr)
	}
}

func isContextSignatureType(stack []ast.Node) bool {
	if _, ok := syntax.ParentOf(stack).(*ast.Ellipsis); ok {
		stack = stack[:len(stack)-1]
	}
	if len(stack) < 3 {
		return false
	}
	_, field := stack[len(stack)-1].(*ast.Field)
	list, _ := stack[len(stack)-2].(*ast.FieldList)
	fn, function := stack[len(stack)-3].(*ast.FuncType)
	return field && function && (list == fn.Params || list == fn.Results)
}

func coreContextObject(info *types.Info, expr ast.Expr) types.Object {
	switch expr := expr.(type) {
	case *ast.Ident:
		return info.Uses[expr]
	case *ast.SelectorExpr:
		return info.Uses[expr.Sel]
	default:
		return nil
	}
}

func contextInResults(typ types.Type) bool {
	results, ok := typ.(*types.Tuple)
	if !ok {
		return false
	}
	for result := range results.Variables() {
		if isContextType(result.Type()) {
			return true
		}
	}
	return false
}

func coreContextCapture(variable *types.Var, stack []ast.Node, call *ast.CallExpr) string {
	for _, node := range slices.Backward(stack) {
		lit, ok := node.(*ast.FuncLit)
		if !ok || lit.Pos() <= variable.Pos() && variable.Pos() < lit.End() {
			continue
		}
		if len(lit.Body.List) == 1 {
			switch stmt := lit.Body.List[0].(type) {
			case *ast.ExprStmt:
				if ast.Unparen(stmt.X) == call {
					continue
				}
			case *ast.ReturnStmt:
				if len(stmt.Results) == 1 && ast.Unparen(stmt.Results[0]) == call {
					continue
				}
			}
		}
		return "closure captures " + variable.Name()
	}
	return ""
}
