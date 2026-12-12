package testing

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
		advanceMockClockRule(),
		{Info: rule.Info{ID: benchmarkLoopID, Source: hygieneSource, Class: rule.Bug, Family: "testing", Summary: "benchmarks use b.Loop() or reset the timer correctly"}, Build: benchmarkLoop},
		{Info: rule.Info{ID: blackBoxTestsID, Source: hygieneSource, Class: rule.Design, Family: "testing", Summary: "black-box tests use an external _test package"}.Mirroring(rule.Whole("testpackage")), Build: blackBoxTests},
		{Info: rule.Info{ID: idDockerTestsTagged, Class: rule.Design, Family: "testing", Source: sourceGuide, Summary: "a test that needs Docker carries the integration build tag"}, Build: dockerTestsTagged, IncludeEmptyPackages: true},
		duplicatedHelpersRule(),
		optOutCommentRule(),
		failpointHandleRule(),
		failpointKeyRule(),
		failpointWaitContextRule(),
		failpointsOverInterfacesRule(),
		{
			Info: rule.Info{ID: idGotBeforeWant, Source: sourceReview, Class: rule.Style, Family: "testing", Summary: "in a failure message, got comes before want"},
			Details: "In _test.go files, flags constant strings passed to testing Error, Errorf, Fatal and Fatalf in which " +
				"\"want\" appears before \"got\". Parenthesized diff legends such as \"(-want +got)\", two words that are " +
				"each a sign followed by got or want, describe a diff's direction and are ignored.",
			Check: checkGotBeforeWant,
		},
		{
			Info:    rule.Info{ID: idNoTestFrameworks, Source: bourgonSource, Class: rule.Style, Family: "testing", Summary: "don't use testing frameworks or DSLs; use the standard testing package"},
			Details: "Flags imports of ginkgo, gomega, goconvey, gopkg.in/check.v1 and goblin.",
			Check:   checkTestFrameworks,
		},
		requireInSetupRule(),
		{Info: specificerrorInfo, IncludeEmptyPackages: true, Build: func() *analysis.Analyzer {
			return &analysis.Analyzer{Name: specificerrorInfo.ID, Doc: syntax.Cite(specificerrorInfo.Summary, catalog(), specificerrorInfo.ID), Run: runSpecificError}
		}},
		{
			Info:    rule.Info{ID: "test-compare-cmp", Source: googleStyle, Class: rule.Style, Family: "testing", Summary: "compare structs with cmp.Diff and protos with protocmp, not hand-written field checks"},
			Details: testCompareCmpDoc,
			Check:   checkCompareCmp,
		},
		{
			Info: rule.Info{ID: idFailureMessage, Source: sourceReview, Class: rule.Style, Family: "testing", Summary: "test failures say what was wrong"},
			Details: "In _test.go files, flags testing Error, Errorf, Fatal and Fatalf calls with no arguments, or with a " +
				"single constant message that has no format verb, since such a message cannot show the values involved. " +
				"A constant message that already states the values, with \" = \" followed later by \"want\" as in " +
				"\"F(x) = false, want true\", is accepted. A call that is a statement of a select case receiving no value " +
				"(a receive whose value is discarded, such as a timeout, a send, or the default case) is not checked: it reports " +
				"that something did or did not happen in time, and there is no got or want to show. Nor is a call that is a " +
				"statement of an if block whose condition holds no value to show: calls returning bool whose arguments are " +
				"all constants or functions, such as hb.HasBufferEvents(), HasEvent(98) or HasAny(isStarted), those compared " +
				"with true or false, any operand compared with nil, and a variable or field compared using == with a constant " +
				"other than true or false (a bool variable compared with those is judged as the variable alone, an outcome whose inputs to show), " +
				"as in dir == \"\", and a len call compared with a constant so that the condition holds exactly when the length is 0 " +
				"(len(x) == 0, len(x) < 1, len(x) <= 0, either way round), whose empty value is all there is to show, " +
				"joined by !, && and ||. The message then states the got and want the condition implies: " +
				"a function has no value to print, and a variable equal to a constant has its value. Any other variable argument " +
				"is an input to show, a variable compared with != leaves its value unknown, and two values compared are a got and a want.",
			Check: checkFailureMessages,
		},
		testLoggerRule(),
		maxWaitRule(),
		{Info: rule.Info{ID: testPathsID, Source: hygieneSource, Class: rule.Risk, Family: "testing", Summary: "no hardcoded or hand-made temporary paths in tests"}.Mirroring(rule.Whole("usetesting")), Build: testPaths},
		{Info: rule.Info{ID: testPortsID, Source: hygieneSource, Class: rule.Risk, Family: "testing", Summary: "no hardcoded ports in tests"}, Build: testPorts},
		{
			Info:    rule.Info{ID: "test-table-driven", Source: googleStyle, Class: rule.Style, Family: "testing", Summary: "prefer table-driven tests for many inputs to the same logic"},
			Details: testTableDrivenDoc,
			Check:   checkTableDriven,
		},
		{
			Info: rule.Info{ID: testThroughRunID, Source: serviceSource, Class: rule.Design, Family: "testing", Summary: "tests drive the program through run() end to end"},
			Details: "In package main with a run function, flags run when the package has no test file in package main, " +
				"and flags the first test file when no test in package main calls run. Tests in an external package " +
				"main_test do not count: package main cannot be imported, so they cannot call run. Test files the build " +
				"excludes, such as integration tests behind a build tag, count when they are in package main and " +
				"mention run. The rule decides from the files of the package variant it analyzes, as golangci-lint " +
				"and go vet give them: the package together with its in-package tests when it has some, the package " +
				"alone when it has none. A driver that also analyzes the package alone when it has in-package tests " +
				"reports run as untested in that variant.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, syntax.RunSettings{Function: defaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured syntax.RunSettings) {
					checkTestThroughRun(pass, configured.Function)
				})
			},
		},
		assertionLibraryRule(),
		{
			Info: rule.Info{ID: "testify-proto-equal", Class: rule.Bug, Family: "testing", Source: "general Go correctness and hygiene", Summary: "do not compare protocol buffer messages with testify's Equal."},
			Details: "Flags calls to the Equal, NotEqual, EqualValues, NotEqualValues, Exactly and ObjectsAreEqual " +
				"functions and methods (and their f variants) of testify's assert, require and suite packages " +
				"that compare a protocol buffer message: one passed for their expected or actual parameter. A " +
				"message among the message and format arguments, as in s.Equal(want, m.GetState(), \"m: %v\", m), " +
				"is only printed and not flagged. Use protocmp with cmp.Diff.",
			Check: checkTestifyProtoEqual,
		},
	}
}
