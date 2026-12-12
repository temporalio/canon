package codereview

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

func isFieldSelection(pass *analysis.Pass, selector *ast.SelectorExpr) bool {
	selection := pass.TypesInfo.Selections[selector]
	return selection != nil && selection.Kind() == types.FieldVal
}

// contextSettings configures the context-in-struct rule.
type contextSettings struct {
	// ExemptFields are struct field names allowed to hold a context.
	ExemptFields []string `json:"exemptFields"`
}

func defaultContextSettings() contextSettings {
	return contextSettings{ExemptFields: []string{"lifecycleCtx"}}
}

func (s contextSettings) check(pass *analysis.Pass) {
	holders := contextHolders(pass)
	required := interfaceRequired(pass)
	owned := ownedLifecycles(pass)
	items := itemTypes(pass)
	inspectSource(pass, func(node ast.Node) bool {
		structType, ok := node.(*ast.StructType)
		if !ok || !holders[structType] || items[pass.TypesInfo.TypeOf(structType)] {
			return true
		}
		for _, field := range structType.Fields.List {
			if !isContext(pass.TypesInfo.TypeOf(field.Type)) {
				continue
			}
			if len(field.Names) == 0 {
				pass.Reportf(field.Pos(), "do not embed context.Context in a struct; pass it as a parameter")
			}
			for _, name := range field.Names {
				field := pass.TypesInfo.Defs[name]
				if !slices.Contains(s.ExemptFields, name.Name) && !required[field] && !owned[field] {
					pass.Reportf(name.Pos(), "do not store context.Context in struct field %s; pass it as a parameter", name.Name)
				}
			}
		}
		return true
	})
}

// interfaceRequired returns the struct fields that a method reads whose
// signature an interface declared in an imported package outside the module
// fixes: one with a
// method of the same name that the receiver's type, or a pointer to it,
// implements. Code Review Comments makes this the one exception to keeping
// contexts out of structs: "methods whose signature must match an interface
// in the standard library or in a third party library", such as the
// Context() method of grpc.ServerStream, which can take no ctx parameter
// and must return a context the type holds.
func interfaceRequired(pass *analysis.Pass) map[types.Object]bool {
	var outside []*types.Package
	module := syntax.ModulePath(pass)
	for _, imported := range pass.Pkg.Imports() {
		if path := imported.Path(); path != module && !strings.HasPrefix(path, module+"/") {
			outside = append(outside, imported)
		}
	}
	imported := interfacesIn(outside)
	required := map[types.Object]bool{}
	for _, function := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		method, _ := pass.TypesInfo.Defs[function.Name].(*types.Func)
		if !implementsMethod(imported, method) {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			if selector, ok := node.(*ast.SelectorExpr); ok && isFieldSelection(pass, selector) {
				required[pass.TypesInfo.Selections[selector].Obj()] = true
			}
			return true
		})
	}
	return required
}

// ownedLifecycles returns the context fields that hold the lifecycle of the
// component that owns them: a context derived from a fresh root
// (context.Background or context.TODO, see freshRoot) and stored together with
// its cancel function in fields of the same value, either by assigning both
// fields from the deriving call or by putting the call's two results into
// one struct literal. The component cancels it on its own shutdown and the
// goroutines it spawns run under it, the lifecycle context a Temporal
// convention requires
// ("All goroutines associated with a component that has a defined lifecycle
// ... must be provided that component's lifecycleCtx for cancellation").
// No caller's context exists that a method parameter could carry instead,
// which is what Code Review Comments' advice is about.
func ownedLifecycles(pass *analysis.Pass) map[types.Object]bool {
	owned := map[types.Object]bool{}
	cancels := map[types.Object]types.Object{}
	inspectSource(pass, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if ok && freshlyDerived(pass.TypesInfo, assign) {
			recordDerived(pass, assign.Lhs[0], assign.Lhs[1], owned, cancels)
		}
		return true
	})
	inspectSource(pass, func(node ast.Node) bool {
		if literal, ok := node.(*ast.CompositeLit); ok {
			ownedInLiteral(pass.TypesInfo, literal, cancels, owned)
		}
		return true
	})
	return owned
}

