package design

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/apisyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const newPrefix = "New"

// constructorRequiredRule describes the rule that a struct that isn't simple data has a New constructor.
func constructorRequiredRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "constructor-required", Family: "constructor", Source: apisyntax.ConventionSource, Class: rule.Design, Summary: "a struct that isn't simple data has a New constructor"},
		Details: "Flags an exported struct type with methods and an unexported field, and no more exported fields " +
			"than unexported ones, when the package has no " +
			"constructor for it, whatever its name: a function, or a method of another type (a factory), whose " +
			"first result is the type or a pointer to it, or is an interface (such as error, or one the type " +
			"implements) that one of its return statements fills with the type. Test suites, types whose method " +
			"set has T() *testing.T, are built by their runner and are not flagged. Nor are simple, primarily " +
			"data-only structs, which the convention exempts: those with more exported fields than unexported " +
			"ones (a configuration decoded from YAML, a test double built from handler fields). Nor are types " +
			"whose zero value is useful, which have nothing required to construct them with, and whose " +
			"constructor taking nothing type-useful-zero-value would flag: those whose doc comment declares " +
			"the zero value valid, usable, ready or useful (as sync.WaitGroup's does), and those no code of the " +
			"package uses in a way that fails while a field is nil (writing to a map, using a channel, calling " +
			"a function, reaching through a pointer or interface, including an embedded one, or asserting the " +
			"type of what an atomic.Value loads), counting the fields of structs of the package they hold by " +
			"value and leaving out fields the package compares with nil, as lazy initialisation does. How the " +
			"constructor is named is constructor-name's concern.",
		Check: checkConstructorRequired,
	}
}

// returnsType reports whether fn constructs typeName: a function, or a
// method of another type (a factory, such as a checker's IgnoreCurrent
// making a Baseline), whose first result is that type or a pointer to it, or
// is an interface (error, or one the type implements) that its return
// statements fill with the type.
func returnsType(pass *analysis.Pass, fn *ast.FuncDecl, typeName *types.TypeName) bool {
	if receiver := syntax.NamedOf(syntax.ReceiverType(pass, fn)); receiver != nil && receiver.Obj() == typeName {
		return false
	}
	returned := syntax.Results(pass, fn)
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
	syntax.Returns(fn, func(stmt *ast.ReturnStmt) {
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
	structType := syntax.StructOf(typeName.Type())
	if !spec.Name.IsExported() || structType == nil || types.NewMethodSet(types.NewPointer(typeName.Type())).Len() == 0 ||
		syntax.IsTestSuite(typeName.Type()) {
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
	// type-useful-zero-value rule objects to a constructor that takes nothing.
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
