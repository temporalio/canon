package style

import (
	"go/ast"

	"github.com/temporalio/canon/internal/syntax"
)

const mainPackageName = "main"

const apiTestSuffix = "_test"

// topLevelNames returns the identifiers declared at package level, other
// than methods.
func topLevelNames(file *ast.File) []*ast.Ident {
	var names []*ast.Ident
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if decl.Recv == nil {
				names = append(names, decl.Name)
			}
		case *ast.GenDecl:
			names = append(names, syntax.SpecNames(decl)...)
		}
	}
	return names
}
