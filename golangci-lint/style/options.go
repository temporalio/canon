package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/optionsyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const unexportedNew = "new"

// optionsStructNameRule describes the rule that the Options struct is named {Component}Options.
func optionsStructNameRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "options-struct-name", Family: "options", Source: optionsyntax.ConventionSource, Class: rule.Style, Summary: "the Options struct is named {Component}Options"},
		Details: "Flags a struct type named Options or ending in Opts, and a struct <X>Options that a constructor " +
			"(New or new, alone or followed by an upper-case letter) of the package takes when the package " +
			"declares neither a type <X> nor a function New<X> or new<X>, and no constructor taking it is named " +
			"New<X> or new<X> followed by an upper-case letter (newNamespaceReplicationCommands for " +
			"namespaceReplicationOptions) or returns, first, a type named X of any package (NewHTTPHandler " +
			"returning http.Handler for HandlerOptions): the options name the component it builds. Options a constructor does not take, such as one call's options, " +
			"configure no component. Structs embedding fx.In (dig.In) are dependency bundles, not options.",
		Check: checkOptionsName,
	}
}

// optionsFileRule describes the rule that the Options struct lives in {component}_options.go.
func optionsFileRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "options-file", Family: "options", Source: optionsyntax.ConventionSource, Class: rule.Style, Summary: "the Options struct lives in {component}_options.go"},
		Details: "Flags a struct <X>Options, that a constructor (New or new, alone or followed by an upper-case " +
			"letter) of the package takes or a function Default<X>Options returns, declared in a file other " +
			"than <x>_options.go, ignoring case and underscores. A struct named just Options names no " +
			"component to name the file after (and _options.go, which the go tool ignores, is no name): " +
			"options-struct-name asks for {Component}Options first. Options no constructor takes, such as one " +
			"call's or a helper's parameters, configure no component. Structs embedding fx.In (dig.In) are " +
			"dependency bundles, not options.",
		Check: checkOptionsFile,
	}
}

// optionsFieldDocRule describes the rule that every Options field has a doc comment.
func optionsFieldDocRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "options-field-doc", Family: "options", Source: optionsyntax.ConventionSource, Class: rule.Style, Summary: "every Options field has a doc comment"},
		Details: "Flags every field, with neither a doc comment nor a line comment, of a struct ending in Options " +
			"that a constructor of the package takes or a function Default<Name> returns, as for options-file. " +
			"Structs embedding fx.In (dig.In) are dependency bundles, not options. In the target of functional " +
			"options (see options-ensure-defaults), a field is not flagged when a function with a doc comment " +
			"sets it through a function literal taking only a pointer to the target: callers set the field " +
			"only through that option, whose doc comment is where they read what it is for. A field no " +
			"documented option sets is flagged.",
		Check: checkOptionsFieldDoc,
	}
}

// optionsPointerTristateRule describes the rule that a pointer field in Options is only for a genuine three-state value.
func optionsPointerTristateRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info:    rule.Info{ID: "options-pointer-tristate", Family: "options", Source: optionsyntax.ConventionSource, Class: rule.Style, Summary: "a pointer field in Options is only for a genuine three-state value"},
		Details: "Flags `if o.F == nil` inside ensureDefaults when F is a pointer to a basic type: a field always filled in is not three-state.",
		Check:   checkPointerTristate,
	}
}

func checkOptionsName(pass *analysis.Pass) {
	taken := optionsyntax.ConstructorParams(pass)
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
			if optionsyntax.IsDependencyBundle(typeName.Type()) {
				return true
			}
			component, hasSuffix := strings.CutSuffix(name, optionsyntax.OptionsSuffix)
			switch {
			case name == optionsyntax.OptionsSuffix || strings.HasSuffix(name, "Opts"):
				pass.Reportf(spec.Name.Pos(), "name the options struct {Component}Options")
			case hasSuffix && taken[typeName] && !namesComponent(pass, component) && !constructorNames(pass, typeName, component):
				pass.Reportf(spec.Name.Pos(), "%s names no component: the package declares no type %s and no constructor of one",
					name, component)
			}
			return true
		})
	}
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
		if fn.Recv != nil || !optionsyntax.TakesType(signature, options.Type()) && !optionsyntax.TakesType(signature, types.NewPointer(options.Type())) {
			continue
		}
		for _, prefix := range []string{optionsyntax.NewPrefix, unexportedNew} {
			rest, ok := strings.CutPrefix(fn.Name.Name, prefix+exported)
			if ok && strings.IndexFunc(rest, unicode.IsUpper) == 0 {
				return true
			}
		}
		if returned := signature.Results(); syntax.IsConstructor(fn) && returned.Len() > 0 {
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
	return slices.ContainsFunc([]string{component, optionsyntax.NewPrefix + exported, unexportedNew + exported}, func(name string) bool {
		return scope.Lookup(name) != nil
	})
}

func checkOptionsFile(pass *analysis.Pass) {
	for _, options := range optionsyntax.OptionsTypes(pass) {
		component := strings.TrimSuffix(options.Spec.Name.Name, optionsyntax.OptionsSuffix)
		if component == "" {
			// A bare Options names no component to name its file after;
			// options-struct-name asks for {Component}Options first.
			continue
		}
		want := strings.ToLower(component) + "options.go"
		if got := strings.ReplaceAll(strings.ToLower(filepath.Base(options.File)), "_", ""); got != want {
			pass.Reportf(options.Spec.Name.Pos(), "move %s to %s_options.go", options.Spec.Name.Name, strings.ToLower(component))
		}
	}
}

func checkOptionsFieldDoc(pass *analysis.Pass) {
	for _, options := range optionsyntax.OptionsTypes(pass) {
		documented := optionDocumented(pass, options.Named)
		for _, field := range options.StructType.Fields.List {
			if field.Doc != nil || field.Comment != nil {
				continue
			}
			if len(field.Names) > 0 && !slices.ContainsFunc(field.Names, func(name *ast.Ident) bool {
				return !documented[pass.TypesInfo.Defs[name]]
			}) {
				continue
			}
			pass.Reportf(field.Pos(), "document what this %s field is for", options.Spec.Name.Name)
		}
	}
}

// optionDocumented returns the fields of t, when it is the target of
// functional options, that a documented option sets: a function literal
// taking only a pointer to t, inside a function with a doc comment, assigns
// them through its parameter.
func optionDocumented(pass *analysis.Pass, t *types.Named) map[types.Object]bool {
	set := map[types.Object]bool{}
	if !optionsyntax.IsFunctionalOptionsTarget(pass, t) {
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
			for selector := range syntax.Writes(literal.Body) {
				if owner, ok := selector.X.(*ast.Ident); ok && pass.TypesInfo.Uses[owner] == param {
					set[pass.TypesInfo.Uses[selector.Sel]] = true
				}
			}
			return true
		})
	}
	return set
}

func checkPointerTristate(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if fn.Name.Name != optionsyntax.EnsureDefaults || !optionsyntax.IsOptionsType(syntax.ReceiverType(pass, fn)) {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			stmt, ok := n.(*ast.IfStmt)
			if !ok {
				return true
			}
			binary, ok := stmt.Cond.(*ast.BinaryExpr)
			if !ok || binary.Op != token.EQL || !syntax.IsNilIdent(pass, binary.Y) {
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
