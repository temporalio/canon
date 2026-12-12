package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const (
	optionsSuffix  = "Options"
	newPrefix      = "New"
	unexportedNew  = "new"
	ensureDefaults = "ensureDefaults"
)

func optionRules() []goRule {
	return []goRule{
		constructorRequiredRule(),
		requiredParamsPositionalRule(),
		optionsStructNameRule(),
		optionsFileRule(),
		optionsFieldDocRule(),
		optionsEnsureDefaultsRule(),
		ensureDefaultsFirstRule(),
		optionsPointerTristateRule(),
	}
}

// constructorRequiredRule describes the rule that a struct that isn't simple data has a New constructor.
func constructorRequiredRule() goRule {
	return goRule{
		info: rule.Info{ID: "constructor-required", Source: conventionSource, Class: rule.Design, Family: "api", Summary: "a struct that isn't simple data has a New constructor"},
		doc: "Flags an exported struct type with methods and an unexported field, and no more exported fields " +
			"than unexported ones, when the package has no " +
			"constructor for it, whatever its name: a function, or a method of another type (a factory), whose " +
			"first result is the type or a pointer to it, or is an interface (such as error, or one the type " +
			"implements) that one of its return statements fills with the type. Test suites, types whose method " +
			"set has T() *testing.T, are built by their runner and are not flagged. Nor are simple, primarily " +
			"data-only structs, which the convention exempts: those with more exported fields than unexported " +
			"ones (a configuration decoded from YAML, a test double built from handler fields). Nor are types " +
			"whose zero value is useful, which have nothing required to construct them with, and whose " +
			"constructor taking nothing useful-zero-value would flag: those whose doc comment declares " +
			"the zero value valid, usable, ready or useful (as sync.WaitGroup's does), and those no code of the " +
			"package uses in a way that fails while a field is nil (writing to a map, using a channel, calling " +
			"a function, reaching through a pointer or interface, including an embedded one, or asserting the " +
			"type of what an atomic.Value loads), counting the fields of structs of the package they hold by " +
			"value and leaving out fields the package compares with nil, as lazy initialisation does. How the " +
			"constructor is named is constructor-name's concern.",
		check: checkConstructorRequired,
	}
}

// requiredParamsPositionalRule describes the rule that required parameters are positional, never fields of an Options struct.
func requiredParamsPositionalRule() goRule {
	return goRule{
		info: rule.Info{ID: "required-params-positional", Source: conventionSource, Class: rule.Design, Family: "options", Summary: "required parameters are positional, never fields of an Options struct"},
		doc: "Flags `if opts.F == nil|\"\"|0` in a function taking a *Options parameter when the branch " +
			"itself, at its top level, returns a non-nil error or panics: F is required, so it belongs in the " +
			"signature. A branch that fills F in and fails only in a nested statement, such as a switch's " +
			"default case, defaults F rather than requiring it.",
		check: checkRequiredPositional,
	}
}

// optionsStructNameRule describes the rule that the Options struct is named {Component}Options.
func optionsStructNameRule() goRule {
	return goRule{
		info: rule.Info{ID: "options-struct-name", Source: conventionSource, Class: rule.Style, Family: "options", Summary: "the Options struct is named {Component}Options"},
		doc: "Flags a struct type named Options or ending in Opts, and a struct <X>Options that a constructor " +
			"(New or new, alone or followed by an upper-case letter) of the package takes when the package " +
			"declares neither a type <X> nor a function New<X> or new<X>, and no constructor taking it is named " +
			"New<X> or new<X> followed by an upper-case letter (newNamespaceReplicationCommands for " +
			"namespaceReplicationOptions) or returns, first, a type named X of any package (NewHTTPHandler " +
			"returning http.Handler for HandlerOptions): the options name the component it builds. Options a constructor does not take, such as one call's options, " +
			"configure no component. Structs embedding fx.In (dig.In) are dependency bundles, not options.",
		check: checkOptionsName,
	}
}

