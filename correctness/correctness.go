package correctness

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// source names where every rule in this package comes from.
const source = "general Go correctness and hygiene"

// spec describes one rule and how it is checked: by check, or, for a rule
// with settings, by the Run that configure gives the analyzer.
type spec struct {
	info      rule.Info
	detail    string
	check     func(pass *analysis.Pass)
	configure func(analyzer *analysis.Analyzer)
}

func newSpec(id string, class rule.Class, family, summary, detail string) spec {
	return spec{
		info:   rule.Info{ID: id, Class: class, Family: family, Source: source, Summary: summary},
		detail: detail,
	}
}

// mirroring records the checks of other linters the rule reimplements,
// whose suppression comments suppress it too.
func (s spec) mirroring(mirrors ...rule.Mirror) spec {
	s.info = s.info.Mirroring(mirrors...)
	return s
}

func (s spec) checking(check func(pass *analysis.Pass)) spec {
	s.check = check
	return s
}

// configuring sets configure, which binds the rule's settings to the
// analyzer's flags and sets its Run.
func (s spec) configuring(configure func(analyzer *analysis.Analyzer)) spec {
	s.configure = configure
	return s
}

func (s spec) analyzer() *analysis.Analyzer {
	info := s.info
	info.Summary += "."
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(info.ID),
		Doc:  syntax.AnalyzerDoc(info, s.detail),
	}
	if s.configure != nil {
		s.configure(analyzer)
	} else {
		analyzer.Run = syntax.Reporting(s.check)
	}
	return analyzer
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
	all := specs()
	infos := make([]rule.Info, 0, len(all))
	for _, s := range all {
		infos = append(infos, s.info)
	}
	return infos
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	all := specs()
	analyzers := make([]*analysis.Analyzer, 0, len(all))
	for _, s := range all {
		analyzers = append(analyzers, s.analyzer())
	}
	return analyzers
}

func specs() []spec {
	var all []spec
	all = append(all, controlSpecs()...)
	all = append(all, errorSpecs()...)
	all = append(all, numericSpecs()...)
	all = append(all, encodingSpecs()...)
	return append(all, logSpecs()...)
}