// freshlyDerived reports whether an assignment takes the context and the
// cancel function that a context.WithCancel, WithTimeout or WithDeadline
// call, or their Cause forms, derives from a fresh root.
func freshlyDerived(info *types.Info, assign *ast.AssignStmt) bool {
	if len(assign.Lhs) != derivedResults || len(assign.Rhs) != 1 {
		return false
	}
	call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	return ok && isFunc(calledFunc(info, call), contextPackage,
		"WithCancel", "WithCancelCause", "WithDeadline", "WithDeadlineCause", "WithTimeout", "WithTimeoutCause") &&
		freshRoot(info, call.Args[0])
}

// recordDerived notes where a freshly derived context and its cancel
// function go: when both go to fields, the context field is owned; when
// both go to variables, the pair is kept for ownedInLiteral.
func recordDerived(pass *analysis.Pass, ctxTarget, cancelTarget ast.Expr, owned map[types.Object]bool, cancels map[types.Object]types.Object) {
	ctxField, ctxIsField := ctxTarget.(*ast.SelectorExpr)
	cancelField, cancelIsField := cancelTarget.(*ast.SelectorExpr)
	if ctxIsField && cancelIsField && isFieldSelection(pass, ctxField) && isFieldSelection(pass, cancelField) {
		owned[pass.TypesInfo.Selections[ctxField].Obj()] = true
		return
	}
	ctxVar, ctxIsVar := identObject(pass.TypesInfo, ctxTarget)
	cancelVar, cancelIsVar := identObject(pass.TypesInfo, cancelTarget)
	if ctxIsVar && cancelIsVar {
		cancels[ctxVar] = cancelVar
	}
}

// ownedInLiteral marks the fields of a struct literal that get a freshly
// derived context whose cancel function the same literal also stores.
func ownedInLiteral(info *types.Info, literal *ast.CompositeLit, cancels map[types.Object]types.Object, owned map[types.Object]bool) {
	values := map[types.Object]ast.Expr{}
	for _, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if value, isVar := identObject(info, pair.Value); isVar {
				values[value] = pair.Key
			}
		}
	}
	for value, key := range values {
		if _, stored := values[cancels[value]]; stored {
			if field, isField := identObject(info, key); isField {
				owned[field] = true
			}
		}
	}
}

// derivedResults is the number of results of a deriving call: the context
// and its cancel function.
const derivedResults = 2

// identObject returns the object an identifier defines or uses. It reports
// false when expr is not an identifier or is the blank identifier.
func identObject(info *types.Info, expr ast.Expr) (types.Object, bool) {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil, false
	}
	object := info.ObjectOf(ident)
	return object, object != nil
}

// freshRoot reports whether a parent context starts from context.Background
// or context.TODO and involves no context variable, as in
// context.Background() or withCallerInfo(context.Background()): it carries
// no caller's deadline, cancellation or values.
func freshRoot(info *types.Info, parent ast.Expr) bool {
	root, inherited := false, false
	ast.Inspect(parent, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			root = root || isFunc(calledFunc(info, node), contextPackage, "Background", "TODO")
		case *ast.Ident:
			variable, ok := info.Uses[node].(*types.Var)
			inherited = inherited || ok && isContext(variable.Type())
		}
		return true
	})
	return root && !inherited
}

// itemTypes returns the declared struct types without methods that are the
// element type of a slice, array, map or channel type in the package: work
// items, such as queued requests each carried with its own context through
// a batcher. Code Review Comments asks for "a ctx parameter to each method
// on that type that needs to pass it along"; such a type has no methods,
// and its many values each carry a different context that no one
// parameter could.
func itemTypes(pass *analysis.Pass) map[types.Type]bool {
	items := map[types.Type]bool{}
	inspectSource(pass, func(node ast.Node) bool {
		var element ast.Expr
		switch node := node.(type) {
		case *ast.ArrayType:
			element = node.Elt
		case *ast.MapType:
			element = node.Value
		case *ast.ChanType:
			element = node.Value
		default:
			return true
		}
		named, ok := types.Unalias(pass.TypesInfo.TypeOf(element)).(*types.Named)
		if ok && types.NewMethodSet(types.NewPointer(named)).Len() == 0 {
			items[named.Underlying()] = true
		}
		return true
	})
	return items
}

