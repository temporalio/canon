package syntax

import (
	"reflect"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
)

// Definition describes one rule and how it is checked. A rule can report
// diagnostics with Check, set up its own Run with Configure, or supply an
// entire analyzer with Build.
type Definition struct {
	Info      rule.Info
	Details   string
	Check     func(*analysis.Pass)
	Configure func(*analysis.Analyzer)
	Build     func() *analysis.Analyzer

	// IncludeEmptyPackages lets the analyzer run when the build excludes
	// every Go file of a package.
	IncludeEmptyPackages bool
}

// Configuring sets configure, which binds the rule's settings to the
// analyzer's flags and sets its Run.
func (d Definition) Configuring(configure func(*analysis.Analyzer)) Definition {
	d.Configure = configure
	return d
}

func (d Definition) analyzer() *analysis.Analyzer {
	if d.Build != nil {
		return d.Build()
	}
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(d.Info.ID),
		Doc:  AnalyzerDoc(d.Info, d.Details),
	}
	if d.Configure != nil {
		d.Configure(analyzer)
	} else {
		analyzer.Run = Reporting(d.Check)
	}
	return analyzer
}

// BuildAnalyzers builds fresh analyzers for definitions in order.
func BuildAnalyzers(definitions []Definition) []*analysis.Analyzer {
	analyzers := make([]*analysis.Analyzer, len(definitions))
	for i, definition := range definitions {
		analyzers[i] = definition.analyzer()
	}
	mirrors.HonourAll(analyzers, RuleInfos(definitions))
	for i, definition := range definitions {
		if !definition.IncludeEmptyPackages {
			WithFiles(analyzers[i : i+1])
		}
	}
	return analyzers
}

// RuleInfos returns the metadata of definitions in order.
func RuleInfos(definitions []Definition) []rule.Info {
	infos := make([]rule.Info, len(definitions))
	for i, definition := range definitions {
		infos[i] = definition.Info
	}
	return infos
}

// CompiledRule makes a rule whose settings, read from the analyzer's flags
// over defaults, are turned into a check by prepare, which may reject them.
func CompiledRule[S any, C ~func(*analysis.Pass)](info rule.Info, details string, defaults S, prepare func(S) (C, error)) Definition {
	return Definition{
		Info:    info,
		Details: details,
		Configure: func(analyzer *analysis.Analyzer) {
			settings := setting.BindChecked(analyzer, defaults, prepare)
			analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, run C) { run(pass) })
		},
	}
}

// SimpleRule makes a rule whose settings cannot be rejected once read.
func SimpleRule[S any, C ~func(*analysis.Pass)](info rule.Info, details string, defaults S, prepare func(S) C) Definition {
	return CompiledRule(info, details, defaults, func(configured S) (C, error) {
		return prepare(configured), nil
	})
}

// ConfiguredRule is one rule implemented by an analyzer, with options its
// check can close over.
type ConfiguredRule struct {
	Info rule.Info
	// Details explains exactly what the analyzer flags.
	Details string
	// Options points at the rule's settings, holding their defaults, or is
	// nil for a rule without settings.
	Options any
	// Flags, when set, are the JSON names of the only settings the rule
	// reads. The others get no flag.
	Flags []string
	// Validate, when set, checks the decoded settings.
	Validate func() error
	// Check reports the rule's diagnostics for one package.
	Check func(*analysis.Pass)
}

// Configured makes a definition whose analyzer reads its settings from
// flags when it first runs, into a fresh copy of the rule, and validates
// them there. Each call to makeRule must supply fresh options.
func Configured(makeRule func() ConfiguredRule) Definition {
	entry := makeRule()
	definition := Definition{Info: entry.Info, Details: entry.Details, Check: entry.Check}
	if entry.Options == nil {
		return definition
	}
	defaults := reflect.ValueOf(entry.Options).Elem().Interface()
	return definition.Configuring(func(analyzer *analysis.Analyzer) {
		settings := setting.BindChecked(analyzer, defaults, func(value any) (func(*analysis.Pass), error) {
			entry := makeRule()
			reflect.ValueOf(entry.Options).Elem().Set(reflect.ValueOf(value))
			if entry.Validate != nil {
				if err := entry.Validate(); err != nil {
					return nil, err
				}
			}
			return entry.Check, nil
		}, entry.Flags...)
		analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, check func(*analysis.Pass)) { check(pass) })
	})
}
