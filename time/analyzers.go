package time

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
		clockInjectedRule(),
		{
			Info:    rule.Info{ID: "duration-type", Source: googleStyle, Class: rule.Risk, Family: "time", Summary: "durations are time.Duration, never a bare number such as timeoutSecs"},
			Details: durationTypeDoc,
			Check:   checkDurationType,
		},
		{Info: rule.Info{ID: idHistoricalOffset, Class: rule.Bug, Family: "time", Source: sourceGuide, Summary: "convert a historical timestamp with the offset recorded at that time"}, Build: func() *analysis.Analyzer {
			return configured(historicalOffset, "offsets", "toPhysical", "toLogical", "historicalFields")
		}},
		{Info: rule.Info{ID: idShardAddTasks, Class: rule.Bug, Family: "time", Source: sourceGuide, Summary: "ShardContext.AddTasks needs an explicit logical-to-physical conversion"}, Build: func() *analysis.Analyzer {
			return configured(shardAddTasks, "logicalTypes", "physicalTypes", "toPhysical", "toLogical", "offsets", "addTasks", "tasksField", "immediateCategories", "convertedTasks")
		}},
		{Info: rule.Info{ID: idSkippedOnce, Class: rule.Bug, Family: "time", Source: sourceGuide, Summary: "subtract AccumulatedSkippedDuration exactly once per value"}, Build: func() *analysis.Analyzer { return configured(skippedOnce, "offsets", "toPhysical", "toLogical") }},
		{Info: rule.Info{ID: idTimeDomains, Class: rule.Bug, Family: "time", Source: sourceGuide, Summary: "no arithmetic or comparison between logical and physical timestamps"}, Build: func() *analysis.Analyzer {
			return configured(timeDomains, "logicalTypes", "physicalTypes", "toPhysical", "toLogical")
		}},
	}
}
