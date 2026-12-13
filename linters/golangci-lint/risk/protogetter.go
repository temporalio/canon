package risk

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/protosyntax"
	"github.com/temporalio/canon/internal/syntax"
)

func checkProtoGetter(pass *analysis.Pass) {
	safe := nonNilSelections(pass)
	nullable := findNullable(pass)
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return
		}
		selection := pass.TypesInfo.Selections[selector]
		if selection == nil || selection.Kind() != types.FieldVal {
			return
		}
		// A message value cannot be nil, so its getters protect nothing.
		receiver := selection.Recv()
		if !isPointer(receiver) || !declaresMessage(receiver) {
			return
		}
		name := protosyntax.GetterPrefix + selector.Sel.Name
		signature := getter(receiver, name)
		if signature == nil {
			return
		}
		if path, parent := accessPath(stack, selector); isWritePath(pass, parent, path) {
			return
		}
		optional := isOptional(selection.Type(), signature)
		if optional && usesPresence(pass, stack, selector) || passesOnZero(pass, stack, selector) {
			return
		}
		nilReceiver := !safe.receivers[selector] && nullable.source(selector.X)
		nilValue := optional && !safe.values[selector] && isDereferenced(stack, selector)
		if nilReceiver || nilValue {
			pass.Reportf(selector.Sel.Pos(), "read %s through %s(), which is safe on a nil message", selector.Sel.Name, name)
		}
	})
}

// declaresMessage reports whether typ is a pointer to a message type, one
// that has its own ProtoReflect method rather than one promoted from a
// message it embeds.
func declaresMessage(typ types.Type) bool {
	method, index, _ := types.LookupFieldOrMethod(typ, true, nil, protosyntax.ProtoReflect)
	_, isFunc := method.(*types.Func)
	return isFunc && len(index) == 1
}

// isMessageGetter reports whether fn is the getter of a message's field:
// a method GetF of a message type that has a field F.
func isMessageGetter(fn *types.Func) bool {
	recv := fn.Signature().Recv()
	if recv == nil || !strings.HasPrefix(fn.Name(), protosyntax.GetterPrefix) || !syntax.IsMessage(recv.Type()) {
		return false
	}
	field, _, _ := types.LookupFieldOrMethod(recv.Type(), true, fn.Pkg(), strings.TrimPrefix(fn.Name(), protosyntax.GetterPrefix))
	v, ok := field.(*types.Var)
	return ok && v.IsField()
}

// isDereferenced reports whether expr is the operand of a pointer
// indirection, *expr.
func isDereferenced(stack []ast.Node, expr ast.Expr) bool {
	_, parent := enclosing(stack, expr)
	_, star := parent.(*ast.StarExpr)
	return star
}

// nullable finds the expressions whose value may be a nil pointer because
// it comes from a field: field selections of pointer type, calls of a
// message's getter that returns a pointer, and variables assigned one of
// these anywhere in the package.
type nullable struct {
	pass *analysis.Pass
	vars map[*types.Var]bool
}

// binding is an assignment of value to a variable.
type protoBinding struct {
	variable *types.Var
	value    ast.Expr
}

func findNullable(pass *analysis.Pass) *nullable {
	found := &nullable{pass: pass, vars: map[*types.Var]bool{}}
	var bindings []protoBinding
	bind := func(targets, values []ast.Expr) {
		if len(targets) != len(values) {
			return
		}
		for index, target := range targets {
			obj, _ := syntax.ObjectOf(pass, target)
			if v, ok := obj.(*types.Var); ok {
				bindings = append(bindings, protoBinding{variable: v, value: values[index]})
			}
		}
	}
	syntax.Visit(pass, func(node ast.Node, _ []ast.Node) {
		switch node := node.(type) {
		case *ast.AssignStmt:
			bind(node.Lhs, node.Rhs)
		case *ast.ValueSpec:
			targets := make([]ast.Expr, 0, len(node.Names))
			for _, name := range node.Names {
				targets = append(targets, name)
			}
			bind(targets, node.Values)
		}
	})
	for changed := true; changed; {
		changed = false
		for _, b := range bindings {
			if !found.vars[b.variable] && found.source(b.value) {
				found.vars[b.variable] = true
				changed = true
			}
		}
	}
	return found
}

// source reports whether the value of expr may be a nil pointer read from
// a field.
func (found *nullable) source(expr ast.Expr) bool {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		selection := found.pass.TypesInfo.Selections[expr]
		return selection != nil && selection.Kind() == types.FieldVal && isPointer(selection.Type())
	case *ast.CallExpr:
		fn := syntax.CalleeFunc(found.pass, expr)
		return fn != nil && isMessageGetter(fn) && isPointerTyped(found.pass, expr)
	case *ast.Ident:
		v, _ := found.pass.TypesInfo.ObjectOf(expr).(*types.Var)
		return found.vars[v]
	}
	return false
}

// passesOnZero reports whether the chain of field selections that expr
// starts is an argument of a testify assertion that the chain's zero value
// passes: False, Zero, Empty or Nil, or an equality assertion whose other
// compared value is a constant zero or nil. Getters would turn a nil
// message along the chain into that zero value, so the assertion would
// pass where reading the field fails the test.
func passesOnZero(pass *analysis.Pass, stack []ast.Node, expr ast.Expr) bool {
	index := len(stack) - 1
	for link, ok := chainLink(stack[index]); ok; link, ok = chainLink(stack[index]) {
		expr = link
		index--
	}
	call, ok := stack[index].(*ast.CallExpr)
	if !ok || !slices.Contains(call.Args, expr) {
		return false
	}
	fn := syntax.CalleeFunc(pass, call)
	switch syntax.TestifyAssertion(fn) {
	case "False", "Zero", "Empty", "Nil":
		return true
	case "Equal", "EqualValues", "Exactly":
		compared := syntax.ComparedArgs(fn, call)
		return slices.Contains(compared, expr) && slices.ContainsFunc(compared, func(other ast.Expr) bool {
			return other != expr && isZeroConstant(pass, other)
		})
	}
	return false
}

// chainLink returns node when, enclosing an expression, it extends it as a
// chain of field selections: it selects from it or parenthesizes it.
func chainLink(node ast.Node) (ast.Expr, bool) {
	switch node := node.(type) {
	case *ast.SelectorExpr:
		return node, true
	case *ast.ParenExpr:
		return node, true
	}
	return nil, false
}

// isZeroConstant reports whether expr is nil or a constant whose value is
// its type's zero value: false, 0 or "".
func isZeroConstant(pass *analysis.Pass, expr ast.Expr) bool {
	value := pass.TypesInfo.Types[expr]
	switch {
	case value.IsNil():
		return true
	case value.Value == nil:
		return false
	case value.Value.Kind() == constant.Bool:
		return !constant.BoolVal(value.Value)
	case value.Value.Kind() == constant.String:
		return constant.StringVal(value.Value) == ""
	}
	return constant.Sign(value.Value) == 0
}
