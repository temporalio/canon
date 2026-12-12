package naming

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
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
		{
			Info:    rule.Info{ID: idConsistentNames, Source: source, Class: rule.Style, Family: "naming", Summary: "don't change a variable's name between functions for the same concept"},
			Details: consistentNamesDetail,
			Check:   checkConsistentNames,
		},
		{
			Info: rule.Info{ID: genericNameID, Source: googleStyle + "; Dave Cheney; Bill Kennedy, Ardan Labs (Ultimate Go, Service)", Class: rule.Style, Family: "naming", Summary: "a package is named for what it provides, never with a generic word"}.Mirroring(rule.Check(rule.Revive, "package-naming")),
			Details: "Flags a package whose name is in the configured list (setting \"names\"), unless its path " +
				"relative to the module matches a glob in the setting \"exemptPaths\". External test packages " +
				"are not checked separately. The default list is the Google Go Style Guide's (util, utils, common, " +
				"helper, helpers, misc, base, types, interfaces and models), which holds " +
				"Cheney's (util, common, base and helpers) and Kennedy's kitchen-sink names (models, types, " +
				"common and util) too, so this one rule implements all three. A malformed glob in exemptPaths " +
				"fails the analyzer with an error naming the flag.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Validated(analyzer, defaultGeneric(), checkGenericSettings)
				analyzer.Run = setting.Run(settings, checkGenericName)
			},
		},
		{
			Info:    rule.Info{ID: idLongVarComment, Source: source, Class: rule.Style, Family: "naming", Summary: "a better name for a variable is hiding in its comment"},
			Details: longVarCommentDetail,
			Check:   checkLongVarComment,
		},
		{
			Info:    rule.Info{ID: "no-get-prefix", Source: googleStyle, Class: rule.Style, Family: "naming", Summary: "getters are named X, not GetX"},
			Details: getterDoc,
			Check:   checkGetPrefix,
		},
		{
			Info: rule.Info{ID: idTypeInName, Source: source, Class: rule.Style, Family: "naming", Summary: "don't name variables after their types"},
			Details: "Flags variables, parameters and fields whose name starts with map, slice, arr, list, ptr, chan, " +
				"str, int or bool followed by an upper-case letter, or ends with Map, Slice, List, Array, Arr, Ptr, " +
				"Pointer, Chan, Str, String, Int or Bool, when the variable's type is of that kind.",
			Check: checkTypeInName,
		},
	}
}
