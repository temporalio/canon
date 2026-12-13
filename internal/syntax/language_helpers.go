package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// EachCall calls visit for every call expression in the non-generated files.
func EachCall(pass *analysis.Pass, visit func(call *ast.CallExpr)) {
	for _, file := range Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				visit(call)
			}
			return true
		})
	}
}

func Signature(t types.Type) *types.Signature {
	sig, _ := t.(*types.Signature)
	return sig
}

// AssignedValues returns the values the scope assigns to the variable, with
// nil for an assignment from a call with several results.
func AssignedValues(pass *analysis.Pass, scope ast.Node, variable *types.Var) []ast.Expr {
	var values []ast.Expr
	ast.Inspect(scope, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			values = append(values, StoredIn(pass, node.Lhs, node.Rhs, variable)...)
		case *ast.ValueSpec:
			values = append(values, StoredIn(pass, node.Names, node.Values, variable)...)
		}
		return true
	})
	return values
}

// StoredIn returns the values of one assignment or declaration that go to
// the variable, with nil where the values are a call with several results.
func StoredIn[E ast.Expr](pass *analysis.Pass, targets []E, values []ast.Expr, variable *types.Var) []ast.Expr {
	var stored []ast.Expr
	for i, target := range targets {
		if IdentObject(pass, target) != variable {
			continue
		}
		if len(values) != len(targets) {
			stored = append(stored, nil)
			continue
		}
		stored = append(stored, values[i])
	}
	return stored
}

// AddressTaken reports whether the scope takes the variable's address.
func AddressTaken(pass *analysis.Pass, scope ast.Node, variable *types.Var) bool {
	taken := false
	ast.Inspect(scope, func(node ast.Node) bool {
		unary, _ := node.(*ast.UnaryExpr)
		taken = taken || unary != nil && unary.Op == token.AND && IdentObject(pass, unary.X) == variable
		return !taken
	})
	return taken
}

type FormatVerb struct {
	Verb       rune
	Start, End int
	Arg        int
}

// FormatVerbs yields directives with byte offsets and zero-based operand
// indexes. The grammar is flags, width, precision, optional index, then
// verb. Width and precision each consume an operand when specified by *.
func FormatVerbs(format string) func(func(FormatVerb) bool) {
	return func(yield func(FormatVerb) bool) {
		arg := 0
		for end := 0; end < len(format); {
			offset := strings.IndexByte(format[end:], '%')
			if offset < 0 {
				return
			}
			start := end + offset
			end = start + 1
			flags := strings.TrimLeft(format[end:], "#0+- ")
			end = len(format) - len(flags)
			indexed := ScanFormatIndex(format, &end, &arg)
			if ScanFormatSize(format, &end, &arg) {
				indexed = false
			}
			if end < len(format) && format[end] == '.' {
				end++
				indexed = ScanFormatIndex(format, &end, &arg)
				if ScanFormatSize(format, &end, &arg) {
					indexed = false
				}
			}
			if !indexed {
				ScanFormatIndex(format, &end, &arg)
			}
			if end == len(format) {
				return
			}
			verb, size := utf8.DecodeRuneInString(format[end:])
			end += size
			if verb != '%' {
				if !yield(FormatVerb{Verb: verb, Start: start, End: end, Arg: arg}) {
					return
				}
				arg++
			}
		}
	}
}

func ScanFormatIndex(format string, end, arg *int) bool {
	if *end == len(format) || format[*end] != '[' {
		return false
	}
	start := *end + 1
	next := start
	ScanFormatDigits(format, &next)
	if next == len(format) || format[next] != ']' {
		return false
	}
	*end = next + 1
	index, err := strconv.ParseUint(format[start:next], 10, 31)
	if err != nil || index == 0 {
		return false
	}
	*arg = int(index) - 1
	return true
}

func ScanFormatSize(format string, end, arg *int) bool {
	if *end < len(format) && format[*end] == '*' {
		*end++
		*arg++
		return true
	}
	ScanFormatDigits(format, end)
	return false
}

func ScanFormatDigits(format string, end *int) {
	for *end < len(format) && format[*end] >= '0' && format[*end] <= '9' {
		*end++
	}
}

// Import paths the rules look for.
const testingPath = "testing"

// InitName is the name of a Go initialization function.
const InitName = "init"

// IsConstructorName reports whether a function name starts with New or new,
// as constructors' names do.
func IsConstructorName(name string) bool {
	return strings.HasPrefix(name, "New") || strings.HasPrefix(name, newBuiltin)
}

// CalleeFunc returns the function or method a call statically calls, or nil.
func CalleeFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// IsPackageFunc reports whether fn is the package-level function path.name.
func IsPackageFunc(fn *types.Func, path, name string) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == path && fn.Name() == name && fn.Signature().Recv() == nil
}

// newBuiltin is the name of the built-in function new.
const newBuiltin = "new"

// IsBuiltinCall reports whether the call calls the named builtin.
func IsBuiltinCall(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if ident == nil {
		return false
	}
	builtin, _ := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return builtin != nil && builtin.Name() == name
}

