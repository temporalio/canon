package repoconventions

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// integrationTag is the build tag the build-tag rules are about.
const integrationTag = "integration"

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	// The build-tag rules also check the files of a package that the build
	// excludes, so they run on a package without compiled files when a
	// driver loads one; the others skip it. golangci-lint loads no such
	// package: go list drops a directory whose files the build excludes
	// all, and no rule sees those files.
	return mirrors.HonourAll([]*analysis.Analyzer{
		integrationTagged(),
		dockerTestsTagged(),
		syntax.WithFiles([]*analysis.Analyzer{signatureLayout()})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(timeDomains, "logicalTypes", "physicalTypes", "toPhysical", "toLogical")})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(shardAddTasks,
			"logicalTypes", "physicalTypes", "toPhysical", "toLogical", "offsets", "addTasks", "tasksField", "immediateCategories", "convertedTasks")})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(skippedOnce, "offsets", "toPhysical", "toLogical")})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(historicalOffset, "offsets", "toPhysical", "toLogical", "historicalFields")})[0],
	}, catalog())
}

// configured returns the analyzer build makes with the time-skipping rules'
// settings, which it reads from its flags when it first runs. Only the
// settings with the json names given, the ones the rule reads, get flags.
func configured(build func(timeSettings) *analysis.Analyzer, names ...string) *analysis.Analyzer {
	analyzer := build(defaultTime())
	settings := setting.BindOnly(analyzer, defaultTime(), build, names...)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		built, err := settings.Get()
		if err != nil {
			return nil, err
		}
		return built.Run(pass)
	}
	return analyzer
}
