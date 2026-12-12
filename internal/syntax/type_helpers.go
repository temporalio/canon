package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

const importSeparator = "/"

const nameSeparator = "."

// JoinNames joins a package path and names with dots.
func JoinNames(parts ...string) string {
	return strings.Join(parts, nameSeparator)
}

// TestSupportImports are the packages only test code imports.
func TestSupportImports() []string {
	return []string{"testing", "go.uber.org/mock/gomock", "github.com/golang/mock/gomock", "github.com/stretchr/testify/"}
}

// IsTestSupport reports whether the package supports tests rather than
// being production code: one of its non-test files imports a testing
// package, which production code never does.
func IsTestSupport(pass *analysis.Pass) bool {
	for _, file := range Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			imported := ImportPath(spec)
			if slices.ContainsFunc(TestSupportImports(), func(support string) bool {
				return imported == support || strings.HasSuffix(support, importSeparator) && strings.HasPrefix(imported, support)
			}) {
				return true
			}
		}
	}
	return false
}

// FileName returns the name of the file holding node.
func FileName(pass *analysis.Pass, node ast.Node) string {
	return pass.Fset.Position(node.Pos()).Filename
}

// StructOf returns the struct type t refers to, through pointers, aliases
// and names, or nil.
func StructOf(t types.Type) *types.Struct {
	if t == nil {
		return nil
	}
	if named := NamedOf(t); named != nil {
		t = named
	}
	structType, _ := t.Underlying().(*types.Struct)
	return structType
}

// HasField reports whether the struct t refers to has a field called name.
func HasField(t types.Type, name string) bool {
	structType := StructOf(t)
	if structType == nil {
		return false
	}
	for field := range structType.Fields() {
		if field.Name() == name {
			return true
		}
	}
	return false
}

// ReceiverType returns the type of the method's receiver, or nil for a
// function.
func ReceiverType(pass *analysis.Pass, fn *ast.FuncDecl) types.Type {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return nil
	}
	return pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)
}

// ReceiverName returns the name of the method's receiver, or "".
func ReceiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return ""
	}
	return fn.Recv.List[0].Names[0].Name
}

// CallObject returns the function or method a call calls, or nil.
func CallObject(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	var ident *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return nil
	}
	fn, _ := pass.TypesInfo.Uses[ident].(*types.Func)
	return fn
}

// FunctionPath returns "package/path.Name" for a function, or
// "package/path.Type.Name" for a method.
func FunctionPath(fn *types.Func) string {
	if fn.Pkg() == nil {
		return fn.Name()
	}
	signature, _ := fn.Type().(*types.Signature)
	if recv := signature.Recv(); recv != nil {
		if named := NamedOf(recv.Type()); named != nil {
			return JoinNames(fn.Pkg().Path(), named.Obj().Name(), fn.Name())
		}
	}
	return JoinNames(fn.Pkg().Path(), fn.Name())
}

// Mentions reports whether any identifier under node satisfies match.
func Mentions(node ast.Node, match func(*ast.Ident) bool) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && match(ident) {
			found = true
		}
		return !found
	})
	return found
}

// IsNilIdent reports whether expr is the predeclared nil.
func IsNilIdent(pass *analysis.Pass, expr ast.Expr) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	_, isNil := pass.TypesInfo.Uses[ident].(*types.Nil)
	return isNil
}

// IsErrorType reports whether t is the predeclared error type.
func IsErrorType(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

// Results returns the types of a function's results.
func Results(pass *analysis.Pass, fn *ast.FuncDecl) []types.Type {
	var list []types.Type
	if fn.Type.Results == nil {
		return nil
	}
	for _, field := range fn.Type.Results.List {
		t := pass.TypesInfo.TypeOf(field.Type)
		for range max(1, len(field.Names)) {
			list = append(list, t)
		}
	}
	return list
}

// IsTestSuite reports whether t is a test suite: its method set, through a
// pointer, has T() *testing.T, as a testify suite's does.
func IsTestSuite(t types.Type) bool {
	// t is a method's receiver, so always a named type or a pointer to one.
	selection := types.NewMethodSet(types.NewPointer(NamedOf(t))).Lookup(nil, "T")
	if selection == nil {
		return false
	}
	signature, _ := selection.Type().(*types.Signature)
	if signature.Params().Len() != 0 || signature.Results().Len() != 1 {
		return false
	}
	result := NamedOf(signature.Results().At(0).Type())
	return result != nil && result.Obj().Pkg() != nil && result.Obj().Pkg().Path() == "testing" && result.Obj().Name() == "T"
}

// IsBuiltin reports whether call calls the named builtin function.
func IsBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	builtin, ok := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return ok && builtin.Name() == name
}

// NamesOneOf reports whether expr is an identifier referring to one of
// objects.
func NamesOneOf(pass *analysis.Pass, expr ast.Expr, objects map[types.Object]bool) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && objects[pass.TypesInfo.Uses[ident]]
}

func ImportPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
}

