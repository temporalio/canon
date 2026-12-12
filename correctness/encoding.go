package correctness

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"sync"

	"github.com/temporalio/lintx/internal/rule"
	"golang.org/x/tools/go/analysis"
)

func encodingSpecs() []spec {
	return []spec{
		protoEqualitySpec(),
		newSpec("proto-copy", rule.Bug, "proto", "do not copy protocol buffer messages by value",
			"Flags a parameter, result, variable or struct field whose type is a message struct type T (where *T "+
				"has a ProtoReflect method that is not promoted through an embedded pointer), a dereference *m that "+
				"yields such a value, and a composite literal T{} that is not immediately addressed with &. Not "+
				"flagged, because nothing is copied: a variable declared without a value (var m T), a variable "+
				"declared from or assigned a composite literal (m := T{...}, var m = T{...}, m = T{...}), and a struct type that holds the "+
				"message through an embedded pointer, such as struct{ *pb.Info }, whose copies share the message.").
			mirroring(rule.Check("govet", "copylocks")).
			checking(checkProtoCopy),
		protoGetterSpec(),
		testifyProtoEqualSpec(),
	}
}

// testifyProtoEqualSpec describes testify-proto-equal.
func testifyProtoEqualSpec() spec {
	return newSpec("testify-proto-equal", rule.Bug, "testing", "do not compare protocol buffer messages with testify's Equal",
		"Flags calls to the Equal, NotEqual, EqualValues, NotEqualValues, Exactly and ObjectsAreEqual "+
			"functions and methods (and their f variants) of testify's assert, require and suite packages "+
			"that compare a protocol buffer message: one passed for their expected or actual parameter. A "+
			"message among the message and format arguments, as in s.Equal(want, m.GetState(), \"m: %v\", m), "+
			"is only printed and not flagged. Use protocmp with cmp.Diff.").
		checking(checkTestifyProtoEqual)
}

// protoEqualitySpec describes proto-equality.
func protoEqualitySpec() spec {
	return newSpec("proto-equality", rule.Bug, "proto", "compare protocol buffer messages with proto.Equal",
		"Flags == and != between two protocol buffer messages (types with a ProtoReflect method) when neither "+
			"side is nil, and reflect.DeepEqual with a message argument. Not flagged, as identity checks: a "+
			"variable compared with an argument of the call that assigned it, such as y := f(x) then y != x "+
			"(did f return a new message?), where m.GetF() and m.F count as the same argument; a range value "+
			"compared with an element of what it ranges over, a composite literal listing it or a slice the "+
			"function appends it to (which element is this?); and a comparison in the body of an if statement "+
			"whose condition only tests its operands for nil, joined by ||, as in if a == nil || b == nil "+
			"{ return a == b }, where == agrees with proto.Equal; and operands that may hold the same pointer, "+
			"following parameters to the arguments the package passes for them (to functions of the package and "+
			"to function literals bound to variables) and range values to the elements of the composite literal "+
			"ranged over, as in a helper given config, failover and one of the two, which asks original == config "+
			"(which one is this?).").
		checking(checkProtoEquality)
}

