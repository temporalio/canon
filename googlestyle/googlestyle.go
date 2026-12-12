package googlestyle

import (
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// The sources the rules come from.
const (
	googleStyle = "Google Go Style Guide"
	effectiveGo = "Effective Go"
)

// entry is one rule: its catalog information, the details of what its analyzer
// flags, and the check itself.
type entry struct {
	info  rule.Info
	doc   string
	check func(pass *analysis.Pass)
	// configure, set instead of check for a rule with settings, binds the
	// settings to the analyzer's flags and sets its Run.
	configure func(analyzer *analysis.Analyzer)
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	all := rules()
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(all), ruleInfos(all)))
}

// ruleInfos describes the rules.
func ruleInfos(all []entry) []rule.Info {
	infos := make([]rule.Info, 0, len(all))
	for _, r := range all {
		infos = append(infos, r.info)
	}
	return infos
}

// buildAnalyzers builds the analyzers of the rules.
func buildAnalyzers(all []entry) []*analysis.Analyzer {
	analyzers := make([]*analysis.Analyzer, 0, len(all))
	for _, r := range all {
		analyzer := &analysis.Analyzer{
			Name: rule.AnalyzerName(r.info.ID),
			Doc:  syntax.AnalyzerDoc(r.info, r.doc),
		}
		if r.configure != nil {
			r.configure(analyzer)
		} else {
			analyzer.Run = syntax.Reporting(r.check)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}

// rules lists every rule in the package.
func rules() []entry {
	return slices.Concat(
		packageNameRules(),
		identifierNameRules(),
		constructorRules(),
		testRules(),
		errorRules(),
		initializationRules(),
		languageRules(),
	)
}
