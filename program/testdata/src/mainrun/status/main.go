package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	code := run(context.Background())
	fmt.Fprint(os.Stderr, "done")
	fmt.Fprintf(os.Stderr, "%d\n", code)
	os.Exit(code)
}

func run(ctx context.Context) int {
	return 0
}