// protoGetterSpec describes proto-getter, which follows
// ghostiam/protogetter.
func protoGetterSpec() spec {
	return newSpec("proto-getter", rule.Risk, "proto", "read protocol buffer fields through their getters",
		"Outside generated files, flags each read of m.Field, where m is a pointer to a message type "+
			"(one declaring ProtoReflect itself, not promoting it from an embedded message) that has a "+
			"GetField method, when m may be nil. ghostiam/protogetter exists \"to aid developers in preventing "+
			"invalid memory address or nil pointer dereference errors\", and the pointers that may be nil are "+
			"the ones read from a field: m is flagged when it is a field selection of pointer type "+
			"(req.Execution.WorkflowId, where unset message fields are nil), a call of a message's getter "+
			"that returns a pointer (req.GetExecution().RunId), or a variable assigned one of these anywhere "+
			"in the package (exec := req.Execution; exec.RunId). A parameter, a call result, a range value or an "+
			"element is not (req.Namespace). Also flagged is the dereference of an optional field (*m.Opt), whose pointer "+
			"is nil when unset, wherever m comes from. Not flagged where flow analysis proves the pointer "+
			"not nil: m (or m.Opt) is a local variable or a field path rooted at one (detail.Info) that "+
			"every path to the read has dereferenced (m.F, *m), found not nil by a condition (if m == nil "+
			"{ return }, m != nil && m.F, for m != nil, a switch case, with !, && and ||), or assigned &T{...} or new(T), and has not been "+
			"assigned since, nor has a path it extends. Only variables that no other function assigns and "+
			"whose address is never taken qualify; a call given a path's base as an argument or receiver "+
			"(other than a getter), or any call of a function value, forgets the path; a function literal "+
			"starts knowing nothing; a path through panic ends; and the order of the reads in one statement "+
			"is unspecified but for && and ||. Also not flagged: "+
			"a write path, that is the field and every selector, index, dereference or parenthesis it is "+
			"the operand of up to an assignment target, ++ or -- operand, & operand or the first argument "+
			"of append (m.A.B[0].C = x); an optional field, one whose "+
			"type is a pointer while GetField returns a non-pointer (proto3 optional and proto2 scalars), "+
			"when its pointer is used for presence: compared with nil, passed as an argument to a function "+
			"or method call (not a conversion or built-in), returned, or assigned, declared or keyed into a "+
			"pointer-typed target; and a chain of field selections passed to a testify assertion that its "+
			"zero value passes (False, Zero, Empty, Nil, or Equal, EqualValues or Exactly against a constant "+
			"zero or nil), where getters would turn a nil message into a silent pass instead of a failing "+
			"test. Each read is reported at the field name.").
		mirroring(rule.Whole("protogetter")).
		checking(checkProtoGetter)
}

// getterPrefix starts the name of a protocol buffer field's getter.
const getterPrefix = "Get"

// protoReflect is the method every protocol buffer message has.
const protoReflect = "ProtoReflect"

// isMessage reports whether values of typ are protocol buffer messages.
func isMessage(typ types.Type) bool {
	return typ != nil && hasMethod(typ, protoReflect)
}

// hasMethod reports whether the method set of typ has the exported method
// name.
func hasMethod(typ types.Type, name string) bool {
	methods := types.NewMethodSet(typ)
	found := false
	for index := range methods.Len() {
		found = found || methods.At(index).Obj().Name() == name
	}
	return found
}

// isMessageValue reports whether typ is a message struct type used by value.
func isMessageValue(typ types.Type) bool {
	if _, pointer := typ.Underlying().(*types.Pointer); pointer {
		return false
	}
	if _, iface := typ.Underlying().(*types.Interface); iface {
		return false
	}
	return isMessage(types.NewPointer(typ))
}

