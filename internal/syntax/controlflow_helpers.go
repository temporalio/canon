package syntax

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

func ExportedFunc(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	if !decl.Name.IsExported() {
		return false
	}
	return decl.Recv == nil || ast.IsExported(ReceiverTypeName(pass.TypesInfo, decl))
}

func ComparesErrorWithNil(info *types.Info, cond *ast.BinaryExpr) bool {
	return IsNilExpr(info, cond.Y) && IsBuiltinError(info.TypeOf(cond.X)) || IsNilExpr(info, cond.X) && IsBuiltinError(info.TypeOf(cond.Y))
}

func IsNilExpr(info *types.Info, expr ast.Expr) bool {
	return info.Types[expr].IsNil()
}

// Uses reports whether expr refers to object.
func Uses(info *types.Info, expr ast.Expr, object types.Object) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		found = found || ok && info.Uses[ident] == object
		return !found
	})
	return found
}

const testingPackage = "testing"

const rapidPackage = "pgregory.net/rapid"

// NeverReturns reports whether calling function ends the goroutine or the
// program: testing and rapid Fatal, FailNow and Skip methods, os.Exit,
// runtime.Goexit, the log package's Fatal and Panic functions, and any
// method named Fatal, Fatalf, Fatalln or Fatalw, which by the convention of
// log, testing and the logging libraries that follow them (zap, logrus,
// glog) logs and then exits.
func NeverReturns(function *types.Func) bool {
	stops := []string{fatalName, fatalfName, "FailNow", "Skip", "Skipf", "SkipNow"}
	return IsFunc(function, testingPackage, stops...) ||
		IsFunc(function, rapidPackage, stops...) ||
		IsFunc(function, "os", "Exit") ||
		IsFunc(function, "runtime", "Goexit") ||
		IsFunc(function, "log", fatalName, fatalfName, "Fatalln", "Panic", "Panicf", "Panicln") ||
		FatalMethod(function)
}

// FatalMethod reports whether function is a method named Fatal, Fatalf,
// Fatalln or Fatalw.
func FatalMethod(function *types.Func) bool {
	if function == nil || function.Signature().Recv() == nil {
		return false
	}
	return slices.Contains([]string{fatalName, fatalfName, "Fatalln", "Fatalw"}, function.Name())
}

const builtinPanicName = "panic"

// fatalName and fatalfName are the testing methods that end a test.
const fatalName = "Fatal"

const fatalfName = "Fatalf"

// InspectSource calls visit for every node of every non-generated file.
func InspectSource(pass *analysis.Pass, visit func(node ast.Node) bool) {
	for _, file := range Handwritten(pass.Files) {
		ast.Inspect(file, visit)
	}
}

// HasNamedType reports whether t is the named type pkgPath.name.
func HasNamedType(t types.Type, pkgPath, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == pkgPath && named.Obj().Name() == name
}

func IsBuiltinError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

func IsBool(t types.Type) bool {
	basic, ok := types.Unalias(t).Underlying().(*types.Basic)
	return ok && basic.Kind() == types.Bool
}

// CalledFunc returns the function or method a call statically calls.
func CalledFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	var ident *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return nil
	}
	function, _ := info.Uses[ident].(*types.Func)
	return function
}

// IsFunc reports whether function is pkgPath.name, or a method of that name
// declared in pkgPath.
func IsFunc(function *types.Func, pkgPath string, names ...string) bool {
	if function == nil || function.Pkg() == nil || function.Pkg().Path() != pkgPath {
		return false
	}
	for _, name := range names {
		if function.Name() == name {
			return true
		}
	}
	return false
}

func IsPanicCall(info *types.Info, node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || ident.Name != builtinPanicName {
		return false
	}
	_, builtin := info.Uses[ident].(*types.Builtin)
	return builtin
}

// ReceiverTypeName returns the name of a method's receiver base type.
func ReceiverTypeName(info *types.Info, decl *ast.FuncDecl) string {
	return ReceiverNamed(info, decl).Obj().Name()
}

// ReceiverNamed returns a method's receiver base type.
func ReceiverNamed(info *types.Info, decl *ast.FuncDecl) *types.Named {
	method, _ := info.Defs[decl.Name].(*types.Func)
	receiver := method.Signature().Recv().Type()
	if pointer, ok := receiver.(*types.Pointer); ok {
		receiver = pointer.Elem()
	}
	named, _ := types.Unalias(receiver).(*types.Named)
	return named
}

// FuncBody is a function declaration or literal that has a body. A literal
// has no name.
type FuncBody struct {
	Name      string
	Signature *ast.FuncType
	Body      *ast.BlockStmt
}

// FunctionsWithBodies returns every function declaration and literal with a
// body in the non-generated files.
func FunctionsWithBodies(pass *analysis.Pass) []FuncBody {
	var found []FuncBody
	InspectSource(pass, func(node ast.Node) bool {
		switch function := node.(type) {
		case *ast.FuncDecl:
			if function.Body != nil {
				found = append(found, FuncBody{Name: function.Name.Name, Signature: function.Type, Body: function.Body})
			}
		case *ast.FuncLit:
			found = append(found, FuncBody{Signature: function.Type, Body: function.Body})
		}
		return true
	})
	return found
}

// InspectBody calls visit for every node in body except those inside
// function literals.
func InspectBody(body ast.Node, visit func(node ast.Node)) {
	ast.Inspect(body, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		if node != nil {
			visit(node)
		}
		return true
	})
}

// TypeString formats t, leaving out the analyzed package's own path.
func TypeString(pass *analysis.Pass, t types.Type) string {
	return types.TypeString(t, types.RelativeTo(pass.Pkg))
}

// InterfacesIn returns the interfaces with methods declared at package level
// in the packages.
func InterfacesIn(pkgs []*types.Package) []*types.Interface {
	var found []*types.Interface
	for _, scope := range pkgs {
		for _, name := range scope.Scope().Names() {
			object, ok := scope.Scope().Lookup(name).(*types.TypeName)
			if !ok {
				continue
			}
			if iface, ok := object.Type().Underlying().(*types.Interface); ok && iface.NumMethods() > 0 {
				found = append(found, iface)
			}
		}
	}
	return found
}

// ImplementsMethod reports whether method is a method its receiver's type
// needs to implement one of the interfaces: one with a method of the same
// name that the receiver's type, or a pointer to it, implements. Such a
// method's signature is the interface's, results included, so it cannot
// return a concrete type.
func ImplementsMethod(interfaces []*types.Interface, method *types.Func) bool {
	receiver := method.Signature().Recv()
	if receiver == nil {
		return false
	}
	recvType := receiver.Type()
	if pointer, ok := recvType.(*types.Pointer); ok {
		recvType = pointer.Elem()
	}
	return slices.ContainsFunc(interfaces, func(iface *types.Interface) bool {
		has := false
		for candidate := range iface.Methods() {
			has = has || candidate.Name() == method.Name()
		}
		return has && (types.Implements(recvType, iface) || types.Implements(types.NewPointer(recvType), iface))
	})
}
