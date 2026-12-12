package http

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
			Info: rule.Info{ID: clientTimeoutID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "no http.Get, http.Post or http.DefaultClient; use a client with a timeout"},
			Details: httpScope + "Flags references to http.Get, http.Head, http.Post, http.PostForm and " +
				"http.DefaultClient, an http.Client composite literal with keyed fields that does not set " +
				"Timeout, and new(http.Client).",
			Check: checkClientTimeout,
		},
		{
			Info: rule.Info{ID: unknownFieldsID, Source: letsGoFurther, Class: rule.Risk, Family: "http", Summary: "JSON decoders of request bodies call DisallowUnknownFields()"},
			Details: httpScope + "A request body decoder is json.NewDecoder applied to an *http.Request's Body, to a " +
				"call of http.MaxBytesReader, or to a variable assigned from either. Flags such a decoder that " +
				"is not held in a variable, or whose variable never has DisallowUnknownFields called on it.",
			Check: checkUnknownFields,
		},
		{
			Info: rule.Info{ID: jsonHelpersID, Source: serviceSource, Class: rule.Style, Family: "http", Summary: "JSON is encoded and decoded through shared generic helpers, not inline in each handler"},
			Details: "In packages that import net/http, flags calls to json.NewDecoder, json.NewEncoder, " +
				"json.Marshal, json.MarshalIndent or json.Unmarshal inside a function or function literal " +
				"with the parameters (http.ResponseWriter, *http.Request) and no results; a function with results is a helper. " +
				"A package whose handlers make only one such call is not flagged: Ryer's helpers are worth having because they are " +
				"one place to change encoding and decoding for every handler, and that one call already is. Test files are not checked.",
			Check: checkJSONHelpers,
		},
		{
			Info: rule.Info{ID: middlewareShapeID, Source: serviceSource, Class: rule.Style, Family: "http", Summary: "middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it"},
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
			Info: rule.Info{ID: newServerID, Source: serviceSource, Class: rule.Design, Family: "http", Summary: "NewServer takes every dependency as an argument and returns an http.Handler"},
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
			Info:    rule.Info{ID: defaultMuxID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux"},
			Details: httpScope + "Flags references to http.Handle, http.HandleFunc and http.DefaultServeMux.",
			Check:   checkDefaultMux,
		},
		{
			Info:    rule.Info{ID: globalDepsID, Source: letsGo, Class: rule.Design, Family: "http", Summary: "dependencies live on an application struct, injected rather than global"},
			Details: globalDependenciesDoc,
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, dependencySettings{ImmutableInitializers: defaultImmutableInitializers()}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, dependencies dependencySettings) {
					checkGlobalDependencies(pass, dependencies.ImmutableInitializers)
				})
			},
		},
		{
			Info:    rule.Info{ID: listenAndServeID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "no http.ListenAndServe or http.ListenAndServeTLS package functions"},
			Details: httpScope + "Flags calls to the package functions, not the http.Server methods of the same names.",
			Check:   checkListenAndServe,
		},
		{
			Info: rule.Info{ID: routesFileID, Source: serviceSource, Class: rule.Style, Family: "http", Summary: "all routes are registered in one routes.go file"},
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
			Info: rule.Info{ID: errorHelperID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "server errors go through one central helper that logs details and hides them from the client"},
			Details: httpScope + "Flags http.Error calls whose message contains a value of error type, and, when more " +
				"than one function writes a 500 response with http.Error or WriteHeader, every such call outside the central helper. " +
				"The central helper is the only one of those functions that takes both an http.ResponseWriter and an error, " +
				"the shape of Edwards' serverError(w, r, err): its own writes, including the bare 500 it falls back to when it cannot build " +
				"a response, are the ones the other functions should go through. With no such function, or more than one, every call is flagged.",
			Check: checkErrorHelper,
		},
		{
			Info: rule.Info{ID: serverTimeoutsID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout"}.
				Mirroring(rule.Check("gosec", "G112")),
			Details: httpScope + "Flags an http.Server composite literal with keyed fields that leaves out any of the " +
				"timeouts (configurable with the \"fields\" setting), and new(http.Server). Not flagged: a server built in a test helper, a function " +
				"(or a function literal inside one) with a parameter of type *testing.T, *testing.B, *testing.F or testing.TB, which only tests can call: " +
				"the timeouts defend a server against slow or malicious clients, and a test server has none.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, timeoutSettings{Fields: defaultTimeouts()}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, timeouts timeoutSettings) { checkServerTimeouts(pass, timeouts.Fields) })
			},
		},
		{
			Info: rule.Info{ID: trailingDataID, Source: letsGoFurther, Class: rule.Risk, Family: "http", Summary: "after decoding, check for trailing data (a second Decode returns io.EOF)"},
			Details: httpScope + "Flags a request body decoder, as defined for " + unknownFieldsID + ", that is not " +
				"held in a variable, or whose variable has Decode called on it fewer than two times and More " +
				"never called on it.",
			Check: checkTrailingData,
		},
		{
			Info: rule.Info{ID: validMethodID, Source: serviceSource, Class: rule.Design, Family: "http", Summary: "a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one"},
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
	}
}
