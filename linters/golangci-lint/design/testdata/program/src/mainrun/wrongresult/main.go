package main

import (
	"context"
	"os"
)

func main() {
	_ = run(context.Background())
	os.Exit(0)
}

func run(ctx context.Context) string { // want "run should take a context.Context first"
	return ""
}
