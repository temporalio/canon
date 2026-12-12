package lib

import (
	"fmt"
	"os"
)

var home = os.Getenv("HOME") // want "only main may use os.Getenv; pass it in as run does"

func show() {
	fmt.Fprintln(os.Stdout, os.Args) // want "only main may use os.Stdout" "only main may use os.Args"
	fmt.Fprintln(os.Stderr, home)    // want "only main may use os.Stderr"
	_ = os.Stdin                     // want "only main may use os.Stdin"
	_ = os.Environ()
}

func main() {
	_ = os.Args // want "only main may use os.Args"
}

// TestHelper is not in a _test.go file, so it is not a test entry point.
func TestHelper() { _ = os.Getenv("X") } // want "only main may use os.Getenv"