// optionsFileRule describes the rule that the Options struct lives in {component}_options.go.
func optionsFileRule() goRule {
	return goRule{
		info: rule.Info{ID: "options-file", Source: conventionSource, Class: rule.Style, Family: "options", Summary: "the Options struct lives in {component}_options.go"},
		doc: "Flags a struct <X>Options, that a constructor (New or new, alone or followed by an upper-case " +
			"letter) of the package takes or a function Default<X>Options returns, declared in a file other " +
			"than <x>_options.go, ignoring case and underscores. A struct named just Options names no " +
			"component to name the file after (and _options.go, which the go tool ignores, is no name): " +
			"options-struct-name asks for {Component}Options first. Options no constructor takes, such as one " +
			"call's or a helper's parameters, configure no component. Structs embedding fx.In (dig.In) are " +
			"dependency bundles, not options.",
		check: checkOptionsFile,
	}
}

// optionsFieldDocRule describes the rule that every Options field has a doc comment.
func optionsFieldDocRule() goRule {
	return goRule{
		info: rule.Info{ID: "options-field-doc", Source: conventionSource, Class: rule.Style, Family: "options", Summary: "every Options field has a doc comment"},
		doc: "Flags every field, with neither a doc comment nor a line comment, of a struct ending in Options " +
			"that a constructor of the package takes or a function Default<Name> returns, as for options-file. " +
			"Structs embedding fx.In (dig.In) are dependency bundles, not options. In the target of functional " +
			"options (see options-ensure-defaults), a field is not flagged when a function with a doc comment " +
			"sets it through a function literal taking only a pointer to the target: callers set the field " +
			"only through that option, whose doc comment is where they read what it is for. A field no " +
			"documented option sets is flagged.",
		check: checkOptionsFieldDoc,
	}
}

// optionsEnsureDefaultsRule describes the rule that every Options struct has a private ensureDefaults().
func optionsEnsureDefaultsRule() goRule {
	return goRule{
		info: rule.Info{ID: "options-ensure-defaults", Source: conventionSource, Class: rule.Design, Family: "options", Summary: "every Options struct has a private ensureDefaults()"},
		doc: "Flags a struct ending in Options, that a constructor of the package takes or a function " +
			"Default<Name> returns (as for options-file), whose pointer method set has no ensureDefaults " +
			"method, when two functions of the package give one of its fields that can be nil (its own or " +
			"promoted from an embedded struct) the same default: each, in the branch of an if statement taken " +
			"when the field, or a variable or struct field assigned straight from it, is nil, assigns it the " +
			"same expression. ensureDefaults is the one predictably named place that sets nil fields to their " +
			"defaults; a default written out in two constructors is the duplication it removes. " +
			"Not flagged: a default set in one function, which ensureDefaults would only move; defaults that " +
			"differ between functions, such as a host that depends on the backend, which one ensureDefaults " +
			"could not hold; structs embedding fx.In (dig.In), which are dependency bundles; and the targets " +
			"of functional options (the package declares a function type, or an interface method, taking a " +
			"pointer to the struct), whose defaults are set where they are built.",
		check: checkEnsureDefaultsExists,
	}
}

// ensureDefaultsFirstRule describes the rule that ensureDefaults() is called at the start of the constructor.
func ensureDefaultsFirstRule() goRule {
	return goRule{
		info: rule.Info{ID: "ensure-defaults-first", Source: conventionSource, Class: rule.Risk, Family: "options", Summary: "ensureDefaults() is called at the start of the constructor"},
		doc: "In a New* function taking an Options parameter whose type the package declares (another " +
			"package's Options, such as an SDK's, cannot have this package's private ensureDefaults) that has an " +
			"ensureDefaults method (a missing one is options-ensure-defaults' finding), flags the parameter when " +
			"the first statement " +
			"using it, after an optional `if opts == nil { opts = ... }`, is not opts.ensureDefaults(). A " +
			"constructor whose first use passes the parameter, unchanged, to another New* function of the " +
			"package taking the same Options type delegates: that constructor is checked instead.",
		check: checkEnsureDefaultsFirst,
	}
}

