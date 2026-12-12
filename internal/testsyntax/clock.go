package testsyntax

import (
	"go/ast"
	"slices"
)

// ImportsAny reports whether file imports one of the packages, or a
// package inside one.
func ImportsAny(file *ast.File, packages []string) bool {
	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		return HasPathPrefix(ImportPath(spec), packages)
	})
}
