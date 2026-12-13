package risk

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/apisyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
)

const getPrefix = "Get"

// accessorSettings lists the types whose fields are read only through
// accessors.
type accessorSettings struct {
	// Types are the types, with their fields and accessors.
	Types []accessorType `json:"types" example:"[{\"type\":\"example.com/api.Request\",\"fields\":[\"Name\"],\"accessorPrefix\":\"Get\"}]"`
}

// accessorType is a type some of whose fields must be read through
// accessors.
type accessorType struct {
	// Type is the type, written "import/path.Name".
	Type string `json:"type"`
	// Fields are the raw fields that must be read through accessors.
	Fields []string `json:"fields"`
	// AccessorPrefix starts the names of the methods allowed to read them.
	AccessorPrefix string `json:"accessorPrefix"`
}

// entry returns the configured type that named is, or nil.
func (s *accessorSettings) entry(named *types.Named) *accessorType {
	if named == nil || named.Obj().Pkg() == nil {
		return nil
	}
	for index, configured := range s.Types {
		if configured.Type == syntax.JoinNames(named.Obj().Pkg().Path(), named.Obj().Name()) {
			return &s.Types[index]
		}
	}
	return nil
}

// fieldAccessorsRule describes the rule that the configured fields of a
// type are read only through its accessors.
func fieldAccessorsRule() syntax.ConfiguredRule {
	accessors := &accessorSettings{}
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "struct-field-accessors", Family: "struct", Source: apisyntax.ConventionSource, Class: rule.Risk, Summary: "fields that have accessors are read through them, not directly"},
		Details: "The types setting lists types, each with its type (written import/path.Name, so a type of the " +
			"same name in another package does not count), fields and accessorPrefix. Flags reading one of a " +
			"type's fields, directly or through its Get method, except inside the type's methods whose names start " +
			"with its accessor prefix, the accessors that compute what readers should see. With no types set, it " +
			"checks nothing.",
		Options: accessors,
		Check:   func(pass *analysis.Pass) { checkAccessors(pass, accessors) },
	}
}

func checkAccessors(pass *analysis.Pass, accessors *accessorSettings) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		receiver := accessors.entry(syntax.NamedOf(syntax.ReceiverType(pass, fn)))
		written := syntax.Writes(fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			selector, ok := n.(*ast.SelectorExpr)
			if !ok || written[selector] {
				return true
			}
			owner := accessors.entry(syntax.NamedOf(pass.TypesInfo.TypeOf(selector.X)))
			if owner == nil || owner == receiver && strings.HasPrefix(fn.Name.Name, owner.AccessorPrefix) {
				return true
			}
			field := strings.TrimPrefix(selector.Sel.Name, getPrefix)
			if slices.Contains(owner.Fields, field) {
				pass.Reportf(selector.Pos(), "read %s through the %s* accessors", selector.Sel.Name, owner.AccessorPrefix)
			}
			return true
		})
	}
}