// optionsPointerTristateRule describes the rule that a pointer field in Options is only for a genuine three-state value.
func optionsPointerTristateRule() goRule {
	return goRule{
		info:  rule.Info{ID: "options-pointer-tristate", Source: conventionSource, Class: rule.Style, Family: "options", Summary: "a pointer field in Options is only for a genuine three-state value"},
		doc:   "Flags `if o.F == nil` inside ensureDefaults when F is a pointer to a basic type: a field always filled in is not three-state.",
		check: checkPointerTristate,
	}
}

// optionsType is one struct type declaration whose name ends in Options.
type optionsType struct {
	spec       *ast.TypeSpec
	structType *ast.StructType
	named      *types.Named
	file       string
}

// optionsTypes returns the component Options structs of the package: those
// a constructor takes or a Default<Name> function returns. Options no
// constructor takes, such as one call's or a helper's parameters, configure
// no component.
func optionsTypes(pass *analysis.Pass) []optionsType {
	configures := componentOptions(pass)
	var found []optionsType
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			structType, ok := spec.Type.(*ast.StructType)
			if !ok || !strings.HasSuffix(spec.Name.Name, optionsSuffix) {
				return true
			}
			named := syntax.NamedOf(pass.TypesInfo.Defs[spec.Name].Type())
			if isDependencyBundle(named) || !configures[named.Obj()] {
				return true
			}
			found = append(found, optionsType{spec: spec, structType: structType, named: named, file: fileName(pass, file)})
			return true
		})
	}
	return found
}

func isOptionsType(t types.Type) bool {
	named := syntax.NamedOf(t)
	return named != nil && strings.HasSuffix(named.Obj().Name(), optionsSuffix) && structOf(named) != nil &&
		!isDependencyBundle(named)
}

// isDependencyBundle reports whether the struct t refers to embeds fx.In:
// a parameter object the dependency injector fills, not options. fx.In is an
// alias of dig.In, so the embedded type is dig's.
func isDependencyBundle(t types.Type) bool {
	// Callers pass only struct types.
	for field := range structOf(t).Fields() {
		named := syntax.NamedOf(field.Type())
		if field.Embedded() && named != nil && named.Obj().Pkg() != nil &&
			named.Obj().Pkg().Path() == "go.uber.org/dig" && named.Obj().Name() == "In" {
			return true
		}
	}
	return false
}

// isFunctionalOptionsTarget reports whether the package declares a function
// type, or an interface method, whose only parameter is a pointer to t: t is
// the target of functional options.
func isFunctionalOptionsTarget(pass *analysis.Pass, t *types.Named) bool {
	takesTarget := func(signature *types.Signature) bool {
		if signature.Params().Len() != 1 {
			return false
		}
		pointer, ok := signature.Params().At(0).Type().(*types.Pointer)
		return ok && types.Identical(pointer.Elem(), t)
	}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		switch underlying := typeName.Type().Underlying().(type) {
		case *types.Signature:
			if takesTarget(underlying) {
				return true
			}
		case *types.Interface:
			for method := range underlying.Methods() {
				if takesTarget(method.Signature()) {
					return true
				}
			}
		}
	}
	return false
}

// returnsType reports whether fn constructs typeName: a function, or a
// method of another type (a factory, such as a checker's IgnoreCurrent
// making a Baseline), whose first result is that type or a pointer to it, or
// is an interface (error, or one the type implements) that its return
// statements fill with the type.
func returnsType(pass *analysis.Pass, fn *ast.FuncDecl, typeName *types.TypeName) bool {
	if receiver := syntax.NamedOf(receiverType(pass, fn)); receiver != nil && receiver.Obj() == typeName {
		return false
	}
	returned := results(pass, fn)
	if len(returned) == 0 {
		return false
	}
	if named := syntax.NamedOf(returned[0]); named != nil && named.Obj() == typeName {
		return true
	}
	if !types.IsInterface(returned[0]) {
		return false
	}
	built := false
	returns(fn, func(stmt *ast.ReturnStmt) {
		if len(stmt.Results) == len(returned) {
			named := syntax.NamedOf(pass.TypesInfo.TypeOf(stmt.Results[0]))
			built = built || named != nil && named.Obj() == typeName
		}
	})
	return built
}

