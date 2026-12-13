package main

import (
	"context"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := terminationContext(context.Background())
	defer stop()
	<-ctx.Done()
}

func terminationContext(parent context.Context) (context.Context, context.CancelFunc) {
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
	return ctx, cancel
}
