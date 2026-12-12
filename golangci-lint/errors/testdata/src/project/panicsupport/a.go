package panicsupport

import "testing"

type Logger struct{}

func (Logger) Fatal(string) {}

// Test is a stub for tests: its panics are fine.
type Test struct {
	T      *testing.T
	Logger Logger
}

func (t *Test) Listener() any { panic("user should implement this method for test") }