func checkConstructorRequired(pass *analysis.Pass) {
	production := syntax.Production(pass.Fset, pass.Files)
	decls := syntax.FuncDecls(production)
	for _, file := range production {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok {
					checkNeedsConstructor(pass, typeSpec, production, decls)
				}
			}
		}
	}
}

func checkNeedsConstructor(pass *analysis.Pass, spec *ast.TypeSpec, production []*ast.File, decls []*ast.FuncDecl) {
	typeName, _ := pass.TypesInfo.Defs[spec.Name].(*types.TypeName)
	structType := structOf(typeName.Type())
	if !spec.Name.IsExported() || structType == nil || types.NewMethodSet(types.NewPointer(typeName.Type())).Len() == 0 ||
		isTestSuite(typeName.Type()) {
		return
	}
	exported, private := 0, 0
	for field := range structType.Fields() {
		if field.Exported() {
			exported++
		} else {
			private++
		}
	}
	// Primarily data: its users set most of its state through exported
	// fields, as a configuration decoded from YAML or a test double built
	// from handler fields is.
	if private == 0 || exported > private {
		return
	}
	// A useful zero value has nothing to construct: Cheney's
	// useful-zero-value rule objects to a constructor that takes nothing.
	if syntax.ZeroValueUseful(pass.TypesInfo, production, syntax.NamedOf(typeName.Type())) {
		return
	}
	for _, fn := range decls {
		if returnsType(pass, fn, typeName) {
			return
		}
	}
	pass.Reportf(spec.Name.Pos(), "%s has behavior and private state; give it a New%s constructor", spec.Name.Name, spec.Name.Name)
}

// optionsParams returns the parameters of fn whose type is an Options
// struct of the package or a pointer to one. Another package's Options, such
// as an SDK's, cannot have this package's private ensureDefaults.
func optionsParams(pass *analysis.Pass, fn *ast.FuncDecl) []*ast.Ident {
	var params []*ast.Ident
	for _, field := range fn.Type.Params.List {
		if t := pass.TypesInfo.TypeOf(field.Type); isOptionsType(t) && syntax.NamedOf(t).Obj().Pkg() == pass.Pkg {
			params = append(params, field.Names...)
		}
	}
	return params
}

// isZeroValue reports whether expr is nil, "" or 0.
func isZeroValue(pass *analysis.Pass, expr ast.Expr) bool {
	if isNilIdent(pass, expr) {
		return true
	}
	value := pass.TypesInfo.Types[expr].Value
	return value != nil && (value.ExactString() == `""` || value.ExactString() == "0")
}

// requiredField returns the field name when cond is `param.F == zero`.
func requiredField(pass *analysis.Pass, cond ast.Expr, param types.Object) (string, bool) {
	binary, ok := cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.EQL || !isZeroValue(pass, binary.Y) {
		return "", false
	}
	selector, ok := binary.X.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	owner, ok := selector.X.(*ast.Ident)
	if !ok || pass.TypesInfo.Uses[owner] != param {
		return "", false
	}
	return selector.Sel.Name, true
}

// rejects reports whether one of block's own statements, not one nested in
// another statement, returns a non-nil last result or panics.
func rejects(pass *analysis.Pass, block *ast.BlockStmt) bool {
	for _, stmt := range block.List {
		switch node := stmt.(type) {
		case *ast.ReturnStmt:
			if len(node.Results) > 0 && !isNilIdent(pass, node.Results[len(node.Results)-1]) {
				return true
			}
		case *ast.ExprStmt:
			if call, ok := node.X.(*ast.CallExpr); ok && syntax.CalleeName(call) == builtinPanic {
				return true
			}
		}
	}
	return false
}

