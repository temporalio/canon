package proto

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// getterPrefix starts the name of a protocol buffer field's getter.
const getterPrefix = "Get"

// protoReflect is the method every protocol buffer message has.
const protoReflect = "ProtoReflect"

func checkProtoEquality(pass *analysis.Pass) {
	aliases := sync.OnceValue(func() *aliasIndex { return newAliasIndex(pass) })
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		if binary, ok := syntax.IsEquality(node); ok {
			if syntax.IsMessage(pass.TypesInfo.TypeOf(binary.X)) && syntax.IsMessage(pass.TypesInfo.TypeOf(binary.Y)) &&
				!syntax.IsNil(pass, binary.X) && !syntax.IsNil(pass, binary.Y) && !isIdentityCheck(pass, stack, binary) &&
				!aliases().mayAlias(binary.X, binary.Y) {
				pass.Reportf(binary.Pos(), "== on messages compares pointers; use proto.Equal")
			}
			return
		}
		call, ok := node.(*ast.CallExpr)
		if !ok || syntax.QualifiedFuncPath(syntax.CalleeFunc(pass, call)) != "reflect.DeepEqual" {
			return
		}
		if slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return syntax.IsMessage(pass.TypesInfo.TypeOf(arg)) }) {
			pass.Reportf(call.Pos(), "reflect.DeepEqual on messages compares internal state; use proto.Equal")
		}
	})
}

// aliasIndex records where the package's parameters and range values get
// their values, to tell when two expressions may hold the same pointer.
type aliasIndex struct {
	pass *analysis.Pass
	// sources maps a parameter of a function or of a function literal bound
	// to a variable to the arguments the package passes for it, and the
	// value variable of a range over a composite literal to its elements.
	sources map[types.Object][]ast.Expr
}

func newAliasIndex(pass *analysis.Pass) *aliasIndex {
	index := &aliasIndex{pass: pass, sources: map[types.Object][]ast.Expr{}}
	closures := map[types.Object]*types.Signature{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			if loop, ok := node.(*ast.RangeStmt); ok && loop.Value != nil {
				literal, isLiteral := ast.Unparen(loop.X).(*ast.CompositeLit)
				if value, found := syntax.ObjectOf(pass, loop.Value); found && isLiteral {
					index.sources[value] = append(index.sources[value], literal.Elts...)
				}
			}
			assign, ok := node.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != len(assign.Rhs) {
				return true
			}
			for position, value := range assign.Rhs {
				literal, isLiteral := ast.Unparen(value).(*ast.FuncLit)
				if target, found := syntax.ObjectOf(pass, assign.Lhs[position]); found && isLiteral {
					closures[target], _ = pass.TypesInfo.TypeOf(literal).(*types.Signature)
				}
			}
			return true
		})
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				index.record(call, closures)
			}
			return true
		})
	}
	return index
}

// record adds the arguments of call to the sources of the parameters they
// are passed for, when call calls a function of the package or a function
// literal bound to a variable.
func (index *aliasIndex) record(call *ast.CallExpr, closures map[types.Object]*types.Signature) {
	var signature *types.Signature
	if fn := syntax.CalleeFunc(index.pass, call); fn != nil && fn.Pkg() == index.pass.Pkg {
		signature = fn.Origin().Signature()
	} else if target, ok := syntax.ObjectOf(index.pass, call.Fun); ok {
		signature = closures[target]
	}
	if signature == nil {
		return
	}
	for position, arg := range call.Args {
		if position < signature.Params().Len() {
			param := signature.Params().At(position)
			index.sources[param] = append(index.sources[param], arg)
		}
	}
}

