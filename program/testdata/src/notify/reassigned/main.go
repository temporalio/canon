package main

import (
	"context"
	"os"
	"os/signal"
)

func main() { // want "handle termination with signal.NotifyContext in main or run"
	ctx, cancel := context.WithCancel(context.Background())
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt) // want "use signal.NotifyContext"
	signals = make(chan os.Signal, 1)
	go func() {
		<-signals
		cancel()
	}()
	<-ctx.Done()
}