func checkRequiredPositional(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		for _, param := range optionsParams(pass, fn) {
			object := pass.TypesInfo.Defs[param]
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				stmt, ok := n.(*ast.IfStmt)
				if !ok {
					return true
				}
				if field, ok := requiredField(pass, stmt.Cond, object); ok && rejects(pass, stmt.Body) {
					pass.Reportf(stmt.Pos(), "%s.%s is required; make it a constructor parameter", param.Name, field)
				}
				return true
			})
		}
	}
}

func checkOptionsName(pass *analysis.Pass) {
	taken := constructorParams(pass)
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			if _, isStruct := spec.Type.(*ast.StructType); !isStruct {
				return true
			}
			name := spec.Name.Name
			typeName := pass.TypesInfo.Defs[spec.Name]
			if isDependencyBundle(typeName.Type()) {
				return true
			}
			component, hasSuffix := strings.CutSuffix(name, optionsSuffix)
			switch {
			case name == optionsSuffix || strings.HasSuffix(name, "Opts"):
				pass.Reportf(spec.Name.Pos(), "name the options struct {Component}Options")
			case hasSuffix && taken[typeName] && !namesComponent(pass, component) && !constructorNames(pass, typeName, component):
				pass.Reportf(spec.Name.Pos(), "%s names no component: the package declares no type %s and no constructor of one",
					name, component)
			}
			return true
		})
	}
}

// componentOptions returns the type names that constructors of the package
// take as parameters, or that a function Default<Name> returns first, as
// the Option Struct Conventions' DefaultCacheOptions does.
func componentOptions(pass *analysis.Pass) map[types.Object]bool {
	configures := constructorParams(pass)
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		returned := results(pass, fn)
		if fn.Recv != nil || len(returned) == 0 || syntax.NamedOf(returned[0]) == nil {
			continue
		}
		typeName := syntax.NamedOf(returned[0]).Obj()
		if fn.Name.Name == "Default"+strings.ToUpper(typeName.Name()[:1])+typeName.Name()[1:] {
			configures[typeName] = true
		}
	}
	return configures
}

// constructorParams returns the type names that constructors of the
// package take as parameters, directly or through a pointer.
func constructorParams(pass *analysis.Pass) map[types.Object]bool {
	taken := map[types.Object]bool{}
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if fn.Recv != nil || !isConstructor(fn) {
			continue
		}
		for _, field := range fn.Type.Params.List {
			if named := syntax.NamedOf(pass.TypesInfo.TypeOf(field.Type)); named != nil {
				taken[named.Obj()] = true
			}
		}
	}
	return taken
}

// constructorNames reports whether a constructor that takes options is
// named New<component> or new<component> followed by more words, as
// newNamespaceReplicationCommands builds the namespace replication commands
// its namespaceReplicationOptions configure, or returns a type named
// component, as NewHTTPHandler returns the http.Handler its HandlerOptions
// configure.
func constructorNames(pass *analysis.Pass, options types.Object, component string) bool {
	exported := strings.ToUpper(component[:1]) + component[1:]
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		signature, _ := pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
		if fn.Recv != nil || !takesType(signature, options.Type()) && !takesType(signature, types.NewPointer(options.Type())) {
			continue
		}
		for _, prefix := range []string{newPrefix, unexportedNew} {
			rest, ok := strings.CutPrefix(fn.Name.Name, prefix+exported)
			if ok && strings.IndexFunc(rest, unicode.IsUpper) == 0 {
				return true
			}
		}
		if returned := signature.Results(); isConstructor(fn) && returned.Len() > 0 {
			// A type of the package named so is namesComponent's; this
			// finds one of another package, such as http.Handler.
			if named := syntax.NamedOf(returned.At(0).Type()); named != nil && named.Obj().Name() == exported {
				return true
			}
		}
	}
	return false
}

// namesComponent reports whether the package declares a type called
// component or a constructor New<component> or new<component>.
func namesComponent(pass *analysis.Pass, component string) bool {
	scope := pass.Pkg.Scope()
	exported := strings.ToUpper(component[:1]) + component[1:]
	return slices.ContainsFunc([]string{component, newPrefix + exported, unexportedNew + exported}, func(name string) bool {
		return scope.Lookup(name) != nil
	})
}

