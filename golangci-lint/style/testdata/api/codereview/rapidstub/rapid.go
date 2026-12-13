// Package rapid is a stub of pgregory.net/rapid for tests.
package rapid

// T is a stub of rapid.T.
type T struct{}

// Fatalf stops the property.
func (*T) Fatalf(string, ...any) {}

// Logf logs.
func (*T) Logf(string, ...any) {}

// Errorf reports a failure and keeps going.
func (*T) Errorf(string, ...any) {}
