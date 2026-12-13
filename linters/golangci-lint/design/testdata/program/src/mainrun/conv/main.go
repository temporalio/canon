package main

import (
	"context"
	"fmt"
	"os"
)

type code int

func run(ctx context.Context, args []string) int { return 0 }

// main converts with code(status) and int(c): a conversion calls nothing.
func main() {
	if status := run(context.Background(), os.Args); status != 0 {
		c := code(status)
		fmt.Fprintln(os.Stderr, c)
		os.Exit(int(c))
	}
}
