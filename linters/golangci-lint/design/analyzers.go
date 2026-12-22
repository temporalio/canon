package design

import (
	"fmt"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/apisyntax"
	"github.com/temporalio/canon/internal/contextsyntax"
	"github.com/temporalio/canon/internal/entrypoint"
	"github.com/temporalio/canon/internal/errorsyntax"
	"github.com/temporalio/canon/internal/httpsyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syncsyntax"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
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
		{Info: rule.Info{ID: idIntegrationTag, Family: "build", Class: rule.Design, Source: buildSourceGuide, Summary: "the integration build tag is used only on test files"}, Build: integrationTagged, IncludeEmptyPackages: true},
		syntax.Configured(constructorCallsValidateRule),
		syntax.Configured(lifecycleConstructorCtxRule),
		syntax.Configured(constructorRejectsMalformedRule),
		syntax.Configured(constructorRequiredRule),
		syntax.Configured(validateMethodRule),
		syntax.Configured(validatedConstructorErrorRule),
		{
			Info: rule.Info{ID: idCustomContext, Family: "context", Source: contextsyntax.SourceReview, Class: rule.Design, Summary: "don't use custom context types, or interfaces other than context.Context, in function signatures"},
			Details: "Flags non-generic named types, including interfaces, that implement context.Context and either are exported " +
				"or are (or are pointed to by) the type of a parameter or result of a function signature in the package. An " +
				"unexported implementation that callers only ever see as a context.Context, as the standard library's own " +
				"context types are, is not flagged.",
			Check: checkCustomContext,
		},
		{
			Info:    rule.Info{ID: idContextInStruct, Family: "context", Source: contextsyntax.SourceReview, Class: rule.Design, Summary: "don't store a context.Context in a struct field"}.Mirroring(rule.Whole("containedctx")),
			Details: contextInStructHow,
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, defaultContextSettings(), nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, s contextSettings) { s.check(pass) })
			},
		},
		syntax.Configured(func() syntax.ConfiguredRule {
			wrapperPebble := contextsyntax.DefaultPebble()
			return syntax.ConfiguredRule{
				Info: rule.Info{ID: "context-pebble-wrapper", Family: "context", Source: contextsyntax.ConventionSource, Class: rule.Design, Summary: "wrappers around Pebble get, set and delete take no context"},
				Details: "Flags a context.Context parameter of a function that calls Pebble's Get, Set, Delete, " +
					"SingleDelete, DeleteRange or Merge and uses the context nowhere. Settings: packages.",
				Options: wrapperPebble,
				Check:   func(pass *analysis.Pass) { checkPebbleWrapper(pass, wrapperPebble) },
			}
		}),
		coreImportsRule(),
		coreNoConcurrencyRule(),
		coreNoContextRule(),
		enumOwnedConversionRule(),
		{
			Info: rule.Info{ID: idAssertBehaviour, Family: "error", Source: errorsyntax.Source, Class: rule.Design, Summary: "assert errors for behaviour, not type"},
			Details: "Flags, in non-test files, type assertions and type switch cases on an error that name a concrete type, " +
				"and errors.As calls whose target points to a concrete type, when the code could assert for behaviour instead: " +
				"the analyzed package or module declares the type, so it can give the type behaviour to assert; or the code " +
				"calls a method of the type other than Error and Unwrap on the asserted value (the variable an assignment, " +
				"the switch or errors.As binds it to, or the assertion itself), so an interface of that method asserts the " +
				"behaviour it uses. " +
				"A type of another module that the code only tells apart from other errors, or reads fields of, such as a " +
				"*serviceerror.NotFound, offers no behaviour to assert, and is not flagged: the coupling is that module's " +
				"API, which the exported error types rule flags where it is declared.",
			Check: checkAssertBehaviour,
		},
		{
			Info:    rule.Info{ID: idNoSentinels, Family: "error", Source: errorsyntax.Source, Class: rule.Design, Summary: "avoid sentinel errors as API"},
			Details: "Flags exported package-level variables whose type implements error.",
			Check:   checkExportedSentinels,
		},
		{
			Info:    rule.Info{ID: idInBandError, Family: "error", Source: sourceReview, Class: rule.Design, Summary: "no in-band errors: return an extra error or bool instead of -1, \"\" or nil"},
			Details: inBandErrorHow,
			Check:   checkInBandErrors,
		},
		failpointsOverInterfacesRule(),
		{
			Info:    rule.Info{ID: idReturnConcrete, Family: "func", Source: apisyntax.SourceReview, Class: rule.Design, Summary: "return concrete types, not interfaces"},
			Details: returnConcreteHow,
			Check:   checkReturnConcrete,
		},
		{
			Info:    rule.Info{ID: idDistinctParams, Family: "func", Source: apisyntax.CheneySource, Class: rule.Design, Summary: "APIs must be hard to misuse: no two adjacent parameters of the same type"},
			Details: distinctParamsDetail,
			Check:   checkDistinctParams,
		},
		{
			Info:    rule.Info{ID: idNoNilArgs, Family: "func", Source: apisyntax.CheneySource, Class: rule.Design, Summary: "don't take nil as a meaningful argument"},
			Details: noNilArgsDetail,
			Check:   checkNilArgs,
		},
		{
			Info: rule.Info{ID: idSynchronous, Family: "func", Source: syncsyntax.SourceReview, Class: rule.Design, Summary: "prefer synchronous functions; don't return a channel just to be asynchronous"},
			Details: "Flags a function that returns a channel and contains a go statement. Not flagged: an adapter that only runs " +
				"a synchronous function in a goroutine, whose body is ch := make(chan T, n) with a constant n of at least 1, " +
				"go func() { ch <- f(...) }() with a statically called f, and return ch, when f is exported if the adapter " +
				"is: callers that want no concurrency call f themselves, and the goroutine ends when f returns, since its " +
				"one send fits in the buffer, so it is the caller-side go statement Code Review Comments recommends, " +
				"written once.",
			Check: checkSynchronous,
		},
		{
			Info:    rule.Info{ID: idSynchronousAPI, Family: "func", Source: syncsyntax.CheneySource, Class: rule.Design, Summary: "leave concurrency to the caller: exported functions are synchronous"},
			Details: synchronousAPIDetail,
			Check:   checkSynchronousAPI,
		},
		{
			Info:    rule.Info{ID: globalDepsID, Family: "global", Source: httpsyntax.LetsGo, Class: rule.Design, Summary: "dependencies live on an application struct, injected rather than global"},
			Details: globalDependenciesDoc,
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, dependencySettings{ImmutableInitializers: defaultImmutableInitializers()}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, dependencies dependencySettings) {
					checkGlobalDependencies(pass, dependencies.ImmutableInitializers)
				})
			},
		},
		{
			Info: rule.Info{ID: noOSGlobalsID, Family: "global", Source: entrypoint.ServiceSource, Class: rule.Design, Summary: "outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values"},
			Details: "Flags every reference to os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr " +
				"except inside func main of package main and, in _test.go files, inside the functions go test calls: " +
				"TestMain and Test, Benchmark, Fuzz and Example functions. go test owns main, so those are the test's entry points. " +
				"Helpers they call, and methods, are still flagged.",
			Check: checkNoOSGlobals,
		},
		{
			Info: rule.Info{ID: newServerID, Family: "http", Source: httpsyntax.ServiceSource, Class: rule.Design, Summary: "NewServer takes every dependency as an argument and returns an http.Handler"},
			Details: "In packages that import net/http, flags a NewServer function whose signature or body refers to " +
				"net/http (an HTTP service constructor) when its only result is not an http.Handler, and every " +
				"package-level variable, of its own package or another, it reads instead of taking as an argument. " +
				"Variables of type error, such as http.ErrServerClosed, are sentinel values to compare with, not " +
				"dependencies, and are not flagged. A NewServer with no net/http " +
				"reference builds some other kind of server and is not checked. " +
				"Test files are not checked.",
			Check: checkNewServer,
		},
		{
			Info: rule.Info{ID: validMethodID, Family: "http", Source: httpsyntax.ServiceSource, Class: rule.Design, Summary: "a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one"},
			Details: "In packages that import net/http, flags a type whose method Valid does not have the " +
				"signature Valid(context.Context) map[string]string, unless the type or a pointer to it implements an " +
				"exported interface with a method Valid declared in a package the package imports, directly or " +
				"not, such as a token library's Claims with Valid() error: that Valid's signature is fixed by a " +
				"package its author cannot change. It also flags a struct type whose name ends in " +
				"Request that has no Valid method and that the package decodes from JSON (json.Unmarshal or " +
				"(*json.Decoder).Decode). A tagged request also needs Valid unless the package only encodes it " +
				"(json.Marshal, json.MarshalIndent or (*json.Encoder).Encode). Encoding and decoding follow pointers, " +
				"container elements and the struct fields selected by encoding/json. An applicable custom JSON or " +
				"text codec stops default field traversal. Local generic helpers contribute only type arguments used " +
				"in a JSON operation. For an imported generic helper given an *http.Request, decode targets are " +
				"inferred from its concrete type arguments. Test files are not checked.",
			Check: checkValidMethod,
		},
		syntax.Configured(func() syntax.ConfiguredRule {
			boundary := &apiBoundarySettings{}
			return syntax.ConfiguredRule{
				Info: rule.Info{ID: "import-boundary", Family: "import", Source: layeringConventionSource, Class: rule.Design, Summary: "packages inside an API boundary import nothing else of the tree around it"},
				Details: "In packages under the inner setting, a module-relative directory, flags an import of a package " +
					"under the outer setting, another module-relative directory, but outside inner: an API's packages " +
					"stay importable without the implementation around them. Both are directory prefixes, and the rule " +
					"checks nothing until both are set.",
				Options: boundary,
				Check:   func(pass *analysis.Pass) { checkAPIBoundary(pass, *boundary) },
			}
		}),
		{
			Info: rule.Info{ID: "import-component-cycles", Family: "import", Source: layeringConventionSource, Class: rule.Design, Summary: "no import cycles between components; shared types go in the root types.go"},
			Details: "Flags a package whose last path element is server importing another package whose last path " +
				"element is server: implementations depend on each other's root types, never on each other.",
			Check: checkServerImports,
		},
		{Info: directoryCyclesInfo, Build: newDirCycles},
		{Info: rule.Info{ID: layerDirectionID, Family: "import", Class: rule.Design, Source: layeringKennedySource, Summary: "imports go down the layers api, app, business, foundation, never up"}, Build: newLayerDirection},
		{Info: rule.Info{ID: rootStdlibID, Family: "import", Class: rule.Design, Source: source, Summary: "the root domain package imports only the standard library"}, Build: func() *analysis.Analyzer { return rootAnalyzer(newRootStdlib) }},
		{Info: rule.Info{ID: sameLayerID, Family: "import", Class: rule.Design, Source: layeringKennedySource, Summary: "packages in the same layer do not import each other"}, Build: newSameLayer},
		syntax.Configured(func() syntax.ConfiguredRule {
			forbidden := &typesImportSettings{Forbidden: []string{serverDir, clientDir}}
			return syntax.ConfiguredRule{
				Info: rule.Info{ID: "import-types-minimal", Family: "import", Source: layeringConventionSource, Class: rule.Design, Summary: "types.go imports no implementation packages"},
				Details: "Flags an import in a file named types.go whose path has an element in the forbidden setting " +
					"(by default server and client), after the path elements it shares with the importing package: a " +
					"shared ancestor such as the module path go.temporal.io/server marks no implementation package.",
				Options: forbidden,
				Check:   func(pass *analysis.Pass) { checkTypesImports(pass, forbidden) },
			}
		}),
		{
			Info: rule.Info{ID: idInterfaceForMock, Family: "interface", Source: apisyntax.SourceReview, Class: rule.Design, Summary: "don't define an interface just so you can mock it"},
			Details: "Flags an interface, declared in a non-test file, implemented by exactly one type declared in non-test files " +
				"and by at least one type declared in _test.go files, when the package's non-test files, generated ones included, " +
				"never call its methods through an interface value. An interface the package itself consumes is on the consumer side of " +
				"the API, where Code Review Comments puts interfaces and their test fakes; implementations in other " +
				"packages may exist that the analyzer cannot see.",
			Check: checkInterfaceForMock,
		},
		{
			Info:    rule.Info{ID: idNarrowParams, Family: "interface", Source: apisyntax.CheneySource, Class: rule.Design, Summary: "functions require only the behaviour they use: accept the narrowest interface"},
			Details: narrowParamsDetail,
			Check:   checkNarrowParams,
		},
		{
			Info: rule.Info{ID: idSmallInterfaces, Family: "interface", Source: bourgonSource, Class: rule.Design, Summary: "interfaces are small and owned by the consumer"},
			Details: fmt.Sprintf("Flags interface types with more than maxMethods members (setting maxMethods, default %d), "+
				"counting the methods an interface declares and each interface it embeds as one: composing small interfaces is "+
				"the idiom, and an embedded interface that is too big is reported where it is declared. "+
				"Also flags exported interfaces that a type declared at package level in a hand-written, non-test file of the "+
				"same package implements (a generated mock does not count) but that no function parameter, struct field or "+
				"result of an interface method in the package uses: "+
				"an interface returned by a method of another interface is part of that interface's contract. A variadic parameter uses its element type. "+
				"An interface with an unexported method is not flagged as declared next to its implementation: only its own package can implement it, "+
				"so no consumer could declare it (the option type of the functional options pattern is one).", defaultMaxMethods),
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, interfaceSettings{MaxMethods: defaultMaxMethods}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, interfaces interfaceSettings) {
					checkInterfaces(pass, interfaces.MaxMethods)
				})
			},
		},
		{Info: rule.Info{ID: foundationLoggingID, Family: "log", Class: rule.Design, Source: layeringKennedySource, Summary: "foundation packages do not log"}, Build: newFoundationLogging},
		{
			Info:    rule.Info{ID: mainCallsRunID, Family: "main", Source: entrypoint.ServiceSource, Class: rule.Design, Summary: "main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error"},
			Details: mainCallsRunDoc,
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, syntax.RunSettings{Function: entrypoint.DefaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured syntax.RunSettings) { checkMainCallsRun(pass, configured.Function) })
			},
		},
		syntax.Configured(requiredParamsPositionalRule),
		syntax.Configured(optionsEnsureDefaultsRule),
		{Info: rule.Info{ID: domainTypesID, Family: "package", Class: rule.Design, Source: source, Summary: "the root domain package's declarations expose no types from outside the standard library"}, Build: func() *analysis.Analyzer { return rootAnalyzer(newDomainTypes) }},
		syntax.Configured(protoConversionErrorRule),
		syntax.Configured(coreAPINoProtoRule),
		syntax.Configured(protoImportEdgeRule),
		syntax.Configured(criticalPrivateFieldsRule),
		{Info: rule.Info{ID: blackBoxTestsID, Family: "test", Source: testsyntax.HygieneSource, Class: rule.Design, Summary: "black-box tests use an external _test package"}.Mirroring(rule.Whole("testpackage")), Build: blackBoxTests},
		{Info: rule.Info{ID: idDockerTestsTagged, Family: "test", Class: rule.Design, Source: testingSourceGuide, Summary: "a test that needs Docker carries the integration build tag"}, Build: dockerTestsTagged, IncludeEmptyPackages: true},
		helperBuildTagRule(),
		{
			Info: rule.Info{ID: testingTestThroughRunID, Family: "test", Source: serviceSource, Class: rule.Design, Summary: "tests drive the program through run() end to end"},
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
		clockInjectedRule(),
		{Info: rule.Info{ID: semanticsID, Family: "type", Class: rule.Design, Source: apiKennedySource, Summary: "each type uses value semantics or pointer semantics, never both"}, Build: newSemantics},
		{
			Info:    rule.Info{ID: idUsefulZeroValue, Family: "type", Source: apisyntax.CheneySource, Class: rule.Design, Summary: "make the zero value useful"},
			Details: zeroValueDetail,
			Check:   checkZeroValue,
		},
	}
}
