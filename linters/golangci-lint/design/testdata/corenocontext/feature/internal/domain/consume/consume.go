package consume

import (
	std "context"
	"time"

	"example.org/project/feature/internal/domain/signatures"
	"example.org/project/feature/shell"
)

type request struct {
	ctx std.Context // want "consumes a context \\(std.Context\\)"
}

func Calls(ctx std.Context) {
	_ = std.Background()                      // want "consumes a context \\(std.Background\\)"
	_ = std.TODO()                            // want "consumes a context \\(std.TODO\\)"
	_, _ = std.WithCancel(ctx)                // want "consumes a context \\(std.WithCancel\\)" "consumes a context \\(argument to std.WithCancel\\)"
	_, _ = std.WithTimeout(nil, 0)            // want "consumes a context \\(std.WithTimeout\\)"
	_, _ = std.WithDeadline(nil, time.Time{}) // want "consumes a context \\(std.WithDeadline\\)"
	_ = std.WithValue(nil, "key", 0)          // want "consumes a context \\(std.WithValue\\)"
	_ = std.WithoutCancel(nil)                // want "consumes a context \\(std.WithoutCancel\\)"
	_ = std.Cause(nil)                        // want "consumes a context \\(std.Cause\\)"
	_ = std.AfterFunc(nil, func() {})         // want "consumes a context \\(std.AfterFunc\\)"
	_ = ctx.Done()                            // want "consumes a context \\(ctx.Done\\)"
	_ = ctx.Err()                             // want "consumes a context \\(ctx.Err\\)"
	_ = ctx.Value("key")                      // want "consumes a context \\(ctx.Value\\)"
	_, _ = ctx.Deadline()                     // want "consumes a context \\(ctx.Deadline\\)"
	_ = std.Context.Done                      // want "consumes a context \\(std.Context.Done\\)"
	_ = std.Canceled                          // want "consumes a context \\(std.Canceled\\)"
}

func CallsOutside(ctx std.Context, port shell.Port, callback func(std.Context)) {
	shell.Take(ctx) // want "consumes a context \\(argument to shell.Take\\)"
	port.Take(ctx)  // want "consumes a context \\(argument to port.Take\\)"
	callback(ctx)   // want "consumes a context \\(argument to callback\\)"
	receive := signatures.Ignore
	receive(ctx)                      // want "consumes a context \\(argument to receive\\)"
	signatures.Ignore(shell.Supply()) // want "consumes a context \\(result of shell.Supply passed to signatures.Ignore\\)"
}

func Store(ctx std.Context, requestPtr *request, m map[string]any, s []any, ch chan any) {
	requestPtr.ctx = ctx     // want "consumes a context \\(assignment of requestPtr.ctx\\)" "consumes a context \\(assignment of ctx\\)"
	local := ctx             // want "consumes a context \\(assignment of ctx\\)"
	_ = local                // want "consumes a context \\(assignment of local\\)"
	_ = request{ctx: ctx}    // want "consumes a context \\(composite literal containing ctx\\)"
	m["ctx"] = ctx           // want "consumes a context \\(assignment of ctx\\)"
	s[0] = ctx               // want "consumes a context \\(assignment of ctx\\)"
	ch <- ctx                // want "consumes a context \\(send of ctx\\)"
	_ = signatures.Supply()  // want "consumes a context \\(assignment of signatures.Supply\\(\\)\\)"
	_, _ = signatures.Pair() // want "consumes a context \\(assignment of signatures.Pair\\(\\)\\)"
}

func Return(ctx std.Context) std.Context {
	return ctx // want "consumes a context \\(return ctx\\)"
}

func ReturnOutside() std.Context {
	return shell.Supply() // want "consumes a context \\(return shell.Supply\\(\\)\\)"
}

func Capture(ctx std.Context) func() {
	return func() {
		signatures.Ignore(ctx) // want "consumes a context \\(closure captures ctx\\)"
		signatures.Ignore(ctx) // want "consumes a context \\(closure captures ctx\\)"
	}
}