func checkOptionsFile(pass *analysis.Pass) {
	for _, options := range optionsTypes(pass) {
		component := strings.TrimSuffix(options.spec.Name.Name, optionsSuffix)
		if component == "" {
			// A bare Options names no component to name its file after;
			// options-struct-name asks for {Component}Options first.
			continue
		}
		want := strings.ToLower(component) + "options.go"
		if got := strings.ReplaceAll(strings.ToLower(filepath.Base(options.file)), "_", ""); got != want {
			pass.Reportf(options.spec.Name.Pos(), "move %s to %s_options.go", options.spec.Name.Name, strings.ToLower(component))
		}
	}
}

func checkOptionsFieldDoc(pass *analysis.Pass) {
	for _, options := range optionsTypes(pass) {
		documented := optionDocumented(pass, options.named)
		for _, field := range options.structType.Fields.List {
			if field.Doc != nil || field.Comment != nil {
				continue
			}
			if len(field.Names) > 0 && !slices.ContainsFunc(field.Names, func(name *ast.Ident) bool {
				return !documented[pass.TypesInfo.Defs[name]]
			}) {
				continue
			}
			pass.Reportf(field.Pos(), "document what this %s field is for", options.spec.Name.Name)
		}
	}
}

// optionDocumented returns the fields of t, when it is the target of
// functional options, that a documented option sets: a function literal
// taking only a pointer to t, inside a function with a doc comment, assigns
// them through its parameter.
func optionDocumented(pass *analysis.Pass, t *types.Named) map[types.Object]bool {
	set := map[types.Object]bool{}
	if !isFunctionalOptionsTarget(pass, t) {
		return set
	}
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if fn.Doc == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			literal, ok := n.(*ast.FuncLit)
			if !ok || len(literal.Type.Params.List) != 1 || len(literal.Type.Params.List[0].Names) != 1 {
				return true
			}
			param := pass.TypesInfo.Defs[literal.Type.Params.List[0].Names[0]]
			pointer, ok := param.Type().(*types.Pointer)
			if !ok || !types.Identical(pointer.Elem(), t) {
				return true
			}
			for selector := range writes(literal.Body) {
				if owner, ok := selector.X.(*ast.Ident); ok && pass.TypesInfo.Uses[owner] == param {
					set[pass.TypesInfo.Uses[selector.Sel]] = true
				}
			}
			return true
		})
	}
	return set
}

func checkEnsureDefaultsExists(pass *analysis.Pass) {
	var duplicated map[*types.Var][]string
	for _, options := range optionsTypes(pass) {
		methods := types.NewMethodSet(types.NewPointer(options.named))
		if isFunctionalOptionsTarget(pass, options.named) || methods.Lookup(pass.Pkg, ensureDefaults) != nil {
			continue
		}
		if duplicated == nil {
			duplicated = duplicatedDefaults(pass)
		}
		for _, field := range nilableFields(options.named) {
			if functions := duplicated[field]; functions != nil {
				pass.Reportf(options.spec.Name.Pos(), "%s needs a private ensureDefaults method: %s and %s both default %s",
					options.spec.Name.Name, functions[0], functions[1], field.Name())
				break
			}
		}
	}
}

// nilableFields returns the fields of the struct t refers to, its own and
// those promoted from embedded structs, that can be nil: the fields
// ensureDefaults sets to defaults.
func nilableFields(t types.Type) []*types.Var {
	var found []*types.Var
	for field := range structOf(t).Fields() {
		switch field.Type().Underlying().(type) {
		case *types.Pointer, *types.Interface, *types.Signature, *types.Map, *types.Slice, *types.Chan:
			found = append(found, field)
		case *types.Struct:
			if field.Embedded() {
				found = append(found, nilableFields(field.Type())...)
			}
		}
	}
	return found
}

