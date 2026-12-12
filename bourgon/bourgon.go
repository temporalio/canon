package bourgon

import (
	"fmt"
	"github.com/temporalio/lintx/internal/mirrors"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

const source = "Peter Bourgon"

// The rule IDs.
const (
	idGoroutineWaited  = "goroutine-waited"
	idActionableLogs   = "actionable-logs"
	idNoTestFrameworks = "no-test-frameworks"
	idSmallInterfaces  = "small-consumer-interfaces"
	defaultMaxMethods  = 5
)

// interfaceSettings configures the small-interface rule.
type interfaceSettings struct {
	// MaxMethods is the most methods an interface may have.
	MaxMethods int `json:"maxMethods"`
}

type entry struct {
	info   rule.Info
	detail string
	check  func(pass *analysis.Pass)
	// configure, in place of check, binds the rule's settings to the
	// analyzer's flags and sets its Run.
	configure func(analyzer *analysis.Analyzer)
}

func rules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idGoroutineWaited, Source: source, Class: rule.Risk, Family: "concurrency", Summary: "every long-running goroutine has a stop mechanism and something waits for it to exit"},
			detail: "Flags go statements running a function literal or a function of the same package whose body has a for " +
				"loop with no condition (a long-running goroutine) but never signals completion: no Done() call, no close, no " +
				"channel send and no decrement of a sync/atomic counter or sync.WaitGroup (Add with a negative constant). " +
				"Not flagged either: a goroutine stopped by a handshake, a select case that receives from a channel and does nothing but return, " +
				"where the channel is made only unbuffered and the package sends on it: that send completes only when the goroutine takes the value " +
				"and returns, so the stopper waits for the exit. Closing the channel, or a buffered one, waits for nothing and does not count.",
			check: checkGoroutineWaited,
		},
		{
			info: rule.Info{ID: idActionableLogs, Source: source, Class: rule.Style, Family: "logging", Summary: "log only actionable information"},
			detail: "Flags log calls whose constant message is a progress marker: one starting with entering, exiting, " +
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
			check: checkActionableLogs,
		},
		{
			info:   rule.Info{ID: idNoTestFrameworks, Source: source, Class: rule.Style, Family: "testing", Summary: "don't use testing frameworks or DSLs; use the standard testing package"},
			detail: "Flags imports of ginkgo, gomega, goconvey, gopkg.in/check.v1 and goblin.",
			check:  checkTestFrameworks,
		},
		{
			info: rule.Info{ID: idSmallInterfaces, Source: source, Class: rule.Design, Family: "api", Summary: "interfaces are small and owned by the consumer"},
			detail: fmt.Sprintf("Flags interface types with more than maxMethods members (setting maxMethods, default %d), "+
				"counting the methods an interface declares and each interface it embeds as one: composing small interfaces is "+
				"the idiom, and an embedded interface that is too big is reported where it is declared. "+
				"Also flags exported interfaces that a type declared at package level in a hand-written, non-test file of the "+
				"same package implements (a generated mock does not count) but that no function parameter, struct field or "+
				"result of an interface method in the package uses: "+
				"an interface returned by a method of another interface is part of that interface's contract. A variadic parameter uses its element type. "+
				"An interface with an unexported method is not flagged as declared next to its implementation: only its own package can implement it, "+
				"so no consumer could declare it (the option type of the functional options pattern is one).", defaultMaxMethods),
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, interfaceSettings{MaxMethods: defaultMaxMethods}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, interfaces interfaceSettings) {
					checkInterfaces(pass, interfaces.MaxMethods)
				})
			},
		},
	}
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), ruleInfos()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	all := rules()
	analyzers := make([]*analysis.Analyzer, 0, len(all))
	for _, r := range all {
		analyzer := &analysis.Analyzer{
			Name: rule.AnalyzerName(r.info.ID),
			Doc:  syntax.AnalyzerDoc(r.info, r.detail),
		}
		if r.configure != nil {
			r.configure(analyzer)
		} else {
			analyzer.Run = syntax.Reporting(r.check)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}

func ruleInfos() []rule.Info {
	all := rules()
	infos := make([]rule.Info, 0, len(all))
	for _, entry := range all {
		infos = append(infos, entry.info)
	}
	return infos
}
