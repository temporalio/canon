package main

import (
	"context"
	"os"
)

func main() {
	code, _ := run(context.Background())
	os.Exit(code)
}

func run(ctx context.Context) (int, error) { // want "run should take a context.Context first"
	return 0, nil
}