// fieldDefault is a default given to a struct field: the field, and the
// expression assigned when it is nil.
type fieldDefault struct {
	field *types.Var
	value string
}

// duplicatedDefaults returns, for each struct field that two functions of
// the package's hand-written production files give the same default, the
// names of two such functions, in source order.
func duplicatedDefaults(pass *analysis.Pass) map[*types.Var][]string {
	carried := carriedFields(pass)
	sites := map[fieldDefault][]*ast.FuncDecl{}
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if stmt, ok := n.(*ast.IfStmt); ok {
				for _, found := range defaultsIn(pass, stmt, carried) {
					if functions := sites[found]; !slices.Contains(functions, fn) {
						sites[found] = append(functions, fn)
					}
				}
			}
			return true
		})
	}
	duplicated := map[*types.Var][]string{}
	for found, functions := range sites {
		if len(functions) > 1 && duplicated[found.field] == nil {
			duplicated[found.field] = []string{functions[0].Name.Name, functions[1].Name.Name}
		}
	}
	return duplicated
}

// defaultsIn returns the defaults an if statement gives struct fields: its
// condition compares the field, or a variable or struct field carried
// from it, with nil, and the branch taken when it is nil assigns to what
// was compared.
func defaultsIn(pass *analysis.Pass, stmt *ast.IfStmt, carried map[types.Object]*types.Var) []fieldDefault {
	binary, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok {
		return nil
	}
	object := nilCompared(pass, binary)
	field := carried[object]
	var whenNil ast.Node = stmt.Body
	if binary.Op == token.NEQ {
		whenNil = stmt.Else
	}
	if field == nil || whenNil == nil {
		return nil
	}
	var found []fieldDefault
	ast.Inspect(whenNil, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok && len(assign.Lhs) == len(assign.Rhs) {
			for i, lhs := range assign.Lhs {
				if objectOf(pass, lhs) == object {
					found = append(found, fieldDefault{field: field, value: types.ExprString(assign.Rhs[i])})
				}
			}
		}
		return true
	})
	return found
}

// carriedFields maps every struct field the package's hand-written
// production files use, and every variable or struct field assigned
// straight from one, such as a constructor's copy of an option, to the
// field.
func carriedFields(pass *analysis.Pass) map[types.Object]*types.Var {
	carried := map[types.Object]*types.Var{}
	note := func(target types.Object, value ast.Expr) {
		if field, ok := objectOf(pass, value).(*types.Var); ok && field.IsField() && target != nil {
			carried[field], carried[target] = field, field
		}
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if field, ok := pass.TypesInfo.Uses[n.Sel].(*types.Var); ok && field.IsField() {
					carried[field] = field
				}
			case *ast.KeyValueExpr:
				// A struct literal's key names the field it sets; a map
				// literal's key is a value.
				if key, ok := n.Key.(*ast.Ident); ok {
					note(pass.TypesInfo.Uses[key], n.Value)
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) {
					for i, lhs := range n.Lhs {
						note(objectOf(pass, lhs), n.Rhs[i])
					}
				}
			}
			return true
		})
	}
	return carried
}

// nilCompared returns the variable or field that `x == nil` or `x != nil`
// compares with nil, or nil.
func nilCompared(pass *analysis.Pass, binary *ast.BinaryExpr) types.Object {
	if binary.Op != token.EQL && binary.Op != token.NEQ || !isNilIdent(pass, binary.Y) {
		return nil
	}
	return objectOf(pass, binary.X)
}

// objectOf returns the variable an identifier or a selector's name refers
// to, or nil.
func objectOf(pass *analysis.Pass, expr ast.Expr) types.Object {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return pass.TypesInfo.ObjectOf(expr)
	case *ast.SelectorExpr:
		return pass.TypesInfo.ObjectOf(expr.Sel)
	}
	return nil
}

