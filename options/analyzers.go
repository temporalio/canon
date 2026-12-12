package options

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
		syntax.Configured(ensureDefaultsFirstRule),
		syntax.Configured(optionsEnsureDefaultsRule),
		syntax.Configured(optionsFieldDocRule),
		syntax.Configured(optionsFileRule),
		syntax.Configured(optionsPointerTristateRule),
		syntax.Configured(optionsStructNameRule),
		syntax.Configured(requiredParamsPositionalRule),
	}
}
