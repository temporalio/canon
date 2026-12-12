package main

import "fmt"

// Where %w sits decides how the message reads in package main too.
func clone(err error, out string) error {
	return fmt.Errorf("git clone failed: %w: %s", err, out) // want `put %w at the end of the format`
}

func fetch(err error) error {
	return fmt.Errorf("git fetch: %w", err)
}

func main() { _, _ = clone(nil, ""), fetch(nil) }
