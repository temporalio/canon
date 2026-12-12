package main

import (
	"context"
	"log"
	"os"
)

func run(ctx context.Context, args []string) error { return nil }

// main exits non-zero through log.Fatal, which prints and calls os.Exit(1).
func main() {
	if err := run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
