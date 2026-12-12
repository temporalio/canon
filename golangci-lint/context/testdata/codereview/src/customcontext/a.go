package customcontext

import (
	"context"
	"time"
)

type MyContext struct{ context.Context } // want "type MyContext implements context.Context"

type ptrContext struct{} // want "type ptrContext implements context.Context"

func (*ptrContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (*ptrContext) Done() <-chan struct{}       { return nil }
func (*ptrContext) Err() error                  { return nil }
func (*ptrContext) Value(key any) any           { return nil }

// takesPtr uses ptrContext in a signature in place of context.Context.
func takesPtr(ctx *ptrContext) {}

type Iface interface { // want "type Iface implements context.Context"
	context.Context
	Extra()
}

type richContext interface { // want "type richContext implements context.Context"
	context.Context
	Logger() string
}

// returnsRich uses richContext as a result.
func returnsRich() richContext { return nil }

type Alias = context.Context

type Generic[T any] struct{ context.Context }

type plain struct{}

// takesPlain uses a type that is not a context in a signature.
func takesPlain(p plain, f func()) {}

// valueCopy is an implementation callers only ever see as a context.Context,
// like the standard library's own context types.
type valueCopy struct {
	context.Context
	values context.Context
}

func (c *valueCopy) Value(key any) any { return c.values.Value(key) }

// CopyValues returns its result as a context.Context.
func CopyValues(dst, src context.Context) context.Context {
	return &valueCopy{Context: dst, values: src}
}

func local() {
	type inner struct{ context.Context }
	_ = inner{}
	type innerUsed struct{ context.Context } // want "type innerUsed implements context.Context"
	use := func(c innerUsed) {}
	_ = use
}
