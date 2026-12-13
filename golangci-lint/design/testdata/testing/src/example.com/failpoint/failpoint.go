package failpoint

import (
	"context"

	"example.com/failpoint/keys"
)

type Key = keys.Key

type Mode int

const Always Mode = 0

type Failpoint[T any] struct{}

func (f *Failpoint[T]) Wait(ctx context.Context) error { return nil }

func (f *Failpoint[T]) Done() <-chan struct{} { return nil }

func (f *Failpoint[T]) Disable() {}

func Hold[T any](ctx context.Context, key Key, recur Mode) (context.Context, *Failpoint[T]) {
	return ctx, &Failpoint[T]{}
}

func Fail[T any](ctx context.Context, key Key, value T, recur Mode) context.Context {
	return ctx
}

func Enabled(key Key) bool { return false }