func checkProtoEquality(pass *analysis.Pass) {
	aliases := sync.OnceValue(func() *aliasIndex { return newAliasIndex(pass) })
	visit(pass, func(node ast.Node, stack []ast.Node) {
		if binary, ok := isEquality(node); ok {
			if isMessage(pass.TypesInfo.TypeOf(binary.X)) && isMessage(pass.TypesInfo.TypeOf(binary.Y)) &&
				!isNil(pass, binary.X) && !isNil(pass, binary.Y) && !isIdentityCheck(pass, stack, binary) &&
				!aliases().mayAlias(binary.X, binary.Y) {
				pass.Reportf(binary.Pos(), "== on messages compares pointers; use proto.Equal")
			}
			return
		}
		call, ok := node.(*ast.CallExpr)
		if !ok || funcPath(calledFunc(pass, call)) != "reflect.DeepEqual" {
			return
		}
		if slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return isMessage(pass.TypesInfo.TypeOf(arg)) }) {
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
				if value, found := objectOf(pass, loop.Value); found && isLiteral {
					index.sources[value] = append(index.sources[value], literal.Elts...)
				}
			}
			assign, ok := node.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != len(assign.Rhs) {
				return true
			}
			for position, value := range assign.Rhs {
				literal, isLiteral := ast.Unparen(value).(*ast.FuncLit)
				if target, found := objectOf(pass, assign.Lhs[position]); found && isLiteral {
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
	if fn := calledFunc(index.pass, call); fn != nil && fn.Pkg() == index.pass.Pkg {
		signature = fn.Origin().Signature()
	} else if target, ok := objectOf(index.pass, call.Fun); ok {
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
	obj, ok := objectOf(index.pass, expr)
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
	body := enclosingBody(stack)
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
	case isNil(pass, binary.Y):
		return slices.Contains(operands, types.ExprString(binary.X))
	}
	return isNil(pass, binary.X) && slices.Contains(operands, types.ExprString(binary.Y))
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
		if value, ok := objectOf(pass, loop.Value); !ok || !refersTo(pass, element, value) {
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
	obj, ok := objectOf(pass, result)
	if !ok {
		return false
	}
	want := fieldText(pass, input)
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		for _, value := range valuesAssignedTo(pass, node, obj) {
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
	if !ok || !strings.HasPrefix(selector.Sel.Name, getterPrefix) || !isMessage(pass.TypesInfo.TypeOf(selector.X)) {
		return types.ExprString(expr)
	}
	return types.ExprString(selector.X) + dot + strings.TrimPrefix(selector.Sel.Name, getterPrefix)
}

// isCopiedMessage reports whether values of typ are messages whose copies
// copy the message: typ is a message struct type that does not reach its
// ProtoReflect method through an embedded pointer.
func isCopiedMessage(typ types.Type) bool {
	if !isMessageValue(typ) {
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
	visit(pass, func(node ast.Node, stack []ast.Node) {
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
			if !isAddressed(parentOf(stack)) && !declares(parentOf(stack)) {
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
		return isNil(pass, parent.X) || isNil(pass, parent.Y)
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

// isTestifyComparison reports whether fn is one of testify's equality
// assertions.
func isTestifyComparison(fn *types.Func) bool {
	return slices.Contains([]string{"Equal", "NotEqual", "EqualValues", "NotEqualValues", "Exactly", "ObjectsAreEqual"}, testifyAssertion(fn))
}

// testifyAssertion returns the name of the testify assertion fn, without
// the f of its formatting variant, or "" when fn is not one.
func testifyAssertion(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	path := fn.Pkg().Path()
	if !slices.Contains([]string{"assert", "require", "suite"}, path[strings.LastIndex(path, "/")+1:]) ||
		!strings.HasPrefix(path, "github.com/stretchr/testify/") {
		return ""
	}
	return strings.TrimSuffix(fn.Name(), "f")
}

// comparedArgs returns the arguments of a call of a testify comparison that
// it compares: those passed for its expected and actual parameters, not the
// test, nor the message and its format arguments.
func comparedArgs(fn *types.Func, call *ast.CallExpr) []ast.Expr {
	params := fn.Signature().Params()
	var compared []ast.Expr
	for index, arg := range call.Args {
		if index < params.Len() && slices.Contains([]string{"expected", "actual"}, params.At(index).Name()) {
			compared = append(compared, arg)
		}
	}
	return compared
}

func checkTestifyProtoEqual(pass *analysis.Pass) {
	visit(pass, func(node ast.Node, _ []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := calledFunc(pass, call)
		if !isTestifyComparison(fn) {
			return
		}
		if slices.ContainsFunc(comparedArgs(fn, call), func(arg ast.Expr) bool {
			typ := pass.TypesInfo.TypeOf(arg)
			return isMessage(typ) || isMessageValue(typ)
		}) {
			pass.Reportf(call.Pos(), "testify compares messages with reflection; use cmp.Diff with protocmp.Transform()")
		}
	})
}
