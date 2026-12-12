package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// protoReflect is the method every protocol buffer message has.
const protoReflect = "ProtoReflect"

// IsMessage reports whether values of typ are protocol buffer messages.
func IsMessage(typ types.Type) bool {
	return typ != nil && HasMethod(typ, protoReflect)
}

// HasMethod reports whether the method set of typ has the exported method
// name.
func HasMethod(typ types.Type, name string) bool {
	methods := types.NewMethodSet(typ)
	found := false
	for index := range methods.Len() {
		found = found || methods.At(index).Obj().Name() == name
	}
	return found
}

// IsMessageValue reports whether typ is a message struct type used by value.
func IsMessageValue(typ types.Type) bool {
	if _, pointer := typ.Underlying().(*types.Pointer); pointer {
		return false
	}
	if _, iface := typ.Underlying().(*types.Interface); iface {
		return false
	}
	return IsMessage(types.NewPointer(typ))
}

// TestifyAssertion returns the name of the testify assertion fn, without
// the f of its formatting variant, or "" when fn is not one.
func TestifyAssertion(fn *types.Func) string {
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

// ComparedArgs returns the arguments of a call of a testify comparison that
// it compares: those passed for its expected and actual parameters, not the
// test, nor the message and its format arguments.
func ComparedArgs(fn *types.Func, call *ast.CallExpr) []ast.Expr {
	params := fn.Signature().Params()
	var compared []ast.Expr
	for index, arg := range call.Args {
		if index < params.Len() && slices.Contains([]string{"expected", "actual"}, params.At(index).Name()) {
			compared = append(compared, arg)
		}
	}
	return compared
}

// ValuesAssignedTo returns the expressions an assignment or declaration
// assigns to obj; a call returning several values stands for each of them.
func ValuesAssignedTo(pass *analysis.Pass, node ast.Node, obj types.Object) []ast.Expr {
	var targets, values []ast.Expr
	switch node := node.(type) {
	case *ast.AssignStmt:
		targets, values = node.Lhs, node.Rhs
	case *ast.ValueSpec:
		for _, name := range node.Names {
			targets = append(targets, name)
		}
		values = node.Values
	default:
		return nil
	}
	var assigned []ast.Expr
	for index, target := range targets {
		if !RefersTo(pass, target, obj) {
			continue
		}
		switch {
		case len(values) == len(targets):
			assigned = append(assigned, values[index])
		case len(values) == 1:
			assigned = append(assigned, values[0])
		}
	}
	return assigned
}

// EnclosingBody returns the body of the innermost function enclosing the
// stack.
func EnclosingBody(stack []ast.Node) *ast.BlockStmt {
	for _, node := range slices.Backward(stack) {
		switch fn := node.(type) {
		case *ast.FuncLit:
			return fn.Body
		case *ast.FuncDecl:
			return fn.Body
		}
	}
	return nil
}

func IsEquality(node ast.Node) (*ast.BinaryExpr, bool) {
	binary, ok := node.(*ast.BinaryExpr)
	return binary, ok && (binary.Op == token.EQL || binary.Op == token.NEQ)
}

// dot separates a package path from a name, and a type name from a method.
const dot = "."

// Visit calls inspect for every node of every file that is not generated,
// with the nodes enclosing it, outermost first.
func Visit(pass *analysis.Pass, inspect func(node ast.Node, stack []ast.Node)) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		InspectWithStack(file, inspect)
	}
}

// InspectWithStack calls inspect for every node under root, including
// root, with the nodes from root down that enclose it, outermost first.
func InspectWithStack(root ast.Node, inspect func(node ast.Node, stack []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		inspect(node, stack)
		stack = append(stack, node)
		return true
	})
}

// ParentOf returns the innermost enclosing node.
// It must not be called for a file node, which has none.
func ParentOf(stack []ast.Node) ast.Node {
	return stack[len(stack)-1]
}

// QualifiedFuncPath returns "pkgpath.Name" for a package-level function and
// "pkgpath.Type.Name" for a method, or "" for nil.
func QualifiedFuncPath(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return fn.Pkg().Path() + dot + fn.Name()
	}
	typ := recv.Type()
	if pointer, ok := typ.(*types.Pointer); ok {
		typ = pointer.Elem()
	}
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok {
		return fn.Pkg().Path() + dot + fn.Name()
	}
	return fn.Pkg().Path() + dot + named.Obj().Name() + dot + fn.Name()
}

// ObjectOf returns the object an identifier expression refers to. It
// reports false when expr is not an identifier or refers to nothing.
func ObjectOf(pass *analysis.Pass, expr ast.Expr) (types.Object, bool) {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil, false
	}
	obj := pass.TypesInfo.ObjectOf(ident)
	return obj, obj != nil
}

// RefersTo reports whether expr is an identifier referring to one of objs.
func RefersTo(pass *analysis.Pass, expr ast.Expr, objs ...types.Object) bool {
	obj, ok := ObjectOf(pass, expr)
	return ok && slices.Contains(objs, obj)
}

// IsNil reports whether expr is the predeclared nil.
func IsNil(pass *analysis.Pass, expr ast.Expr) bool {
	return pass.TypesInfo.Types[expr].IsNil()
}
