package bug

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"

	"github.com/temporalio/lintx/internal/errorsyntax"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/syncsyntax"
	"github.com/temporalio/lintx/internal/syntax"
	"github.com/temporalio/lintx/internal/testsyntax"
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
		{Info: rule.Info{ID: benchmarkLoopID, Family: "benchmark", Source: testsyntax.HygieneSource, Class: rule.Bug, Summary: "benchmarks use b.Loop() or reset the timer correctly"}, Build: benchmarkLoop},
		{
			Info:    rule.Info{ID: idNoNilChannel, Family: "channel", Source: syncsyntax.CheneySource, Class: rule.Bug, Summary: "don't send to or receive from a nil channel"},
			Details: "Flags sends, receives and range loops on a local channel declared with var and no initializer that the function never assigns or takes the address of.",
			Check:   checkNilChannel,
		},
		{
			Info:    rule.Info{ID: idSenderCloses, Family: "channel", Source: syncsyntax.CheneySource, Class: rule.Bug, Summary: "only the sender closes a channel"},
			Details: "Flags close of a bidirectional channel parameter in a function that receives from it and never sends on it.",
			Check:   checkSenderCloses,
		},
		{Info: rule.Info{ID: constantTimeID, Family: "crypto", Class: rule.Bug, Source: source, Summary: "compare secrets in constant time"}, Build: newConstantTime},
		{Info: rule.Info{ID: homemadeCryptoID, Family: "crypto", Class: rule.Bug, Source: source, Summary: "no home-made or unapproved cryptography"}, Build: newHomemadeCrypto},
		{Info: rule.Info{ID: seededRandID, Family: "crypto", Class: rule.Bug, Source: source, Summary: "do not seed random generators by hand for security purposes"}, Build: newSeededRand},
		{
			Info: rule.Info{ID: "defer-in-loop", Family: "defer", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "no defer inside a loop body."}.Mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop")),
			Details: "Flags a defer statement whose innermost enclosing for or range loop is in the same function. " +
				"A defer inside a function literal that is itself inside a loop is not flagged, and neither is a " +
				"defer that releases what an iteration variable of the loop selects from outside it: the deferred " +
				"call mentions a variable the loop's own clause declares (a range key or value, or a variable " +
				"of the for statement's init), and every other variable it mentions, apart from those declared " +
				"in the defer itself, is declared outside the loop, as in for i := range managers { " +
				"managers[i].Start(); defer managers[i].Stop() }, where each element lives until the function " +
				"returns by design. A defer of something the iteration creates, such as f, _ := os.Open(name); " +
				"defer f.Close(), or of nothing the iteration selects, such as mu.Lock(); defer mu.Unlock(), " +
				"is still flagged.",
			Check: checkDeferInLoop,
		},
		{
			Info: rule.Info{ID: "error-compare-is", Family: "error", Source: errorsyntax.GoogleStyle, Class: rule.Bug, Summary: "compare errors with errors.Is and errors.As, never == or a type assertion"}.
				Mirroring(rule.Whole("errorlint")),
			Details: "Flags == and != where either side has the error interface type and neither side is nil, a case other " +
				"than nil of a switch on a value of the error interface type, which compares with ==, and type " +
				"assertions and type switches on a value of the error interface type. Bodies of methods named Is, As, Unwrap " +
				"and Error are not checked.",
			Check: checkErrorCompare,
		},
		{Info: opaqueErrorInfo, IncludeEmptyPackages: true, Build: func() *analysis.Analyzer {
			return &analysis.Analyzer{Name: rule.AnalyzerName(opaqueErrorInfo.ID), Doc: syntax.Cite(opaqueErrorInfo.Summary, catalog(), opaqueErrorInfo.ID), Run: runOpaqueErrors}
		}},
		{
			Info: rule.Info{ID: "error-recoverable-return", Family: "error", Source: errorsyntax.ConventionSource, Class: rule.Bug, Summary: "a recoverable operational error is returned, never Fatal, DPanic or panic"},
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
			Info: rule.Info{ID: "error-strconv", Family: "error", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "check strconv parse errors."}.Mirroring(rule.Whole("errcheck")),
			Details: "Flags a call to a strconv function that returns an error when the call is a statement on its own " +
				"or its error result is assigned to the blank identifier.",
			Check: checkStrconvError,
		},
		{
			Info: rule.Info{ID: "error-string-concat", Family: "error", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "combine errors with errors.Join or %w, not string concatenation."},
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
			Info:    rule.Info{ID: idNoErrorText, Family: "error", Source: errorsyntax.Source, Class: rule.Bug, Summary: "never inspect err.Error() text"},
			Details: noErrorTextDetail,
			Check:   checkErrorText,
		},
		{
			Info:    rule.Info{ID: "error-typed-nil", Family: "error", Source: errorsyntax.GoogleStyle, Class: rule.Bug, Summary: "do not return a typed nil pointer as an error"},
			Details: typedNilDoc,
			Check:   func(pass *analysis.Pass) { checkTypedNil(pass, allocating.Get(pass.Fset)) },
		},
		{
			Info: rule.Info{ID: "error-unchecked-close", Family: "error", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "check Close, Flush and Sync errors on writable resources."}.Mirroring(rule.Whole("errcheck")),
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
		failpointHandleRule(),
		{
			Info: rule.Info{ID: "float-equality", Family: "float", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "no floating-point equality comparisons."},
			Details: "Flags == and != with a floating-point or complex operand when an operand is computed by floating-point " +
				"arithmetic in the function, where rounding makes exact equality unreliable: after parentheses and " +
				"conversions, it is a non-constant +, -, * or / expression of floating-point or complex type, or a " +
				"variable declared in the function that the function assigns such an expression or updates with " +
				"+=, -=, *= or /=. Values that are stored, passed, parsed or returned without arithmetic in the " +
				"function, such as a field, a parameter, a call's result or a constant, compare exactly as set, " +
				"so comparing them is a test of identity or change, not of computed closeness, and is not flagged. " +
				"Also not flagged: both operands constant; both sides the same expression (the x != x NaN test); a " +
				"computed variable compared with the constant 0, a test for nothing accumulated or a guard before " +
				"dividing; a comparison of two operands that the same function also orders with <, <=, > or >=, as " +
				"a sort comparator's tie-break does, where a tolerance would break the ordering; and a test of " +
				"whether a stored value changed, which a tolerance would miss: one operand is a variable the " +
				"function sets once from a plain read of a stored value E (an identifier or field selection chain, " +
				"as in old := r.rate), and the other is a computed value the function stores in E, by assigning it " +
				"to E or keying it into a composite literal under E's field name.",
			Check: checkFloatEquality,
		},
		{
			Info:    rule.Info{ID: "func-must-prefix", Family: "func", Source: errorsyntax.GoogleStyle, Class: rule.Bug, Summary: "a Must function panics on failure and is called only at package initialization or in tests"},
			Details: mustDoc,
			Check:   checkMust,
		},
		{
			Info: rule.Info{ID: idCopyLock, Family: "lock", Source: syncsyntax.SourceReview, Class: rule.Bug, Summary: "don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type"}.
				Mirroring(rule.Check("govet", "copylocks")),
			Details: "A value contains a lock when its type is one of sync's Cond, Map, Mutex, Once, Pool, RWMutex or WaitGroup, " +
				"strings.Builder or any sync/atomic type, or a struct or array holding one by value. Flags such values as " +
				"parameters and receivers; returned, assigned or declared from an addressable expression or map element; passed to " +
				"a call other than a conversion or a built-in function (unsafe.Sizeof, Alignof and Offsetof are built-ins); " +
				"or used as a range value. Every copy is flagged, used or not. A result type is not a copy in itself: " +
				"returning a new value, such as a constructor's composite literal, copies nothing, as vet's copylocks " +
				"also holds, so only a return of an existing variable, field, element or pointer target is flagged.",
			Check: checkCopyLocks,
		},
		syntax.Configured(muGuardedInsideRule),
		syntax.Configured(muReadNeedsLockRule),
		syntax.Configured(muWriteNeedsLockRule),
		syntax.Configured(lockUnlockPairedRule),
		syntax.Configured(lockedCallerRule),
		syntax.Configured(lockedNoRelockRule),
		{
			Info: rule.Info{ID: "log-key-value", Family: "log", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "structured log calls use key-value pairs with constant keys."}.Mirroring(rule.Whole("sloglint"), rule.Whole("loggercheck")),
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
		{
			Info: rule.Info{ID: "loop-spin", Family: "loop", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "no for loop that spins without blocking."},
			Details: "Flags a for statement (not a range statement) whose body contains only continue statements and " +
				"calls to runtime.Gosched, and whose body either calls runtime.Gosched or is empty with a " +
				"condition that does no work: no condition, or one that calls nothing but built-ins, conversions " +
				"and sync/atomic loads. As in staticcheck's SA5002, an empty loop whose condition calls another " +
				"function, such as for drain() {}, does work on every iteration and is not flagged, and neither " +
				"is a condition that receives from a channel.",
			Check: checkSpinLoop,
		},
		{
			Info: rule.Info{ID: "proto-copy", Family: "proto", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "do not copy protocol buffer messages by value."}.Mirroring(rule.Check("govet", "copylocks")),
			Details: "Flags a parameter, result, variable or struct field whose type is a message struct type T (where *T " +
				"has a ProtoReflect method that is not promoted through an embedded pointer), a dereference *m that " +
				"yields such a value, and a composite literal T{} that is not immediately addressed with &. Not " +
				"flagged, because nothing is copied: a variable declared without a value (var m T), a variable " +
				"declared from or assigned a composite literal (m := T{...}, var m = T{...}, m = T{...}), and a struct type that holds the " +
				"message through an embedded pointer, such as struct{ *pb.Info }, whose copies share the message.",
			Check: checkProtoCopy,
		},
		{
			Info: rule.Info{ID: "proto-equality", Family: "proto", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "compare protocol buffer messages with proto.Equal."},
			Details: "Flags == and != between two protocol buffer messages (types with a ProtoReflect method) when neither " +
				"side is nil, and reflect.DeepEqual with a message argument. Not flagged, as identity checks: a " +
				"variable compared with an argument of the call that assigned it, such as y := f(x) then y != x " +
				"(did f return a new message?), where m.GetF() and m.F count as the same argument; a range value " +
				"compared with an element of what it ranges over, a composite literal listing it or a slice the " +
				"function appends it to (which element is this?); and a comparison in the body of an if statement " +
				"whose condition only tests its operands for nil, joined by ||, as in if a == nil || b == nil " +
				"{ return a == b }, where == agrees with proto.Equal; and operands that may hold the same pointer, " +
				"following parameters to the arguments the package passes for them (to functions of the package and " +
				"to function literals bound to variables) and range values to the elements of the composite literal " +
				"ranged over, as in a helper given config, failover and one of the two, which asks original == config " +
				"(which one is this?).",
			Check: checkProtoEquality,
		},
		syntax.Configured(timeUnixNanosRule),
		syntax.Configured(rlockedCallerRule),
		{
			Info: rule.Info{ID: "select-empty", Family: "select", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "no select {} or busy loops with an empty default in production code."},
			Details: "In files that are not tests, flags a select statement with no cases, and, as staticcheck's SA5004 " +
				"does, a select statement with an empty default case that is the whole body of a for loop. A " +
				"non-blocking select followed by other statements in the loop, such as a priority check before a " +
				"blocking select, does not spin and is not flagged.",
			Check: checkEmptySelect,
		},
		{Info: parsedBoundsInfo, IncludeEmptyPackages: true, Build: func() *analysis.Analyzer {
			return &analysis.Analyzer{Name: rule.AnalyzerName(parsedBoundsInfo.ID), Doc: syntax.Cite(parsedBoundsInfo.Summary, catalog(), parsedBoundsInfo.ID), Run: runParsedBounds, Requires: []*analysis.Analyzer{buildssa.Analyzer}}
		}},
		{
			Info: rule.Info{ID: "testify-proto-equal", Family: "testify", Class: rule.Bug, Source: "general Go correctness and hygiene", Summary: "do not compare protocol buffer messages with testify's Equal."},
			Details: "Flags calls to the Equal, NotEqual, EqualValues, NotEqualValues, Exactly and ObjectsAreEqual " +
				"functions and methods (and their f variants) of testify's assert, require and suite packages " +
				"that compare a protocol buffer message: one passed for their expected or actual parameter. A " +
				"message among the message and format arguments, as in s.Equal(want, m.GetState(), \"m: %v\", m), " +
				"is only printed and not flagged. Use protocmp with cmp.Diff.",
			Check: checkTestifyProtoEqual,
		},
		{Info: rule.Info{ID: idTimeDomains, Family: "time", Class: rule.Bug, Source: sourceGuide, Summary: "no arithmetic or comparison between logical and physical timestamps"}, Build: func() *analysis.Analyzer {
			return configured(timeDomains, "logicalTypes", "physicalTypes", "toPhysical", "toLogical")
		}},
		{Info: rule.Info{ID: idHistoricalOffset, Family: "time", Class: rule.Bug, Source: sourceGuide, Summary: "convert a historical timestamp with the offset recorded at that time"}, Build: func() *analysis.Analyzer {
			return configured(historicalOffset, "offsets", "toPhysical", "toLogical", "historicalFields")
		}},
		{Info: rule.Info{ID: idShardAddTasks, Family: "time", Class: rule.Bug, Source: sourceGuide, Summary: "ShardContext.AddTasks needs an explicit logical-to-physical conversion"}, Build: func() *analysis.Analyzer {
			return configured(shardAddTasks, "logicalTypes", "physicalTypes", "toPhysical", "toLogical", "offsets", "addTasks", "tasksField", "immediateCategories", "convertedTasks")
		}},
		{Info: rule.Info{ID: idSkippedOnce, Family: "time", Class: rule.Bug, Source: sourceGuide, Summary: "subtract AccumulatedSkippedDuration exactly once per value"}, Build: func() *analysis.Analyzer { return configured(skippedOnce, "offsets", "toPhysical", "toLogical") }},
	}
}
