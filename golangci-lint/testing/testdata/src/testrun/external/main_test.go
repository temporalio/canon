package main_test

import "testing"

// TestNothing is in package main_test, which cannot import package main
// and so cannot call run.
func TestNothing(t *testing.T) {}
