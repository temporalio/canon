package logging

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
			Info: rule.Info{ID: idActionableLogs, Source: source, Class: rule.Style, Family: "logging", Summary: "log only actionable information"},
			Details: "Flags log calls whose constant message is a progress marker: one starting with entering, exiting, " +
				"entered, exited, enter, exit, here, start, starting, started, finish, finishing, finished, done, begin, " +
				"beginning, end, ending, called, calling or inside. " +
				"A message with a word that reports a failure (fail, failed, failing, failure, failures, error, errors), such as \"start failed, rolling back\", is not flagged: " +
				"serious errors are the actionable information Bourgon says humans should read. " +
				"Debug-level calls are not flagged: Bourgon exempts debug logging, \"useful during development and problem diagnosis\". " +
				"Command-line tools are not checked: packages that import a command-line framework (github.com/urfave/cli, its v2 and v3, github.com/spf13/cobra, github.com/alecthomas/kong), " +
				"call flag.Parse, or read the arguments in os.Args (os.Args[0], the program's name, is not one). " +
				"Bourgon's rule is that \"services should only log actionable information\", and a command-line tool's output is read by the operator who ran it. " +
				"For the same reason test files, and test suites and helpers (files that import testing or testify or declare " +
				"a function taking a test handle), are not checked: their log is the test's output, not a service's.",
			Check: checkActionableLogs,
		},
		{
			Info: rule.Info{ID: logKeyStyleID, Class: rule.Style, Family: "logging", Source: "general Go correctness and hygiene", Summary: "log keys use one naming style."}.Mirroring(rule.Whole("sloglint")),
			Details: "Classifies every constant key found by log-key-value as snake_case, camelCase, kebab-case, " +
				"any of them (one lowercase word) or none. Flags keys that fit no style, and keys of another style " +
				"than the configured one. Settings: {\"style\": \"auto\" | \"snake\" | \"camel\" | \"kebab\"}; " +
				"with auto, the default, the first key in the package that is not a single word sets the style.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, keyStyleSettings{Style: defaultKeyStyle()}, checkKeyStyleSettings)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, value keyStyleSettings) { checkLogKeyStyle(pass, value.Style) })
			},
		},
		{
			Info: rule.Info{ID: "log-key-value", Class: rule.Bug, Family: "logging", Source: "general Go correctness and hygiene", Summary: "structured log calls use key-value pairs with constant keys."}.Mirroring(rule.Whole("sloglint"), rule.Whole("loggercheck")),
			Details: "For log/slog's Debug, Info, Warn, Error, their Context variants, Log, With and Group (functions and " +
				"*slog.Logger methods) and zap's SugaredLogger Debugw, Infow, Warnw, Errorw, DPanicw, Panicw, Fatalw " +
				"and With, walks the arguments after the message: slog.Attr and zap.Field values stand alone, every " +
				"other argument is a key that must be a constant string followed by a value. Also flags non-constant " +
				"keys given to slog's and zap's attribute and field constructors. Calls that spread a slice with ... " +
				"are skipped. A key forwarded from elsewhere is not flagged, since it is checked where it is chosen: " +
				"a parameter of an enclosing function (a wrapper such as NewStringTag(key, value string)), the " +
				"Key field of a slog.Attr or zap.Field (an adapter between the two), and x.Key or x.Key() " +
				"followed by x.Value or x.Value() as its value (an adapter from another key-value type, such as " +
				"zap.Any(t.Key(), t.Value())).",
			Check: checkLogKeyValue,
		},
	}
}
