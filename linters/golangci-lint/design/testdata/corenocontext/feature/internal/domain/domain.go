package domain

import ctx "context"

type Request struct {
	Context ctx.Context // want "uses context.Context; a core function that needs cancellation does I/O, so return an effect for the shell to perform instead"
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
