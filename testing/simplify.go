package testing

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// wrap builds an analyzer for a rule of this package that delegates to an
// analyzer from golang.org/x/tools.
func wrap(ruleID, details string, inner *analysis.Analyzer) *analysis.Analyzer {
	analyzer := syntax.NewAnalyzer(syntax.RuleInfo(catalog(), ruleID), details, inner.Run)
	analyzer.Requires = inner.Requires
	analyzer.ResultType = inner.ResultType
	analyzer.FactTypes = inner.FactTypes
	return analyzer
}
