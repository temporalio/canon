package codereview

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// sourceReview is the document the rules come from.
const sourceReview = "Go Code Review Comments"

// entry pairs a rule with the code that checks it.
type entry struct {
	info rule.Info
	// how explains exactly what the analyzer flags.
	how string
	run func(pass *analysis.Pass)
	// configure, in place of run, binds the rule's settings to the
	// analyzer's flags and sets its Run.
	configure func(analyzer *analysis.Analyzer)
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), ruleInfos()))
}

// ruleInfos describes the package's rules.
func ruleInfos() []rule.Info {
	all := table()
	infos := make([]rule.Info, 0, len(all))
	for _, e := range all {
		infos = append(infos, e.info)
	}
	return infos
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	entries := table()
	analyzers := make([]*analysis.Analyzer, 0, len(entries))
	for _, entry := range entries {
		analyzer := &analysis.Analyzer{
			Name: rule.AnalyzerName(entry.info.ID),
			Doc:  syntax.AnalyzerDoc(entry.info, entry.how),
		}
		if entry.configure != nil {
			entry.configure(analyzer)
		} else {
			analyzer.Run = syntax.Reporting(entry.run)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}
