package syntax

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
)

// docSeparator separates a rule's summary from the rest of its analyzer's
// documentation.
const docSeparator = "\n\n"

// Reporting adapts a check that only reports diagnostics to the run
// function an analyzer needs, which also returns a result and an error.
func Reporting[P any](check func(P)) func(P) (any, error) {
	return func(pass P) (any, error) {
		check(pass)
		return nil, nil
	}
}

// AnalyzerDoc returns the documentation of the analyzer that implements a
// rule: the rule's summary, a blank line, the details, a blank line, and
// the rule's class and [citation].
func AnalyzerDoc(info rule.Info, details string) string {
	return info.Summary + docSeparator + details + docSeparator + citation(info)
}

// citation gives the class and source of the rule the analyzer implements.
func citation(info rule.Info) string {
	return "Class: " + string(info.Class) + ".\nSource: " + info.Source + "."
}

// Cite returns doc, the documentation of the analyzer that implements the
// rule of the catalog identified by id, ending with the rule's class and [citation].
// The documentation of an analyzer that implements no rule of the catalog is
// left as it is.
func Cite(doc string, catalog []rule.Info, id string) string {
	for _, entry := range catalog {
		if entry.ID == id {
			return doc + docSeparator + citation(entry)
		}
	}
	return doc
}

// WithFiles makes each analyzer skip a package that has no Go files to
// check, as when the build excludes them all, and returns the analyzers.
// The rules are written for packages with files.
func WithFiles(analyzers []*analysis.Analyzer) []*analysis.Analyzer {
	for _, analyzer := range analyzers {
		run := analyzer.Run
		analyzer.Run = func(pass *analysis.Pass) (any, error) {
			if len(pass.Files) == 0 {
				return nil, nil
			}
			return run(pass)
		}
	}
	return analyzers
}

// ModulePath returns the path of the module of the pass's package, or ""
// when the driver gives no module, as outside module mode.
func ModulePath(pass *analysis.Pass) string {
	if pass.Module == nil {
		return ""
	}
	return pass.Module.Path
}

// RuleInfo returns the catalog entry for id.
func RuleInfo(catalog []rule.Info, id string) rule.Info {
	for _, entry := range catalog {
		if entry.ID == id {
			return entry
		}
	}
	panic("missing rule metadata for " + id)
}

// NewAnalyzer builds an analyzer whose documentation starts with the rule's summary.
func NewAnalyzer(info rule.Info, details string, run func(*analysis.Pass) (any, error)) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(info.ID),
		Doc:  AnalyzerDoc(info, details),
		Run:  run,
	}
}

// SourceAnalyzer builds an analyzer for a rule that inspects each non-generated file.
func SourceAnalyzer(info rule.Info, doc string, check func(*analysis.Pass, *ast.File)) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(info.ID),
		Doc:  doc + docSeparator + citation(info),
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if !IsGenerated(file) {
					check(pass, file)
				}
			}
			return nil, nil
		},
	}
}
