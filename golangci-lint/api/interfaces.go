package api

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// usedTypes returns the types of the parameters and struct fields declared
// in the files.
func usedTypes(pass *analysis.Pass, files []*ast.File) []types.Type {
	var used []types.Type
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			var lists []*ast.FieldList
			switch node := node.(type) {
			case *ast.FuncType:
				lists = append(lists, node.Params)
			case *ast.StructType:
				lists = append(lists, node.Fields)
			case *ast.InterfaceType:
				lists = append(lists, interfaceResults(node)...)
			}
			for _, fields := range lists {
				for _, field := range fields.List {
					typ := field.Type
					if variadic, ok := typ.(*ast.Ellipsis); ok {
						typ = variadic.Elt
					}
					used = append(used, pass.TypesInfo.TypeOf(typ))
				}
			}
			return true
		})
	}
	return used
}

// interfaceResults returns the result lists of an interface's methods. An
// interface that another interface's method returns is part of that
// interface's contract, consumed wherever the other one is.
func interfaceResults(iface *ast.InterfaceType) []*ast.FieldList {
	var lists []*ast.FieldList
	for _, method := range iface.Methods.List {
		if fn, ok := method.Type.(*ast.FuncType); ok && fn.Results != nil {
			lists = append(lists, fn.Results)
		}
	}
	return lists
}

func isUsed(typ types.Type, used []types.Type) bool {
	for _, candidate := range used {
		if types.Identical(candidate, typ) {
			return true
		}
	}
	return false
}

// concreteTypes returns the non-interface types the files declare at
// package level.
func concreteTypes(pass *analysis.Pass, files []*ast.File) []types.Type {
	var found []types.Type
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				if spec, ok := spec.(*ast.TypeSpec); ok && !types.IsInterface(pass.TypesInfo.Defs[spec.Name].Type()) {
					found = append(found, pass.TypesInfo.Defs[spec.Name].Type())
				}
			}
		}
	}
	return found
}

// implementedBy reports whether one of the types, or a pointer to one,
// implements iface.
func implementedBy(candidates []types.Type, iface *types.Interface) bool {
	for _, candidate := range candidates {
		if types.Implements(candidate, iface) || types.Implements(types.NewPointer(candidate), iface) {
			return true
		}
	}
	return false
}

// checkInterfaces flags large interfaces, and exported interfaces declared
// next to an implementation that the package does not consume. Only
// hand-written production types count as implementations: a generated
// mock beside a contract is not the producer the rule is about.
func checkInterfaces(pass *analysis.Pass, maxMethods int) {
	files := syntax.Production(pass.Fset, pass.Files)
	used := usedTypes(pass, files)
	implementations := concreteTypes(pass, files)
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)
			if !ok {
				return true
			}
			typeName := pass.TypesInfo.Defs[spec.Name]
			iface, ok := typeName.Type().Underlying().(*types.Interface)
			if !ok {
				return true
			}
			if size := iface.NumExplicitMethods() + iface.NumEmbeddeds(); size > maxMethods {
				pass.Reportf(spec.Pos(), "interface %s has %d members (methods and embedded interfaces); keep interfaces small", spec.Name.Name, size)
			}
			if typeName.Exported() && iface.NumMethods() > 0 && !isSealed(iface) && implementedBy(implementations, iface) && !isUsed(typeName.Type(), used) {
				pass.Reportf(spec.Pos(), "interface %s is declared next to its implementation; define it where it is used", spec.Name.Name)
			}
			return true
		})
	}
}

// isSealed reports whether an interface has an unexported method: only its
// own package can implement it, so no consumer could declare it. It is a
// closed set of the package's own types, such as the option type of the
// functional options pattern, not an abstraction of a dependency.
func isSealed(iface *types.Interface) bool {
	for method := range iface.Methods() {
		if !method.Exported() {
			return true
		}
	}
	return false
}

