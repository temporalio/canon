package signatures

import (
	"context"

	"example.org/project/feature/shell"
)

type (
	Port         interface{ Take(context.Context) }
	PortAlias    = Port
	EmbeddedPort interface{ shell.Port }
	Callback     func(context.Context) context.Context
)

type Worker struct{}

func (Worker) Take(ctx context.Context) {}
func Ignore(_ context.Context)          {}
func Supply() context.Context           { return nil }
func Pair() (context.Context, int)      { return Supply(), 0 }
func TakePair(context.Context, int)     {}
func Keep[T any](context.Context, T)    {}

func Forward(ctx context.Context, port PortAlias, embedded EmbeddedPort, worker Worker) context.Context {
	Ignore((ctx))
	port.Take(ctx)
	embedded.Take(ctx)
	worker.Take(ctx)
	Worker.Take(worker, ctx)
	Keep[int](ctx, 1)
	Ignore(Supply())
	TakePair(Pair())
	_ = func() { Ignore(ctx) }
	_ = func() context.Context { return Forward(ctx, port, embedded, worker) }
	_ = func(ctx context.Context) { Ignore(ctx) }
	return Supply()
}

func ForwardPair() (context.Context, int) { return Pair() }
