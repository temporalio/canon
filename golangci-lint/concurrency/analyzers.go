package concurrency

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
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
			Info: rule.Info{ID: "atomic-functions", Class: rule.Risk, Family: "concurrency", Source: "general Go correctness and hygiene", Summary: "use atomic types instead of sync/atomic functions on raw fields."},
			Details: "Flags every call to a package-level function of sync/atomic, such as atomic.AddInt64. " +
				"Values that are accessed atomically should be atomic.Int64 and its relatives, which cannot " +
				"also be read or written directly.",
			Check: checkAtomicFunctions,
		},
		{
			Info:    rule.Info{ID: "channel-direction", Source: googleStyle, Class: rule.Style, Family: "concurrency", Summary: "channel parameters are directional when the function only sends or only receives"},
			Details: channelDirectionDoc,
			Check:   checkChannelDirection,
		},
		{
			Info: rule.Info{ID: idCopyLock, Source: sourceReview, Class: rule.Bug, Family: "concurrency", Summary: "don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type"}.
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
		{
			Info: rule.Info{ID: "empty-select", Class: rule.Bug, Family: "concurrency", Source: "general Go correctness and hygiene", Summary: "no select {} or busy loops with an empty default in production code."},
			Details: "In files that are not tests, flags a select statement with no cases, and, as staticcheck's SA5004 " +
				"does, a select statement with an empty default case that is the whole body of a for loop. A " +
				"non-blocking select followed by other statements in the loop, such as a priority check before a " +
				"blocking select, does not spin and is not flagged.",
			Check: checkEmptySelect,
		},
		{
			Info: rule.Info{
				ID: idGoroutineStops, Class: rule.Risk, Family: "concurrency", Source: cheneySource + "; Go Code Review Comments",
				Summary: "never start a goroutine without knowing when it will stop",
			},
			Details: goroutineStopsDetail,
			Check:   checkGoroutineStops,
		},
		syntax.Configured(goroutineLifecycleCtxRule),
		syntax.Configured(goroutineOwnerHasLifecycleRule),
		syntax.Configured(goroPoolArgumentsRule),
		{Info: rule.Info{ID: goroutineSendID, Source: hygieneSource, Class: rule.Risk, Family: "concurrency", Summary: "goroutines send on buffered channels or select on ctx.Done()"}, Build: goroutineSend},
		{
			Info: rule.Info{ID: idGoroutineWaited, Source: bourgonSource, Class: rule.Risk, Family: "concurrency", Summary: "every long-running goroutine has a stop mechanism and something waits for it to exit"},
			Details: "Flags go statements running a function literal or a function of the same package whose body has a for " +
				"loop with no condition (a long-running goroutine) but never signals completion: no Done() call, no close, no " +
				"channel send and no decrement of a sync/atomic counter or sync.WaitGroup (Add with a negative constant). " +
				"Not flagged either: a goroutine stopped by a handshake, a select case that receives from a channel and does nothing but return, " +
				"where the channel is made only unbuffered and the package sends on it: that send completes only when the goroutine takes the value " +
				"and returns, so the stopper waits for the exit. Closing the channel, or a buffered one, waits for nothing and does not count.",
			Check: checkGoroutineWaited,
		},
		syntax.Configured(muGuardedInsideRule),
		{Info: rule.Info{ID: lockBlockingID, Source: hygieneSource, Class: rule.Risk, Family: "concurrency", Summary: "no lock held across a blocking call"}, Build: lockBlocking},
		{Info: rule.Info{ID: lockOrderID, Source: hygieneSource, Class: rule.Risk, Family: "concurrency", Summary: "functions taking several locks document the lock order"}, Build: lockOrder},
		syntax.Configured(lockUnlockPairedRule),
		syntax.Configured(lockedCallerRule),
		syntax.Configured(lockedNoRelockRule),
		syntax.Configured(lockedSuffixEarnedRule),
		syntax.Configured(muReadNeedsLockRule),
		syntax.Configured(muWriteNeedsLockRule),
		syntax.Configured(muEmbeddedMutexRule),
		syntax.Configured(noBareGoRule),
		{
			Info:    rule.Info{ID: "no-constructor-goroutine", Source: googleStyle, Class: rule.Risk, Family: "concurrency", Summary: "do not spawn goroutines in constructors or init"},
			Details: noConstructorGoroutineDoc,
			Check:   checkConstructorGoroutine,
		},
		syntax.Configured(muNamedMutexRule),
		{
			Info:    rule.Info{ID: idNoNilChannel, Source: cheneySource, Class: rule.Bug, Family: "concurrency", Summary: "don't send to or receive from a nil channel"},
			Details: "Flags sends, receives and range loops on a local channel declared with var and no initializer that the function never assigns or takes the address of.",
			Check:   checkNilChannel,
		},
		{
			Info:    rule.Info{ID: idNoSelfWait, Source: cheneySource, Class: rule.Style, Family: "concurrency", Summary: "if a function waits on its own goroutine, do the work directly"},
			Details: noSelfWaitDetail,
			Check:   checkSelfWait,
		},
		syntax.Configured(rlockedCallerRule),
		{Info: rule.Info{ID: selectDoneID, Source: hygieneSource, Class: rule.Risk, Family: "concurrency", Summary: "every blocking select also waits on ctx.Done()"}, Build: selectDone},
		{
			Info:    rule.Info{ID: idSenderCloses, Source: cheneySource, Class: rule.Bug, Family: "concurrency", Summary: "only the sender closes a channel"},
			Details: "Flags close of a bidirectional channel parameter in a function that receives from it and never sends on it.",
			Check:   checkSenderCloses,
		},
		{
			Info: rule.Info{ID: "spin-loop", Class: rule.Bug, Family: "concurrency", Source: "general Go correctness and hygiene", Summary: "no for loop that spins without blocking."},
			Details: "Flags a for statement (not a range statement) whose body contains only continue statements and " +
				"calls to runtime.Gosched, and whose body either calls runtime.Gosched or is empty with a " +
				"condition that does no work: no condition, or one that calls nothing but built-ins, conversions " +
				"and sync/atomic loads. As in staticcheck's SA5002, an empty loop whose condition calls another " +
				"function, such as for drain() {}, does work on every iteration and is not flagged, and neither " +
				"is a condition that receives from a channel.",
			Check: checkSpinLoop,
		},
		{
			Info:    rule.Info{ID: idSynchronousAPI, Source: cheneySource, Class: rule.Design, Family: "concurrency", Summary: "leave concurrency to the caller: exported functions are synchronous"},
			Details: synchronousAPIDetail,
			Check:   checkSynchronousAPI,
		},
		{
			Info: rule.Info{ID: idSynchronous, Source: sourceReview, Class: rule.Design, Family: "concurrency", Summary: "prefer synchronous functions; don't return a channel just to be asynchronous"},
			Details: "Flags a function that returns a channel and contains a go statement. Not flagged: an adapter that only runs " +
				"a synchronous function in a goroutine, whose body is ch := make(chan T, n) with a constant n of at least 1, " +
				"go func() { ch <- f(...) }() with a statically called f, and return ch, when f is exported if the adapter " +
				"is: callers that want no concurrency call f themselves, and the goroutine ends when f returns, since its " +
				"one send fits in the buffer, so it is the caller-side go statement Code Review Comments recommends, " +
				"written once.",
			Check: checkSynchronous,
		},
		syntax.Configured(muUnguardedOutsideRule),
	}
}
