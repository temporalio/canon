package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(run(context.Background()))
}

func run(ctx context.Context) int { return 0 }

func helper() int { return 1 }
