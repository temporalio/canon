package risk

import (
	"golang.org/x/tools/go/analysis"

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
		{
			Info: rule.Info{ID: "atomic-functions", Family: "atomic", Class: rule.Risk, Source: "general Go correctness and hygiene", Summary: "use atomic types instead of sync/atomic functions on raw fields."},
			Details: "Flags every call to a package-level function of sync/atomic, such as atomic.AddInt64. " +
				"Values that are accessed atomically should be atomic.Int64 and its relatives, which cannot " +
				"also be read or written directly.",
			Check: checkAtomicFunctions,
		},
		{
			Info: rule.Info{ID: dbContextID, Family: "context", Source: letsGo, Class: rule.Risk, Summary: "database calls use the *Context variants with a deadline"}.Mirroring(rule.Whole("noctx")),
			Details: allScope + "Flags calls to database/sql methods that have a variant with a Context suffix, " +
				"and calls to a Context variant whose context argument is context.Background() or " +
				"context.TODO(). Whether another context has a deadline cannot be checked.",
			Check: checkDBContext,
		},
		{
			Info: rule.Info{ID: idContextKey, Family: "context", Source: contextsyntax.SourceReview, Class: rule.Risk, Summary: "context keys are unexported, non-built-in types"}.
				Mirroring(rule.Check(rule.Revive, "context-keys-type"), rule.Whole("golint"), rule.Check(rule.Staticcheck, "SA1029")),
			Details: "Flags context.WithValue calls whose key is not of an unexported named type (or a pointer to one): " +
				"built-in types, exported types and unnamed types are flagged. A key of interface or type parameter type " +
				"is not flagged, since its dynamic type is chosen where the key is defined, not where it is passed on; " +
				"conversions to an interface, as in any(\"k\"), are looked through.",
			Check: checkContextKeys,
		},
		syntax.Configured(func() syntax.ConfiguredRule {
			iterPebble := contextsyntax.DefaultPebble()
			return syntax.ConfiguredRule{
				Info:    rule.Info{ID: "context-pebble-iter", Family: "context", Source: contextsyntax.ConventionSource, Class: rule.Risk, Summary: "Pebble iteration uses NewIterWithContext"},
				Details: "Flags calls to Pebble's NewIter. Settings: packages, Pebble's import paths.",
				Options: iterPebble,
				Check:   func(pass *analysis.Pass) { checkPebbleIter(pass, iterPebble) },
			}
		}),
		failpointWaitContextRule(),
		{Info: rule.Info{ID: onlyMainExitsID, Family: "func", Class: rule.Risk, Source: source, Summary: "only func main shuts the program down"}.Mirroring(rule.Check(rule.Revive, "deep-exit")), Build: newOnlyMainExits},
		{
			Info:    rule.Info{ID: "global-mutable", Family: "global", Source: rule.GoogleStyle, Class: rule.Risk, Summary: "no mutable package-level variables"}.Mirroring(rule.Whole("gochecknoglobals")),
			Details: mutableGlobalsDoc,
			Check:   checkMutableGlobals,
		},
		syntax.Configured(noBareGoRule),
		{
			Info:    rule.Info{ID: "goroutine-constructor", Family: "goroutine", Source: syncsyntax.GoogleStyle, Class: rule.Risk, Summary: "do not spawn goroutines in constructors or init"},
			Details: noConstructorGoroutineDoc,
			Check:   checkConstructorGoroutine,
		},
		{
			Info: rule.Info{
				ID: idGoroutineStops, Family: "goroutine", Class: rule.Risk, Source: syncsyntax.CheneySource + "; Go Code Review Comments",
				Summary: "never start a goroutine without knowing when it will stop",
			},
			Details: goroutineStopsDetail,
			Check:   checkGoroutineStops,
		},
		syntax.Configured(goroutineLifecycleCtxRule),
		syntax.Configured(goroutineOwnerHasLifecycleRule),
		syntax.Configured(goroPoolArgumentsRule),
		{Info: rule.Info{ID: goroutineSendID, Family: "goroutine", Source: hygieneSource, Class: rule.Risk, Summary: "goroutines send on buffered channels or select on ctx.Done()"}, Build: goroutineSend},
		{
			Info: rule.Info{ID: idGoroutineWaited, Family: "goroutine", Source: bourgonSource, Class: rule.Risk, Summary: "every long-running goroutine has a stop mechanism and something waits for it to exit"},
			Details: "Flags go statements running a function literal or a function of the same package whose body has a for " +
				"loop with no condition (a long-running goroutine) but never signals completion: no Done() call, no close, no " +
				"channel send and no decrement of a sync/atomic counter or sync.WaitGroup (Add with a negative constant). " +
				"Not flagged either: a goroutine stopped by a handshake, a select case that receives from a channel and does nothing but return, " +
				"where the channel is made only unbuffered and the package sends on it: that send completes only when the goroutine takes the value " +
				"and returns, so the stopper waits for the exit. Closing the channel, or a buffered one, waits for nothing and does not count.",
			Check: checkGoroutineWaited,
		},
		{
			Info: rule.Info{ID: clientTimeoutID, Family: "http", Source: httpsyntax.LetsGo, Class: rule.Risk, Summary: "no http.Get, http.Post or http.DefaultClient; use a client with a timeout"},
			Details: httpsyntax.HttpScope + "Flags references to http.Get, http.Head, http.Post, http.PostForm and " +
				"http.DefaultClient, an http.Client composite literal with keyed fields that does not set " +
				"Timeout, and new(http.Client).",
			Check: checkClientTimeout,
		},
		{
			Info:    rule.Info{ID: defaultMuxID, Family: "http", Source: httpsyntax.LetsGo, Class: rule.Risk, Summary: "no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux"},
			Details: httpsyntax.HttpScope + "Flags references to http.Handle, http.HandleFunc and http.DefaultServeMux.",
			Check:   checkDefaultMux,
		},
		{
			Info: rule.Info{ID: trailingDataID, Family: "http", Source: letsGoFurther, Class: rule.Risk, Summary: "after decoding, check for trailing data (a second Decode returns io.EOF)"},
			Details: httpsyntax.HttpScope + "Flags a request body decoder, as defined for " + unknownFieldsID + ", that is not " +
				"held in a variable, or whose variable has Decode called on it fewer than two times and More " +
				"never called on it.",
			Check: checkTrailingData,
		},
		{
			Info: rule.Info{ID: unknownFieldsID, Family: "http", Source: letsGoFurther, Class: rule.Risk, Summary: "JSON decoders of request bodies call DisallowUnknownFields()"},
			Details: httpsyntax.HttpScope + "A request body decoder is json.NewDecoder applied to an *http.Request's Body, to a " +
				"call of http.MaxBytesReader, or to a variable assigned from either. Flags such a decoder that " +
				"is not held in a variable, or whose variable never has DisallowUnknownFields called on it.",
			Check: checkUnknownFields,
		},
		{
			Info:    rule.Info{ID: listenAndServeID, Family: "http", Source: httpsyntax.LetsGo, Class: rule.Risk, Summary: "no http.ListenAndServe or http.ListenAndServeTLS package functions"},
			Details: httpsyntax.HttpScope + "Flags calls to the package functions, not the http.Server methods of the same names.",
			Check:   checkListenAndServe,
		},
		{
			Info: rule.Info{ID: errorHelperID, Family: "http", Source: httpsyntax.LetsGo, Class: rule.Risk, Summary: "server errors go through one central helper that logs details and hides them from the client"},
			Details: httpsyntax.HttpScope + "Flags http.Error calls whose message contains a value of error type, and, when more " +
				"than one function writes a 500 response with http.Error or WriteHeader, every such call outside the central helper. " +
				"The central helper is the only one of those functions that takes both an http.ResponseWriter and an error, " +
				"the shape of Edwards' serverError(w, r, err): its own writes, including the bare 500 it falls back to when it cannot build " +
				"a response, are the ones the other functions should go through. With no such function, or more than one, every call is flagged.",
			Check: checkErrorHelper,
		},
		{
			Info: rule.Info{ID: serverTimeoutsID, Family: "http", Source: httpsyntax.LetsGo, Class: rule.Risk, Summary: "every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout"}.
				Mirroring(rule.Check("gosec", "G112")),
			Details: httpsyntax.HttpScope + "Flags an http.Server composite literal with keyed fields that leaves out any of the " +
				"timeouts (configurable with the \"fields\" setting), and new(http.Server). Not flagged: a server built in a test helper, a function " +
				"(or a function literal inside one) with a parameter of type *testing.T, *testing.B, *testing.F or testing.TB, which only tests can call: " +
				"the timeouts defend a server against slow or malicious clients, and a test server has none.",
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, timeoutSettings{Fields: defaultTimeouts()}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, timeouts timeoutSettings) { checkServerTimeouts(pass, timeouts.Fields) })
			},
		},
		{Info: rule.Info{ID: lockBlockingID, Family: "lock", Source: hygieneSource, Class: rule.Risk, Summary: "no lock held across a blocking call"}, Build: lockBlocking},
		{Info: rule.Info{ID: lockOrderID, Family: "lock", Source: hygieneSource, Class: rule.Risk, Summary: "functions taking several locks document the lock order"}, Build: lockOrder},
		{
			Info: rule.Info{ID: "map-keys-sorted", Family: "map", Class: rule.Risk, Source: "Temporal workflow determinism guidance", Summary: "sort maps.Keys directly to ensure deterministic iteration"},
			Details: "In handwritten production Go files, flags references to the standard library's maps.Keys, including " +
				"function values, unless the reference calls maps.Keys directly as the first argument to slices.Sorted, " +
				"slices.SortedFunc or slices.SortedStableFunc. Parentheses, explicit type arguments, import aliases and " +
				"dot imports are allowed in those calls. Collecting keys and sorting the slice later, or passing the iterator " +
				"to a helper, still triggers a finding. Generated files and _test.go files are skipped. " +
				"The check applies to packages at any import path. It only checks maps.Keys.",
			Check: checkMapKeysSorted,
		},
		syntax.Configured(ensureDefaultsFirstRule),
		{
			Info:    rule.Info{ID: "panic-library", Family: "panic", Source: effectiveGo, Class: rule.Risk, Summary: "keep panic out of library code; return errors"},
			Details: noLibraryPanicDoc,
			Check:   checkLibraryPanic,
		},
		{
			Info: rule.Info{ID: "panic-with-logger", Family: "panic", Source: errorsyntax.ConventionSource, Class: rule.Risk, Summary: "no panic() in production code where a logger is available"},
			Details: "Flags the builtin panic, outside test files, files built only with the test_dep tag (the " +
				"convention's mark for test utilities, excluded from production builds) and test-support packages " +
				"(those whose non-test files import testing, gomock or testify), in a function with a parameter, or a receiver field, " +
				"whose named type ends in Logger and has a Fatal or DPanic method, the logger calls to use instead " +
				"of panic. A logger with neither, such as a Temporal " +
				"workflow's go.temporal.io/sdk/log.Logger (Debug, Info, Warn, Error), offers no replacement, so the " +
				"panic stays the way to stop and nothing is flagged. Re-panicking with the value " +
				"recover() returned propagates another panic rather than raising one, and is not flagged.",
			Check: checkPanicWithLogger,
		},
		{
			Info: rule.Info{ID: "proto-getter", Family: "proto", Class: rule.Risk, Source: "general Go correctness and hygiene", Summary: "read protocol buffer fields through their getters."}.Mirroring(rule.Whole("protogetter")),
			Details: "Outside generated files, flags each read of m.Field, where m is a pointer to a message type " +
				"(one declaring ProtoReflect itself, not promoting it from an embedded message) that has a " +
				"GetField method, when m may be nil. ghostiam/protogetter exists \"to aid developers in preventing " +
				"invalid memory address or nil pointer dereference errors\", and the pointers that may be nil are " +
				"the ones read from a field: m is flagged when it is a field selection of pointer type " +
				"(req.Execution.WorkflowId, where unset message fields are nil), a call of a message's getter " +
				"that returns a pointer (req.GetExecution().RunId), or a variable assigned one of these anywhere " +
				"in the package (exec := req.Execution; exec.RunId). A parameter, a call result, a range value or an " +
				"element is not (req.Namespace). Also flagged is the dereference of an optional field (*m.Opt), whose pointer " +
				"is nil when unset, wherever m comes from. Not flagged where flow analysis proves the pointer " +
				"not nil: m (or m.Opt) is a local variable or a field path rooted at one (detail.Info) that " +
				"every path to the read has dereferenced (m.F, *m), found not nil by a condition (if m == nil " +
				"{ return }, m != nil && m.F, for m != nil, a switch case, with !, && and ||), or assigned &T{...} or new(T), and has not been " +
				"assigned since, nor has a path it extends. Only variables that no other function assigns and " +
				"whose address is never taken qualify; a call given a path's base as an argument or receiver " +
				"(other than a getter), or any call of a function value, forgets the path; a function literal " +
				"starts knowing nothing; a path through panic ends; and the order of the reads in one statement " +
				"is unspecified but for && and ||. Also not flagged: " +
				"a write path, that is the field and every selector, index, dereference or parenthesis it is " +
				"the operand of up to an assignment target, ++ or -- operand, & operand or the first argument " +
				"of append (m.A.B[0].C = x); an optional field, one whose " +
				"type is a pointer while GetField returns a non-pointer (proto3 optional and proto2 scalars), " +
				"when its pointer is used for presence: compared with nil, passed as an argument to a function " +
				"or method call (not a conversion or built-in), returned, or assigned, declared or keyed into a " +
				"pointer-typed target; and a chain of field selections passed to a testify assertion that its " +
				"zero value passes (False, Zero, Empty, Nil, or Equal, EqualValues or Exactly against a constant " +
				"zero or nil), where getters would turn a nil message into a silent pass instead of a failing " +
				"test. Each read is reported at the field name.",
			Check: checkProtoGetter,
		},
		{Info: rule.Info{ID: selectDoneID, Family: "select", Source: hygieneSource, Class: rule.Risk, Summary: "every blocking select also waits on ctx.Done()"}, Build: selectDone},
		{
			Info: rule.Info{ID: entrypoint.NotifyContextID, Family: "signal", Source: entrypoint.ServiceSource, Class: rule.Risk, Summary: "handle termination with signal.NotifyContext in run"},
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
				settings := setting.Plain(analyzer, syntax.RunSettings{Function: entrypoint.DefaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured syntax.RunSettings) {
					checkNotifyContext(pass, configured.Function)
				})
			},
		},
		syntax.Configured(fieldAccessorsRule),
		maxWaitRule(),
		advanceMockClockRule(),
		{Info: rule.Info{ID: testPathsID, Family: "test", Source: testsyntax.HygieneSource, Class: rule.Risk, Summary: "no hardcoded or hand-made temporary paths in tests"}.Mirroring(rule.Whole("usetesting")), Build: testPaths},
		{Info: rule.Info{ID: testPortsID, Family: "test", Source: testsyntax.HygieneSource, Class: rule.Risk, Summary: "no hardcoded ports in tests"}, Build: testPorts},
		requireInSetupRule(),
		{Info: specificErrorInfo, IncludeEmptyPackages: true, Build: func() *analysis.Analyzer {
			return &analysis.Analyzer{Name: rule.AnalyzerName(specificErrorInfo.ID), Doc: syntax.Cite(specificErrorInfo.Summary, catalog(), specificErrorInfo.ID), Run: runSpecificError}
		}},
		{
			Info:    rule.Info{ID: "time-duration-type", Family: "time", Source: googleStyle, Class: rule.Risk, Summary: "durations are time.Duration, never a bare number such as timeoutSecs"},
			Details: durationTypeDoc,
			Check:   checkDurationType,
		},
	}
}