// roots adds to found what expr may hold: for a parameter or range value
// with recorded sources, what those may hold; for another variable, the
// variable; and for any other expression, its text.
func (index *aliasIndex) roots(expr ast.Expr, seen map[types.Object]bool, found map[any]bool) {
	obj, ok := syntax.ObjectOf(index.pass, expr)
	if !ok {
		found[types.ExprString(ast.Unparen(expr))] = true
		return
	}
	if seen[obj] {
		return
	}
	seen[obj] = true
	sources := index.sources[obj]
	if len(sources) == 0 {
		found[obj] = true
	}
	for _, source := range sources {
		index.roots(source, seen, found)
	}
}

// mayAlias reports whether x and y may hold the same pointer: what they
// may hold, followed through parameters to the arguments the package
// passes and through range values to the elements of the composite literal
// ranged over, overlaps, as when a function is passed both a projection and
// one of the projections to tell which one it is.
func (index *aliasIndex) mayAlias(x, y ast.Expr) bool {
	left, right := map[any]bool{}, map[any]bool{}
	index.roots(x, map[types.Object]bool{}, left)
	index.roots(y, map[types.Object]bool{}, right)
	for root := range left {
		if right[root] {
			return true
		}
	}
	return false
}

// isIdentityCheck reports whether binary asks whether two pointers are the
// same: one side is a variable that the enclosing function assigns from a
// call given the other side, or ranges over elements that include the other
// side, or the comparison runs only when one side is nil.
func isIdentityCheck(pass *analysis.Pass, stack []ast.Node, binary *ast.BinaryExpr) bool {
	if nilGuarded(pass, stack, binary) {
		return true
	}
	body := syntax.EnclosingBody(stack)
	return body != nil && (derivedFrom(pass, body, binary.X, binary.Y) || derivedFrom(pass, body, binary.Y, binary.X) ||
		rangesOver(pass, stack, body, binary.X, binary.Y) || rangesOver(pass, stack, body, binary.Y, binary.X))
}

// nilGuarded reports whether binary is in the body of an if statement whose
// condition is one or more nil tests of its operands joined by ||, as in
// if a == nil || b == nil { return a == b }, where == agrees with
// proto.Equal.
func nilGuarded(pass *analysis.Pass, stack []ast.Node, binary *ast.BinaryExpr) bool {
	operands := []string{types.ExprString(binary.X), types.ExprString(binary.Y)}
	for index := len(stack) - 1; index > 0; index-- {
		ifStmt, ok := stack[index-1].(*ast.IfStmt)
		if ok && ifStmt.Body == stack[index] && nilTests(pass, ifStmt.Cond, operands) {
			return true
		}
	}
	return false
}

// nilTests reports whether cond is x == nil or nil == x, with x one of
// operands, or such tests joined by ||.
func nilTests(pass *analysis.Pass, cond ast.Expr, operands []string) bool {
	binary, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	switch {
	case !ok:
		return false
	case binary.Op == token.LOR:
		return nilTests(pass, binary.X, operands) && nilTests(pass, binary.Y, operands)
	case binary.Op != token.EQL:
		return false
	case syntax.IsNil(pass, binary.Y):
		return slices.Contains(operands, types.ExprString(binary.X))
	}
	return syntax.IsNil(pass, binary.X) && slices.Contains(operands, types.ExprString(binary.Y))
}

// rangesOver reports whether element is the value variable of a range
// statement enclosing the stack whose elements include other: the range
// is over a composite literal listing other, or over a variable that body
// appends other to.
func rangesOver(pass *analysis.Pass, stack []ast.Node, body ast.Node, element, other ast.Expr) bool {
	want := types.ExprString(other)
	isOther := func(expr ast.Expr) bool { return types.ExprString(expr) == want }
	for _, node := range stack {
		loop, ok := node.(*ast.RangeStmt)
		if !ok || loop.Value == nil {
			continue
		}
		if value, ok := syntax.ObjectOf(pass, loop.Value); !ok || !syntax.RefersTo(pass, element, value) {
			continue
		}
		if literal, ok := ast.Unparen(loop.X).(*ast.CompositeLit); ok {
			return slices.ContainsFunc(literal.Elts, isOther)
		}
		slice := types.ExprString(loop.X)
		found := false
		ast.Inspect(body, func(child ast.Node) bool {
			call, ok := child.(*ast.CallExpr)
			found = found || ok && isBuiltin(pass, call.Fun, appendBuiltin) && len(call.Args) > 1 &&
				types.ExprString(call.Args[0]) == slice && slices.ContainsFunc(call.Args[1:], isOther)
			return !found
		})
		return found
	}
	return false
}

