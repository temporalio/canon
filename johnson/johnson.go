package johnson

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	rootStdlibID  = "root-stdlib-only"
	domainTypesID = "no-dependency-types-in-domain"
)

const source = "Ben Johnson, Standard Package Layout"

// catalog describes the package's rules.
func catalog() []rule.Info {
	return []rule.Info{
		{ID: rootStdlibID, Class: rule.Design, Family: "layering", Source: source, Summary: "the root domain package imports only the standard library"},
		{ID: domainTypesID, Class: rule.Design, Family: "layering", Source: source, Summary: "the root domain package's declarations expose no types from outside the standard library"},
	}
}

// rootSettings holds the setting every rule in the package accepts.
type rootSettings struct {
	// Root is the path of the root domain package. Empty means the module
	// path.
	Root string `json:"root"`
}

// rootFinder returns the root domain package path for a pass, or "" when
// there is none and the rule does not apply. Only the main module has a root:
// packages of other modules never do.
type rootFinder func(pass *analysis.Pass) string

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), catalog()))
}

// buildAnalyzers builds the package's analyzers. Each checks only the root
// domain package: the package at the root flag's path, or else at the
// module path.
func buildAnalyzers() []*analysis.Analyzer {
	builders := []func(rootFinder) *analysis.Analyzer{newRootStdlib, newDomainTypes}
	analyzers := make([]*analysis.Analyzer, 0, len(builders))
	for _, build := range builders {
		var settings *setting.Settings[rootSettings, rootSettings]
		analyzer := build(func(pass *analysis.Pass) string {
			// The analyzer's Run checked the settings before calling the
			// rule's.
			configured, _ := settings.Get()
			switch {
			case pass.Module == nil || pass.Module.Version != "":
				return ""
			case configured.Root != "":
				return configured.Root
			}
			return pass.Module.Path
		})
		settings = setting.PlainFlags(analyzer, rootSettings{}, nil)
		run := analyzer.Run
		analyzer.Run = func(pass *analysis.Pass) (any, error) {
			if _, err := settings.Get(); err != nil {
				return nil, err
			}
			return run(pass)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}

// pathSeparator separates the elements of an import path.
const pathSeparator = "/"

func isStandard(path string) bool {
	first, _, _ := strings.Cut(path, pathSeparator)
	return !strings.Contains(first, ".")
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "`\"")
}

func newRootStdlib(root rootFinder) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(rootStdlibID),
		Doc: syntax.Cite("the root domain package imports only the standard library\n\n"+
			"Flags every import, in the root domain package's non-test, non-generated files, "+
			"of a path whose first element contains a dot.", catalog(), rootStdlibID),
		Run: func(pass *analysis.Pass) (any, error) {
			rootPath := root(pass)
			if rootPath == "" || pass.Pkg.Path() != rootPath {
				return nil, nil
			}
			for _, file := range syntax.Production(pass.Fset, pass.Files) {
				for _, spec := range file.Imports {
					if path := importPath(spec); !isStandard(path) {
						pass.Reportf(spec.Pos(), "root domain package imports %s; it may import only the standard library", path)
					}
				}
			}
			return nil, nil
		},
	}
}

// exposedPackages returns the paths of the packages whose types appear in
// the declaration of obj, sorted.
func exposedPackages(obj types.Object) []string {
	seen := map[string]bool{}
	qualifier := func(pkg *types.Package) string {
		seen[pkg.Path()] = true
		return pkg.Name()
	}
	named, isNamed := obj.Type().(*types.Named)
	if _, isType := obj.(*types.TypeName); isType && isNamed {
		types.TypeString(named.Underlying(), qualifier)
		for method := range named.Methods() {
			if method.Exported() {
				types.TypeString(method.Type(), qualifier)
			}
		}
	} else {
		types.TypeString(types.Unalias(obj.Type()), qualifier)
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}

// declaredInSource reports whether pos is in one of the files.
func declaredInSource(fset *token.FileSet, files []*ast.File, pos token.Pos) bool {
	name := fset.Position(pos).Filename
	return slices.ContainsFunc(files, func(file *ast.File) bool { return fset.Position(file.Package).Filename == name })
}

func newDomainTypes(root rootFinder) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(domainTypesID),
		Doc: syntax.Cite("the root domain package's declarations expose no types from outside the standard library\n\n"+
			"For each exported package-level declaration in the root domain package's non-test, "+
			"non-generated files, flags every package other than the root and the standard library "+
			"whose types appear in it: in a type's underlying type (including unexported fields) and "+
			"exported methods, or in a function's, variable's or constant's type.", catalog(), domainTypesID),
		Run: func(pass *analysis.Pass) (any, error) {
			rootPath := root(pass)
			if rootPath == "" || pass.Pkg.Path() != rootPath {
				return nil, nil
			}
			files := syntax.Production(pass.Fset, pass.Files)
			scope := pass.Pkg.Scope()
			for _, name := range scope.Names() {
				obj := scope.Lookup(name)
				if !obj.Exported() || !declaredInSource(pass.Fset, files, obj.Pos()) {
					continue
				}
				for _, path := range exposedPackages(obj) {
					if path != rootPath && !isStandard(path) {
						pass.Reportf(obj.Pos(), "domain declaration %s exposes types from %s", name, path)
					}
				}
			}
			return nil, nil
		},
	}
}
