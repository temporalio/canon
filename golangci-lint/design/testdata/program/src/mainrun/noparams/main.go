package main

import "os"

func main() {
	if run() != nil {
		os.Exit(1)
	}
}

func run() error { // want "run should take a context.Context first"
	return nil
}