// writtenSelector returns the selector at the root of an assigned
// expression such as x.f, x.f[k] or x.f.g.
func WrittenSelectors(lhs ast.Expr) []*ast.SelectorExpr {
	var selectors []*ast.SelectorExpr
	for expr := ast.Unparen(lhs); expr != nil; {
		switch e := expr.(type) {
		case *ast.SelectorExpr:
			selectors = append(selectors, e)
			expr = ast.Unparen(e.X)
		case *ast.IndexExpr:
			expr = ast.Unparen(e.X)
		case *ast.StarExpr:
			expr = ast.Unparen(e.X)
		default:
			expr = nil
		}
	}
	return selectors
}

// Writes returns the selectors written by assignments, increments and
// address-of expressions in node.
func Writes(node ast.Node) map[*ast.SelectorExpr]bool {
	written := map[*ast.SelectorExpr]bool{}
	mark := func(expr ast.Expr) {
		for _, selector := range WrittenSelectors(expr) {
			written[selector] = true
		}
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range stmt.Lhs {
				mark(lhs)
			}
		case *ast.IncDecStmt:
			mark(stmt.X)
		case *ast.UnaryExpr:
			if stmt.Op == token.AND {
				mark(stmt.X)
			}
		}
		return true
	})
	return written
}

// IsFieldSelection reports whether selector selects a field, not a method
// such as the mutex's TryLock.
func IsFieldSelection(pass *analysis.Pass, selector *ast.SelectorExpr) bool {
	selection := pass.TypesInfo.Selections[selector]
	return selection != nil && selection.Kind() == types.FieldVal
}

// IsConstructor reports whether a function is a constructor: named New or
// new, alone or followed by an upper-case letter. A constructor sets up an
// object no other goroutine can see yet, so it needs no lock.
func IsConstructor(fn *ast.FuncDecl) bool {
	for _, prefix := range []string{newPrefix, unexportedNew} {
		if rest, ok := strings.CutPrefix(fn.Name.Name, prefix); ok {
			return rest == "" || unicode.IsUpper([]rune(rest)[0])
		}
	}
	return false
}

const newPrefix = "New"

const unexportedNew = "new"

// contextPackage is the import path of the standard context package.
const contextPackage = "context"

func IsContext(t types.Type) bool {
	named := NamedOf(t)
	return named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == contextPackage && named.Obj().Name() == "Context"
}

// Returns calls visit for each return statement of fn, not of nested
// function literals.
func Returns(fn *ast.FuncDecl, visit func(*ast.ReturnStmt)) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			visit(node)
		}
		return true
	})
}

// DeriveFrom returns seeds and the variables body derives from them, as
// derivedObjects does for one value.
func DeriveFrom(pass *analysis.Pass, body *ast.BlockStmt, seeds map[types.Object]bool) map[types.Object]bool {
	d := Derivation{pass: pass, derived: seeds}
	for d.changed = true; d.changed; {
		d.changed = false
		ast.Inspect(body, d.visit)
	}
	return d.derived
}

// Derivation tracks the variables derived from a value.
type Derivation struct {
	pass    *analysis.Pass
	derived map[types.Object]bool
	// changed reports whether the last pass derived another variable.
	changed bool
}

func (d *Derivation) visit(n ast.Node) bool {
	switch node := n.(type) {
	case *ast.AssignStmt:
		d.flow(node.Rhs, node.Lhs...)
	case *ast.ValueSpec:
		targets := make([]ast.Expr, 0, len(node.Names))
		for _, name := range node.Names {
			targets = append(targets, name)
		}
		d.flow(node.Values, targets...)
	case *ast.RangeStmt:
		d.flow([]ast.Expr{node.X}, node.Key, node.Value)
	case *ast.TypeSwitchStmt:
		// In switch t := x.(type), each clause declares its own t.
		if assign, ok := node.Assign.(*ast.AssignStmt); ok && d.carries(assign.Rhs) {
			for _, clause := range node.Body.List {
				d.mark(d.pass.TypesInfo.Implicits[clause])
			}
		}
	}
	return true
}

// carries reports whether one of exprs mentions a derived variable.
func (d *Derivation) carries(exprs []ast.Expr) bool {
	return slices.ContainsFunc(exprs, func(expr ast.Expr) bool {
		return Mentions(expr, func(ident *ast.Ident) bool { return d.derived[d.pass.TypesInfo.ObjectOf(ident)] })
	})
}

// mark records object, when there is one, as derived.
func (d *Derivation) mark(object types.Object) {
	if object != nil && !d.derived[object] {
		d.derived[object], d.changed = true, true
	}
}

// flow marks the variables the targets write into as derived when one of
// sources mentions a derived variable.
func (d *Derivation) flow(sources []ast.Expr, targets ...ast.Expr) {
	if !d.carries(sources) {
		return
	}
	for _, target := range targets {
		d.mark(d.pass.TypesInfo.ObjectOf(RootIdent(target)))
	}
}

// RootIdent returns the variable an assignment target writes into: x for x,
// x.f, x[i] or *x, or nil for another target, such as a call's result.
func RootIdent(expr ast.Expr) *ast.Ident {
	switch node := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return node
	case *ast.SelectorExpr:
		return RootIdent(node.X)
	case *ast.IndexExpr:
		return RootIdent(node.X)
	case *ast.StarExpr:
		return RootIdent(node.X)
	}
	return nil
}
