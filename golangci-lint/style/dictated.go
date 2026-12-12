package style

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// methodSet indexes, by method name, the methods of concrete named types and
// the named, non-generic interfaces that declare a method of that name.
type methodSet struct {
	methods    map[string][]*types.Func
	interfaces map[string][]*types.Interface
}

func newMethodSet() methodSet {
	return methodSet{methods: map[string][]*types.Func{}, interfaces: map[string][]*types.Interface{}}
}

func (set methodSet) add(typeName *types.TypeName) {
	named, ok := typeName.Type().(*types.Named)
	if !ok {
		// unsafe.Pointer is a type name for a basic type.
		return
	}
	if iface, ok := named.Underlying().(*types.Interface); ok {
		if named.TypeParams().Len() > 0 {
			// Implements is undefined for uninstantiated generic types.
			return
		}
		for method := range iface.Methods() {
			set.interfaces[method.Name()] = append(set.interfaces[method.Name()], iface)
		}
		return
	}
	for method := range named.Methods() {
		set.methods[method.Name()] = append(set.methods[method.Name()], method)
	}
}

// implementsInterface reports whether method is how its receiver type
// implements one of the set's interfaces that declares a method of the same
// name, so that the interface fixes the method's name and signature.
func (set methodSet) implementsInterface(method *types.Func) bool {
	receiver := syntax.NamedOf(method.Signature().Recv().Type())
	for _, iface := range set.interfaces[method.Name()] {
		if types.Implements(receiver, iface) || types.Implements(types.NewPointer(receiver), iface) {
			return true
		}
	}
	return false
}

// methodIndex indexes the package-level types declared in the analyzed
// package and in every package it imports, directly or not. Names and
// signatures they fix are not chosen by the code that has to match them.
type methodIndex struct {
	// all holds every type.
	all methodSet
	// outside holds the types declared outside the package's handwritten
	// files: in the packages it imports and in its generated files.
	outside methodSet
}

// newMethodIndex indexes the package-level types the analyzed package can
// reach.
func newMethodIndex(pass *analysis.Pass) methodIndex {
	index := methodIndex{all: newMethodSet(), outside: newMethodSet()}
	generated := generatedFiles(pass)
	for _, pkg := range reachablePackages(pass.Pkg) {
		scope := pkg.Scope()
		for _, name := range scope.Names() {
			typeName, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || typeName.IsAlias() {
				continue
			}
			index.all.add(typeName)
			if pkg != pass.Pkg || generated[pass.Fset.File(typeName.Pos())] {
				index.outside.add(typeName)
			}
		}
	}
	return index
}

// reachablePackages returns pkg and every package it imports, directly or
// not.
func reachablePackages(pkg *types.Package) []*types.Package {
	seen := map[*types.Package]bool{}
	var found []*types.Package
	var visit func(pkg *types.Package)
	visit = func(pkg *types.Package) {
		if seen[pkg] {
			return
		}
		seen[pkg] = true
		found = append(found, pkg)
		for _, imported := range pkg.Imports() {
			visit(imported)
		}
	}
	visit(pkg)
	return found
}

// generatedFiles returns the package's generated files.
func generatedFiles(pass *analysis.Pass) map[*token.File]bool {
	generated := map[*token.File]bool{}
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			generated[pass.Fset.File(file.Pos())] = true
		}
	}
	return generated
}

// funcValues returns the functions and methods the package refers to other
// than by calling them: passed as arguments, assigned, or taken as method
// values. Their signatures must match the function types they are used as.
func apiFuncValues(pass *analysis.Pass) map[types.Object]bool {
	called := map[*ast.Ident]bool{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				called[apiCalleeIdent(call.Fun)] = true
			}
			return true
		})
	}
	values := map[types.Object]bool{}
	for ident, object := range pass.TypesInfo.Uses {
		if _, isFunc := object.(*types.Func); isFunc && !called[ident] {
			values[object] = true
		}
	}
	return values
}

// calleeIdent returns the identifier that names a called function, looking
// through parentheses, selectors and instantiations, or nil.
func apiCalleeIdent(fun ast.Expr) *ast.Ident {
	for {
		switch current := ast.Unparen(fun).(type) {
		case *ast.Ident:
			return current
		case *ast.SelectorExpr:
			return current.Sel
		case *ast.IndexExpr:
			fun = current.X
		case *ast.IndexListExpr:
			fun = current.X
		default:
			return nil
		}
	}
}