// StringLiteral returns the value of a string literal.
func StringLiteral(expr ast.Expr) (string, bool) {
	lit, _ := expr.(*ast.BasicLit)
	if lit == nil || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

// IsTestingType reports whether t is *testing.T, *testing.B, *testing.F or
// testing.TB.
func IsTestingType(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, _ := t.(*types.Named)
	if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != testingPath {
		return false
	}
	switch named.Obj().Name() {
	case "T", "B", "F", "TB":
		return true
	}
	return false
}

// TestingMethodCall returns the method name when the call is a method call
// on a value of a testing type.
func TestingMethodCall(pass *analysis.Pass, call *ast.CallExpr) string {
	selector, _ := call.Fun.(*ast.SelectorExpr)
	if selector == nil || !IsTestingType(pass.TypesInfo.TypeOf(selector.X)) {
		return ""
	}
	return selector.Sel.Name
}

// InspectShallow walks the node without entering function literals.
func InspectShallow(node ast.Node, visit func(ast.Node) bool) {
	ast.Inspect(node, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		return visit(n)
	})
}

// PackageTypes returns the defined types declared at package level in pkg
// and in the packages it imports directly.
func PackageTypes(pkg *types.Package) []*types.Named {
	var named []*types.Named
	for _, declaring := range append([]*types.Package{pkg}, pkg.Imports()...) {
		for _, name := range declaring.Scope().Names() {
			if typeName, ok := declaring.Scope().Lookup(name).(*types.TypeName); ok && !typeName.IsAlias() {
				if defined, ok := typeName.Type().(*types.Named); ok {
					named = append(named, defined)
				}
			}
		}
	}
	return named
}

// InterfaceScope maps a method name to the interfaces declared at package
// level in a package and its direct imports that have a method of that
// name, generic ones included.
type InterfaceScope map[string][]*types.Named

// NewInterfaceScope collects the interfaces of the package and its direct
// imports.
func NewInterfaceScope(pkg *types.Package) InterfaceScope {
	scope := InterfaceScope{}
	for _, named := range PackageTypes(pkg) {
		iface, ok := named.Underlying().(*types.Interface)
		if !ok {
			continue
		}
		for method := range iface.Methods() {
			scope[method.Name()] = append(scope[method.Name()], named)
		}
	}
	return scope
}

// implements reports whether the concrete method implements a method of the
// same name of an interface in scope: its receiver type, or a pointer to it,
// implements the interface.
func (s InterfaceScope) Implements(method *types.Func) bool {
	recv := method.Signature().Recv()
	if recv == nil {
		return false
	}
	receiver := types.NewPointer(NamedOf(recv.Type()))
	return slices.ContainsFunc(s[method.Name()], func(iface *types.Named) bool {
		return ImplementsNamed(receiver, iface)
	})
}

// ImplementsNamed reports whether t implements the interface type iface.
// When iface or t is generic, its instantiation is unknown, so t implements
// iface when it has each of iface's methods with the same number of
// parameters and results and the same variadic form.
func ImplementsNamed(t types.Type, iface *types.Named) bool {
	underlying, ok := iface.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	if iface.TypeParams().Len() == 0 && !IsGeneric(t) {
		return types.Implements(t, underlying)
	}
	for method := range underlying.Methods() {
		found, _, _ := types.LookupFieldOrMethod(t, true, method.Pkg(), method.Name())
		fn, ok := found.(*types.Func)
		if !ok || !SameShape(fn.Signature(), method.Signature()) {
			return false
		}
	}
	return underlying.NumMethods() > 0
}

// IsGeneric reports whether t, or the type it points to, is a generic type
// or an instance of one.
func IsGeneric(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && (named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0)
}

// SameShape reports whether two signatures have the same number of
// parameters and results and the same variadic form.
func SameShape(a, b *types.Signature) bool {
	return a.Params().Len() == b.Params().Len() && a.Results().Len() == b.Results().Len() && a.Variadic() == b.Variadic()
}

func SpecNames(decl *ast.GenDecl) []*ast.Ident {
	var names []*ast.Ident
	for _, spec := range decl.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			names = append(names, spec.Name)
		case *ast.ValueSpec:
			names = append(names, spec.Names...)
		}
	}
	return names
}

func IdentObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	ident, _ := expr.(*ast.Ident)
	if ident == nil {
		return nil
	}
	if object := pass.TypesInfo.Defs[ident]; object != nil {
		return object
	}
	return pass.TypesInfo.Uses[ident]
}

// ModifiedTargets calls visit for each expression the body assigns to,
// increments, decrements or takes the address of.
func ModifiedTargets(body *ast.BlockStmt, visit func(target ast.Expr)) {
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				visit(target)
			}
		case *ast.IncDecStmt:
			visit(node.X)
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				visit(node.X)
			}
		}
		return true
	})
}

// RootOf strips field selections, indexing, dereferences and parentheses to
// find the variable an expression modifies.
func RootOf(expr ast.Expr) ast.Expr {
	for {
		switch inner := expr.(type) {
		case *ast.SelectorExpr:
			expr = inner.X
		case *ast.IndexExpr:
			expr = inner.X
		case *ast.StarExpr:
			expr = inner.X
		case *ast.ParenExpr:
			expr = inner.X
		default:
			return expr
		}
	}
}

// LocalDeclarations maps each variable declared in the body to the
// statement declaring it. Variables declared together, such as the context
// and cancel function of ctx, cancel := context.WithCancel(parent), belong
// together.
func LocalDeclarations(pass *analysis.Pass, body ast.Node) map[types.Object]ast.Node {
	declarations := map[types.Object]ast.Node{}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				declarations[pass.TypesInfo.Defs[IdentOf(target)]] = node
			}
		case *ast.ValueSpec:
			for _, name := range node.Names {
				declarations[pass.TypesInfo.Defs[name]] = node
			}
		}
		return true
	})
	delete(declarations, nil)
	return declarations
}

func IdentOf(expr ast.Expr) *ast.Ident {
	ident, _ := expr.(*ast.Ident)
	return ident
}
