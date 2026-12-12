package security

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
		{Info: rule.Info{ID: constantTimeID, Class: rule.Bug, Family: "security", Source: source, Summary: "compare secrets in constant time"}, Build: newConstantTime},
		{Info: rule.Info{ID: seededRandID, Class: rule.Bug, Family: "security", Source: source, Summary: "do not seed random generators by hand for security purposes"}, Build: newSeededRand},
		{Info: rule.Info{ID: homemadeCryptoID, Class: rule.Bug, Family: "security", Source: source, Summary: "no home-made or unapproved cryptography"}, Build: newHomemadeCrypto},
	}
}