// declaredType is a non-generic, non-alias type declared at package level in
// a non-generated file.
type declaredType struct {
	object *types.TypeName
	pos    token.Pos
	test   bool
}

func (d declaredType) iface() *types.Interface {
	iface, ok := d.object.Type().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return nil
	}
	return iface
}

func (d declaredType) implements(iface *types.Interface) bool {
	declared := d.object.Type()
	return types.Implements(declared, iface) || types.Implements(types.NewPointer(declared), iface)
}

// packageTypes splits the package's declared types into interfaces with
// methods and concrete types. Only a type declared with an interface type
// literal is an interface the package defines: a type defined from another
// interface, as in type FairTaskManager TaskManager, gives an existing
// interface a second name, such as a distinct key for dependency
// injection, and designs no interface of its own.
func packageTypes(pass *analysis.Pass) ([]declaredType, []declaredType) {
	var interfaces, concrete []declaredType
	for _, file := range syntax.Handwritten(pass.Files) {
		test := syntax.IsTest(pass.Fset, file)
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				spec, _ := spec.(*ast.TypeSpec)
				if spec.Assign.IsValid() || spec.TypeParams != nil {
					continue
				}
				object, _ := pass.TypesInfo.Defs[spec.Name].(*types.TypeName)
				declared := declaredType{object: object, pos: spec.Name.Pos(), test: test}
				switch {
				case types.IsInterface(object.Type()):
					if _, literal := spec.Type.(*ast.InterfaceType); literal && declared.iface() != nil {
						interfaces = append(interfaces, declared)
					}
				default:
					concrete = append(concrete, declared)
				}
			}
		}
	}
	return interfaces, concrete
}

// interfaceFacts is what the interface rules need to know about one
// interface.
type interfaceFacts struct {
	declaredType
	uses            int
	implementations []declaredType
	testDoubles     bool
}

func interfaceReport(pass *analysis.Pass) []interfaceFacts {
	uses := map[types.Object]int{}
	for _, object := range pass.TypesInfo.Uses {
		uses[object]++
	}
	interfaces, concrete := packageTypes(pass)
	facts := make([]interfaceFacts, 0, len(interfaces))
	for _, declared := range interfaces {
		if declared.test {
			continue
		}
		fact := interfaceFacts{declaredType: declared, uses: uses[declared.object]}
		for _, candidate := range concrete {
			if !candidate.implements(declared.iface()) {
				continue
			}
			if candidate.test {
				fact.testDoubles = true
			} else {
				fact.implementations = append(fact.implementations, candidate)
			}
		}
		facts = append(facts, fact)
	}
	return facts
}

func checkUnusedInterfaces(pass *analysis.Pass) {
	for _, fact := range interfaceReport(pass) {
		if !fact.object.Exported() && fact.uses == 0 {
			pass.Reportf(fact.pos, "interface %s is never used; define an interface when something needs it", fact.object.Name())
		}
	}
}

// interfaceCalls returns the interface methods the package's non-test
// files call, or take as method values, through a value of interface type.
// Generated files count: a generated client that calls the interface, as
// RPC wrapper generators write, consumes it as surely as hand-written code.
func interfaceCalls(pass *analysis.Pass) map[types.Object]bool {
	called := map[types.Object]bool{}
	for _, file := range pass.Files {
		if syntax.IsTest(pass.Fset, file) {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if selection := pass.TypesInfo.Selections[selector]; selection != nil && types.IsInterface(selection.Recv()) {
				called[selection.Obj()] = true
			}
			return true
		})
	}
	return called
}

// consumes reports whether the package calls one of iface's methods through
// a value of interface type: it uses values of the interface, so the
// interface is on the consumer side, where Code Review Comments puts it.
func consumes(called map[types.Object]bool, iface *types.Interface) bool {
	for method := range iface.Methods() {
		if called[method] {
			return true
		}
	}
	return false
}

