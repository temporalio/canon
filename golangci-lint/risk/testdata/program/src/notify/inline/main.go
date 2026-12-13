package main

import (
	"context"
	"os"
	"os/signal"
)

func main() {
	run(terminationContext(context.Background()))
}

func run(ctx context.Context) { <-ctx.Done() }

func terminationContext(parent context.Context) context.Context {
	ctx, cancel := context.WithCancel(parent)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	go func() {
		select {
		case <-signals:
			cancel()
		case <-ctx.Done():
		}
		signal.Stop(signals)
	}()
	return ctx
}