// contextHolders returns the struct types whose context fields Code Review
// Comments objects to: those declared as named types, and those that are
// the type of a field of another struct, as part of it. Not included: a
// declared type that is a context wrapper (see decoratesContext), which
// must hold the context it decorates, as the context package's own types
// do; and other struct literals, such as the element type of a slice that
// records a mock's calls, which can have no methods to take a ctx
// parameter instead.
func contextHolders(pass *analysis.Pass) map[*ast.StructType]bool {
	holders := map[*ast.StructType]bool{}
	iface := contextInterface(pass.Pkg)
	inspectSource(pass, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.TypeSpec:
			if structType, ok := node.Type.(*ast.StructType); ok && !decoratesContext(iface, pass.TypesInfo.Defs[node.Name].Type()) {
				holders[structType] = true
			}
		case *ast.Field:
			if structType, ok := node.Type.(*ast.StructType); ok {
				holders[structType] = true
			}
		}
		return true
	})
	return holders
}

// decoratesContext reports whether a declared type is a context wrapper: it
// implements context.Context (iface, nil when the package does not import
// context) and declares one of its methods itself, overriding what an
// embedded context would provide.
func decoratesContext(iface *types.Interface, declared types.Type) bool {
	if iface == nil || !types.Implements(types.NewPointer(declared), iface) {
		return false
	}
	named, _ := declared.(*types.Named)
	for method := range named.Methods() {
		for required := range iface.Methods() {
			if required.Name() == method.Name() {
				return true
			}
		}
	}
	return false
}

// contextInterface returns context.Context when the package imports
// context.
func contextInterface(pkg *types.Package) *types.Interface {
	for _, imported := range pkg.Imports() {
		if imported.Path() == contextPackage {
			iface, _ := imported.Scope().Lookup("Context").Type().Underlying().(*types.Interface)
			return iface
		}
	}
	return nil
}

func checkCustomContext(pass *analysis.Pass) {
	iface := contextInterface(pass.Pkg)
	if iface == nil {
		return
	}
	inSignatures := signatureTypes(pass)
	inspectSource(pass, func(node ast.Node) bool {
		spec, ok := node.(*ast.TypeSpec)
		if !ok || spec.Assign.IsValid() || spec.TypeParams != nil {
			return true
		}
		object := pass.TypesInfo.Defs[spec.Name]
		if !object.Exported() && !inSignatures[object] {
			return true
		}
		declared := object.Type()
		if types.Implements(declared, iface) || types.Implements(types.NewPointer(declared), iface) {
			pass.Reportf(spec.Name.Pos(), "type %s implements context.Context; pass a context.Context instead of a custom context type", spec.Name.Name)
		}
		return true
	})
}

// signatureTypes returns the named types that are, or that pointers in are,
// the type of a parameter or result of a function signature in the
// non-generated files. Receivers are not signature types: every method of a
// context implementation has one.
func signatureTypes(pass *analysis.Pass) map[types.Object]bool {
	found := map[types.Object]bool{}
	add := func(fields *ast.FieldList) {
		if fields == nil {
			return
		}
		for _, field := range fields.List {
			if named := syntax.NamedOf(pass.TypesInfo.TypeOf(field.Type)); named != nil {
				found[named.Obj()] = true
			}
		}
	}
	inspectSource(pass, func(node ast.Node) bool {
		if signature, ok := node.(*ast.FuncType); ok {
			add(signature.Params)
			add(signature.Results)
		}
		return true
	})
	return found
}

