package helpertag // want "test helper file testmain.go needs //go:build test_dep"

// main outside package main is an ordinary function.
func main() {}
