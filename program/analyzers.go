package program

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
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
		{
			Info:    rule.Info{ID: mainCallsRunID, Source: serviceSource, Class: rule.Design, Family: "program", Summary: "main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error"},
			Details: mainCallsRunDoc,
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, syntax.RunSettings{Function: defaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured syntax.RunSettings) { checkMainCallsRun(pass, configured.Function) })
			},
		},
		{
			Info: rule.Info{ID: noOSGlobalsID, Source: serviceSource, Class: rule.Design, Family: "program", Summary: "outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values"},
			Details: "Flags every reference to os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr " +
				"except inside func main of package main and, in _test.go files, inside the functions go test calls: " +
				"TestMain and Test, Benchmark, Fuzz and Example functions. go test owns main, so those are the test's entry points. " +
				"Helpers they call, and methods, are still flagged.",
			Check: checkNoOSGlobals,
		},
		{Info: rule.Info{ID: onlyMainExitsID, Class: rule.Risk, Family: "program", Source: source, Summary: "only func main shuts the program down"}.Mirroring(rule.Check(rule.Revive, "deep-exit")), Build: newOnlyMainExits},
		{
			Info: rule.Info{ID: notifyContextID, Source: serviceSource, Class: rule.Risk, Family: "program", Summary: "handle termination with signal.NotifyContext in run"},
			Details: "In package main, checks signal.Notify in main, run, and package-local helpers reached by statically resolved calls. " +
				"It accepts manual cancellation when a goroutine receives on the registered channel and cancels a derived " +
				"context that the program waits on or passes as a context argument. When run is defined, main must pass the context to run or wait on it. " +
				"This proof follows straight-line setup and returns from package-local helpers. " +
				"Flags func main when neither main nor run calls signal.NotifyContext and the program lacks equivalent cancellation. " +
				"Calling signal.NotifyContext in main is accepted because main does nothing " +
				"but pass the resulting context to run. func main is not flagged when the package's production files " +
				"have no value of type context.Context and no call that listens or serves (net.Listen, net.ListenPacket, " +
				"and the ListenAndServe, ListenAndServeTLS, Serve and ServeTLS functions and methods of net/http): such a " +
				"program, like a code generator that runs to completion, has nothing for termination to cancel.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, syntax.RunSettings{Function: defaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured syntax.RunSettings) {
					checkNotifyContext(pass, configured.Function)
				})
			},
		},
	}
}
