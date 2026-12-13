package main

import (
	"flag"
	"os"
)

// main generates code and exits: nothing to cancel on termination.
func main() {
	out := flag.String("out", ".", "output directory")
	flag.Parse()
	_ = os.WriteFile(*out, nil, 0o600)
}
