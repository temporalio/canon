package style

import (
	"go/ast"
	"go/build/constraint"
	"go/types"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const filePlaceHelperDoc = `An unexported package-level function, type, constant or variable
belongs in the sole other file in its package that references it.
Repeated references in a file count once. References inside the
declaration itself, such as recursive calls, do not count. Zero user
files, several user files, or a sole user in the declaration's own
file leave the declaration in place. When a package has active same-package
tests, the rule checks its test variant so those references are visible.

Production declarations count production files and are exempt if any test
references them. Declarations in _test.go files count only test files of
the same package. Exported names, including test entry points, are exempt,
as are methods, init, main in a command, blank identifiers, type aliases,
types with declared methods, and interfaces with required methods.
Promoted methods alone do not exempt a type.

Constants of a named type defined in the package stay with their type for
this check. Their references count toward the type's user files, and
references within the group do not count toward its own placement.
Generated declarations and destinations are exempt, but references in
generated files still count. The declaration and destination must have
identical //go:build lines, or both omit one.`

type helperSource struct {
	name      string
	test      bool
	generated bool
	buildLine string
}

type helperSite struct {
	node   ast.Node
	names  []*ast.Ident
	source *helperSource
}

type fileHelper struct {
	name    *ast.Ident
	kind    string
	source  *helperSource
	user    *helperSource
	blocked bool
}

func checkFilePlaceHelper(pass *analysis.Pass) {
	if testedElsewhere(pass, pass.IgnoredFiles...) {
		return
	}
	sites := fileHelperSites(pass)
	helpers, byObject := indexFileHelpers(pass, sites)
	for _, site := range sites {
		site.recordUses(pass.TypesInfo, byObject)
	}
	for _, helper := range helpers {
		user := helper.user
		if helper.blocked || user == nil || user == helper.source || user.generated || user.buildLine != helper.source.buildLine {
			continue
		}
		pass.Reportf(helper.name.Pos(), "%s %s is used only in %s and belongs there",
			helper.kind, helper.name.Name, user.name)
	}
}

func fileHelperSites(pass *analysis.Pass) []helperSite {
	var sites []helperSite
	for _, file := range pass.Files {
		source := &helperSource{
			name:      filepath.Base(pass.Fset.File(file.Package).Name()),
			test:      syntax.IsTest(pass.Fset, file),
			generated: syntax.IsGenerated(file),
			buildLine: helperBuildLine(file),
		}
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				site := helperSite{node: decl, source: source}
				if decl.Recv == nil {
					site.names = []*ast.Ident{decl.Name}
				}
				sites = append(sites, site)
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						sites = append(sites, helperSite{node: spec, names: []*ast.Ident{spec.Name}, source: source})
					case *ast.ValueSpec:
						sites = append(sites, helperSite{node: spec, names: spec.Names, source: source})
					}
				}
			}
		}
	}
	return sites
}

func helperBuildLine(file *ast.File) string {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}
		for _, comment := range group.List {
			if constraint.IsGoBuild(comment.Text) {
				return comment.Text
			}
		}
	}
	return ""
}

func indexFileHelpers(pass *analysis.Pass, sites []helperSite) ([]*fileHelper, map[types.Object]*fileHelper) {
	var helpers []*fileHelper
	byObject := map[types.Object]*fileHelper{}
	enumTypes := map[*types.Const]*types.TypeName{}
	for _, site := range sites {
		for _, name := range site.names {
			if name.Name == "_" {
				continue
			}
			object := pass.TypesInfo.Defs[name]
			if constant, ok := object.(*types.Const); ok {
				if named, ok := types.Unalias(constant.Type()).(*types.Named); ok && named.Obj().Pkg() == pass.Pkg {
					enumTypes[constant] = named.Obj()
					continue
				}
			}
			if site.source.generated || name.IsExported() {
				continue
			}
			kind := fileHelperKind(object)
			if kind == "" {
				continue
			}
			helper := &fileHelper{name: name, kind: kind, source: site.source}
			helpers = append(helpers, helper)
			byObject[object] = helper
		}
	}
	for member, typeName := range enumTypes {
		if helper := byObject[typeName]; helper != nil {
			byObject[member] = helper
		}
	}
	return helpers, byObject
}

func fileHelperKind(object types.Object) string {
	switch object := object.(type) {
	case *types.Func:
		if object.Name() != "init" && !(object.Name() == "main" && object.Pkg().Name() == mainPackageName) {
			return "function"
		}
	case *types.TypeName:
		if object.IsAlias() {
			return ""
		}
		if named, ok := object.Type().(*types.Named); ok && named.NumMethods() > 0 {
			return ""
		}
		if iface, ok := object.Type().Underlying().(*types.Interface); ok && iface.NumMethods() > 0 {
			return ""
		}
		return "type"
	case *types.Const:
		return "constant"
	case *types.Var:
		return "variable"
	}
	return ""
}

func (site helperSite) recordUses(info *types.Info, byObject map[types.Object]*fileHelper) {
	var declared []*fileHelper
	for _, name := range site.names {
		if helper := byObject[info.Defs[name]]; helper != nil {
			declared = append(declared, helper)
		}
	}
	for node := range ast.Preorder(site.node) {
		id, ok := node.(*ast.Ident)
		if !ok {
			continue
		}
		helper := byObject[info.Uses[id]]
		if helper == nil || helper.blocked {
			continue
		}
		switch {
		case site.source.test != helper.source.test:
			helper.blocked = site.source.test
		case slices.Contains(declared, helper):
		case helper.user == nil:
			helper.user = site.source
		case helper.user != site.source:
			helper.blocked = true
		}
	}
}