// derivedFrom reports whether result is a variable that body assigns from a
// call with input among its arguments.
func derivedFrom(pass *analysis.Pass, body ast.Node, result, input ast.Expr) bool {
	obj, ok := syntax.ObjectOf(pass, result)
	if !ok {
		return false
	}
	want := fieldText(pass, input)
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		for _, value := range syntax.ValuesAssignedTo(pass, node, obj) {
			call, ok := ast.Unparen(value).(*ast.CallExpr)
			found = found || ok && slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return fieldText(pass, arg) == want })
		}
		return !found
	})
	return found
}

// fieldText returns the text of expr, with a call of a message's getter
// m.GetF() written as the field m.F it reads.
func fieldText(pass *analysis.Pass, expr ast.Expr) string {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return types.ExprString(expr)
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !strings.HasPrefix(selector.Sel.Name, getterPrefix) || !syntax.IsMessage(pass.TypesInfo.TypeOf(selector.X)) {
		return types.ExprString(expr)
	}
	return types.ExprString(selector.X) + dot + strings.TrimPrefix(selector.Sel.Name, getterPrefix)
}

// isCopiedMessage reports whether values of typ are messages whose copies
// copy the message: typ is a message struct type that does not reach its
// ProtoReflect method through an embedded pointer.
func isCopiedMessage(typ types.Type) bool {
	if !syntax.IsMessageValue(typ) {
		return false
	}
	_, _, indirect := types.LookupFieldOrMethod(typ, true, nil, protoReflect)
	return !indirect
}

func checkProtoCopy(pass *analysis.Pass) {
	report := func(node ast.Node, typ types.Type) {
		if isCopiedMessage(typ) {
			pass.Reportf(node.Pos(), "%s is a message copied by value; use a pointer", types.TypeString(typ, types.RelativeTo(pass.Pkg)))
		}
	}
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		switch node := node.(type) {
		case *ast.Field:
			report(node, pass.TypesInfo.TypeOf(node.Type))
		case *ast.ValueSpec:
			for index, name := range node.Names {
				if len(node.Values) > 0 && !initializedByLiteral(node, index) {
					report(name, pass.TypesInfo.TypeOf(name))
				}
			}
		case *ast.StarExpr:
			if pass.TypesInfo.Types[node].IsValue() {
				report(node, pass.TypesInfo.TypeOf(node))
			}
		case *ast.CompositeLit:
			if !isAddressed(syntax.ParentOf(stack)) && !declares(syntax.ParentOf(stack)) {
				report(node, pass.TypesInfo.TypeOf(node))
			}
		}
	})
}

// initializedByLiteral reports whether the variable spec declares at index
// gets its own composite literal as its value.
func initializedByLiteral(spec *ast.ValueSpec, index int) bool {
	if len(spec.Values) != len(spec.Names) {
		return false
	}
	_, ok := spec.Values[index].(*ast.CompositeLit)
	return ok
}

// isAddressed reports whether parent takes the address of its operand.
func isAddressed(parent ast.Node) bool {
	unary, ok := parent.(*ast.UnaryExpr)
	return ok && unary.Op == token.AND
}

// declares reports whether parent, the parent of a composite literal,
// declares or assigns a variable with the literal as its value, as vet's
// copylocks allows: a fresh literal copies no existing message.
func declares(parent ast.Node) bool {
	switch parent.(type) {
	case *ast.AssignStmt, *ast.ValueSpec:
		return true
	}
	return false
}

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
		return isBuiltin(pass, parent.Fun, appendBuiltin) && parent.Args[0] == path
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
