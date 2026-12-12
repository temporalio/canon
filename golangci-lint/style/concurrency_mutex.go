package style

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syncsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// muEmbeddedMutexRule describes the rule that a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type.
func muEmbeddedMutexRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info:    rule.Info{ID: "mutex-embedded-in-mu", Family: "mutex", Source: syncsyntax.ConventionSource, Class: rule.Style, Summary: "a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type"},
		Details: "Flags an embedded sync.Mutex or sync.RWMutex in any struct that is not the anonymous struct type of a field named mu.",
		Check:   checkEmbeddedMutex,
	}
}

// muNamedMutexRule describes the rule that no named mutex fields.
func muNamedMutexRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info:    rule.Info{ID: "lock-named-mutex", Family: "lock", Source: syncsyntax.ConventionSource, Class: rule.Style, Summary: "no named mutex fields"},
		Details: "Flags every named struct field of type sync.Mutex, sync.RWMutex, or a pointer to either.",
		Check:   checkNamedMutex,
	}
}

// muUnguardedOutsideRule describes the rule that unguarded, immutable fields are outside mu.
func muUnguardedOutsideRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "lock-unguarded-fields", Family: "lock", Source: syncsyntax.ConventionSource, Class: rule.Style, Summary: "unguarded, immutable fields are outside mu"},
		Details: "Flags a field of basic type inside mu that the package never writes outside functions named " +
			"New or new, alone or followed by an upper-case letter. Writes are assignments, increments and taking the field's address.",
		Check: checkUnguardedOutside,
	}
}

// lockedSuffixEarnedRule describes the rule that a function with the Locked or RLocked suffix touches fields inside mu.
func lockedSuffixEarnedRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "locked-suffix-earned", Family: "locked", Source: syncsyntax.ConventionSource, Class: rule.Style, Summary: "a function with the Locked or RLocked suffix touches fields inside mu"},
		Details: "Flags a *Locked or *RLocked function that neither accesses an x.mu.<field>, nor accesses a field of " +
			"a struct that holds a sync.Mutex or sync.RWMutex directly and has no mu field (its fields beside " +
			"the mutex are the guarded ones), nor calls another *Locked or *RLocked function. Test, Benchmark " +
			"and Fuzz functions, and Test methods of test suites, in test files, and predicates named Locked, " +
			"IsLocked or isLocked, have no lock suffix. A method implementing an interface method of the same " +
			"name, of the package or a package it imports, is not flagged: the interface's contract chose the " +
			"name and its caller holds the lock. A function with no mutex in reach is flagged here, once, " +
			"rather than at its call sites by locked-caller.",
		Check: checkSuffixEarned,
	}
}

func eachStruct(pass *analysis.Pass, visit func(*ast.StructType)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			if structType, ok := n.(*ast.StructType); ok {
				visit(structType)
			}
			return true
		})
	}
}

func checkEmbeddedMutex(pass *analysis.Pass) {
	allowed := map[*ast.StructType]bool{}
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			inner, ok := field.Type.(*ast.StructType)
			if ok && len(field.Names) == 1 && field.Names[0].Name == syncsyntax.MuField {
				allowed[inner] = true
			}
		}
	})
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			if len(field.Names) == 0 && syncsyntax.IsMutex(pass.TypesInfo.TypeOf(field.Type)) && !allowed[structType] {
				pass.Reportf(field.Pos(), "embed the mutex in a field named mu of anonymous struct type")
			}
		}
	})
}

func checkNamedMutex(pass *analysis.Pass) {
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			if !syncsyntax.IsMutex(pass.TypesInfo.TypeOf(field.Type)) {
				continue
			}
			for _, name := range field.Names {
				pass.Reportf(name.Pos(), "mutex field %s must be embedded, unnamed, in a mu struct", name.Name)
			}
		}
	})
}

func checkSuffixEarned(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if syncsyntax.DeclaredSuffix(pass, fn) == syncsyntax.NoSuffix || implementsInterfaceMethod(pass, fn) {
			continue
		}
		facts := syncsyntax.FactsOf(pass, fn)
		if len(facts.Accesses) == 0 && len(facts.Callees) == 0 && !touchesUngroupedGuarded(pass, fn) {
			pass.Reportf(fn.Name.Pos(), "%s has a lock suffix but touches no field inside mu", fn.Name.Name)
		}
	}
}

// implementsInterfaceMethod reports whether fn is a method its type has in
// order to implement an interface, of the package or of a package it imports,
// with a method of that name: the interface's contract chose the name, and an
// implementation that guards nothing of its own still runs under the lock
// its caller holds.
func implementsInterfaceMethod(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return false
	}
	// A method's receiver is always a named type or a pointer to one.
	receiver := types.NewPointer(syntax.NamedOf(syntax.ReceiverType(pass, fn)))
	scopes := []*types.Scope{pass.Pkg.Scope()}
	for _, imported := range pass.Pkg.Imports() {
		scopes = append(scopes, imported.Scope())
	}
	for _, scope := range scopes {
		for _, name := range scope.Names() {
			typeName, ok := scope.Lookup(name).(*types.TypeName)
			if !ok {
				continue
			}
			iface, ok := typeName.Type().Underlying().(*types.Interface)
			if !ok || iface.Empty() {
				continue
			}
			method, _, _ := types.LookupFieldOrMethod(iface, false, typeName.Pkg(), fn.Name.Name)
			if method != nil && types.Implements(receiver, iface) {
				return true
			}
		}
	}
	return false
}

// touchesUngroupedGuarded reports whether fn accesses a field, other than
// a mutex, of a struct that holds a mutex directly and has no mu field: such
// a struct keeps its guarded fields beside the mutex rather than inside mu.
func touchesUngroupedGuarded(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if !ok {
			return !found
		}
		selection := pass.TypesInfo.Selections[selector]
		found = found || selection != nil && selection.Kind() == types.FieldVal &&
			!syncsyntax.IsMutex(selection.Type()) && holdsMutexDirectly(selection.Recv())
		return !found
	})
	return found
}

// holdsMutexDirectly reports whether the struct t refers to has a mutex
// field, embedded or named (even one named mu), and no mu field grouping
// fields in a struct.
func holdsMutexDirectly(t types.Type) bool {
	// t is the receiver of a field selection, so always a struct.
	structType := syntax.StructOf(t)
	holds := false
	for field := range structType.Fields() {
		mutex := syncsyntax.IsMutex(field.Type())
		if field.Name() == syncsyntax.MuField && !mutex && syntax.StructOf(field.Type()) != nil {
			return false
		}
		holds = holds || mutex
	}
	return holds
}

func checkUnguardedOutside(pass *analysis.Pass) {
	candidates := map[*types.Var]*ast.Ident{}
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			inner, ok := field.Type.(*ast.StructType)
			if !ok || len(field.Names) != 1 || field.Names[0].Name != syncsyntax.MuField {
				continue
			}
			for _, guarded := range inner.Fields.List {
				for _, name := range guarded.Names {
					object, _ := pass.TypesInfo.Defs[name].(*types.Var)
					if _, basic := object.Type().Underlying().(*types.Basic); basic {
						candidates[object] = name
					}
				}
			}
		}
	})
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if syntax.IsConstructor(fn) {
			continue
		}
		for selector := range syntax.Writes(fn.Body) {
			if object, ok := pass.TypesInfo.Uses[selector.Sel].(*types.Var); ok {
				delete(candidates, object)
			}
		}
	}
	for _, name := range candidates {
		pass.Reportf(name.Pos(), "%s is never written after construction; move it outside mu", name.Name)
	}
}
