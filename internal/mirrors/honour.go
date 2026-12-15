package mirrors

import (
	"go/ast"
	"go/token"
	"slices"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
)

// honour makes the analyzer of the rule drop each finding that a
// suppression comment written for a check the rule mirrors covers, and
// prefixes its remaining findings with the rule class, and returns the analyzer.
func honour(analyzer *analysis.Analyzer, entry rule.Info) *analysis.Analyzer {
	if len(entry.Mirrors) == 0 && entry.Class == "" {
		return analyzer
	}
	catalog := []rule.Info{entry}
	run := analyzer.Run
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		report := pass.Report
		var directives func(token.Pos) []suppression
		if len(entry.Mirrors) > 0 {
			directives = fileDirectives(pass, catalog)
		}
		prefix := "[canon/" + string(entry.Class) + "] "
		pass.Report = func(diagnostic analysis.Diagnostic) {
			if directives != nil {
				position := positionIn(pass.Fset)(diagnostic.Pos)
				finding := flagged{RuleID: entry.ID, Pos: position}
				if suppressed(finding, directives(diagnostic.Pos)) {
					return
				}
			}
			if entry.Class != "" {
				diagnostic.Message = prefix + diagnostic.Message
			}
			report(diagnostic)
		}
		defer func() { pass.Report = report }()
		return run(pass)
	}
	return analyzer
}

// fileDirectives returns a function giving the borrowed directives of the
// pass's file that holds a position, worked out once per file.
func fileDirectives(pass *analysis.Pass, catalog []rule.Info) func(token.Pos) []suppression {
	var mu sync.Mutex
	byFile := map[*ast.File][]suppression{}
	return func(pos token.Pos) []suppression {
		for _, file := range pass.Files {
			if file.FileStart > pos || pos > file.FileEnd {
				continue
			}
			mu.Lock()
			defer mu.Unlock()
			directives, ok := byFile[file]
			if !ok {
				directives = borrowedDirectives(pass.Fset, file, catalog, positionIn(pass.Fset))
				byFile[file] = directives
			}
			return directives
		}
		return nil
	}
}

// positionIn converts a position in fset into a location.
func positionIn(fset *token.FileSet) func(token.Pos) location {
	return func(pos token.Pos) location {
		position := fset.Position(pos)
		return location{File: position.Filename, Line: position.Line, Column: position.Column}
	}
}

// HonourAll applies [honour] to each analyzer of a rule package, given the
// package's rules, and returns the analyzers. An analyzer is matched to the
// rule it is named after. A rule that mirrors a check but has no analyzer is
// a mistake in the package, and HonourAll panics.
func HonourAll(analyzers []*analysis.Analyzer, rules []rule.Info) []*analysis.Analyzer {
	for _, entry := range rules {
		index := slices.IndexFunc(analyzers, func(analyzer *analysis.Analyzer) bool {
			return analyzer.Name == rule.AnalyzerName(entry.ID)
		})
		switch {
		case index >= 0:
			honour(analyzers[index], entry)
		case len(entry.Mirrors) > 0:
			panic("mirrors: rule " + entry.ID + " mirrors other linters' checks but has no analyzer")
		}
	}
	return analyzers
}
