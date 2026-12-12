package main

import (
	"context"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	subscribeFromMain()
	run(ctx)
}

func run(context.Context) { subscribeFromRun() }

func subscribeFromMain() {
	signal.Notify(make(chan os.Signal, 1), os.Interrupt) // want "use signal.NotifyContext"
}

func subscribeFromRun() { subscribe() }

func subscribe() {
	signal.Notify(make(chan os.Signal, 1), os.Interrupt) // want "use signal.NotifyContext"
}
