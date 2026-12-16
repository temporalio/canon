package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/buildsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

const filePlaceTypeDoc = `A production file can declare at most one defined type with methods
declared in production files, including methods in another file. Generated
production methods count, but generated files are exempt from placement. Alias declarations, interface methods, promoted
methods and methods declared only in test files do not count. A method with
an aliased receiver counts for its defined type. A file with one such
type must be named after the type in snake case, plus .go. A GOOS, GOARCH,
or GOOS_GOARCH suffix is allowed, as is a suffix matching a tag in the
file's //go:build expression.
A single word is simply lowercased. An uppercase letter starts a new word
after a lowercase letter or digit, or at the end of an acronym before a
lowercase letter. For example, RGB8Color belongs in rgb8_color.go.`

func checkFilePlaceType(pass *analysis.Pass) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		names := typesWithProductionMethods(pass, file)
		filename := filepath.Base(pass.Fset.File(file.Package).Name())
		switch len(names) {
		case 0:
		case 1:
			name := names[0]
			want := typeFileStem(name.Name) + ".go"
			if !matchesPlacementStem(file, filename, typeFileStem(name.Name)) {
				pass.Reportf(name.Pos(), "type %s belongs in %s (declared in %s)", name.Name, want, filename)
			}
		default:
			typeNames := make([]string, len(names))
			for i, name := range names {
				typeNames[i] = name.Name
			}
			pass.Reportf(names[1].Pos(), "%s declares several types with methods (%s). Give each its own file",
				filename, strings.Join(typeNames, ", "))
		}
	}
}

func typesWithProductionMethods(pass *analysis.Pass, file *ast.File) []*ast.Ident {
	var names []*ast.Ident
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			declared := spec.(*ast.TypeSpec)
			if !declared.Assign.IsValid() && hasProductionMethod(pass, declared.Name) {
				names = append(names, declared.Name)
			}
		}
	}
	return names
}

func hasProductionMethod(pass *analysis.Pass, name *ast.Ident) bool {
	object := pass.TypesInfo.Defs[name]
	named, ok := object.Type().(*types.Named)
	if !ok {
		return false
	}
	for method := range named.Methods() {
		if file := pass.Fset.File(method.Pos()); file != nil && !buildsyntax.IsGoTest(file.Name()) {
			return true
		}
	}
	return false
}
