package domain

import ctx "context"

type Request struct {
	Context ctx.Context // want "uses context.Context; let the shell handle cancellation and return effects for it to perform"
}

type Port interface {
	Run(ctx.Context) // want "uses context.Context"
}

func Forward(c ctx.Context) ctx.Context { // want "uses context.Context" "uses context.Context"
	return c
}

func New() {
	_, cancel := ctx.WithCancel(ctx.Background()) // want "uses context.WithCancel" "uses context.Background"
	cancel()
}

var _ = ctx.Canceled // want "uses context.Canceled"

func ForwardToPort(c ctx.Context, p Port) { // want "uses context.Context"
	p.Run(c)
}