func checkInterfaceForMock(pass *analysis.Pass) {
	called := interfaceCalls(pass)
	for _, fact := range interfaceReport(pass) {
		if len(fact.implementations) == 1 && fact.testDoubles && !consumes(called, fact.iface()) {
			pass.Reportf(fact.pos, "interface %s has one real implementation, %s, plus test doubles; don't define an interface just to mock it",
				fact.object.Name(), fact.implementations[0].object.Name())
		}
	}
}

func checkReturnConcrete(pass *analysis.Pass) {
	known := knownInterfaces(pass.Pkg)
	funcTypes := knownFuncTypes(append([]*types.Package{pass.Pkg}, pass.Pkg.Imports()...))
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, decl := range file.Decls {
			function, ok := decl.(*ast.FuncDecl)
			if !ok || function.Body == nil || !syntax.ExportedFunc(pass, function) {
				continue
			}
			declared, _ := pass.TypesInfo.Defs[function.Name].(*types.Func)
			if !syntax.ImplementsMethod(known, declared) && !matchesFuncType(funcTypes, declared) {
				checkConcreteResults(pass, function, declared.Signature(), known)
			}
		}
	}
}

// knownFuncTypes returns the signatures of the function types declared at
// package level in the packages, such as type CertProviderFactory func(...)
// CertProvider.
func knownFuncTypes(pkgs []*types.Package) []*types.Signature {
	var found []*types.Signature
	for _, pkg := range pkgs {
		for _, name := range pkg.Scope().Names() {
			if object, ok := pkg.Scope().Lookup(name).(*types.TypeName); ok {
				if signature, ok := object.Type().Underlying().(*types.Signature); ok {
					found = append(found, signature)
				}
			}
		}
	}
	return found
}

// matchesFuncType reports whether a function, not a method, has the
// signature of one of the function types, so that it can be a value of that
// type, as a default factory is: the type fixes its results, interface
// included, as an interface fixes the signature of a method implementing
// it.
func matchesFuncType(funcTypes []*types.Signature, function *types.Func) bool {
	signature := function.Signature()
	return signature.Recv() == nil && slices.ContainsFunc(funcTypes, func(candidate *types.Signature) bool {
		return types.Identical(candidate, signature)
	})
}

// knownInterfaces returns the interfaces with methods declared at package
// level in the package and in the packages it imports.
func knownInterfaces(pkg *types.Package) []*types.Interface {
	return syntax.InterfacesIn(append([]*types.Package{pkg}, pkg.Imports()...))
}

// sealed reports whether an interface has an unexported method, so that
// only its own package can implement it. Such an interface is a closed set
// of variants, such as the option type of the functional options pattern,
// not an abstraction for consumers to mock, and its constructors return it
// so that callers can mix the variants.
func sealed(iface *types.Interface) bool {
	for method := range iface.Methods() {
		if !method.Exported() {
			return true
		}
	}
	return false
}

func checkConcreteResults(pass *analysis.Pass, function *ast.FuncDecl, signature *types.Signature, known []*types.Interface) {
	results := signature.Results()
	for index := range results.Len() {
		result := results.At(index).Type()
		iface, ok := result.Underlying().(*types.Interface)
		if !ok || syntax.IsBuiltinError(result) || iface.NumMethods() == 0 || sealed(iface) {
			continue
		}
		if concrete := onlyReturned(pass, function.Body, index, results.Len()); concrete != nil && !onlyImplements(concrete, iface, known) {
			pass.Reportf(function.Name.Pos(), "%s returns interface %s but always returns %s; return the concrete type",
				function.Name.Name, syntax.TypeString(pass, result), syntax.TypeString(pass, concrete))
		}
	}
}

