package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(start(context.Background()))
}

func start(ctx context.Context) int {
	return 0
}