// isNilReset reports whether stmt is `if p == nil { p = ... }`.
func isNilReset(pass *analysis.Pass, stmt ast.Stmt, param types.Object) bool {
	ifStmt, ok := stmt.(*ast.IfStmt)
	if !ok || ifStmt.Init != nil || ifStmt.Else != nil {
		return false
	}
	binary, ok := ifStmt.Cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.EQL || !isNilIdent(pass, binary.Y) {
		return false
	}
	ident, ok := binary.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[ident] == param
}

// isEnsureDefaultsCall reports whether stmt is `p.ensureDefaults()`.
func isEnsureDefaultsCall(pass *analysis.Pass, stmt ast.Stmt, param types.Object) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != ensureDefaults {
		return false
	}
	owner, ok := selector.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[owner] == param
}

func checkEnsureDefaultsFirst(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if !strings.HasPrefix(fn.Name.Name, newPrefix) {
			continue
		}
		for _, param := range optionsParams(pass, fn) {
			object := pass.TypesInfo.Defs[param]
			if hasEnsureDefaults(object.Type()) && !ensuresFirst(pass, fn.Body.List, object) {
				pass.Reportf(param.Pos(), "call %s.ensureDefaults() before using %s", param.Name, param.Name)
			}
		}
	}
}

// hasEnsureDefaults reports whether the pointer method set of the Options
// type t has an ensureDefaults method. Without one there is nothing to call:
// the missing method is options-ensure-defaults' finding.
func hasEnsureDefaults(t types.Type) bool {
	named := syntax.NamedOf(t)
	object, _, _ := types.LookupFieldOrMethod(types.NewPointer(named), true, named.Obj().Pkg(), ensureDefaults)
	_, isMethod := object.(*types.Func)
	return isMethod
}

func ensuresFirst(pass *analysis.Pass, stmts []ast.Stmt, param types.Object) bool {
	uses := func(ident *ast.Ident) bool { return pass.TypesInfo.Uses[ident] == param }
	for _, stmt := range stmts {
		if !mentions(stmt, uses) || isNilReset(pass, stmt, param) {
			continue
		}
		return isEnsureDefaultsCall(pass, stmt, param) || delegates(pass, stmt, param)
	}
	return false
}

// delegates reports whether stmt passes param, as a whole argument, to a
// New* function of the package that takes param's type, and uses param in
// no other way: that constructor calls ensureDefaults.
func delegates(pass *analysis.Pass, stmt ast.Stmt, param types.Object) bool {
	passed, other := false, false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			callee := calleeFunc(pass, node)
			for _, arg := range node.Args {
				ident, ok := ast.Unparen(arg).(*ast.Ident)
				if !ok || pass.TypesInfo.Uses[ident] != param {
					continue
				}
				if callee != nil && callee.Pkg() == pass.Pkg && strings.HasPrefix(callee.Name(), newPrefix) &&
					callee.Signature().Recv() == nil && takesType(callee.Signature(), param.Type()) {
					passed = true
				} else {
					other = true
				}
			}
		case *ast.SelectorExpr:
			if ident, ok := node.X.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == param {
				other = true
			}
		}
		return true
	})
	return passed && !other
}

// takesType reports whether the signature has a parameter of type t.
func takesType(signature *types.Signature, t types.Type) bool {
	for param := range signature.Params().Variables() {
		if types.Identical(param.Type(), t) {
			return true
		}
	}
	return false
}

func checkPointerTristate(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if fn.Name.Name != ensureDefaults || !isOptionsType(receiverType(pass, fn)) {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			stmt, ok := n.(*ast.IfStmt)
			if !ok {
				return true
			}
			binary, ok := stmt.Cond.(*ast.BinaryExpr)
			if !ok || binary.Op != token.EQL || !isNilIdent(pass, binary.Y) {
				return true
			}
			pointer, ok := pass.TypesInfo.TypeOf(binary.X).(*types.Pointer)
			if !ok {
				return true
			}
			if _, basic := pointer.Elem().Underlying().(*types.Basic); basic {
				pass.Reportf(stmt.Pos(), "%s is always filled in, so it is not three-state; drop the pointer",
					types.ExprString(binary.X))
			}
			return true
		})
	}
}
