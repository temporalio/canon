package main

import (
	"context"
	"log"
	"os"
)

func run(ctx context.Context, args []string) error { return nil }

// main only prints the error: the program still exits with status 0.
func main() { // want "main should call os.Exit or log.Fatal so that a failure gives a non-zero status"
	if err := run(context.Background(), os.Args); err != nil {
		log.Print(err) // want "move log.Print into run"
	}
}
