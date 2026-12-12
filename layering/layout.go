package layering

import (
	"go/ast"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const serverDir = "server"

const clientDir = "client"

// typesImportSettings lists the path elements types.go may not import.
type typesImportSettings struct {
	// Forbidden lists import path elements that mark implementation
	// packages.
	Forbidden []string `json:"forbidden"`
}

// apiBoundarySettings names the directories of an import boundary. The rule
// is inert until both are set.
type apiBoundarySettings struct {
	// Inner is the module-relative directory whose packages are restricted.
	Inner string `json:"inner"`
	// Outer is the module-relative directory those packages may import from
	// only inside Inner.
	Outer string `json:"outer"`
}

func eachImport(pass *analysis.Pass, visit func(file *ast.File, spec *ast.ImportSpec)) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			visit(file, spec)
		}
	}
}

func checkTypesImports(pass *analysis.Pass, forbidden *typesImportSettings) {
	eachImport(pass, func(file *ast.File, spec *ast.ImportSpec) {
		if filepath.Base(syntax.FileName(pass, file)) != typesFile {
			return
		}
		for element := range strings.SplitSeq(unshared(syntax.ImportPath(spec), pass.Pkg.Path()), importSeparator) {
			if slices.Contains(forbidden.Forbidden, element) {
				pass.Reportf(spec.Pos(), "types.go must not import implementation package %s", syntax.ImportPath(spec))
				return
			}
		}
	})
}

// unshared returns the elements of path after those it shares, from the
// start, with own.
func unshared(path, own string) string {
	elements, owned := strings.Split(path, importSeparator), strings.Split(own, importSeparator)
	shared := 0
	for shared < len(elements) && shared < len(owned) && elements[shared] == owned[shared] {
		shared++
	}
	return strings.Join(elements[shared:], importSeparator)
}

func checkServerImports(pass *analysis.Pass) {
	if path.Base(pass.Pkg.Path()) != serverDir {
		return
	}
	eachImport(pass, func(_ *ast.File, spec *ast.ImportSpec) {
		if path.Base(syntax.ImportPath(spec)) == serverDir {
			pass.Reportf(spec.Pos(), "one component's server must not import another's; share the root types instead")
		}
	})
}

// underDir reports whether the slash-separated path rel is dir or inside it.
func underDir(rel, dir string) bool {
	return rel == dir || strings.HasPrefix(rel, dir+importSeparator)
}

func checkAPIBoundary(pass *analysis.Pass, boundary apiBoundarySettings) {
	if boundary.Inner == "" || boundary.Outer == "" || !underDir(rule.ImportPath(pass.Pkg.Path()).Within(syntax.ModulePath(pass)), boundary.Inner) {
		return
	}
	eachImport(pass, func(_ *ast.File, spec *ast.ImportSpec) {
		imported := rule.ImportPath(syntax.ImportPath(spec)).Within(syntax.ModulePath(pass))
		if underDir(imported, boundary.Outer) && !underDir(imported, boundary.Inner) {
			pass.Reportf(spec.Pos(), "%s must not import %s without explicit approval", boundary.Inner, syntax.ImportPath(spec))
		}
	})
}
