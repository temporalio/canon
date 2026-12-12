package main

import "context"

func main() { // want "handle termination with signal.NotifyContext in main or run"
	run(context.Background())
}

func run(ctx context.Context) {}
