package style

import (
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/apisyntax"
	"github.com/temporalio/canon/internal/errorsyntax"
	"github.com/temporalio/canon/internal/httpsyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syncsyntax"
	"github.com/temporalio/canon/internal/syntax"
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
			Info:    rule.Info{ID: "channel-direction", Family: "channel", Source: syncsyntax.GoogleStyle, Class: rule.Style, Summary: "channel parameters are directional when the function only sends or only receives"},
			Details: channelDirectionDoc,
			Check:   checkChannelDirection,
		},
		{
			Info:    rule.Info{ID: "comment-consider-format", Family: "comment", Source: conventionSource, Class: rule.Style, Summary: "a CONSIDER reads CONSIDER(<name>): <description>"},
			Details: considerFormatDetail,
			Check:   forCommentLines(checkConsider),
		},
		{Info: rule.Info{ID: markerCommentsID, Family: "comment", Source: docsHygieneSource, Class: rule.Style, Summary: "no XXX, HACK or BUG markers in comments"}.Mirroring(rule.Whole("godox")), Build: markerComments},
		{
			Info:    rule.Info{ID: idApologyComments, Family: "comment", Source: docsCheneySource, Class: rule.Style, Summary: "don't comment bad code; rewrite it"},
			Details: apologyCommentsDetail,
			Check:   checkApologyComments,
		},
		syntax.Configured(func() syntax.ConfiguredRule {
			tickets := &ticketSettings{Pattern: `https://\S+`}
			return syntax.ConfiguredRule{
				Info:     rule.Info{ID: "comment-todo-format", Family: "comment", Source: conventionSource, Class: rule.Style, Summary: "a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it"},
				Details:  todoFormatDetail,
				Options:  tickets,
				Validate: tickets.compile,
				Check:    tickets.check,
			}
		}),
		{
			Info:    rule.Info{ID: idCommentWhy, Family: "comment", Source: docsCheneySource, Class: rule.Style, Summary: "comments explain why, not what"},
			Details: commentWhyDetail,
			Check:   checkCommentWhy,
		},
		{
			Info:    rule.Info{ID: "constructor-name", Family: "constructor", Source: apiEffectiveGo, Class: rule.Style, Summary: "a constructor of type T is named NewT, or New for the package's own type"},
			Details: constructorNameDoc,
			Check:   checkConstructorName,
		},
		{
			Info: rule.Info{ID: idDocSentence, Family: "doc", Source: docsSourceReview, Class: rule.Style, Summary: "doc comments are full sentences that begin with the name being documented"}.
				Mirroring(rule.Check(rule.Revive, "exported"), rule.Whole("golint")),
			Details: docSentenceHow,
			Check:   checkDocSentences,
		},
		docGoRule(),
		{
			Info:    rule.Info{ID: idIndentErrorFlow, Family: "error", Source: idiomsSourceReview, Class: rule.Style, Summary: "handle the error first and return; the normal path continues unindented"},
			Details: indentErrorFlowHow,
			Check:   checkIndentErrorFlow,
		},
		{
			Info: rule.Info{
				ID: idHandleOnce, Family: "error", Class: rule.Style, Source: errorsyntax.Source + "; Bill Kennedy, Ardan Labs (Ultimate Go, Service)",
				Summary: "handle an error once: either log it or return it, never both",
			},
			Details: handleOnceDetail + " " + errorBranchLogDetail,
			Check:   checkHandleOnce,
		},
		optOutCommentRule(),
		{
			Info:    rule.Info{ID: idWrapErrors, Family: "error", Source: errorsyntax.Source, Class: rule.Style, Summary: "wrap errors with context when returning them up a layer"}.Mirroring(rule.Whole("wrapcheck")),
			Details: wrapErrorsDetail(),
			Configure: func(analyzer *analysis.Analyzer) {
				wrap := setting.PlainFlags(analyzer, wrapSettings{IgnoreSigs: defaultIgnoreSigs()}, nil)
				analyzer.Run = setting.Run(wrap, func(pass *analysis.Pass, wrap wrapSettings) {
					checkWrapErrors(pass, slices.Concat(wrap.IgnoreSigs, wrap.ExtraIgnoreSigs))
				})
			},
		},
		{
			Info:    rule.Info{ID: "errorf-wrap-last", Family: "errorf", Source: errorsyntax.GoogleStyle, Class: rule.Style, Summary: "put %w at the end: \"...: %w\""},
			Details: wrapLastDoc,
			Check:   checkWrapLast,
		},
		failpointKeyRule(),
		fileNameCatchAllRule(),
		{
			Info:    rule.Info{ID: "file-order", Family: "file", Class: rule.Style, Source: filePlacementSource, Summary: "order values, types, functions and helpers in a file"},
			Details: fileOrderDoc,
			Check:   checkFileOrder,
		},
		{
			Info:    rule.Info{ID: "file-place-helper", Family: "file", Class: rule.Style, Source: filePlacementSource, Summary: "a helper used in one file lives in that file"},
			Details: filePlaceHelperDoc,
			Check:   checkFilePlaceHelper,
		},
		{
			Info:    rule.Info{ID: "file-place-method", Family: "file", Class: rule.Style, Source: filePlacementSource, Summary: "methods live with their receiver type"},
			Details: filePlaceMethodDoc,
			Check:   checkFilePlaceMethod,
		},
		{
			Info:    rule.Info{ID: "file-place-type", Family: "file", Class: rule.Style, Source: filePlacementSource, Summary: "one type with methods per file, named after the type"},
			Details: filePlaceTypeDoc,
			Check:   checkFilePlaceType,
		},
		{
			Info:    rule.Info{ID: "format-quote-verb", Family: "format", Source: rule.GoogleStyle, Class: rule.Style, Summary: "use %q for strings that need quoting"},
			Details: formatQuoteVerbDoc,
			Configure: func(analyzer *analysis.Analyzer) {
				analyzer.FactTypes = []analysis.Fact{new(textBuilderFact)}
				analyzer.Run = syntax.Reporting(checkQuoteVerb)
			},
		},
		{Info: rule.Info{ID: gotoID, Family: "func", Source: idiomsHygieneSource, Class: rule.Style, Summary: "no goto"}, Build: gotoStatements},
		{
			Info:    rule.Info{ID: "func-helper-follows-caller", Family: "func", Class: rule.Style, Source: filePlacementSource, Summary: "a helper follows its sole caller in the file"},
			Details: funcHelperFollowsCallerDoc,
			Check:   checkFuncHelperFollowsCaller,
		},
		{
			Info: rule.Info{ID: lineOfSightID, Family: "func", Source: sightSource, Class: rule.Style, Summary: "line of sight: the happy path stays at the left margin"},
			Details: "Flags two shapes. First, a function returning an error whose last statement returns a " +
				"visible failure right after an if statement without else whose body has statements besides the " +
				"return it ends with, a nil error: the happy path's logic is indented and the failure is at the margin, " +
				"what Ryer means by \"Don't hide happy path logic inside a nest of indented braces\". An if whose body is " +
				"a lone return is not flagged: it hides no logic, and inverting it only swaps two one-line returns, which " +
				"for a chain of lookups each returning on a hit breaks the chain's parallel shape, and for a compound " +
				"condition needs its negation. A visible failure lists " +
				"every result and its error is a variable other than nil, a field or package member, a " +
				"composite literal, or a call of fmt.Errorf, of a package named errors, or of a function " +
				"named New*. A final return that delegates to another call (return f(x), return nil, f(x)) " +
				"is the main path, and the if before it is a guard clause. Nor is an if whose condition uses " +
				"the error variable the final return propagates without testing it for success with err == nil, " +
				"as errors.Is(err, ErrX) and err != nil && ctx.Err() != nil do: it handles one kind of failure early. Second, an if statement " +
				"whose else block ends with a return and is shorter than the if body, whether or not the body " +
				"returns too: Ryer's \"Avoid else returns; consider flipping the if statement\". An if and else of " +
				"equal length are not flagged: neither is the happy path to keep at the margin. An else-if arm is not flagged: its else is the last of a chain of " +
				"alternatives, which a guard clause would not make clearer.",
			Check: checkLineOfSight,
		},
		{
			Info: rule.Info{ID: idNamedResults, Family: "func", Source: apisyntax.SourceReview, Class: rule.Style, Summary: "named results only where they document something"},
			Details: "Flags named results of a function with a body unless two results have identical types, the body has " +
				"a defer statement, or a name documents a result whose meaning its type does not give: a result of a " +
				"basic type (bool, int, string and the like, not a named type) or of a function type, with a name of " +
				"more than one letter that the function's name does not contain, as in ExecuteTask() (taskDropped bool, " +
				"err error). Code Review Comments allows names when \"the meaning of a result isn't clear from context\"; " +
				"a one-letter name, or one the function's name already says, as in IsValid() (valid bool), documents nothing.",
			Check: checkNamedResults,
		},
		{
			Info:    rule.Info{ID: idEarlyReturn, Family: "func", Source: idiomsCheneySource, Class: rule.Style, Summary: "return early: guard clauses, not nested ifs"}.Mirroring(rule.Check(rule.Revive, "early-return")),
			Details: earlyReturnDetail,
			Check:   checkEarlyReturn,
		},
		{
			Info: rule.Info{ID: idSmallPointer, Family: "func", Source: apisyntax.SourceReview, Class: rule.Style, Summary: "don't pass pointers to small values to save bytes"},
			Details: "Flags a parameter that points to a boolean, numeric or string type or to an interface, the fixed-size " +
				"values Code Review Comments names (*string, *io.Reader), when the function uses it and only reads through " +
				"it: it never writes through it, compares it with nil, calls a method on it, or passes it on. Pointers to " +
				"structs are not flagged, however small, since the advice does not apply to \"small structs that might " +
				"grow\". Nor is a parameter to which a defer statement in the package passes an address, as in " +
				"`defer recordResult(&err)`: the pointer lets the deferred call see the value the variable holds when " +
				"the function returns, not save bytes. Functions whose signature is fixed elsewhere are not checked: methods that " +
				"implement an interface declaring a method of the same name, in the package or any package it imports, " +
				"and functions and methods used as values rather than only called.",
			Check: checkSmallPointers,
		},
		{
			Info:    rule.Info{ID: idVariadic, Family: "func", Source: apisyntax.CheneySource, Class: rule.Style, Summary: "prefer variadic ...T over []T parameters when callers usually pass a few items"},
			Details: variadicDetail,
			Check:   checkVariadic,
		},
		{Info: rule.Info{
			ID: complexityID, Family: "func",
			Class:   rule.Style,
			Source:  idiomsSource,
			Summary: "every function fits a weighted-line budget in which nested lines cost more",
		}, Build: newComplexity},
		{
			Info:    rule.Info{ID: idNoSelfWait, Family: "goroutine", Source: syncsyntax.CheneySource, Class: rule.Style, Summary: "if a function waits on its own goroutine, do the work directly"},
			Details: noSelfWaitDetail,
			Check:   checkSelfWait,
		},
		{
			Info: rule.Info{ID: jsonHelpersID, Family: "http", Source: httpsyntax.ServiceSource, Class: rule.Style, Summary: "JSON is encoded and decoded through shared generic helpers, not inline in each handler"},
			Details: "In packages that import net/http, flags calls to json.NewDecoder, json.NewEncoder, " +
				"json.Marshal, json.MarshalIndent or json.Unmarshal inside a function or function literal " +
				"with the parameters (http.ResponseWriter, *http.Request) and no results; a function with results is a helper. " +
				"A package whose handlers make only one such call is not flagged: Ryer's helpers are worth having because they are " +
				"one place to change encoding and decoding for every handler, and that one call already is. Test files are not checked.",
			Check: checkJSONHelpers,
		},
		{
			Info: rule.Info{ID: middlewareShapeID, Family: "http", Source: httpsyntax.ServiceSource, Class: rule.Style, Summary: "middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it"},
			Details: "In packages that import net/http, flags an unexported function or method that takes an http.Handler or " +
				"http.HandlerFunc and returns one, unless its signature is exactly func(http.Handler) " +
				"http.Handler. Not flagged: a function with a parameter of middleware type (a function from a handler to " +
				"a handler, or a slice or variadic list of them), such as Chain(h, mws...), which applies middleware " +
				"rather than being one; and exported functions and methods, a package's API for wrapping handlers, " +
				"which Ryer's article does not address and where the standard library's own form, as in " +
				"http.TimeoutHandler and http.StripPrefix and in instrumentation libraries, takes options beside the " +
				"handler. Test files are not checked.",
			Check: checkMiddlewareShape,
		},
		{
			Info: rule.Info{ID: routesFileID, Family: "http", Source: httpsyntax.ServiceSource, Class: rule.Style, Summary: "all routes are registered in one routes.go file"},
			Details: "In packages that import net/http, flags every call to http.Handle, http.HandleFunc, " +
				"(*http.ServeMux).Handle or (*http.ServeMux).HandleFunc outside the routes file " +
				"(configurable with the \"file\" setting), except on a local variable assigned http.NewServeMux() " +
				"whose every use calls one of its methods: a mux that is never passed, stored, returned or " +
				"assigned is an in-process dispatcher nothing serves, not a service's route table. A package with a " +
				"single registration is not flagged: its whole API surface is already in one place. Test files " +
				"are not checked.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, routesSettings{File: defaultRoutes})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured routesSettings) { checkRoutesFile(pass, configured.File) })
			},
		},
		{
			Info:    rule.Info{ID: "init-only-for-setup", Family: "init", Source: idiomsEffectiveGo, Class: rule.Style, Summary: "use init only for initialization that declarations cannot express"}.Mirroring(rule.Whole("gochecknoinits")),
			Details: noInitDoc,
			Check:   checkInit,
		},
		{
			Info:    rule.Info{ID: idUnusedInterface, Family: "interface", Source: apisyntax.SourceReview, Class: rule.Style, Summary: "don't define an interface before a second implementation or a consumer needs it"},
			Details: "Flags an unexported interface, declared with an interface type literal in a non-test file, that the package never refers to.",
			Check:   checkUnusedInterfaces,
		},
		syntax.Configured(muNamedMutexRule),
		syntax.Configured(muUnguardedOutsideRule),
		syntax.Configured(lockedSuffixEarnedRule),
		{
			Info: rule.Info{ID: idActionableLogs, Family: "log", Source: loggingSource, Class: rule.Style, Summary: "log only actionable information"},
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
			Info: rule.Info{ID: logKeyStyleID, Family: "log", Class: rule.Style, Source: "general Go correctness and hygiene", Summary: "log keys use one naming style."}.Mirroring(rule.Whole("sloglint")),
			Details: "Classifies every constant key found by log-key-value as snake_case, camelCase, kebab-case, " +
				"any of them (one lowercase word) or none. Flags keys that fit no style, and keys of another style " +
				"than the configured one. Settings: {\"style\": \"auto\" | \"snake\" | \"camel\" | \"kebab\"}; " +
				"with auto, the default, the first key in the package that is not a single word sets the style.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, keyStyleSettings{Style: defaultKeyStyle()}, checkKeyStyleSettings)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, value keyStyleSettings) { checkLogKeyStyle(pass, value.Style) })
			},
		},
		syntax.Configured(muEmbeddedMutexRule),
		{
			Info:    rule.Info{ID: idConsistentNames, Family: "name", Source: namingSource, Class: rule.Style, Summary: "don't change a variable's name between functions for the same concept"},
			Details: consistentNamesDetail,
			Check:   checkConsistentNames,
		},
		{
			Info:    rule.Info{ID: "name-no-get-prefix", Family: "name", Source: namingGoogleStyle, Class: rule.Style, Summary: "getters are named X, not GetX"},
			Details: getterDoc,
			Check:   checkGetPrefix,
		},
		{
			Info: rule.Info{ID: idTypeInName, Family: "name", Source: namingSource, Class: rule.Style, Summary: "don't name variables after their types"},
			Details: "Flags variables, parameters and fields whose name starts with map, slice, arr, list, ptr, chan, " +
				"str, int or bool followed by an upper-case letter, or ends with Map, Slice, List, Array, Arr, Ptr, " +
				"Pointer, Chan, Str, String, Int or Bool, when the variable's type is of that kind.",
			Check: checkTypeInName,
		},
		{
			Info:    rule.Info{ID: idLongVarComment, Family: "name", Source: namingSource, Class: rule.Style, Summary: "a better name for a variable is hiding in its comment"},
			Details: longVarCommentDetail,
			Check:   checkLongVarComment,
		},
		{
			Info:    rule.Info{ID: "nolint-reason", Family: "nolint", Source: conventionSource, Class: rule.Style, Summary: "explain why a nolint directive is safe"},
			Details: nolintReasonDoc,
			Check:   checkNolintReason,
		},
		syntax.Configured(optionsFieldDocRule),
		syntax.Configured(optionsFileRule),
		syntax.Configured(optionsPointerTristateRule),
		syntax.Configured(optionsStructNameRule),
		{
			Info: rule.Info{ID: genericNameID, Family: "package", Source: namingGoogleStyle + "; Dave Cheney; Bill Kennedy, Ardan Labs (Ultimate Go, Service)", Class: rule.Style, Summary: "a package is named for what it provides, never with a generic word"}.Mirroring(rule.Check(rule.Revive, "package-naming")),
			Details: "Flags a package whose name is in the configured list (setting \"names\"), unless its path " +
				"relative to the module matches a glob in the setting \"exemptPaths\". External test packages " +
				"are not checked separately. The default list is the Google Go Style Guide's (util, utils, common, " +
				"helper, helpers, misc, base, types, interfaces and models), which holds " +
				"Cheney's (util, common, base and helpers) and Kennedy's kitchen-sink names (models, types, " +
				"common and util) too, so this one rule implements all three. A malformed glob in exemptPaths " +
				"fails the analyzer with an error naming the flag.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Validated(analyzer, defaultGeneric(), checkGenericSettings)
				analyzer.Run = setting.Run(settings, checkGenericName)
			},
		},
		{
			Info:    rule.Info{ID: "package-unexported-default", Family: "package", Source: apiGoogleStyle, Class: rule.Style, Summary: "unexported is the default; export only what other packages use"},
			Details: unexportedDefaultDoc,
			Check:   checkUnexportedDefault,
		},
		syntax.Configured(convertLocationRule),
		{Info: rule.Info{ID: idSignatureLayout, Family: "signature", Class: rule.Style, Source: sourceGuide, Summary: "a split signature has every parameter on one line or one parameter per line"}, Build: signatureLayout},
		{
			Info:    rule.Info{ID: idEmptySlice, Family: "slice", Source: idiomsSourceReview, Class: rule.Style, Summary: "declare empty slices as var s []T, not s := []T{}"},
			Details: "Flags empty slice composite literals in := statements and var declarations.",
			Check:   checkEmptySlices,
		},
		{Info: rule.Info{ID: repeatedStringsID, Family: "string", Source: idiomsHygieneSource, Class: rule.Style, Summary: "no string literal repeated three or more times in a package"}.Mirroring(rule.Whole("goconst")), Build: repeatedStrings},
		{
			Info:    rule.Info{ID: "test-compare-cmp", Family: "test", Source: testingGoogleStyle, Class: rule.Style, Summary: "compare structs with cmp.Diff and protos with protocmp, not hand-written field checks"},
			Details: testCompareCmpDoc,
			Check:   checkCompareCmp,
		},
		duplicatedHelpersRule(),
		{
			Info: rule.Info{ID: idFailureMessage, Family: "test", Source: testingSourceReview, Class: rule.Style, Summary: "test failures say what was wrong"},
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
		{
			Info:    rule.Info{ID: idNoTestFrameworks, Family: "test", Source: bourgonSource, Class: rule.Style, Summary: "don't use testing frameworks or DSLs; use the standard testing package"},
			Details: "Flags imports of ginkgo, gomega, goconvey, gopkg.in/check.v1 and goblin.",
			Check:   checkTestFrameworks,
		},
		{
			Info: rule.Info{ID: idGotBeforeWant, Family: "test", Source: testingSourceReview, Class: rule.Style, Summary: "in a failure message, got comes before want"},
			Details: "In _test.go files, flags constant strings passed to testing Error, Errorf, Fatal and Fatalf in which " +
				"\"want\" appears before \"got\". Parenthesized diff legends such as \"(-want +got)\", two words that are " +
				"each a sign followed by got or want, describe a diff's direction and are ignored.",
			Check: checkGotBeforeWant,
		},
		testLoggerRule(),
		{
			Info:    rule.Info{ID: "test-table-driven", Family: "test", Source: testingGoogleStyle, Class: rule.Style, Summary: "prefer table-driven tests for many inputs to the same logic"},
			Details: testTableDrivenDoc,
			Check:   checkTableDriven,
		},
		{
			Info:    rule.Info{ID: "test-table-inline", Family: "test", Source: conventionSource, Class: rule.Style, Summary: "write test cases inline in the range clause"},
			Details: testTableInlineDoc,
			Check:   checkTestTableInline,
		},
		assertionLibraryRule(),
		{
			Info:    rule.Info{ID: "type-members-contiguous", Family: "type", Class: rule.Style, Source: filePlacementSource, Summary: "keep a type and its members together"},
			Details: typeMembersContiguousDoc,
			Check:   checkTypeMembersContiguous,
		},
	}
}
