package layering

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.BuildAnalyzers(definitions())
}

// catalog describes the package's rules.
func catalog() []rule.Info {
	return syntax.RuleInfos(definitions())
}

func definitions() []syntax.Definition {
	return []syntax.Definition{
		{Info: dircyclesInfo, Build: newDirCycles},
		{Info: rule.Info{ID: foundationLoggingID, Class: rule.Design, Family: "layering", Source: kennedySource, Summary: "foundation packages do not log"}, Build: newFoundationLogging},
		syntax.Configured(func() syntax.ConfiguredRule {
			boundary := &apiBoundarySettings{}
			return syntax.ConfiguredRule{
				Info: rule.Info{ID: "import-boundary", Source: conventionSource, Class: rule.Design, Family: "layering", Summary: "packages inside an API boundary import nothing else of the tree around it"},
				Details: "In packages under the inner setting, a module-relative directory, flags an import of a package " +
					"under the outer setting, another module-relative directory, but outside inner: an API's packages " +
					"stay importable without the implementation around them. Both are directory prefixes, and the rule " +
					"checks nothing until both are set.",
				Options: boundary,
				Check:   func(pass *analysis.Pass) { checkAPIBoundary(pass, *boundary) },
			}
		}),
		{Info: rule.Info{ID: layerDirectionID, Class: rule.Design, Family: "layering", Source: kennedySource, Summary: "imports go down the layers api, app, business, foundation, never up"}, Build: newLayerDirection},
		{
			Info: rule.Info{ID: "no-component-cycles", Source: conventionSource, Class: rule.Design, Family: "layering", Summary: "no import cycles between components; shared types go in the root types.go"},
			Details: "Flags a package whose last path element is server importing another package whose last path " +
				"element is server: implementations depend on each other's root types, never on each other.",
			Check: checkServerImports,
		},
		{Info: rule.Info{ID: domainTypesID, Class: rule.Design, Family: "layering", Source: source, Summary: "the root domain package's declarations expose no types from outside the standard library"}, Build: func() *analysis.Analyzer { return rootAnalyzer(newDomainTypes) }},
		{Info: rule.Info{ID: sameLayerID, Class: rule.Design, Family: "layering", Source: kennedySource, Summary: "packages in the same layer do not import each other"}, Build: newSameLayer},
		{Info: rule.Info{ID: rootStdlibID, Class: rule.Design, Family: "layering", Source: source, Summary: "the root domain package imports only the standard library"}, Build: func() *analysis.Analyzer { return rootAnalyzer(newRootStdlib) }},
		syntax.Configured(func() syntax.ConfiguredRule {
			forbidden := &typesImportSettings{Forbidden: []string{serverDir, clientDir}}
			return syntax.ConfiguredRule{
				Info: rule.Info{ID: "types-minimal-imports", Source: conventionSource, Class: rule.Design, Family: "layering", Summary: "types.go imports no implementation packages"},
				Details: "Flags an import in a file named types.go whose path has an element in the forbidden setting " +
					"(by default server and client), after the path elements it shares with the importing package: a " +
					"shared ancestor such as the module path go.temporal.io/server marks no implementation package.",
				Options: forbidden,
				Check:   func(pass *analysis.Pass) { checkTypesImports(pass, forbidden) },
			}
		}),
	}
}
