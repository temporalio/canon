package optionsyntax

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const OptionsSuffix = "Options"

const NewPrefix = "New"

const EnsureDefaults = "ensureDefaults"

// optionsType is one struct type declaration whose name ends in Options.
type optionsType struct {
	Spec       *ast.TypeSpec
	StructType *ast.StructType
	Named      *types.Named
	File       string
}

// optionsTypes returns the component Options structs of the package: those
// a constructor takes or a Default<Name> function returns. Options no
// constructor takes, such as one call's or a helper's parameters, configure
// no component.
func OptionsTypes(pass *analysis.Pass) []optionsType {
	configures := componentOptions(pass)
	var found []optionsType
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			structType, ok := spec.Type.(*ast.StructType)
			if !ok || !strings.HasSuffix(spec.Name.Name, OptionsSuffix) {
				return true
			}
			named := syntax.NamedOf(pass.TypesInfo.Defs[spec.Name].Type())
			if IsDependencyBundle(named) || !configures[named.Obj()] {
				return true
			}
			found = append(found, optionsType{Spec: spec, StructType: structType, Named: named, File: syntax.FileName(pass, file)})
			return true
		})
	}
	return found
}

func IsOptionsType(t types.Type) bool {
	named := syntax.NamedOf(t)
	return named != nil && strings.HasSuffix(named.Obj().Name(), OptionsSuffix) && syntax.StructOf(named) != nil &&
		!IsDependencyBundle(named)
}

// isDependencyBundle reports whether the struct t refers to embeds fx.In:
// a parameter object the dependency injector fills, not options. fx.In is an
// alias of dig.In, so the embedded type is dig's.
func IsDependencyBundle(t types.Type) bool {
	// Callers pass only struct types.
	for field := range syntax.StructOf(t).Fields() {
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
func IsFunctionalOptionsTarget(pass *analysis.Pass, t *types.Named) bool {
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

// optionsParams returns the parameters of fn whose type is an Options
// struct of the package or a pointer to one. Another package's Options, such
// as an SDK's, cannot have this package's private ensureDefaults.
func OptionsParams(pass *analysis.Pass, fn *ast.FuncDecl) []*ast.Ident {
	var params []*ast.Ident
	for _, field := range fn.Type.Params.List {
		if t := pass.TypesInfo.TypeOf(field.Type); IsOptionsType(t) && syntax.NamedOf(t).Obj().Pkg() == pass.Pkg {
			params = append(params, field.Names...)
		}
	}
	return params
}

// componentOptions returns the type names that constructors of the package
// take as parameters, or that a function Default<Name> returns first, as
// the Option Struct Conventions' DefaultCacheOptions does.
func componentOptions(pass *analysis.Pass) map[types.Object]bool {
	configures := ConstructorParams(pass)
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		returned := syntax.Results(pass, fn)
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
func ConstructorParams(pass *analysis.Pass) map[types.Object]bool {
	taken := map[types.Object]bool{}
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if fn.Recv != nil || !syntax.IsConstructor(fn) {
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

// takesType reports whether the signature has a parameter of type t.
func TakesType(signature *types.Signature, t types.Type) bool {
	for param := range signature.Params().Variables() {
		if types.Identical(param.Type(), t) {
			return true
		}
	}
	return false
}
