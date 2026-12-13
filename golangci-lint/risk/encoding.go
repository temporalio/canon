package risk

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/protosyntax"
	"github.com/temporalio/canon/internal/syntax"
)

// accessPath climbs from expr through the expressions that extend it as an
// operand (x.f, x[i], *x and (x)) and returns the outermost of them with the
// node that encloses it. stack holds the nodes enclosing expr, starting
// with the file, which ends the climb.
func accessPath(stack []ast.Node, expr ast.Expr) (ast.Expr, ast.Node) {
	for index := len(stack) - 1; ; index-- {
		parent, ok := stack[index].(ast.Expr)
		if !ok || operandOf(parent) != expr {
			return expr, stack[index]
		}
		expr = parent
	}
}

// operandOf returns the operand that a selector, index, dereference or
// parenthesized expression extends, or nil for any other expression.
func operandOf(expr ast.Expr) ast.Expr {
	switch expr := expr.(type) {
	case *ast.SelectorExpr:
		return expr.X
	case *ast.IndexExpr:
		return expr.X
	case *ast.StarExpr:
		return expr.X
	case *ast.ParenExpr:
		return expr.X
	}
	return nil
}

// isWritePath reports whether path, the outermost expression of an access
// path, is written through rather than read: it is assigned to, incremented
// or decremented, has its address taken, or is the slice that the built-in
// append extends.
func isWritePath(pass *analysis.Pass, parent ast.Node, path ast.Expr) bool {
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		return slices.Contains(parent.Lhs, path)
	case *ast.IncDecStmt:
		return true
	case *ast.UnaryExpr:
		return parent.Op == token.AND
	case *ast.CallExpr:
		return protosyntax.IsBuiltin(pass, parent.Fun, protosyntax.AppendBuiltin) && parent.Args[0] == path
	}
	return false
}

// enclosing returns expr with its parentheses and the node, at the latest
// the file, that encloses them.
func enclosing(stack []ast.Node, expr ast.Expr) (ast.Expr, ast.Node) {
	for index := len(stack) - 1; ; index-- {
		paren, ok := stack[index].(*ast.ParenExpr)
		if !ok || paren.X != expr {
			return expr, stack[index]
		}
		expr = paren
	}
}

// usesPresence reports whether the optional field read expr is used as the
// pointer that records the field's presence: compared with nil, passed to a
// function, returned, or assigned, declared or keyed into a pointer-typed
// target.
func usesPresence(pass *analysis.Pass, stack []ast.Node, expr ast.Expr) bool {
	expr, parent := enclosing(stack, expr)
	switch parent := parent.(type) {
	case *ast.BinaryExpr:
		// A pointer is an operand only of == and !=.
		return syntax.IsNil(pass, parent.X) || syntax.IsNil(pass, parent.Y)
	case *ast.CallExpr:
		// A pointer cannot be called, so expr is an argument.
		fun := pass.TypesInfo.Types[parent.Fun]
		return !fun.IsType() && !fun.IsBuiltin()
	case *ast.ReturnStmt:
		return true
	case *ast.AssignStmt:
		index := slices.Index(parent.Rhs, expr)
		return index >= 0 && isPointerTyped(pass, parent.Lhs[index])
	case *ast.ValueSpec:
		index := slices.Index(parent.Values, expr)
		return index >= 0 && isPointerTyped(pass, parent.Names[index])
	case *ast.KeyValueExpr:
		return parent.Value == expr && isPointerTyped(pass, parent.Key)
	}
	return false
}

// isPointerTyped reports whether expr has a pointer type.
func isPointerTyped(pass *analysis.Pass, expr ast.Expr) bool {
	typ := pass.TypesInfo.TypeOf(expr)
	return typ != nil && isPointer(typ)
}

func isPointer(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Pointer)
	return ok
}

// getter returns the signature of the getter method name of recv, a
// pointer to a message, or nil when it has none.
func getter(recv types.Type, name string) *types.Signature {
	method := types.NewMethodSet(recv).Lookup(nil, name)
	if method == nil {
		return nil
	}
	signature, _ := method.Type().(*types.Signature)
	return signature
}

// isOptional reports whether a field of type field, with the getter
// signature, is an optional field: the field is a pointer that records
// presence, but the getter returns the value and so cannot.
func isOptional(field types.Type, signature *types.Signature) bool {
	results := signature.Results()
	return isPointer(field) && results.Len() == 1 && !isPointer(results.At(0).Type())
}
