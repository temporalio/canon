package hygiene

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// source is the attribution shared by every rule in the package.
const source = "general Go hygiene"

// The IDs of the package's rules.
const (
	gotoID            = "no-goto"
	markerCommentsID  = "marker-comments"
	repeatedStringsID = "repeated-strings"
	selectDoneID      = "select-done"
	goroutineSendID   = "goroutine-send"
	lockBlockingID    = "lock-blocking"
	lockOrderID       = "lock-order"
	blackBoxTestsID   = "black-box-tests"
	testPortsID       = "test-ports"
	testPathsID       = "test-paths"
	benchmarkLoopID   = "benchmark-loop"
)

// rules describes the package's rules.
func rules() []rule.Info {
	// Mirrors are the checks of other linters a rule reimplements, whose
	// suppression comments suppress it too.
	return []rule.Info{
		{ID: gotoID, Source: source, Class: rule.Style, Family: "idioms", Summary: "no goto"},
		rule.Info{ID: markerCommentsID, Source: source, Class: rule.Style, Family: "docs", Summary: "no XXX, HACK or BUG markers in comments"}.Mirroring(rule.Whole("godox")),
		rule.Info{ID: repeatedStringsID, Source: source, Class: rule.Style, Family: "idioms", Summary: "no string literal repeated three or more times in a package"}.Mirroring(rule.Whole("goconst")),
		{ID: selectDoneID, Source: source, Class: rule.Risk, Family: "concurrency", Summary: "every blocking select also waits on ctx.Done()"},
		{ID: goroutineSendID, Source: source, Class: rule.Risk, Family: "concurrency", Summary: "goroutines send on buffered channels or select on ctx.Done()"},
		{ID: lockBlockingID, Source: source, Class: rule.Risk, Family: "concurrency", Summary: "no lock held across a blocking call"},
		{ID: lockOrderID, Source: source, Class: rule.Risk, Family: "concurrency", Summary: "functions taking several locks document the lock order"},
		rule.Info{ID: blackBoxTestsID, Source: source, Class: rule.Design, Family: "testing", Summary: "black-box tests use an external _test package"}.Mirroring(rule.Whole("testpackage")),
		{ID: testPortsID, Source: source, Class: rule.Risk, Family: "testing", Summary: "no hardcoded ports in tests"},
		rule.Info{ID: testPathsID, Source: source, Class: rule.Risk, Family: "testing", Summary: "no hardcoded or hand-made temporary paths in tests"}.Mirroring(rule.Whole("usetesting")),
		{ID: benchmarkLoopID, Source: source, Class: rule.Bug, Family: "testing", Summary: "benchmarks use b.Loop() or reset the timer correctly"},
	}
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), rules()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		gotoStatements(),
		markerComments(),
		repeatedStrings(),
		selectDone(),
		goroutineSend(),
		lockBlocking(),
		lockOrder(),
		blackBoxTests(),
		testPorts(),
		testPaths(),
		benchmarkLoop(),
	}
}

// info returns the catalog entry for a rule of this package.
func info(ruleID string) rule.Info {
	byID := map[string]rule.Info{}
	for _, entry := range rules() {
		byID[entry.ID] = entry
	}
	return byID[ruleID]
}

// newAnalyzer builds an analyzer for a rule of this package. The analyzer's
// documentation starts with the rule's summary.
func newAnalyzer(ruleID, details string, run func(*analysis.Pass) (any, error)) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(ruleID),
		Doc:  syntax.AnalyzerDoc(info(ruleID), details),
		Run:  run,
	}
}
