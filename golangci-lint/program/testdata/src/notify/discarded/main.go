package main

import (
	"context"
	"os"
	"os/signal"
)

func main() { // want "handle termination with signal.NotifyContext in main or run"
	terminationContext(context.Background())
	run(context.Background())
}

func run(ctx context.Context) { <-ctx.Done() }

func terminationContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt) // want "use signal.NotifyContext"
	go func() {
		select {
		case <-signals:
			cancel()
		case <-ctx.Done():
		}
		signal.Stop(signals)
	}()
	return ctx, cancel
}
