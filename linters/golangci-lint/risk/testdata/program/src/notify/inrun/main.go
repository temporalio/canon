package main

import (
	"context"
	"os"
	"os/signal"
)

func main() {
	run(context.Background())
}

func run(ctx context.Context) {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	_ = ctx
}