func checkContextKeys(pass *analysis.Pass) {
	inspectSource(pass, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 || !isFunc(calledFunc(pass.TypesInfo, call), contextPackage, "WithValue") {
			return true
		}
		key := convertedFrom(pass.TypesInfo, call.Args[1])
		if !types.IsInterface(pass.TypesInfo.TypeOf(key)) && !unexportedNamed(pass.TypesInfo.TypeOf(key)) {
			pass.Reportf(key.Pos(), "context key should have an unexported named type, not %s", typeString(pass, pass.TypesInfo.TypeOf(key)))
		}
		return true
	})
}

// convertedFrom returns the operand of conversions to interface types, such
// as any(x), and expr itself otherwise.
func convertedFrom(info *types.Info, expr ast.Expr) ast.Expr {
	for {
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() || !types.IsInterface(info.TypeOf(call.Fun)) {
			return expr
		}
		expr = call.Args[0]
	}
}

func unexportedNamed(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && !named.Obj().Exported()
}

// contextInStructHow explains what context-in-struct flags.
const contextInStructHow = "Flags struct fields of type context.Context, including embedded ones, of struct types declared as " +
	"named types or that are the type of another struct's field. Field names listed in the rule's exemptFields " +
	"setting (default [\"lifecycleCtx\"]) are allowed. Not flagged: a field read by a method whose signature an " +
	"interface declared in an imported package outside the module fixes (a method of the same name in an interface the type " +
	"implements), the exception Code Review Comments makes for \"methods whose signature must match an interface " +
	"in the standard library or in a third party library\", such as a grpc.ServerStream's Context() method; a type that implements context.Context and " +
	"declares one of its methods (Deadline, Done, Err, Value) itself, a wrapper that holds the context it decorates " +
	"as the context package's own types do, whose methods' signatures are context.Context's; and other struct " +
	"literal types, such as the element type of a slice recording a mock's calls, which have no methods that could " +
	"take a ctx parameter instead; for the same reason, a declared struct type with no methods that is the element " +
	"type of a slice, array, map or channel, a work item such as a queued request carried with its own context; and " +
	"a component's own lifecycle context: a field holding a context derived (WithCancel, WithTimeout, WithDeadline " +
	"and their Cause forms) from context.Background or context.TODO, with no context variable involved, and stored " +
	"with its cancel function in fields of the same value, by assigning both fields from the call or by putting both " +
	"results in one struct literal. That is the lifecycle context a Temporal convention requires for a component's goroutines; " +
	"no caller's context exists that a parameter could carry. A context derived from a parameter or other variable, " +
	"or stored without its cancel function, is flagged."

// contextRules describes the rules about contexts.
func contextRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idContextInStruct, Source: sourceReview, Class: rule.Design, Family: "context", Summary: "don't store a context.Context in a struct field"}.Mirroring(rule.Whole("containedctx")),
			how:  contextInStructHow,
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, defaultContextSettings(), nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, s contextSettings) { s.check(pass) })
			},
		},
		{
			info: rule.Info{ID: idCustomContext, Source: sourceReview, Class: rule.Design, Family: "context", Summary: "don't use custom context types, or interfaces other than context.Context, in function signatures"},
			how: "Flags non-generic named types, including interfaces, that implement context.Context and either are exported " +
				"or are (or are pointed to by) the type of a parameter or result of a function signature in the package. An " +
				"unexported implementation that callers only ever see as a context.Context, as the standard library's own " +
				"context types are, is not flagged.",
			run: checkCustomContext,
		},
		{
			info: rule.Info{ID: idContextKey, Source: sourceReview, Class: rule.Risk, Family: "context", Summary: "context keys are unexported, non-built-in types"}.
				Mirroring(rule.Check(rule.Revive, "context-keys-type"), rule.Whole("golint"), rule.Check(rule.Staticcheck, "SA1029")),
			how: "Flags context.WithValue calls whose key is not of an unexported named type (or a pointer to one): " +
				"built-in types, exported types and unnamed types are flagged. A key of interface or type parameter type " +
				"is not flagged, since its dynamic type is chosen where the key is defined, not where it is passed on; " +
				"conversions to an interface, as in any(\"k\"), are looked through.",
			run: checkContextKeys,
		},
	}
}
