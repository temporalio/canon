package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(run(context.Background()))
}

func run(ctx context.Context) int { return 0 } // want "no test in package main drives the program through run"
