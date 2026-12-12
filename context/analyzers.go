package context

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
			Info:    rule.Info{ID: idContextInStruct, Source: sourceReview, Class: rule.Design, Family: "context", Summary: "don't store a context.Context in a struct field"}.Mirroring(rule.Whole("containedctx")),
			Details: contextInStructHow,
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, defaultContextSettings(), nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, s contextSettings) { s.check(pass) })
			},
		},
		{
			Info: rule.Info{ID: idContextKey, Source: sourceReview, Class: rule.Risk, Family: "context", Summary: "context keys are unexported, non-built-in types"}.
				Mirroring(rule.Check(rule.Revive, "context-keys-type"), rule.Whole("golint"), rule.Check(rule.Staticcheck, "SA1029")),
			Details: "Flags context.WithValue calls whose key is not of an unexported named type (or a pointer to one): " +
				"built-in types, exported types and unnamed types are flagged. A key of interface or type parameter type " +
				"is not flagged, since its dynamic type is chosen where the key is defined, not where it is passed on; " +
				"conversions to an interface, as in any(\"k\"), are looked through.",
			Check: checkContextKeys,
		},
		{
			Info: rule.Info{ID: idCustomContext, Source: sourceReview, Class: rule.Design, Family: "context", Summary: "don't use custom context types, or interfaces other than context.Context, in function signatures"},
			Details: "Flags non-generic named types, including interfaces, that implement context.Context and either are exported " +
				"or are (or are pointed to by) the type of a parameter or result of a function signature in the package. An " +
				"unexported implementation that callers only ever see as a context.Context, as the standard library's own " +
				"context types are, is not flagged.",
			Check: checkCustomContext,
		},
		{
			Info: rule.Info{ID: dbContextID, Source: letsGo, Class: rule.Risk, Family: "context", Summary: "database calls use the *Context variants with a deadline"}.Mirroring(rule.Whole("noctx")),
			Details: allScope + "Flags calls to database/sql methods that have a variant with a Context suffix, " +
				"and calls to a Context variant whose context argument is context.Background() or " +
				"context.TODO(). Whether another context has a deadline cannot be checked.",
			Check: checkDBContext,
		},
		syntax.Configured(lifecycleConstructorCtxRule),
		syntax.Configured(func() syntax.ConfiguredRule {
			iterPebble := defaultPebble()
			return syntax.ConfiguredRule{
				Info:    rule.Info{ID: "pebble-iter-context", Source: conventionSource, Class: rule.Risk, Family: "context", Summary: "Pebble iteration uses NewIterWithContext"},
				Details: "Flags calls to Pebble's NewIter. Settings: packages, Pebble's import paths.",
				Options: iterPebble,
				Check:   func(pass *analysis.Pass) { checkPebbleIter(pass, iterPebble) },
			}
		}),
		syntax.Configured(func() syntax.ConfiguredRule {
			wrapperPebble := defaultPebble()
			return syntax.ConfiguredRule{
				Info: rule.Info{ID: "pebble-no-context-wrapper", Source: conventionSource, Class: rule.Design, Family: "context", Summary: "wrappers around Pebble get, set and delete take no context"},
				Details: "Flags a context.Context parameter of a function that calls Pebble's Get, Set, Delete, " +
					"SingleDelete, DeleteRange or Merge and uses the context nowhere. Settings: packages.",
				Options: wrapperPebble,
				Check:   func(pass *analysis.Pass) { checkPebbleWrapper(pass, wrapperPebble) },
			}
		}),
	}
}
