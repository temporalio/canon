package bug

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/logsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// isForwardedKey reports whether a key that is not constant was chosen
// elsewhere, where it is checked: it is a parameter of a function enclosing
// the stack, as in a wrapper such as NewStringTag(key, value string), the
// Key of an attribute or field, as in an adapter from slog to zap, or the
// Key of a key-value pair whose Value is the value, as in an adapter from
// another tag type, zap.Any(t.Key(), t.Value()).
func isForwardedKey(pass *analysis.Pass, stack []ast.Node, expr, value ast.Expr) bool {
	expr = ast.Unparen(expr)
	if holder, ok := memberOf(expr, "Key"); ok {
		other, paired := memberOf(value, "Value")
		return logsyntax.IsStandalone(pass.TypesInfo.TypeOf(holder)) || paired && types.ExprString(other) == types.ExprString(holder)
	}
	obj, ok := syntax.ObjectOf(pass, expr)
	if !ok {
		return false
	}
	for _, node := range stack {
		var params *ast.FieldList
		switch fn := node.(type) {
		case *ast.FuncDecl:
			params = fn.Type.Params
		case *ast.FuncLit:
			params = fn.Type.Params
		default:
			continue
		}
		if obj.Pos() >= params.Pos() && obj.Pos() < params.End() {
			return true
		}
	}
	return false
}

// memberOf returns x when expr is x.name or x.name(), and reports whether
// it is.
func memberOf(expr ast.Expr, name string) (ast.Expr, bool) {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 0 {
		expr = call.Fun
	}
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != name {
		return nil, false
	}
	return selector.X, true
}

func checkLogKeyValue(pass *analysis.Pass) {
	logsyntax.LogKeys(pass, func(expr, value ast.Expr, stack []ast.Node) {
		if _, ok := logsyntax.ConstantKey(pass, expr); !ok && !isForwardedKey(pass, stack, expr, value) {
			pass.Reportf(expr.Pos(), "log key %s is not a constant string", types.ExprString(expr))
		}
	}, func(expr ast.Expr) {
		pass.Reportf(expr.Pos(), "log key %s has no value", types.ExprString(expr))
	})
}
