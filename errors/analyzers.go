package errors

import (
	"slices"

	"github.com/temporalio/lintx/internal/runcache"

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
	allocating := runcache.New(newAllocatingIndex)
	return []syntax.Definition{
		{
			Info: rule.Info{ID: idAssertBehaviour, Source: source, Class: rule.Design, Family: "errors", Summary: "assert errors for behaviour, not type"},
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
			Info: rule.Info{ID: "error-compare-is", Source: googleStyle, Class: rule.Bug, Family: "errors", Summary: "compare errors with errors.Is and errors.As, never == or a type assertion"}.
				Mirroring(rule.Whole("errorlint")),
			Details: "Flags == and != where either side has the error interface type and neither side is nil, a case other " +
				"than nil of a switch on a value of the error interface type, which compares with ==, and type " +
				"assertions and type switches on a value of the error interface type. Bodies of methods named Is, As, Unwrap " +
				"and Error are not checked.",
			Check: checkErrorCompare,
		},
		{
			Info: rule.Info{ID: "error-string-concat", Class: rule.Bug, Family: "errors", Source: "general Go correctness and hygiene", Summary: "combine errors with errors.Join or %w, not string concatenation."},
			Details: "Flags err.Error(), for any error value, when the string built from it becomes an error: it is passed, " +
				"directly or through +, +=, parentheses or fmt.Sprintf, to a call that returns only an error, such as " +
				"errors.New, fmt.Errorf or an error constructor, or it is assigned to a variable that the same " +
				"function passes to such a call in the same way. Not flagged: a call that is also given the error " +
				"itself as an argument, such as NewApplicationError(err.Error(), \"type\", err), which keeps the " +
				"error in the chain, and one given an error, or slice of errors, built from parts of the error, such as " +
				"NewMultiOperationExecution(err.Error(), []error{err.OperationErrors()[0], other}), which rebuilds the " +
				"error with a part changed; a constructor other than errors.New and fmt.Errorf that has no error parameter, " +
				"such as serviceerror.NewUnavailable(err.Error()), which translates the error into a type that cannot " +
				"hold a cause, so that %w or errors.Join would replace the type the code chose rather than keep the " +
				"chain; a constructor whose every error parameter is given another error and that has no parameter of slice of errors, " +
				"such as NewDestinationDownError(callErr.Error(), saveErr), whose one cause is the error the code chose, so that " +
				"joining the error into it would change that cause rather than keep a chain (Go's errors blog: whether to wrap " +
				"is a choice about what the error exposes); and a string built for another purpose, such as a log message, a warning list or " +
				"an Error method's result.",
			Check: checkErrorStringConcat,
		},
		{
			Info:    rule.Info{ID: "error-typed-nil", Source: googleStyle, Class: rule.Bug, Family: "errors", Summary: "do not return a typed nil pointer as an error"},
			Details: typedNilDoc,
			Check:   func(pass *analysis.Pass) { checkTypedNil(pass, allocating.Get(pass.Fset)) },
		},
		{
			Info:    rule.Info{ID: "errorf-wrap-last", Source: googleStyle, Class: rule.Style, Family: "errors", Summary: "put %w at the end: \"...: %w\""},
			Details: wrapLastDoc,
			Check:   checkWrapLast,
		},
		{
			Info: rule.Info{
				ID: idHandleOnce, Class: rule.Style, Family: "errors", Source: source + "; Bill Kennedy, Ardan Labs (Ultimate Go, Service)",
				Summary: "handle an error once: either log it or return it, never both",
			},
			Details: handleOnceDetail + " " + errorBranchLogDetail,
			Check:   checkHandleOnce,
		},
		{
			Info:    rule.Info{ID: idInBandError, Source: sourceReview, Class: rule.Design, Family: "errors", Summary: "no in-band errors: return an extra error or bool instead of -1, \"\" or nil"},
			Details: inBandErrorHow,
			Check:   checkInBandErrors,
		},
		{
			Info:    rule.Info{ID: "must-functions", Source: googleStyle, Class: rule.Bug, Family: "errors", Summary: "a Must function panics on failure and is called only at package initialization or in tests"},
			Details: mustDoc,
			Check:   checkMust,
		},
		{
			Info:    rule.Info{ID: idNoErrorText, Source: source, Class: rule.Bug, Family: "errors", Summary: "never inspect err.Error() text"},
			Details: noErrorTextDetail,
			Check:   checkErrorText,
		},
		{
			Info:    rule.Info{ID: idNoSentinels, Source: source, Class: rule.Design, Family: "errors", Summary: "avoid sentinel errors as API"},
			Details: "Flags exported package-level variables whose type implements error.",
			Check:   checkExportedSentinels,
		},
		{
			Info:    rule.Info{ID: "no-library-panic", Source: effectiveGo, Class: rule.Risk, Family: "errors", Summary: "keep panic out of library code; return errors"},
			Details: noLibraryPanicDoc,
			Check:   checkLibraryPanic,
		},
		{
			Info: rule.Info{ID: "no-panic-with-logger", Source: conventionSource, Class: rule.Risk, Family: "errors", Summary: "no panic() in production code where a logger is available"},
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
		{Info: opaqueerrorsInfo, IncludeEmptyPackages: true, Build: func() *analysis.Analyzer {
			return &analysis.Analyzer{Name: opaqueerrorsInfo.ID, Doc: syntax.Cite(opaqueerrorsInfo.Summary, catalog(), opaqueerrorsInfo.ID), Run: runOpaqueErrors}
		}},
		{
			Info: rule.Info{ID: "recoverable-error-returned", Source: conventionSource, Class: rule.Bug, Family: "errors", Summary: "a recoverable operational error is returned, never Fatal, DPanic or panic"},
			Details: "Flags a call whose name starts with Fatal, DPanic, Dpanic or Panic (any case), or the builtin panic, " +
				"in a branch of an if statement that runs when a recoverable error happened: its condition tests for context.Canceled, " +
				"context.DeadlineExceeded, a context's Err method, syscall.ENOSPC, os.ErrDeadlineExceeded or net.Error, or for a variable " +
				"the if's init assigns from one of them, as err := ctx.Err() does. The test's polarity decides the branch: a comparison with " +
				"nil holds the error when it is !=, a comparison with another value when it is ==, and any other test, such as errors.Is, " +
				"errors.As or the ok of a net.Error assertion, when it is true; ! inverts it, and a test on either side of && or || counts. " +
				"The body is checked when the condition holds such an error and the else branch when its negation does, so a guard such as " +
				"ctx.Err() == nil, which skips the branch on cancellation, does not make a crash in its body one for the context's error.",
			Check: checkRecoverable,
		},
		{
			Info: rule.Info{ID: "strconv-error", Class: rule.Bug, Family: "errors", Source: "general Go correctness and hygiene", Summary: "check strconv parse errors."}.Mirroring(rule.Whole("errcheck")),
			Details: "Flags a call to a strconv function that returns an error when the call is a statement on its own " +
				"or its error result is assigned to the blank identifier.",
			Check: checkStrconvError,
		},
		{
			Info: rule.Info{ID: "unchecked-close", Class: rule.Bug, Family: "errors", Source: "general Go correctness and hygiene", Summary: "check Close, Flush and Sync errors on writable resources."}.Mirroring(rule.Whole("errcheck")),
			Details: "Flags a Close, Flush or Sync method call that returns only an error, on a value whose type (or " +
				"pointer type) has a Write method, when the call is a statement, is deferred or started as a " +
				"goroutine, or has its result assigned to the blank identifier. Not flagged: a call on a local " +
				"variable whose every assignment in its function is the result of os.Open, or of os.OpenFile with " +
				"a constant read-only flag, since a file opened only for reading has no writes to lose; and a Close " +
				"of a local variable that its function first syncs with a Sync call whose error it checks and after " +
				"that neither writes to with a Write, WriteString, WriteAt, ReadFrom or Truncate method nor " +
				"passes to a call, since its writes are already flushed and checked; and a local variable that its " +
				"function assigns, only with results of calls such as tls.Dial, and never writes to: every other use " +
				"of it is an == or != comparison or a Close, Flush or Sync call on it, as for a connection dialed " +
				"only to test the handshake; and a call, neither deferred nor started as a goroutine, on a failure " +
				"path: its statement is followed in the same block, after only statements that do not branch, by a " +
				"return statement whose final result is an error that is not nil, either a call of fmt.Errorf or " +
				"errors.New or an error variable that an enclosing if statement's condition checks with err != nil " +
				"(alone or joined to others by &&), since the operation has already failed and its error is " +
				"reported, so a lost write has nothing more to report.",
			Check: checkUncheckedClose,
		},
		{
			Info:    rule.Info{ID: idWrapErrors, Source: source, Class: rule.Style, Family: "errors", Summary: "wrap errors with context when returning them up a layer"}.Mirroring(rule.Whole("wrapcheck")),
			Details: wrapErrorsDetail(),
			Configure: func(analyzer *analysis.Analyzer) {
				wrap := setting.PlainFlags(analyzer, wrapSettings{IgnoreSigs: defaultIgnoreSigs()}, nil)
				analyzer.Run = setting.Run(wrap, func(pass *analysis.Pass, wrap wrapSettings) {
					checkWrapErrors(pass, slices.Concat(wrap.IgnoreSigs, wrap.ExtraIgnoreSigs))
				})
			},
		},
	}
}
