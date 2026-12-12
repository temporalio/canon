package time

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
)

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
