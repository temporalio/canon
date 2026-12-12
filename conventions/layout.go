package conventions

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

const (
	serverDir = "server"
	clientDir = "client"
)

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

func layoutRules() []goRule {
	forbidden := &typesImportSettings{Forbidden: []string{serverDir, clientDir}}
	boundary := &apiBoundarySettings{}
	return []goRule{
		{
			info: rule.Info{ID: "types-minimal-imports", Source: conventionSource, Class: rule.Design, Family: "layering", Summary: "types.go imports no implementation packages"},
			doc: "Flags an import in a file named types.go whose path has an element in the forbidden setting " +
				"(by default server and client), after the path elements it shares with the importing package: a " +
				"shared ancestor such as the module path go.temporal.io/server marks no implementation package.",
			options: forbidden,
			check:   func(pass *analysis.Pass) { checkTypesImports(pass, forbidden) },
		},
		{
			info: rule.Info{ID: "no-component-cycles", Source: conventionSource, Class: rule.Design, Family: "layering", Summary: "no import cycles between components; shared types go in the root types.go"},
			doc: "Flags a package whose last path element is server importing another package whose last path " +
				"element is server: implementations depend on each other's root types, never on each other.",
			check: checkServerImports,
		},
		{
			info: rule.Info{ID: "import-boundary", Source: conventionSource, Class: rule.Design, Family: "layering", Summary: "packages inside an API boundary import nothing else of the tree around it"},
			doc: "In packages under the inner setting, a module-relative directory, flags an import of a package " +
				"under the outer setting, another module-relative directory, but outside inner: an API's packages " +
				"stay importable without the implementation around them. Both are directory prefixes, and the rule " +
				"checks nothing until both are set.",
			options: boundary,
			check:   func(pass *analysis.Pass) { checkAPIBoundary(pass, *boundary) },
		},
	}
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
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
		if filepath.Base(fileName(pass, file)) != typesFile {
			return
		}
		for element := range strings.SplitSeq(unshared(importPath(spec), pass.Pkg.Path()), pathSeparator) {
			if slices.Contains(forbidden.Forbidden, element) {
				pass.Reportf(spec.Pos(), "types.go must not import implementation package %s", importPath(spec))
				return
			}
		}
	})
}

// unshared returns the elements of path after those it shares, from the
// start, with own.
func unshared(path, own string) string {
	elements, owned := strings.Split(path, pathSeparator), strings.Split(own, pathSeparator)
	shared := 0
	for shared < len(elements) && shared < len(owned) && elements[shared] == owned[shared] {
		shared++
	}
	return strings.Join(elements[shared:], pathSeparator)
}

func checkServerImports(pass *analysis.Pass) {
	if path.Base(pass.Pkg.Path()) != serverDir {
		return
	}
	eachImport(pass, func(_ *ast.File, spec *ast.ImportSpec) {
		if path.Base(importPath(spec)) == serverDir {
			pass.Reportf(spec.Pos(), "one component's server must not import another's; share the root types instead")
		}
	})
}

// underDir reports whether the slash-separated path rel is dir or inside it.
func underDir(rel, dir string) bool {
	return rel == dir || strings.HasPrefix(rel, dir+pathSeparator)
}

func checkAPIBoundary(pass *analysis.Pass, boundary apiBoundarySettings) {
	if boundary.Inner == "" || boundary.Outer == "" || !underDir(rule.ImportPath(pass.Pkg.Path()).Within(syntax.ModulePath(pass)), boundary.Inner) {
		return
	}
	eachImport(pass, func(_ *ast.File, spec *ast.ImportSpec) {
		imported := rule.ImportPath(importPath(spec)).Within(syntax.ModulePath(pass))
		if underDir(imported, boundary.Outer) && !underDir(imported, boundary.Inner) {
			pass.Reportf(spec.Pos(), "%s must not import %s without explicit approval", boundary.Inner, importPath(spec))
		}
	})
}
