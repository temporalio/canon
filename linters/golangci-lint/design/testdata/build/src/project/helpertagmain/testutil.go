package main // want "test helper file testutil.go needs //go:build test_dep"

type tool struct{}

// main is a method, not the program's entry point.
func (tool) main() {}