// onlyImplements reports whether the concrete type exists only to implement
// the interface: it is unexported, and every exported method of its method
// set is one of the interface's, or one of another known interface that the
// type implements, which callers reach through that interface, as a client
// decorator's Route method is reached by asserting the RoutingClient
// interface. Methods promoted from an embedded sync.Mutex or sync.RWMutex do
// not count: see isLockMethod. Effective Go, which Code Review Comments supplements, says such
// a type need not be exported and its constructor should return the
// interface, as crc32.NewIEEE returns hash.Hash32: the concrete type would
// give callers nothing more.
func onlyImplements(concrete types.Type, iface *types.Interface, known []*types.Interface) bool {
	named := syntax.NamedOf(concrete)
	if named.Obj().Exported() {
		return false
	}
	methods := types.NewMethodSet(concrete)
	for i := range methods.Len() {
		method := methods.At(i).Obj()
		if method.Exported() && !interfaceHas(iface, method.Name()) && !implementedVia(concrete, method.Name(), known) &&
			!isLockMethod(method) {
			return false
		}
	}
	return true
}

// syncPackage is the path of package sync.
const syncPackage = "sync"

// isLockMethod reports whether method is one of sync.Mutex's or
// sync.RWMutex's, promoted from an embedded lock: the type's own
// synchronization, which no caller could use without racing or deadlocking
// the type's methods, so not a method a concrete result would let callers
// use.
func isLockMethod(method types.Object) bool {
	function, _ := method.(*types.Func)
	receiver := function.Signature().Recv().Type()
	if pointer, ok := receiver.(*types.Pointer); ok {
		receiver = pointer.Elem()
	}
	return syntax.HasNamedType(receiver, syncPackage, "Mutex") || syntax.HasNamedType(receiver, syncPackage, "RWMutex")
}

// implementedVia reports whether one of the interfaces has a method of that
// name and the concrete type implements it.
func implementedVia(concrete types.Type, name string, interfaces []*types.Interface) bool {
	return slices.ContainsFunc(interfaces, func(other *types.Interface) bool {
		return interfaceHas(other, name) && types.Implements(concrete, other)
	})
}

func interfaceHas(iface *types.Interface, name string) bool {
	for method := range iface.Methods() {
		if method.Name() == name {
			return true
		}
	}
	return false
}

// onlyReturned returns the one concrete type, declared in the package, that
// every return statement gives for result index, or nil when there is none.
func onlyReturned(pass *analysis.Pass, body *ast.BlockStmt, index, count int) types.Type {
	var found types.Type
	mixed := false
	syntax.InspectBody(body, func(node ast.Node) {
		ret, ok := node.(*ast.ReturnStmt)
		if !ok {
			return
		}
		if len(ret.Results) != count {
			mixed = true
			return
		}
		returned := pass.TypesInfo.TypeOf(ret.Results[index])
		if found == nil {
			found = returned
		}
		mixed = mixed || !types.Identical(found, returned) || !declaredIn(pass.Pkg, returned)
	})
	if mixed {
		return nil
	}
	return found
}

func declaredIn(pkg *types.Package, t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() == pkg && !types.IsInterface(named)
}

// returnConcreteHow explains what return-concrete-type flags.
const returnConcreteHow = "Flags an exported function whose interface result (other than error or an empty interface) is, in every " +
	"return statement, the same concrete type declared in the package. Not flagged: a type that exists only " +
	"to implement the interface, an unexported type none of whose exported methods, other than those promoted from an " +
	"embedded sync.Mutex or sync.RWMutex (its own lock, which callers could only race or deadlock), is outside the interface or " +
	"another interface, declared in the package or a package it imports, that the type implements (callers reach " +
	"such a method by asserting that interface), " +
	"such as a decorator wrapping the interface it returns, which Effective Go says the constructor should " +
	"return as the interface, as crc32.NewIEEE returns hash.Hash32; an interface with an " +
	"unexported method, which only its package can implement, such as the option type of the functional " +
	"options pattern (a closed set of variants that callers mix, not an abstraction to mock); and a method " +
	"whose receiver's type implements an interface, declared in the package or a package it imports, that " +
	"has a method of the same name, since the method's signature must then be the interface's; and a function " +
	"whose signature is identical to a function type declared in the package or a package it imports, such as a " +
	"default factory of type CertProviderFactory, since that type fixes its results in the same way."
