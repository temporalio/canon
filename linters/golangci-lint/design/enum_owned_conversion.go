package design

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
)

const enumOwnedConversionID = "enum-owned-conversion"

type enumOwnedConversionSettings struct {
	// EnumDefinition compares the two definitions during the survey. Remove
	// this setting after the survey.
	EnumDefinition string `json:"enum-definition" doc:"enum definition: narrow or wide"`
}

// ownedEnumFact records the declaring module so callers can ignore enums
// in dependencies, even when a dependency shares the module's path prefix.
type ownedEnumFact struct {
	Module string
}

func (*ownedEnumFact) AFact() {}

func enumOwnedConversionRule() syntax.Definition {
	info := rule.Info{
		ID:      enumOwnedConversionID,
		Family:  "enum",
		Source:  "Parse, don't validate",
		Class:   rule.Design,
		Summary: "values of an enum type come from its owning package, which validates them",
	}
	return syntax.Definition{Info: info, Build: func() *analysis.Analyzer {
		analyzer := syntax.NewAnalyzer(info,
			"Checks conversions to same-module enum types outside their declaring packages, including in tests. "+
				"A constant or a value already of the enum type can be converted directly. "+
				"Add //canon:open-enum to the type's doc comment to allow conversions from other packages.", nil)
		analyzer.FactTypes = []analysis.Fact{new(ownedEnumFact)}
		settings := setting.PlainFlags(analyzer, enumOwnedConversionSettings{EnumDefinition: "narrow"}, func(s enumOwnedConversionSettings) error {
			switch s.EnumDefinition {
			case "narrow", "wide":
				return nil
			default:
				return setting.Invalid("enum-definition", fmt.Errorf("want narrow or wide, got %q", s.EnumDefinition))
			}
		})
		analyzer.Run = setting.Run(settings, checkEnumOwnedConversion)
		return analyzer
	}}
}

func checkEnumOwnedConversion(pass *analysis.Pass, settings enumOwnedConversionSettings) {
	module := syntax.ModulePath(pass)
	if module == "" {
		return
	}
	exportOwnedEnums(pass, module, settings.EnumDefinition == "wide")
	for _, file := range syntax.Handwritten(pass.Files) {
		for node := range ast.Preorder(file) {
			if call, ok := node.(*ast.CallExpr); ok {
				checkOwnedEnumConversion(pass, call, module)
			}
		}
	}
}

func exportOwnedEnums(pass *analysis.Pass, module string, wide bool) {
	eligible := make(map[*types.TypeName]bool)
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range group.Specs {
				decl, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				obj, ok := pass.TypesInfo.Defs[decl.Name].(*types.TypeName)
				if !ok || obj.IsAlias() || hasOpenEnumDirective(decl.Doc) ||
					(!group.Lparen.IsValid() && hasOpenEnumDirective(group.Doc)) {
					continue
				}
				eligible[obj] = true
			}
		}
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if group, ok := decl.(*ast.GenDecl); ok && group.Tok == token.CONST {
				exportEnumsInConstBlock(pass, group, eligible, module, wide)
			}
		}
	}
}

func hasOpenEnumDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		if strings.TrimRight(comment.Text, " \t") == "//canon:open-enum" {
			return true
		}
	}
	return false
}

func exportEnumsInConstBlock(pass *analysis.Pass, group *ast.GenDecl, eligible map[*types.TypeName]bool, module string, wide bool) {
	counts := make(map[*types.TypeName]int)
	var values []ast.Expr
	for _, spec := range group.Specs {
		decl, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		// A const spec with no expression list repeats the preceding list.
		if len(decl.Values) != 0 {
			values = decl.Values
		}
		for i, name := range decl.Names {
			obj, ok := pass.TypesInfo.Defs[name].(*types.Const)
			if !ok || name.Name == "_" {
				continue
			}
			named, ok := types.Unalias(obj.Type()).(*types.Named)
			if !ok || !eligible[named.Obj()] {
				continue
			}
			counts[named.Obj()]++
			if wide || counts[named.Obj()] >= 2 || (i < len(values) && usesIota(pass.TypesInfo, values[i])) {
				pass.ExportObjectFact(named.Obj(), &ownedEnumFact{Module: module})
				delete(eligible, named.Obj())
			}
		}
	}
}

func usesIota(info *types.Info, expr ast.Expr) bool {
	iotaObj := types.Universe.Lookup("iota")
	for node := range ast.Preorder(expr) {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == iotaObj {
			return true
		}
	}
	return false
}

func checkOwnedEnumConversion(pass *analysis.Pass, call *ast.CallExpr, module string) {
	target := pass.TypesInfo.Types[call.Fun]
	if !target.IsType() || len(call.Args) != 1 {
		return
	}
	named, ok := types.Unalias(target.Type).(*types.Named)
	if !ok {
		return
	}
	obj := named.Obj()
	owner := obj.Pkg()
	if owner == nil || owner == pass.Pkg {
		return
	}
	arg := pass.TypesInfo.Types[call.Args[0]]
	if arg.Value != nil || types.Identical(arg.Type, named) {
		return
	}
	var fact ownedEnumFact
	if !pass.ImportObjectFact(obj, &fact) || fact.Module != module {
		return
	}

	name := owner.Name() + "." + obj.Name()
	if constructor := enumConstructor(owner, named); constructor != "" {
		pass.Reportf(call.Pos(), "unchecked conversion to %s; use %s.%s (enum_owned_conversion)", name, owner.Name(), constructor)
		return
	}
	pass.Reportf(call.Pos(), "unchecked conversion to %s; add a constructor in package %s that validates the value (enum_owned_conversion)", name, owner.Name())
}

func enumConstructor(owner *types.Package, enum *types.Named) string {
	errorType := types.Universe.Lookup("error").Type()
	for _, name := range owner.Scope().Names() {
		fn, ok := owner.Scope().Lookup(name).(*types.Func)
		if !ok || !fn.Exported() {
			continue
		}
		results := fn.Signature().Results()
		if results.Len() == 2 && types.Identical(results.At(0).Type(), enum) {
			second := results.At(1).Type()
			if types.Identical(second, errorType) || types.Identical(second, types.Typ[types.Bool]) {
				return name
			}
		}
	}
	return ""
}
